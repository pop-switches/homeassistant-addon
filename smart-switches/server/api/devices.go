package api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/pop-switches/homeassistant-addon/smart-switches/config"
	"github.com/pop-switches/homeassistant-addon/smart-switches/firmware"
	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
	"github.com/pop-switches/homeassistant-addon/smart-switches/ota"
	"github.com/pop-switches/homeassistant-addon/smart-switches/semver"
	"github.com/pop-switches/homeassistant-addon/smart-switches/store"
)

const (
	// HeartbeatInterval is how often devices report (ARCH-005).
	HeartbeatInterval = 5 * time.Minute
	// OfflineAfter is how long without a heartbeat before a device is offline:
	// three missed heartbeats.
	OfflineAfter = 3 * HeartbeatInterval
)

// ---- POST /api/devices/heartbeat ----

// PostHeartbeatRequest is the wire format the firmware sends (ARCH-005), so
// its fields are snake_case like the other device-facing payloads.
type PostHeartbeatRequest struct {
	Body PostHeartbeatRequestBody

	// sourceIP is the TCP peer address, filled in by Resolve.
	sourceIP string
}

type PostHeartbeatRequestBody struct {
	DeviceID           string  `json:"device_id" minLength:"1" example:"E6614103E7A5A437" doc:"Uppercase hex of machine.unique_id(); the same value as a switch's uuid"`
	Name               string  `json:"name" example:"living-room" doc:"Name configured on the device"`
	Layout             string  `json:"layout" example:"v8" doc:"Layout key of the device; picks the firmware repo"`
	Version            string  `json:"version" example:"v1.2.3" doc:"Installed firmware version"`
	IP                 string  `json:"ip,omitempty" example:"192.168.1.40" doc:"Device's IP address; the TCP source address is used when missing"`
	UptimeS            int64   `json:"uptime_s" minimum:"0" doc:"Seconds since boot"`
	OTACapable         bool    `json:"ota_capable" doc:"Whether the device serves the /ota/* endpoints"`
	LastBootReason     string  `json:"last_boot_reason,omitempty" example:"ota" doc:"power, ota, rollback or watchdog"`
	MAC                *string `json:"mac,omitempty" example:"28:CD:C1:00:00:01"`
	RSSI               *int    `json:"rssi,omitempty" example:"-61" doc:"WiFi signal strength in dBm"`
	FreeMem            *int64  `json:"free_mem,omitempty" doc:"Free heap in bytes"`
	MicroPythonVersion *string `json:"micropython_version,omitempty" example:"1.24.1"`
}

// Resolve records the client's address, which handlers don't otherwise see.
func (r *PostHeartbeatRequest) Resolve(ctx huma.Context) []error {
	host, _, err := net.SplitHostPort(ctx.RemoteAddr())
	if err == nil {
		r.sourceIP = host
	}

	return nil
}

type PostHeartbeatResponse struct{}

func (s *server) RegisterPostHeartbeat(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		OperationID:   "post-device-heartbeat",
		Path:          "/api/devices/heartbeat",
		DefaultStatus: http.StatusOK,
		Summary:       "Report a device heartbeat",
		Description: "Sent by switch firmware on boot, every ~5 minutes and after an update. " +
			"Records the device by its id; the device need not be configured as a switch. " +
			"A 200 also confirms a freshly installed update on the device.",
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, s.postHeartbeat)
}

func (s *server) postHeartbeat(ctx context.Context, req *PostHeartbeatRequest) (*PostHeartbeatResponse, error) {
	b := req.Body

	id := config.NormalizeUUID(b.DeviceID)
	if id == "" {
		return nil, huma.Error422UnprocessableEntity("device_id must not be empty")
	}

	// Prefer the address the device reports: behind Docker's NAT the TCP
	// source may be a gateway rather than the device
	ip := strings.TrimSpace(b.IP)
	if net.ParseIP(ip) == nil {
		ip = req.sourceIP
	} else if req.sourceIP != "" && req.sourceIP != ip {
		fmt.Printf("Device %s reports ip %s but connected from %s\n", id, ip, req.sourceIP)
	}

	d := model.Device{
		DeviceID:           id,
		Name:               strings.TrimSpace(b.Name),
		Layout:             strings.TrimSpace(b.Layout),
		Version:            strings.TrimSpace(b.Version),
		IP:                 ip,
		UptimeS:            b.UptimeS,
		OTACapable:         b.OTACapable,
		LastBootReason:     strings.TrimSpace(b.LastBootReason),
		MAC:                b.MAC,
		RSSI:               b.RSSI,
		FreeMem:            b.FreeMem,
		MicroPythonVersion: b.MicroPythonVersion,
		LastSeen:           s.clock(),
	}

	if err := s.store.UpsertDevice(ctx, d); err != nil {
		return nil, err
	}

	if s.updater != nil {
		s.updater.Heartbeat(d)
	}

	return &PostHeartbeatResponse{}, nil
}

