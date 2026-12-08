package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lucaspopp0/ha-smart-switches/smart-switches/config"
	"github.com/lucaspopp0/ha-smart-switches/smart-switches/homeassistant"
	"github.com/lucaspopp0/ha-smart-switches/smart-switches/homeassistant/mocks"
	"github.com/lucaspopp0/ha-smart-switches/smart-switches/model"
)

// serverHarness embeds the server under test and exposes its mocked
// dependencies and a test API to register handlers on.
type serverHarness struct {
	*server

	MockHA *mocks.MockAPI
	API    humatest.TestAPI
}

func newServerHarness(t *testing.T) *serverHarness {
	t.Helper()

	_, api := humatest.New(t)
	mockHA := mocks.NewMockAPI(t)

	return &serverHarness{
		server: &server{ha: mockHA},
		MockHA: mockHA,
		API:    api,
	}
}

func testConfig() config.Config {
	return config.Config{Switches: map[string]model.Switch{
		"living-room": {Layouts: map[model.LayoutVersion]model.LayoutInstance{
			model.V9: {
				Version: model.V9,
				Buttons: map[string]model.Command{
					"on": {Cmd: "script.on", Color: []int{0, 255, 0}},
				},
			},
		}},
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

func TestGetSwitch(t *testing.T) {
	tests := map[string]struct {
		path     string
		wantCode int
	}{
		"found":          {path: "/api/switches/living-room/v9", wantCode: http.StatusOK},
		"unknown switch": {path: "/api/switches/nope/v9", wantCode: http.StatusNotFound},
		"unknown layout": {path: "/api/switches/living-room/v3", wantCode: http.StatusNotFound},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := newServerHarness(t)
			h.cfg = testConfig()
			h.RegisterGetSwitch(h.API)

			resp := h.API.Get(tc.path)

			require.Equal(t, tc.wantCode, resp.Code, resp.Body.String())

			if tc.wantCode == http.StatusOK {
				var layout model.LayoutInstance
				require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &layout))
				assert.Equal(t, model.V9, layout.Version)
				assert.Equal(t, "script.on", layout.Buttons["on"].Cmd)
			}
		})
	}
}

func TestPostPress(t *testing.T) {
	press := func(t *testing.T, h *serverHarness, sw, layout, key string) *httptest.ResponseRecorder {
		h.RegisterPostPress(h.API)

		return h.API.Post("/api/press", "Content-Type: application/json",
			jsonBody(t, map[string]string{"switch": sw, "layout": layout, "key": key}))
	}

	t.Run("executes the configured command", func(t *testing.T) {
		h := newServerHarness(t)
		h.cfg = testConfig()
		h.MockHA.EXPECT().Execute("script.on").Return(okResponse("ok"), nil).Once()

		resp := press(t, h, "living-room", "v9", "on")

		assert.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
	})

	t.Run("no switches configured", func(t *testing.T) {
		h := newServerHarness(t)

		resp := press(t, h, "living-room", "v9", "on")

		assert.Equal(t, http.StatusNotFound, resp.Code)
	})

	t.Run("unknown switch", func(t *testing.T) {
		h := newServerHarness(t)
		h.cfg = testConfig()

		resp := press(t, h, "nope", "v9", "on")

		assert.Equal(t, http.StatusNotFound, resp.Code)
	})

	tests := map[string]struct{ layout, key string }{
		"unconfigured layout": {layout: "v3", key: "on"},
		"unconfigured button": {layout: "v9", key: "99"},
	}

	for name, tc := range tests {
		t.Run(name+" is a bad request", func(t *testing.T) {
			h := newServerHarness(t)
			h.cfg = testConfig()

			resp := press(t, h, "living-room", tc.layout, tc.key)

			assert.Equal(t, http.StatusBadRequest, resp.Code)
		})
	}

	t.Run("home assistant failure", func(t *testing.T) {
		h := newServerHarness(t)
		h.cfg = testConfig()
		h.MockHA.EXPECT().Execute("script.on").Return(nil, errors.New("boom")).Once()

		resp := press(t, h, "living-room", "v9", "on")

		assert.Equal(t, http.StatusInternalServerError, resp.Code)
	})
}

func TestConfigEndpoints(t *testing.T) {
	t.Run("put updates memory and file, get returns it", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "switches.json")
		t.Setenv("SWITCHES_JSON", path)

		h := newServerHarness(t)
		h.RegisterGetConfig(h.API)
		h.RegisterPutConfig(h.API)

		resp := h.API.Put("/api/config", "Content-Type: application/json", jsonBody(t, testConfig()))
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

		assert.Equal(t, "script.on", h.cfg.Switches["living-room"].Layouts[model.V9].Buttons["on"].Cmd)
		assert.FileExists(t, path)

		resp = h.API.Get("/api/config")
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

		var got config.Config
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &got))
		assert.Equal(t, 255, got.Switches["living-room"].Layouts[model.V9].Buttons["on"].Color[1])
	})

	t.Run("get with a missing file returns an empty config", func(t *testing.T) {
		t.Setenv("SWITCHES_JSON", filepath.Join(t.TempDir(), "switches.json"))

		h := newServerHarness(t)
		h.RegisterGetConfig(h.API)

		resp := h.API.Get("/api/config")
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

		var got config.Config
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &got))
		assert.Empty(t, got.Switches)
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
		assert.Equal(t, "GET, PUT, OPTIONS", rec.Header().Get("Access-Control-Allow-Methods"))
	})
}
