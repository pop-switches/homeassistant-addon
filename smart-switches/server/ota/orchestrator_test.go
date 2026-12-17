package ota

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/pop-switches/homeassistant-addon/smart-switches/firmware"
	fwmocks "github.com/pop-switches/homeassistant-addon/smart-switches/firmware/mocks"
	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
)

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// testRelease builds a bundle and matching manifest from files.
func testRelease(t *testing.T, version string, files map[string][]byte) (*firmware.Release, []byte) {
	t.Helper()

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	m := firmware.Manifest{Version: version}

	for _, path := range []string{"__init__.py", "big.py", "start.py"} {
		data, ok := files[path]
		if !ok {
			continue
		}

		require.NoError(t, tw.WriteHeader(&tar.Header{Name: "app/" + path, Mode: 0o644, Size: int64(len(data)), Typeflag: tar.TypeReg}))
		_, err := tw.Write(data)
		require.NoError(t, err)

		m.Files = append(m.Files, firmware.ManifestFile{Path: path, Size: int64(len(data)), SHA256: sum(data)})
	}

	require.NoError(t, tw.Close())
	m.BundleSHA256 = sum(buf.Bytes())

	return &firmware.Release{Repo: firmware.RepoCurrent, Version: version, BundleName: "firmware-" + version + ".tar", Manifest: m}, buf.Bytes()
}

var testFiles = map[string][]byte{
	"__init__.py": {},
	"start.py":    []byte("print('new')\n"),
	"big.py":      bytes.Repeat([]byte("0123456789"), 700), // 7000 bytes, 4 chunks
}

// fakeDevice speaks the device side of /ota/* like the firmware does.
type fakeDevice struct {
	*httptest.Server

	mu        sync.Mutex
	key       string
	files     map[string]firmware.ManifestFile
	staged    map[string][]byte
	committed bool
	aborted   bool
	open      bool

	refuseBegin  bool
	dropChunks   int // fail this many chunk requests with a closed connection
	lostResponse bool
}

func newFakeDevice(t *testing.T) *fakeDevice {
	t.Helper()

	d := &fakeDevice{staged: map[string][]byte{}}
	d.Server = httptest.NewServer(http.HandlerFunc(d.serve))
	t.Cleanup(d.Close)

	return d
}

func (d *fakeDevice) ip() string {
	host, _, _ := net.SplitHostPort(d.Listener.Addr().String())
	return host
}

func (d *fakeDevice) port() int {
	_, port, _ := net.SplitHostPort(d.Listener.Addr().String())
	p, _ := strconv.Atoi(port)
	return p
}

func reply(w http.ResponseWriter, status int, body any) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func (d *fakeDevice) serve(w http.ResponseWriter, r *http.Request) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.key != "" && r.Header.Get("X-OTA-Key") != d.key {
		reply(w, 401, map[string]string{"error": "bad key"})
		return
	}

	body, _ := io.ReadAll(r.Body)

	switch r.URL.Path {
	case "/ota/begin":
		if d.refuseBegin {
			reply(w, 507, map[string]any{"error": "not enough space"})
			return
		}

		var req BeginRequest
		json.Unmarshal(body, &req)
		d.files = map[string]firmware.ManifestFile{}
		for _, f := range req.Files {
			d.files[f.Path] = f
		}
		d.staged = map[string][]byte{}
		d.open = true
		reply(w, 200, map[string]bool{"ok": true})
	case "/ota/file":
		if d.dropChunks > 0 {
			d.dropChunks--
			hj, _ := w.(http.Hijacker)
			conn, _, _ := hj.Hijack()
			conn.Close()
			return
		}

		q, _ := url.ParseQuery(r.URL.RawQuery)
		path := q.Get("path")
		offset, _ := strconv.Atoi(q.Get("offset"))
		cur := d.staged[path]

		if offset != len(cur) {
			size := int64(len(cur))
			reply(w, 409, map[string]any{"error": "wrong offset", "size": size})
			return
		}

		d.staged[path] = append(cur, body...)

		if d.lostResponse {
			// Written, but the answer never arrives
			d.lostResponse = false
			hj, _ := w.(http.Hijacker)
			conn, _, _ := hj.Hijack()
			conn.Close()
			return
		}

		reply(w, 200, map[string]int{"size": len(d.staged[path])})
	case "/ota/commit":
		for path, f := range d.files {
			if sum(d.staged[path]) != f.SHA256 {
				reply(w, 422, map[string]string{"error": "sha256 mismatch: " + path})
				return
			}
		}
		d.committed = true
		reply(w, 200, map[string]bool{"ok": true})
	case "/ota/abort":
		d.aborted = true
		d.staged = map[string][]byte{}
		reply(w, 200, map[string]bool{"ok": true})
	default:
		w.WriteHeader(404)
	}
}

