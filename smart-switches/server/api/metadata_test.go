package api

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
)

func TestPostMetadata(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

	post := func(t *testing.T, h *serverHarness, body any) int {
		t.Helper()

		h.now = func() time.Time { return now }
		h.RegisterPostMetadata(h.API)

		return h.API.Post("/api/metadata", "Content-Type: application/json", jsonBody(t, body)).Code
	}

	t.Run("stores the report stamped with the server clock", func(t *testing.T) {
		h := newServerHarness(t)
		h.MockStore.EXPECT().UpsertSwitchMetadata(mock.Anything, model.SwitchMetadata{
			SwitchName:      "living-room",
			FirmwareVersion: "v1.2.3",
			Layout:          "v4",
			DeviceUUID:      "E6614103E7A5A437",
			LastSeen:        now,
		}).Return(nil).Once()

		code := post(t, h, map[string]string{
			"switch": "living-room", "version": "v1.2.3", "layout": "v4", "uuid": "e6614103e7a5a437",
		})

		assert.Equal(t, http.StatusOK, code)
	})

	t.Run("layout is optional", func(t *testing.T) {
		h := newServerHarness(t)
		h.MockStore.EXPECT().UpsertSwitchMetadata(mock.Anything, model.SwitchMetadata{
			SwitchName:      "living-room",
			FirmwareVersion: "v1.2.3",
			DeviceUUID:      "E6614103E7A5A437",
			LastSeen:        now,
		}).Return(nil).Once()

		code := post(t, h, map[string]string{"switch": "living-room", "version": "v1.2.3", "uuid": "E6614103E7A5A437"})

		assert.Equal(t, http.StatusOK, code)
	})

	t.Run("accepts a switch that is not configured", func(t *testing.T) {
		// The handler never consults the config, so an unknown switch is stored.
		h := newServerHarness(t)
		h.MockStore.EXPECT().UpsertSwitchMetadata(mock.Anything, mock.MatchedBy(func(md model.SwitchMetadata) bool {
			return md.SwitchName == "brand-new"
		})).Return(nil).Once()

		code := post(t, h, map[string]string{"switch": "brand-new", "version": "v0.0.1", "uuid": "AB12"})

		assert.Equal(t, http.StatusOK, code)
	})

	t.Run("trims whitespace from the version", func(t *testing.T) {
		h := newServerHarness(t)
		h.MockStore.EXPECT().UpsertSwitchMetadata(mock.Anything, mock.MatchedBy(func(md model.SwitchMetadata) bool {
			return md.FirmwareVersion == "v1.2.3"
		})).Return(nil).Once()

		code := post(t, h, map[string]string{"switch": "living-room", "version": " v1.2.3\n", "uuid": "AB12"})

		assert.Equal(t, http.StatusOK, code)
	})

	invalid := map[string]map[string]string{
		"empty switch":       {"switch": "", "version": "v1.2.3", "uuid": "AB12"},
		"empty version":      {"switch": "living-room", "version": "", "uuid": "AB12"},
		"blank switch":       {"switch": "  ", "version": "v1.2.3", "uuid": "AB12"},
		"blank version":      {"switch": "living-room", "version": " \n", "uuid": "AB12"},
		"missing switch":     {"version": "v1.2.3", "uuid": "AB12"},
		"missing version":    {"switch": "living-room", "uuid": "AB12"},
		"missing uuid":       {"switch": "living-room", "version": "v1.2.3"},
		"empty uuid":         {"switch": "living-room", "version": "v1.2.3", "uuid": ""},
		"blank uuid":         {"switch": "living-room", "version": "v1.2.3", "uuid": "  "},
		"missing everything": {},
	}

	for name, body := range invalid {
		t.Run(name+" is rejected", func(t *testing.T) {
			h := newServerHarness(t) // the mock store fails the test on any call

			assert.Equal(t, http.StatusUnprocessableEntity, post(t, h, body))
		})
	}

	t.Run("store failure", func(t *testing.T) {
		h := newServerHarness(t)
		h.MockStore.EXPECT().UpsertSwitchMetadata(mock.Anything, mock.Anything).Return(errors.New("boom")).Once()

		code := post(t, h, map[string]string{"switch": "living-room", "version": "v1.2.3", "uuid": "AB12"})

		assert.Equal(t, http.StatusInternalServerError, code)
	})

	t.Run("uses the real clock by default", func(t *testing.T) {
		h := newServerHarness(t)

		var got model.SwitchMetadata

		h.MockStore.EXPECT().UpsertSwitchMetadata(mock.Anything, mock.Anything).
			Run(func(_ context.Context, md model.SwitchMetadata) { got = md }).Return(nil).Once()

		before := time.Now()
		h.RegisterPostMetadata(h.API)
		resp := h.API.Post("/api/metadata", "Content-Type: application/json",
			jsonBody(t, map[string]string{"switch": "living-room", "version": "v1.2.3", "uuid": "AB12"}))
		require.Equal(t, http.StatusOK, resp.Code)

		assert.False(t, got.LastSeen.Before(before.UTC().Truncate(time.Second)))
		assert.Equal(t, time.UTC, got.LastSeen.Location())
	})
}
