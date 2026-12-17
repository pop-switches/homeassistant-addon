package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/pop-switches/homeassistant-addon/smart-switches/config"
	fwmocks "github.com/pop-switches/homeassistant-addon/smart-switches/firmware/mocks"
	"github.com/pop-switches/homeassistant-addon/smart-switches/homeassistant"
	hamocks "github.com/pop-switches/homeassistant-addon/smart-switches/homeassistant/mocks"
	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
	otamocks "github.com/pop-switches/homeassistant-addon/smart-switches/ota/mocks"
	"github.com/pop-switches/homeassistant-addon/smart-switches/store"
	storemocks "github.com/pop-switches/homeassistant-addon/smart-switches/store/mocks"
)

// serverHarness embeds the server under test and exposes its mocked
// dependencies and a test API to register handlers on.
type serverHarness struct {
	*server

	MockHA       *hamocks.MockAPI
	MockStore    *storemocks.MockStore
	MockReleases *fwmocks.MockSource
	MockUpdater  *otamocks.MockUpdater
	API          humatest.TestAPI
}

func newServerHarness(t *testing.T) *serverHarness {
	t.Helper()

	_, api := humatest.New(t)
	mockHA := hamocks.NewMockAPI(t)
	mockStore := storemocks.NewMockStore(t)
	mockReleases := fwmocks.NewMockSource(t)
	mockUpdater := otamocks.NewMockUpdater(t)

	return &serverHarness{
		server:       &server{ha: mockHA, store: mockStore, releases: mockReleases, updater: mockUpdater},
		MockHA:       mockHA,
		MockStore:    mockStore,
		MockReleases: mockReleases,
		MockUpdater:  mockUpdater,
		API:          api,
	}
}

const testUUID = "E6614103E7A5A437"

func testConfig() *config.Config {
	return &config.Config{SwitchesV2: map[string]model.SwitchV2{
		testUUID: {
			UUID:          testUUID,
			Name:          "living-room (v9)",
			LayoutVersion: model.V9,
			Buttons: map[string]model.Command{
				"on": {Cmd: "script.on", Color: []int{0, 255, 0}},
			},
		},
	}}
}

func jsonBody(t *testing.T, v any) *strings.Reader {
	t.Helper()

	b, err := json.Marshal(v)
	require.NoError(t, err)

	return strings.NewReader(string(b))
}

func okResponse(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestGetSwitchV2(t *testing.T) {
	sw := testConfig().SwitchesV2[testUUID]

	tests := map[string]struct {
		storeErr  error
		wantCode  int
		wantFound bool
	}{
		"found":         {wantCode: http.StatusOK, wantFound: true},
		"unknown uuid":  {storeErr: store.ErrSwitchNotFound, wantCode: http.StatusNotFound},
		"store failure": {storeErr: errors.New("boom"), wantCode: http.StatusInternalServerError},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := newServerHarness(t)
			h.RegisterGetSwitchV2(h.API)

			if tc.storeErr != nil {
				h.MockStore.EXPECT().GetSwitch(mock.Anything, testUUID).Return(nil, tc.storeErr).Once()
			} else {
				h.MockStore.EXPECT().GetSwitch(mock.Anything, testUUID).Return(&sw, nil).Once()
			}

			resp := h.API.Get("/api/switches-v2/" + testUUID)

			require.Equal(t, tc.wantCode, resp.Code, resp.Body.String())

			if tc.wantFound {
				var got model.SwitchV2
				require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &got))
				assert.Equal(t, testUUID, got.UUID)
				assert.Equal(t, model.V9, got.LayoutVersion)
				assert.Equal(t, "script.on", got.Buttons["on"].Cmd)
			}
		})
	}
}

