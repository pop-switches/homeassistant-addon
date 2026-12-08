package homeassistant

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestAPI points the package-level base URL at a test server for the
// duration of the test.
func newTestAPI(t *testing.T, handler http.HandlerFunc) API {
	t.Helper()

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	orig := baseURL
	baseURL = srv.URL + "/"
	t.Cleanup(func() { baseURL = orig })

	return NewAPI(APIConfig{SupervisorToken: "test-token"})
}

func TestIsExecutable(t *testing.T) {
	tests := map[string]struct {
		state  EntityState
		wantOK bool
	}{
		"script":                  {state: EntityState{EntityID: "script.movie", Attributes: map[string]any{"friendly_name": "Movie"}}, wantOK: true},
		"scene":                   {state: EntityState{EntityID: "scene.relax", Attributes: map[string]any{"friendly_name": "Relax"}}, wantOK: true},
		"light is not executable": {state: EntityState{EntityID: "light.kitchen", Attributes: map[string]any{"friendly_name": "Kitchen"}}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			exe, ok := isExecutable(tc.state)

			require.Equal(t, tc.wantOK, ok)

			if ok {
				assert.Equal(t, tc.state.EntityID, exe.EntityID)
				assert.Equal(t, tc.state.Attributes["friendly_name"], exe.FriendlyName)
			}
		})
	}
}

func TestListExecutables(t *testing.T) {
	t.Run("filters states down to executables", func(t *testing.T) {
		api := newTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "/core/api/states", r.URL.Path)
			assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))

			json.NewEncoder(w).Encode([]EntityState{
				{EntityID: "script.movie", State: "off", Attributes: map[string]any{"friendly_name": "Movie"}},
				{EntityID: "scene.relax", State: "scening", Attributes: map[string]any{"friendly_name": "Relax"}},
				{EntityID: "light.kitchen", State: "on", Attributes: map[string]any{"friendly_name": "Kitchen"}},
			})
		})

		exes, err := api.ListExecutables()

		require.NoError(t, err)
		require.Len(t, exes, 2)
		assert.Equal(t, "script", exes["script.movie"].Domain)
		assert.Equal(t, "Relax", exes["scene.relax"].FriendlyName)
	})
}

func TestGetStates(t *testing.T) {
	t.Run("error status", func(t *testing.T) {
		api := newTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "nope", http.StatusUnauthorized)
		})

		_, err := api.GetStates()

		assert.ErrorContains(t, err, "401")
	})
}

func TestExecute(t *testing.T) {
	tests := map[string]struct {
		entityID string
		wantPath string
	}{
		"script": {entityID: "script.movie", wantPath: "/core/api/services/script/turn_on"},
		"scene":  {entityID: "scene.relax", wantPath: "/core/api/services/scene/turn_on"},
	}

	for name, tc := range tests {
		t.Run("infers the service path for a "+name, func(t *testing.T) {
			var gotPath string
			var gotBody map[string]any

			api := newTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				assert.Equal(t, http.MethodPost, r.Method)

				b, _ := io.ReadAll(r.Body)
				json.Unmarshal(b, &gotBody)
				w.Write([]byte("[]"))
			})

			resp, err := api.Execute(tc.entityID)
			require.NoError(t, err)
			resp.Body.Close()

			assert.Equal(t, tc.wantPath, gotPath)
			assert.Equal(t, tc.entityID, gotBody["entity_id"])
		})
	}

	t.Run("rejects an unsupported domain without sending a request", func(t *testing.T) {
		api := newTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
			t.Error("no request should be sent for an unsupported entity")
		})

		_, err := api.Execute("light.kitchen")

		assert.Error(t, err)
	})
}

func TestAddOns(t *testing.T) {
	t.Run("GetAddOnInfo", func(t *testing.T) {
		api := newTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "/addons/self/info", r.URL.Path)

			w.Write([]byte(`{"slug":"abc_smart-switches"}`))
		})

		info, err := api.GetAddOnInfo("self")

		require.NoError(t, err)
		assert.Equal(t, "abc_smart-switches", info.Slug)
	})

	t.Run("ListAddOns error status", func(t *testing.T) {
		api := newTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})

		_, err := api.ListAddOns()

		assert.Error(t, err)
	})
}