// ---- views ----

type DeviceView struct {
	DeviceID           string    `json:"deviceId" example:"E6614103E7A5A437"`
	Name               string    `json:"name" doc:"Name configured on the device"`
	Layout             string    `json:"layout"`
	Version            string    `json:"version" doc:"Installed firmware version"`
	IP                 string    `json:"ip"`
	UptimeS            int64     `json:"uptimeS"`
	OTACapable         bool      `json:"otaCapable"`
	LastBootReason     string    `json:"lastBootReason"`
	MAC                *string   `json:"mac,omitempty"`
	RSSI               *int      `json:"rssi,omitempty"`
	FreeMem            *int64    `json:"freeMem,omitempty"`
	MicroPythonVersion *string   `json:"micropythonVersion,omitempty"`
	LastSeen           time.Time `json:"lastSeen"`

	Online bool   `json:"online" doc:"False after 3 missed heartbeats"`
	Repo   string `json:"repo" doc:"Firmware repo for the device's layout" example:"firmware"`

	LatestVersion   *string `json:"latestVersion,omitempty" doc:"Latest release of the device's firmware repo, if known"`
	UpdateAvailable *bool   `json:"updateAvailable,omitempty" doc:"Unset when either version is unknown"`

	SwitchUUID *string `json:"switchUuid,omitempty" doc:"The configured switch this device is; unset for an unclaimed device"`
	SwitchName *string `json:"switchName,omitempty"`

	Update *UpdateJobView `json:"update,omitempty" doc:"The device's latest update since the add-on started"`
}