func TestGetSwitchMetadata(t *testing.T) {
	sw := testConfig().SwitchesV2[testUUID]
	seen := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := map[string]struct {
		switchErr error
		md        *model.SwitchMetadata
		mdErr     error
		wantCode  int
	}{
		"found":          {md: &model.SwitchMetadata{FirmwareVersion: "v1.2.3", DeviceUUID: testUUID, LastSeen: seen}, wantCode: http.StatusOK},
		"never reported": {mdErr: store.ErrMetadataNotFound, wantCode: http.StatusNotFound},
		"unknown uuid":   {switchErr: store.ErrSwitchNotFound, wantCode: http.StatusNotFound},
		"store failure":  {mdErr: errors.New("boom"), wantCode: http.StatusInternalServerError},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := newServerHarness(t)
			h.RegisterGetSwitchMetadata(h.API)

			if tc.switchErr != nil {
				h.MockStore.EXPECT().GetSwitch(mock.Anything, testUUID).Return(nil, tc.switchErr).Once()
			} else {
				h.MockStore.EXPECT().GetSwitch(mock.Anything, testUUID).Return(&sw, nil).Once()
				h.MockStore.EXPECT().GetSwitchMetadata(mock.Anything, config.NormalizeUUID(sw.UUID)).Return(tc.md, tc.mdErr).Once()
			}

			resp := h.API.Get("/api/switches-v2/" + testUUID + "/metadata")

			require.Equal(t, tc.wantCode, resp.Code, resp.Body.String())

			if tc.wantCode == http.StatusOK {
				var got GetSwitchMetadataResponseBody
				require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &got))
				assert.Equal(t, "v1.2.3", got.Version)
				assert.True(t, seen.Equal(got.LastSeen))
			}
		})
	}
}

func TestPostPress(t *testing.T) {
	post := func(t *testing.T, h *serverHarness, body map[string]string) *httptest.ResponseRecorder {
		h.RegisterPostPress(h.API)

		return h.API.Post("/api/press", "Content-Type: application/json", jsonBody(t, body))
	}

	withUUID := map[string]string{"switch": "living-room", "layout": "v9", "key": "on", "uuid": "e6614103e7a5a437"}

	t.Run("routes by uuid", func(t *testing.T) {
		h := newServerHarness(t)
		h.MockStore.EXPECT().GetCommandByUUID(mock.Anything, "e6614103e7a5a437", "on").
			Return(&model.Command{Cmd: "script.on"}, nil).Once()
		h.MockHA.EXPECT().Execute("script.on").Return(okResponse("ok"), nil).Once()

		resp := post(t, h, withUUID)

		assert.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
	})

	t.Run("ignores the switch name and layout", func(t *testing.T) {
		h := newServerHarness(t)
		h.MockStore.EXPECT().GetCommandByUUID(mock.Anything, mock.Anything, "on").
			Return(&model.Command{Cmd: "script.on"}, nil).Once()
		h.MockHA.EXPECT().Execute("script.on").Return(okResponse("ok"), nil).Once()

		resp := post(t, h, map[string]string{"switch": "renamed", "layout": "v3", "key": "on", "uuid": "E6614103E7A5A437"})

		assert.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
	})

	// The store mock fails the test if it is called, so these never reach it.
	t.Run("rejects a missing uuid", func(t *testing.T) {
		h := newServerHarness(t)

		resp := post(t, h, map[string]string{"switch": "living-room", "layout": "v9", "key": "on"})

		assert.Equal(t, http.StatusUnprocessableEntity, resp.Code, resp.Body.String())
	})

	t.Run("rejects a blank uuid", func(t *testing.T) {
		h := newServerHarness(t)

		resp := post(t, h, map[string]string{"switch": "living-room", "layout": "v9", "key": "on", "uuid": "  "})

		assert.Equal(t, http.StatusUnprocessableEntity, resp.Code, resp.Body.String())
	})

	errs := map[string]struct {
		storeErr error
		wantCode int
	}{
		"unknown switch":      {storeErr: store.ErrSwitchNotFound, wantCode: http.StatusNotFound},
		"unconfigured button": {storeErr: store.ErrCommandNotFound, wantCode: http.StatusBadRequest},
		"store failure":       {storeErr: errors.New("boom"), wantCode: http.StatusInternalServerError},
	}

	for name, tc := range errs {
		t.Run(name, func(t *testing.T) {
			h := newServerHarness(t)
			h.MockStore.EXPECT().GetCommandByUUID(mock.Anything, mock.Anything, mock.Anything).
				Return(nil, tc.storeErr).Once()

			assert.Equal(t, tc.wantCode, post(t, h, withUUID).Code)
		})
	}

	t.Run("home assistant failure", func(t *testing.T) {
		h := newServerHarness(t)
		h.MockStore.EXPECT().GetCommandByUUID(mock.Anything, mock.Anything, "on").
			Return(&model.Command{Cmd: "script.on"}, nil).Once()
		h.MockHA.EXPECT().Execute("script.on").Return(nil, errors.New("boom")).Once()

		resp := post(t, h, withUUID)

		assert.Equal(t, http.StatusInternalServerError, resp.Code)
	})
}