type orchestratorHarness struct {
	*Orchestrator

	MockReleases *fwmocks.MockSource
	Device       *fakeDevice
	release      *firmware.Release
	bundle       []byte
}

func newOrchestratorHarness(t *testing.T) *orchestratorHarness {
	t.Helper()

	releases := fwmocks.NewMockSource(t)
	device := newFakeDevice(t)
	release, bundle := testRelease(t, "v1.3.0", testFiles)

	client := NewClient(func() string { return "secret" })
	client.Port = device.port()
	device.key = "secret"

	o := NewOrchestrator(releases, client)
	o.ConfirmTimeout = 2 * time.Second
	o.RetryDelay = time.Millisecond

	return &orchestratorHarness{Orchestrator: o, MockReleases: releases, Device: device, release: release, bundle: bundle}
}

func (h *orchestratorHarness) device() model.Device {
	return model.Device{DeviceID: "AB12", Layout: "v8", Version: "v1.2.0", IP: h.Device.ip(), OTACapable: true}
}

func (h *orchestratorHarness) expectRelease() {
	h.MockReleases.EXPECT().Latest(firmware.RepoCurrent).Return(h.release, true).Maybe()
	h.MockReleases.EXPECT().Bundle(mock.Anything, firmware.RepoCurrent).Return(h.release, h.bundle, nil).Maybe()
}

// waitFor polls the job until it reaches state, feeding heartbeats meanwhile.
func (h *orchestratorHarness) waitFor(t *testing.T, state State, heartbeat *model.Device) Job {
	t.Helper()

	var job Job

	require.Eventually(t, func() bool {
		var err error
		job, err = h.Job("AB12")
		require.NoError(t, err)

		if heartbeat != nil && job.State == StateConfirming {
			h.Heartbeat(*heartbeat)
		}

		return job.State == state
	}, 5*time.Second, 5*time.Millisecond, "last state %s (%s)", job.State, job.Error)

	return job
}