type UpdateJobView struct {
	State         ota.State `json:"state" enum:"queued,downloading_bundle,uploading,verifying,rebooting,confirming,succeeded,failed,rolled_back"`
	FromVersion   string    `json:"fromVersion"`
	TargetVersion string    `json:"targetVersion"`
	Error         string    `json:"error,omitempty"`
	BytesSent     int64     `json:"bytesSent"`
	BytesTotal    int64     `json:"bytesTotal"`
	StartedAt     time.Time `json:"startedAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

func newJobView(j ota.Job) *UpdateJobView {
	return &UpdateJobView{
		State:         j.State,
		FromVersion:   j.FromVersion,
		TargetVersion: j.TargetVersion,
		Error:         j.Error,
		BytesSent:     j.BytesSent,
		BytesTotal:    j.BytesTotal,
		StartedAt:     j.StartedAt,
		UpdatedAt:     j.UpdatedAt,
	}
}

func (s *server) isOnline(d model.Device) bool {
	return s.clock().Sub(d.LastSeen) <= OfflineAfter
}

// deviceView combines a device with its release, linked switch and job.
func (s *server) deviceView(d model.Device, cfg *config.Config) DeviceView {
	v := DeviceView{
		DeviceID:           d.DeviceID,
		Name:               d.Name,
		Layout:             d.Layout,
		Version:            d.Version,
		IP:                 d.IP,
		UptimeS:            d.UptimeS,
		OTACapable:         d.OTACapable,
		LastBootReason:     d.LastBootReason,
		MAC:                d.MAC,
		RSSI:               d.RSSI,
		FreeMem:            d.FreeMem,
		MicroPythonVersion: d.MicroPythonVersion,
		LastSeen:           d.LastSeen,
		Online:             s.isOnline(d),
		Repo:               firmware.RepoForLayout(d.Layout),
	}

	if s.releases != nil {
		if rel, ok := s.releases.Latest(v.Repo); ok {
			latest := rel.Version
			v.LatestVersion = &latest

			if known(latest) && known(d.Version) {
				available := semver.Newer(latest, d.Version)
				v.UpdateAvailable = &available
			}
		}
	}

	if sw, ok := linkedSwitch(d, cfg); ok {
		v.SwitchUUID = &sw.UUID
		v.SwitchName = &sw.Name
	}

	if s.updater != nil {
		if job, err := s.updater.Job(d.DeviceID); err == nil {
			v.Update = newJobView(job)
		}
	}

	return v
}

func known(version string) bool {
	v, err := semver.Parse(version)
	return err == nil && v.Known()
}

// linkedSwitch finds the configured switch a device is: by uuid, which is the
// same value as the device id, or else by name.
func linkedSwitch(d model.Device, cfg *config.Config) (model.SwitchV2, bool) {
	if cfg == nil {
		return model.SwitchV2{}, false
	}

	if sw, ok := cfg.SwitchesV2[d.DeviceID]; ok {
		return sw, true
	}

	if d.Name == "" {
		return model.SwitchV2{}, false
	}

	keys := make([]string, 0, len(cfg.SwitchesV2))
	for k := range cfg.SwitchesV2 {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	for _, k := range keys {
		if sw := cfg.SwitchesV2[k]; strings.EqualFold(sw.Name, d.Name) {
			return sw, true
		}
	}

	return model.SwitchV2{}, false
}

// ---- GET /api/devices ----

type ListDevicesResponse struct {
	Body ListDevicesResponseBody
}

type ListDevicesResponseBody struct {
	Devices []DeviceView `json:"devices"`
}

func (s *server) RegisterListDevices(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "list-devices",
		Path:        "/api/devices",
		Summary:     "List devices that have sent a heartbeat",
		Errors:      []int{http.StatusInternalServerError},
	}, s.listDevices)
}

func (s *server) listDevices(ctx context.Context, _ *struct{}) (*ListDevicesResponse, error) {
	devices, err := s.store.ListDevices(ctx)
	if err != nil {
		return nil, err
	}

	cfg, err := s.store.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	views := make([]DeviceView, 0, len(devices))
	for _, d := range devices {
		views = append(views, s.deviceView(d, cfg))
	}

	return &ListDevicesResponse{Body: ListDevicesResponseBody{Devices: views}}, nil
}

// ---- GET /api/devices/{id} ----

type DeviceIDRequest struct {
	ID string `path:"id" example:"E6614103E7A5A437" doc:"Device id, case-insensitive"`
}

type GetDeviceResponse struct {
	Body DeviceView
}

func (s *server) RegisterGetDevice(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "get-device",
		Path:        "/api/devices/{id}",
		Summary:     "Get a device",
		Errors:      []int{http.StatusNotFound, http.StatusInternalServerError},
	}, s.getDevice)
}

func (s *server) lookupDevice(ctx context.Context, id string) (*model.Device, error) {
	d, err := s.store.GetDevice(ctx, config.NormalizeUUID(id))
	if errors.Is(err, store.ErrDeviceNotFound) {
		return nil, huma.Error404NotFound(fmt.Sprintf("No device with id %q has sent a heartbeat", id))
	}

	return d, err
}

func (s *server) getDevice(ctx context.Context, req *DeviceIDRequest) (*GetDeviceResponse, error) {
	d, err := s.lookupDevice(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	cfg, err := s.store.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	return &GetDeviceResponse{Body: s.deviceView(*d, cfg)}, nil
}

// ---- POST /api/devices/{id}/update ----

type StartUpdateRequest struct {
	ID   string `path:"id" example:"E6614103E7A5A437" doc:"Device id, case-insensitive"`
	Body StartUpdateRequestBody
}

type StartUpdateRequestBody struct {
	Version string `json:"version,omitempty" example:"v1.3.0" doc:"Version to install. Only the latest release is supported; empty means latest"`
}

type UpdateJobResponse struct {
	Body UpdateJobView
}

func (s *server) RegisterStartUpdate(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		OperationID:   "start-device-update",
		Path:          "/api/devices/{id}/update",
		DefaultStatus: http.StatusAccepted,
		Summary:       "Update a device's firmware",
		Description: "Pushes the latest firmware release to the device over the LAN. " +
			"One update runs at a time. Poll GET on the same path for progress.",
		Errors: []int{
			http.StatusNotFound,
			http.StatusConflict,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, s.startUpdate)
}

func (s *server) startUpdate(ctx context.Context, req *StartUpdateRequest) (*UpdateJobResponse, error) {
	d, err := s.lookupDevice(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	job, err := s.updater.Start(*d, s.isOnline(*d), strings.TrimSpace(req.Body.Version))

	switch {
	case errors.Is(err, ota.ErrBusy):
		return nil, huma.Error409Conflict(err.Error())
	case errors.Is(err, ota.ErrOffline), errors.Is(err, ota.ErrNotCapable),
		errors.Is(err, ota.ErrNoRelease), errors.Is(err, ota.ErrWrongVersion):
		return nil, huma.Error422UnprocessableEntity(err.Error())
	case err != nil:
		return nil, err
	}

	return &UpdateJobResponse{Body: *newJobView(job)}, nil
}

// ---- GET /api/devices/{id}/update ----

func (s *server) RegisterGetUpdate(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "get-device-update",
		Path:        "/api/devices/{id}/update",
		Summary:     "Get the progress of a device's latest update",
		Description: "Updates are kept in memory: after an add-on restart no update is known.",
		Errors:      []int{http.StatusNotFound},
	}, s.getUpdate)
}

func (s *server) getUpdate(ctx context.Context, req *DeviceIDRequest) (*UpdateJobResponse, error) {
	job, err := s.updater.Job(config.NormalizeUUID(req.ID))
	if errors.Is(err, ota.ErrNoJob) {
		return nil, huma.Error404NotFound(err.Error())
	}

	if err != nil {
		return nil, err
	}

	return &UpdateJobResponse{Body: *newJobView(job)}, nil
}