func TestConfigEndpoints(t *testing.T) {
	t.Run("get returns the stored config", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterGetConfig(h.API)
		h.MockStore.EXPECT().GetConfig(mock.Anything).Return(testConfig(), nil).Once()

		resp := h.API.Get("/api/config")
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

		var got config.Config
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &got))
		assert.Equal(t, 255, got.SwitchesV2[testUUID].Buttons["on"].Color[1])
	})

	t.Run("get store failure", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterGetConfig(h.API)
		h.MockStore.EXPECT().GetConfig(mock.Anything).Return(nil, errors.New("boom")).Once()

		resp := h.API.Get("/api/config")

		assert.Equal(t, http.StatusInternalServerError, resp.Code)
	})

	t.Run("put replaces the stored config", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterPutConfig(h.API)
		h.MockStore.EXPECT().ReplaceConfig(mock.Anything, testConfig()).Return(nil).Once()

		resp := h.API.Put("/api/config", "Content-Type: application/json", jsonBody(t, testConfig()))

		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
	})

	t.Run("put rejects an invalid config", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterPutConfig(h.API)
		h.MockStore.EXPECT().ReplaceConfig(mock.Anything, mock.Anything).
			Return(fmt.Errorf("%w: duplicate name", config.ErrInvalid)).Once()

		resp := h.API.Put("/api/config", "Content-Type: application/json", jsonBody(t, testConfig()))

		assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	})

	t.Run("put store failure", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterPutConfig(h.API)
		h.MockStore.EXPECT().ReplaceConfig(mock.Anything, mock.Anything).Return(errors.New("boom")).Once()

		resp := h.API.Put("/api/config", "Content-Type: application/json", jsonBody(t, testConfig()))

		assert.Equal(t, http.StatusInternalServerError, resp.Code)
	})
}

func TestListExecutables(t *testing.T) {
	t.Run("returns executables and caches them", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterListExecutables(h.API)
		h.MockHA.EXPECT().ListExecutables().Return(homeassistant.Executables{
			"script.movie": {Domain: "script", EntityID: "script.movie", FriendlyName: "Movie"},
		}, nil).Once()

		resp := h.API.Get("/api/executables")
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

		var body ListExecutablesResponseBody
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &body))
		assert.Equal(t, "Movie", body.Executables["script.movie"].FriendlyName)
		assert.Equal(t, "script.movie", h.executables["script.movie"].EntityID)
	})

	t.Run("home assistant error", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterListExecutables(h.API)
		h.MockHA.EXPECT().ListExecutables().Return(nil, errors.New("boom")).Once()

		resp := h.API.Get("/api/executables")

		assert.Equal(t, http.StatusInternalServerError, resp.Code)
	})
}

func TestListAreas(t *testing.T) {
	t.Run("returns areas", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterListAreas(h.API)
		h.MockHA.EXPECT().ListAreas(mock.Anything).Return([]homeassistant.Area{
			{AreaID: "kitchen", Name: "Kitchen"},
		}, nil).Once()

		resp := h.API.Get("/api/areas")
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

		var body ListAreasResponseBody
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &body))
		require.Len(t, body.Areas, 1)
		assert.Equal(t, "Kitchen", body.Areas[0].Name)
	})

	t.Run("home assistant error", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterListAreas(h.API)
		h.MockHA.EXPECT().ListAreas(mock.Anything).Return(nil, errors.New("boom")).Once()

		resp := h.API.Get("/api/areas")

		assert.Equal(t, http.StatusInternalServerError, resp.Code)
	})
}

func TestGetLayoutDefinitions(t *testing.T) {
	h := newServerHarness(t)
	h.RegisterGetLayoutDefinitions(h.API)

	resp := h.API.Get("/api/layout-definitions")
	require.Equal(t, http.StatusOK, resp.Code)

	var got map[string]struct {
		Buttons []string `json:"Buttons"`
	}
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &got))

	assert.Len(t, got, len(model.LayoutDefinitions))
	assert.NotEmpty(t, got["v9"].Buttons)
}

func TestAllowCORS(t *testing.T) {
	t.Run("sets headers and calls the next handler", func(t *testing.T) {
		var reached bool

		h := AllowCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reached = true
		}))

		req := httptest.NewRequest(http.MethodGet, "/api/ping", http.NoBody)
		req.Header.Set("Origin", "http://example.test")

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		assert.True(t, reached, "next handler was not called")
		assert.Equal(t, "http://example.test", rec.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, "GET, PUT, POST, OPTIONS", rec.Header().Get("Access-Control-Allow-Methods"))
	})
}