func TestOrchestrator(t *testing.T) {
	t.Run("happy path ends on a heartbeat with the new version", func(t *testing.T) {
		h := newOrchestratorHarness(t)
		h.expectRelease()

		job, err := h.Start(h.device(), true, "")
		require.NoError(t, err)
		assert.Equal(t, "v1.3.0", job.TargetVersion)
		assert.Equal(t, int64(7013), job.BytesTotal)

		updated := h.device()
		updated.Version = "v1.3.0"
		updated.LastBootReason = "ota"
		updated.UptimeS = 1

		job = h.waitFor(t, StateSucceeded, &updated)
		assert.Equal(t, job.BytesTotal, job.BytesSent)
		assert.True(t, h.Device.committed)
		assert.Equal(t, testFiles["big.py"], h.Device.staged["big.py"])
		assert.Contains(t, h.Device.staged, "__init__.py")

		// A finished job frees the slot for the next device
		_, err = h.Start(h.device(), true, "")
		assert.NoError(t, err)
	})

	t.Run("refuses offline, incapable and busy", func(t *testing.T) {
		h := newOrchestratorHarness(t)
		h.expectRelease()

		_, err := h.Start(h.device(), false, "")
		assert.ErrorIs(t, err, ErrOffline)

		incapable := h.device()
		incapable.OTACapable = false
		_, err = h.Start(incapable, true, "")
		assert.ErrorIs(t, err, ErrNotCapable)

		_, err = h.Start(h.device(), true, "v9.9.9")
		assert.ErrorIs(t, err, ErrWrongVersion)

		_, err = h.Start(h.device(), true, "v1.3.0")
		require.NoError(t, err)

		other := h.device()
		other.DeviceID = "CD34"
		_, err = h.Start(other, true, "")
		assert.ErrorIs(t, err, ErrBusy)

		h.waitFor(t, StateConfirming, nil)
	})

	t.Run("no release known", func(t *testing.T) {
		h := newOrchestratorHarness(t)
		legacy := h.device()
		legacy.Layout = "v4"
		h.MockReleases.EXPECT().Latest(firmware.RepoLegacy).Return(nil, false)

		_, err := h.Start(legacy, true, "")
		assert.ErrorIs(t, err, ErrNoRelease)
	})

	t.Run("bad checksum in the bundle never reaches the device", func(t *testing.T) {
		h := newOrchestratorHarness(t)
		h.release.Manifest.Files[1].SHA256 = sum([]byte("other"))
		h.expectRelease()

		_, err := h.Start(h.device(), true, "")
		require.NoError(t, err)

		job := h.waitFor(t, StateFailed, nil)
		assert.Contains(t, job.Error, "sha256")
		assert.False(t, h.Device.open)
	})

	t.Run("device refuses begin", func(t *testing.T) {
		h := newOrchestratorHarness(t)
		h.expectRelease()
		h.Device.refuseBegin = true

		_, err := h.Start(h.device(), true, "")
		require.NoError(t, err)

		job := h.waitFor(t, StateFailed, nil)
		assert.Contains(t, job.Error, "not enough space")
		assert.True(t, h.Device.aborted)
	})

	t.Run("dropped chunks are retried", func(t *testing.T) {
		h := newOrchestratorHarness(t)
		h.expectRelease()
		h.Device.dropChunks = 2

		_, err := h.Start(h.device(), true, "")
		require.NoError(t, err)

		h.waitFor(t, StateConfirming, nil)
		assert.True(t, h.Device.committed)
	})

	t.Run("a lost response resumes from the device's size", func(t *testing.T) {
		h := newOrchestratorHarness(t)
		h.expectRelease()
		h.Device.lostResponse = true

		_, err := h.Start(h.device(), true, "")
		require.NoError(t, err)

		h.waitFor(t, StateConfirming, nil)
		assert.Equal(t, testFiles["big.py"], h.Device.staged["big.py"])
	})

	t.Run("device that keeps dropping fails and aborts", func(t *testing.T) {
		h := newOrchestratorHarness(t)
		h.expectRelease()
		h.Device.dropChunks = 1000

		_, err := h.Start(h.device(), true, "")
		require.NoError(t, err)

		h.waitFor(t, StateFailed, nil)
		assert.True(t, h.Device.aborted)
	})

	t.Run("wrong key fails", func(t *testing.T) {
		h := newOrchestratorHarness(t)
		h.expectRelease()
		h.Device.key = "other"

		_, err := h.Start(h.device(), true, "")
		require.NoError(t, err)

		job := h.waitFor(t, StateFailed, nil)
		assert.Contains(t, job.Error, "401")
	})

	t.Run("no confirming heartbeat fails after the timeout", func(t *testing.T) {
		h := newOrchestratorHarness(t)
		h.expectRelease()
		h.ConfirmTimeout = 50 * time.Millisecond

		_, err := h.Start(h.device(), true, "")
		require.NoError(t, err)

		// Heartbeats from before the reboot (long uptime) are ignored
		stale := h.device()
		stale.UptimeS = 3600
		stale.LastBootReason = "rollback"

		job := h.waitFor(t, StateFailed, &stale)
		assert.Contains(t, job.Error, "did not report")
	})

	t.Run("rollback is reported", func(t *testing.T) {
		h := newOrchestratorHarness(t)
		h.expectRelease()

		_, err := h.Start(h.device(), true, "")
		require.NoError(t, err)

		rolled := h.device()
		rolled.LastBootReason = "rollback"

		job := h.waitFor(t, StateRolledBack, &rolled)
		assert.Contains(t, job.Error, "v1.2.0")
	})

	t.Run("no job yet", func(t *testing.T) {
		h := newOrchestratorHarness(t)
		_, err := h.Job("AB12")
		assert.ErrorIs(t, err, ErrNoJob)
	})
}

func TestExtractBundle(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		release, bundle := testRelease(t, "v1.0.0", map[string][]byte{"start.py": []byte("x")})
		release.Manifest.Files = append(release.Manifest.Files, firmware.ManifestFile{Path: "big.py", Size: 1, SHA256: sum([]byte("y"))})

		_, err := ExtractBundle(bundle, &release.Manifest)
		assert.ErrorContains(t, err, "not in the bundle")
	})

	t.Run("size mismatch", func(t *testing.T) {
		release, bundle := testRelease(t, "v1.0.0", map[string][]byte{"start.py": []byte("x")})
		release.Manifest.Files[0].Size = 2

		_, err := ExtractBundle(bundle, &release.Manifest)
		assert.ErrorContains(t, err, "size")
	})

	t.Run("not a tar", func(t *testing.T) {
		release, _ := testRelease(t, "v1.0.0", map[string][]byte{"start.py": []byte("x")})

		_, err := ExtractBundle([]byte("garbage that is not a tar archive at all, long enough"), &release.Manifest)
		assert.Error(t, err)
	})
}
