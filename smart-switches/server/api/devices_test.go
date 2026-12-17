package api

import (
	"encoding/json"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
	"github.com/pop-switches/homeassistant-addon/smart-switches/store"
)

var heartbeatNow = time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)

func heartbeatBody() map[string]any {
	return map[string]any{
		"device_id":        "e6614103e7a5a437",
		"name":             "living-room",
		"layout":           "v8",
		"version":          "v1.2.3",
		"ip":               "10.0.0.5",
		"uptime_s":         12,
		"ota_capable":      true,
		"last_boot_reason": "ota",
		"rssi":             -61,
	}
}

func TestPostHeartbeat(t *testing.T) {
	post := func(t *testing.T, h *serverHarness, body any) int {
		t.Helper()

		h.now = func() time.Time { return heartbeatNow }
		h.RegisterPostHeartbeat(h.API)

		return h.API.Post("/api/devices/heartbeat", "Content-Type: application/json", jsonBody(t, body)).Code
	}

	t.Run("stores a new device", func(t *testing.T) {
		h := newServerHarness(t)
		rssi := -61
		want := model.Device{
			DeviceID: testUUID, Name: "living-room", Layout: "v8", Version: "v1.2.3", IP: "10.0.0.5",
			UptimeS: 12, OTACapable: true, LastBootReason: "ota", RSSI: &rssi, LastSeen: heartbeatNow,
		}
		h.MockStore.EXPECT().UpsertDevice(mock.Anything, want).Return(nil).Once()

		assert.Equal(t, http.StatusOK, post(t, h, heartbeatBody()))
	})

	t.Run("falls back to the source address when ip is missing or invalid", func(t *testing.T) {
		for name, ip := range map[string]any{"missing": nil, "invalid": "not-an-ip"} {
			t.Run(name, func(t *testing.T) {
				h := newServerHarness(t)
				body := heartbeatBody()
				if ip == nil {
					delete(body, "ip")
				} else {
					body["ip"] = ip
				}

				// humatest requests come from a loopback address
				h.MockStore.EXPECT().UpsertDevice(mock.Anything, mock.MatchedBy(func(d model.Device) bool {
					return net.ParseIP(d.IP) != nil
				})).Return(nil).Once()

				assert.Equal(t, http.StatusOK, post(t, h, body))
			})
		}
	})

	t.Run("rejects malformed payloads", func(t *testing.T) {
		tests := map[string]func(b map[string]any){
			"empty device id":  func(b map[string]any) { b["device_id"] = "  " },
			"missing id":       func(b map[string]any) { delete(b, "device_id") },
			"unknown field":    func(b map[string]any) { b["firmware_type"] = "current" },
			"negative uptime":  func(b map[string]any) { b["uptime_s"] = -1 },
			"uptime as string": func(b map[string]any) { b["uptime_s"] = "12" },
		}
		for name, mutate := range tests {
			t.Run(name, func(t *testing.T) {
				h := newServerHarness(t)
				body := heartbeatBody()
				mutate(body)

				code := post(t, h, body)
				assert.Contains(t, []int{http.StatusBadRequest, http.StatusUnprocessableEntity}, code)
			})
		}
	})

	t.Run("store errors are 500", func(t *testing.T) {
		h := newServerHarness(t)
		h.MockStore.EXPECT().UpsertDevice(mock.Anything, mock.Anything).Return(assert.AnError).Once()

		assert.Equal(t, http.StatusInternalServerError, post(t, h, heartbeatBody()))
	})
}

func storedDevice(lastSeen time.Time) model.Device {
	return model.Device{
		DeviceID: testUUID, Name: "living-room", Layout: "v8", Version: "v1.2.3",
		IP: "10.0.0.5", OTACapable: true, LastSeen: lastSeen,
	}
}

func TestListDevices(t *testing.T) {
	list := func(t *testing.T, h *serverHarness) []DeviceView {
		t.Helper()

		h.now = func() time.Time { return heartbeatNow }
		h.RegisterListDevices(h.API)

		resp := h.API.Get("/api/devices")
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

		var body ListDevicesResponseBody
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &body))

		return body.Devices
	}

	t.Run("derives online and the linked switch", func(t *testing.T) {
		h := newServerHarness(t)
		unclaimed := model.Device{DeviceID: "AAAA", Name: "garage", Layout: "v4", Version: "v0.0.0", LastSeen: heartbeatNow.Add(-OfflineAfter - time.Second)}
		h.MockStore.EXPECT().ListDevices(mock.Anything).Return([]model.Device{storedDevice(heartbeatNow.Add(-time.Minute)), unclaimed}, nil)
		h.MockStore.EXPECT().GetConfig(mock.Anything).Return(testConfig(), nil)

		devices := list(t, h)
		require.Len(t, devices, 2)

		d := devices[0]
		assert.True(t, d.Online)
		require.NotNil(t, d.SwitchName)
		assert.Equal(t, "living-room (v9)", *d.SwitchName)

		u := devices[1]
		assert.False(t, u.Online)
		assert.Nil(t, u.SwitchUUID, "unclaimed")
	})

	t.Run("links by name when the uuid is not configured", func(t *testing.T) {
		h := newServerHarness(t)
		d := storedDevice(heartbeatNow)
		d.DeviceID = "BBBB"
		d.Name = "LIVING-ROOM (V9)"
		h.MockStore.EXPECT().ListDevices(mock.Anything).Return([]model.Device{d}, nil)
		h.MockStore.EXPECT().GetConfig(mock.Anything).Return(testConfig(), nil)

		devices := list(t, h)
		require.NotNil(t, devices[0].SwitchUUID)
		assert.Equal(t, testUUID, *devices[0].SwitchUUID)
	})

	t.Run("empty", func(t *testing.T) {
		h := newServerHarness(t)
		h.MockStore.EXPECT().ListDevices(mock.Anything).Return([]model.Device{}, nil)
		h.MockStore.EXPECT().GetConfig(mock.Anything).Return(testConfig(), nil)

		assert.Empty(t, list(t, h))
	})
}

func TestGetDevice(t *testing.T) {
	t.Run("found, case-insensitive", func(t *testing.T) {
		h := newServerHarness(t)
		h.now = func() time.Time { return heartbeatNow }
		h.RegisterGetDevice(h.API)
		h.MockStore.EXPECT().GetDevice(mock.Anything, testUUID).Return(new(storedDevice(heartbeatNow)), nil)
		h.MockStore.EXPECT().GetConfig(mock.Anything).Return(testConfig(), nil)

		resp := h.API.Get("/api/devices/e6614103e7a5a437")
		assert.Equal(t, http.StatusOK, resp.Code)
	})

	t.Run("not found", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterGetDevice(h.API)
		h.MockStore.EXPECT().GetDevice(mock.Anything, "NOPE").Return(nil, store.ErrDeviceNotFound)

		assert.Equal(t, http.StatusNotFound, h.API.Get("/api/devices/nope").Code)
	})
}
