package api

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func TestRestrictSurface(t *testing.T) {
	handler := RestrictSurface(okHandler())

	serve := func(sf surface, method, path string) int {
		req := httptest.NewRequest(method, path, http.NoBody)
		if sf != "" {
			req = req.WithContext(withSurface(req.Context(), sf))
		}

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		return rec.Code
	}

	t.Run("device surface serves only the device routes", func(t *testing.T) {
		assert.Equal(t, http.StatusOK, serve(surfaceDevice, http.MethodPost, "/api/press"))
		assert.Equal(t, http.StatusOK, serve(surfaceDevice, http.MethodPost, "/api/metadata"))
	})

	t.Run("device surface refuses everything else", func(t *testing.T) {
		for _, c := range []struct{ method, path string }{
			{http.MethodGet, "/api/press"},
			{http.MethodPut, "/api/press"},
			{http.MethodGet, "/api/config"},
			{http.MethodPut, "/api/config"},
			{http.MethodGet, "/api/areas"},
			{http.MethodGet, "/api/executables"},
			{http.MethodGet, "/api/switches-v2/E6614103E7A5A437"},
			{http.MethodGet, "/api/ping"},
			{http.MethodGet, "/api/docs"},
			{http.MethodGet, "/api/openapi.json"},
			{http.MethodGet, "/api/schemas/PostPressRequestBody.json"},
			{http.MethodGet, "/"},
			{http.MethodGet, "/index.html"},
			{http.MethodGet, "/switches/living-room"},
			{http.MethodPost, "/api/press/"},
			{http.MethodPost, "/api/press/../config"},
			{http.MethodPost, "/API/press"},
			{http.MethodOptions, "/api/press"},
		} {
			assert.Equal(t, http.StatusNotFound, serve(surfaceDevice, c.method, c.path),
				"%s %s must not be served on the device surface", c.method, c.path)
		}
	})

	t.Run("admin surface serves everything", func(t *testing.T) {
		for _, c := range []struct{ method, path string }{
			{http.MethodPost, "/api/press"},
			{http.MethodGet, "/api/config"},
			{http.MethodPut, "/api/config"},
			{http.MethodGet, "/api/docs"},
			{http.MethodGet, "/"},
		} {
			assert.Equal(t, http.StatusOK, serve(surfaceAdmin, c.method, c.path), "%s %s", c.method, c.path)
		}
	})

	t.Run("an untagged request fails closed", func(t *testing.T) {
		assert.Equal(t, http.StatusNotFound, serve("", http.MethodPost, "/api/press"))
		assert.Equal(t, http.StatusNotFound, serve("", http.MethodGet, "/api/config"))
	})

	t.Run("client headers cannot change the surface", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/config", http.NoBody)
		req = req.WithContext(withSurface(req.Context(), surfaceDevice))
		req.Header.Set("X-Ingress-Path", "/api/hassio_ingress/abc")
		req.Header.Set("X-Forwarded-For", "172.30.32.2")
		req.Header.Set("X-Remote-User-Id", "admin")
		req.Host = "localhost:8125"

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

// A request over a real TCP connection is tagged by the listener it arrived on.
func TestListenerSetsSurface(t *testing.T) {
	s := &server{router: chi.NewMux()}
	s.router.Use(RestrictSurface)
	s.router.Get("/api/config", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "config")
	})
	s.router.Post("/api/press", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "press")
	})

	start := func(sf surface) string {
		srv := s.listener("127.0.0.1:0", sf)

		ln, err := net.Listen("tcp", srv.Addr)
		require.NoError(t, err)

		go func() { _ = srv.Serve(ln) }()
		t.Cleanup(func() { _ = srv.Shutdown(context.Background()) })

		return "http://" + ln.Addr().String()
	}

	device := start(surfaceDevice)
	admin := start(surfaceAdmin)

	do := func(method, url string) (int, string) {
		req, err := http.NewRequest(method, url, http.NoBody)
		require.NoError(t, err)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)

		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		return resp.StatusCode, string(body)
	}

	code, body := do(http.MethodPost, device+"/api/press")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "press", body)

	code, _ = do(http.MethodGet, device+"/api/config")
	assert.Equal(t, http.StatusNotFound, code, "admin route must not be served on the device port")

	code, body = do(http.MethodGet, admin+"/api/config")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "config", body)

	code, _ = do(http.MethodPost, admin+"/api/press")
	assert.Equal(t, http.StatusOK, code, "the admin port serves the device routes too")
}

// Every route exposed on the device port must exist, so a renamed endpoint cannot
// silently leave switches unable to reach the add-on.
func TestDeviceRoutesAreRegistered(t *testing.T) {
	api := humachi.New(chi.NewMux(), huma.DefaultConfig("Smart Switches", ""))
	huma.AutoRegister(api, &server{})

	registered := map[string]bool{}

	for path, item := range api.OpenAPI().Paths {
		for method, op := range map[string]*huma.Operation{
			http.MethodGet:    item.Get,
			http.MethodPost:   item.Post,
			http.MethodPut:    item.Put,
			http.MethodDelete: item.Delete,
		} {
			if op != nil {
				registered[method+" "+path] = true
			}
		}
	}

	for route := range deviceRoutes {
		assert.True(t, registered[route], "%s is in deviceRoutes but is not a registered operation", route)
	}
}

// The admin port is protected by not being published, so the add-on manifest must never
// map it or move the device port.
func TestManifestPublishesOnlyTheDevicePort(t *testing.T) {
	raw, err := os.ReadFile("../../config.yml")
	require.NoError(t, err)

	manifest := string(raw)

	assert.Regexp(t, regexp.MustCompile(`(?m)^ingress_port:\s*`+defaultAdminPort+`\s*$`), manifest,
		"ingress_port must be the admin port")
	assert.NotRegexp(t, regexp.MustCompile(`(?m)^host_network:\s*true`), manifest,
		"host networking would publish the admin port")

	var published []string

	inPorts := false

	for _, line := range strings.Split(manifest, "\n") {
		switch {
		case strings.HasPrefix(line, "ports:"):
			inPorts = true
		case inPorts && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")):
			if trimmed := strings.TrimSpace(line); trimmed != "" && !strings.HasPrefix(trimmed, "#") {
				published = append(published, trimmed)
			}
		case inPorts && strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#"):
			inPorts = false
		}
	}

	assert.Equal(t, []string{defaultServerPort + "/tcp: " + defaultServerPort}, published,
		"only the device port may be published")
}
