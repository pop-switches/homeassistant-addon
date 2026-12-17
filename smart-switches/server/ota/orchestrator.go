package ota

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/pop-switches/homeassistant-addon/smart-switches/firmware"
	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
)

// State is where an update job is (ARCH-005 state diagram).
type State string

const (
	StateQueued            State = "queued"
	StateDownloadingBundle State = "downloading_bundle"
	StateUploading         State = "uploading"
	StateVerifying         State = "verifying"
	StateRebooting         State = "rebooting"
	StateConfirming        State = "confirming"
	StateSucceeded         State = "succeeded"
	StateFailed            State = "failed"
	StateRolledBack        State = "rolled_back"
)

// Done reports whether the job has finished.
func (s State) Done() bool {
	return s == StateSucceeded || s == StateFailed || s == StateRolledBack
}

var (
	ErrBusy          = errors.New("another update is in progress")
	ErrOffline       = errors.New("device is offline")
	ErrNotCapable    = errors.New("device cannot take OTA updates")
	ErrNoRelease     = errors.New("no firmware release is known for this device")
	ErrWrongVersion  = errors.New("only the latest release can be installed")
	ErrNoJob         = errors.New("no update has run for this device")
	errNoHeartbeat   = errors.New("the device did not report the new version in time")
	errUploadStalled = errors.New("upload made no progress")
)

// Job is one update of one device. Jobs live in memory: after an add-on
// restart no job is known, so the UI is never stuck on a job that stopped.
type Job struct {
	DeviceID      string
	Repo          string
	FromVersion   string
	TargetVersion string
	State         State
	Error         string
	BytesSent     int64
	BytesTotal    int64
	StartedAt     time.Time
	UpdatedAt     time.Time
}

// Updater is what the API needs from the orchestrator.
type Updater interface {
	// Start begins updating d to version (empty means latest). online is the
	// device's derived online state.
	Start(d model.Device, online bool, version string) (Job, error)

	// Job returns the latest job of the device.
	Job(deviceID string) (Job, error)

	// Heartbeat tells a confirming job that its device reported in.
	Heartbeat(d model.Device)
}

// Device is the client the orchestrator pushes files with.
type Device interface {
	Begin(ctx context.Context, ip string, req BeginRequest) error
	PutFile(ctx context.Context, ip, path string, offset int64, data []byte) (int64, error)
	Commit(ctx context.Context, ip string) error
	Abort(ctx context.Context, ip string) error
}

// Orchestrator runs at most one update at a time, so a bad release can only
// ever reach the one device the user picked.
type Orchestrator struct {
	releases firmware.Source
	device   Device

	// ConfirmTimeout is how long after commit the device has to report the
	// new version.
	ConfirmTimeout time.Duration
	// ChunkRetries is how often a failed chunk is resent.
	ChunkRetries int
	RetryDelay   time.Duration
	Now          func() time.Time

	mu         sync.Mutex
	jobs       map[string]*Job
	active     string
	heartbeats chan model.Device
}

var _ Updater = (*Orchestrator)(nil)

func NewOrchestrator(releases firmware.Source, device Device) *Orchestrator {
	return &Orchestrator{
		releases:       releases,
		device:         device,
		ConfirmTimeout: 120 * time.Second,
		ChunkRetries:   3,
		RetryDelay:     time.Second,
		Now:            time.Now,
		jobs:           map[string]*Job{},
	}
}

func (o *Orchestrator) now() time.Time {
	return o.Now().UTC()
}

func (o *Orchestrator) Start(d model.Device, online bool, version string) (Job, error) {
	if !online {
		return Job{}, ErrOffline
	}

	if !d.OTACapable {
		return Job{}, ErrNotCapable
	}

	repo := firmware.RepoForLayout(d.Layout)

	release, ok := o.releases.Latest(repo)
	if !ok {
		return Job{}, ErrNoRelease
	}

	if version != "" && version != release.Version {
		return Job{}, fmt.Errorf("%w (%s)", ErrWrongVersion, release.Version)
	}

	o.mu.Lock()
	defer o.mu.Unlock()

	if o.active != "" {
		return Job{}, ErrBusy
	}

	now := o.now()
	job := &Job{
		DeviceID:      d.DeviceID,
		Repo:          repo,
		FromVersion:   d.Version,
		TargetVersion: release.Version,
		State:         StateQueued,
		BytesTotal:    release.Manifest.TotalSize(),
		StartedAt:     now,
		UpdatedAt:     now,
	}

	o.jobs[d.DeviceID] = job
	o.active = d.DeviceID
	o.heartbeats = make(chan model.Device, 8)

	go o.run(job, d.IP, o.heartbeats)

	return *job, nil
}

func (o *Orchestrator) Job(deviceID string) (Job, error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	job, ok := o.jobs[deviceID]
	if !ok {
		return Job{}, ErrNoJob
	}

	return *job, nil
}

func (o *Orchestrator) Heartbeat(d model.Device) {
	o.mu.Lock()
	defer o.mu.Unlock()

	if o.active != d.DeviceID || o.heartbeats == nil {
		return
	}

	select {
	case o.heartbeats <- d:
	default:
		// The job is not listening yet; a later heartbeat will do
	}
}

func (o *Orchestrator) set(job *Job, update func(j *Job)) {
	o.mu.Lock()
	defer o.mu.Unlock()

	update(job)
	job.UpdatedAt = o.now()

	if job.State.Done() && o.active == job.DeviceID {
		o.active = ""
		o.heartbeats = nil
	}
}

func (o *Orchestrator) setState(job *Job, s State) {
	o.set(job, func(j *Job) { j.State = s })
}

func (o *Orchestrator) fail(job *Job, err error) {
	fmt.Printf("Update of %s failed: %v\n", job.DeviceID, err)
	o.set(job, func(j *Job) {
		j.State = StateFailed
		j.Error = err.Error()
	})
}

func (o *Orchestrator) run(job *Job, ip string, heartbeats <-chan model.Device) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	o.setState(job, StateDownloadingBundle)

	release, bundle, err := o.releases.Bundle(ctx, job.Repo)
	if err != nil {
		o.fail(job, err)
		return
	}

	if release.Version != job.TargetVersion {
		o.fail(job, fmt.Errorf("latest release changed to %s while starting", release.Version))
		return
	}

	files, err := ExtractBundle(bundle, &release.Manifest)
	if err != nil {
		o.fail(job, err)
		return
	}

	o.setState(job, StateUploading)

	if err := o.upload(ctx, job, ip, release, files); err != nil {
		// Leave the device as it was: next/ is removed, app/ was never touched
		_ = o.device.Abort(ctx, ip)
		o.fail(job, err)
		return
	}

	o.setState(job, StateVerifying)

	if err := o.device.Commit(ctx, ip); err != nil {
		var devErr *DeviceError
		if errors.As(err, &devErr) {
			// The device refused (e.g. a checksum mismatch) and kept its version
			_ = o.device.Abort(ctx, ip)
			o.fail(job, fmt.Errorf("commit: %w", err))
			return
		}

		// A network error here may just be the device resetting before its
		// answer got out, so wait for the heartbeat either way
		fmt.Printf("Commit to %s ended with %v; waiting for its heartbeat\n", job.DeviceID, err)
	}

	o.setState(job, StateRebooting)
	o.confirm(job, heartbeats)
}

func (o *Orchestrator) upload(ctx context.Context, job *Job, ip string, release *firmware.Release, files map[string][]byte) error {
	err := o.device.Begin(ctx, ip, BeginRequest{
		Version:   release.Version,
		Files:     release.Manifest.Files,
		TotalSize: release.Manifest.TotalSize(),
	})
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}

	// Upload in manifest order, so progress is predictable
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}

	sort.Strings(paths)

	var sent int64

	for _, path := range paths {
		data := files[path]

		var offset int64
		for offset < int64(len(data)) || (len(data) == 0 && offset == 0) {
			end := min(offset+ChunkSize, int64(len(data)))

			size, err := o.putChunk(ctx, ip, path, offset, data[offset:end])
			if err != nil {
				return fmt.Errorf("upload %s: %w", path, err)
			}

			if size <= offset && end > offset {
				return fmt.Errorf("upload %s: %w", path, errUploadStalled)
			}

			sent += size - offset
			offset = size

			o.set(job, func(j *Job) { j.BytesSent = sent })

			if len(data) == 0 {
				break
			}
		}
	}

	return nil
}

// putChunk sends one chunk, retrying on network errors. A 409 carries the
// size the device has, which is where the upload resumes.
func (o *Orchestrator) putChunk(ctx context.Context, ip, path string, offset int64, chunk []byte) (int64, error) {
	var lastErr error

	for attempt := 0; attempt <= o.ChunkRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return 0, ctx.Err()
			case <-time.After(o.RetryDelay):
			}
		}

		size, err := o.device.PutFile(ctx, ip, path, offset, chunk)
		if err == nil {
			return size, nil
		}

		var devErr *DeviceError
		if errors.As(err, &devErr) {
			if devErr.Status == 409 && devErr.Size != nil {
				return *devErr.Size, nil
			}

			// Any other refusal won't change on a retry
			return 0, err
		}

		lastErr = err
	}

	return 0, lastErr
}

func (o *Orchestrator) confirm(job *Job, heartbeats <-chan model.Device) {
	timeout := time.NewTimer(o.ConfirmTimeout)
	defer timeout.Stop()

	committedAt := o.now()

	// Heartbeats queued during the upload say nothing about the new version
	for drained := false; !drained; {
		select {
		case <-heartbeats:
		default:
			drained = true
		}
	}

	o.setState(job, StateConfirming)

	for {
		select {
		case <-timeout.C:
			o.fail(job, errNoHeartbeat)
			return
		case d := <-heartbeats:
			// Only a device that has booted since the commit can confirm or
			// report a rollback. Allow some slack for clock granularity
			sinceCommit := o.now().Sub(committedAt) + 5*time.Second
			if time.Duration(d.UptimeS)*time.Second > sinceCommit {
				continue
			}

			switch {
			case d.Version == job.TargetVersion:
				o.setState(job, StateSucceeded)
				return
			case d.LastBootReason == "rollback":
				o.set(job, func(j *Job) {
					j.State = StateRolledBack
					j.Error = fmt.Sprintf("the device went back to %s", d.Version)
				})
				return
			}
			// Still on the old version without a rollback (e.g. the swap
			// never happened); keep waiting until the timeout
		}
	}
}
