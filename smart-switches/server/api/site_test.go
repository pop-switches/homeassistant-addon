package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestSite(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	files := map[string]string{
		"index.html":                  `<script src="/__INGRESS_PREFIX__/app-1.js"></script>`,
		"404/index.html":              `not found page`,
		"switches/index.html":         `switches page /__INGRESS_PREFIX__/app-1.js`,
		"app-1.js":                    `fetch("/__INGRESS_PREFIX__/page-data/index/page-data.json")`,
		"page-data/app-data.json":     `{}`,
		"logo.png":                    "/__INGRESS_PREFIX__ binary",
		"../outside-the-site-root.js": "secret",
	}

	for name, content := range files {
		full := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func serve(t *testing.T, root, urlPath, ingressPath string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "http://example.test"+urlPath, nil)
	if ingressPath != "" {
		req.Header.Set(ingressPathHeader, ingressPath)
	}

	rec := httptest.NewRecorder()
	serveSite(rec, req, root)
	return rec
}

func TestServeSite(t *testing.T) {
	root := newTestSite(t)

	t.Run("rewrites the ingress prefix", func(t *testing.T) {
		rec := serve(t, root, "/", "/api/hassio_ingress/abc123")

		require.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, `<script src="/api/hassio_ingress/abc123/app-1.js"></script>`, rec.Body.String())
		assert.True(t, strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html"))
		assert.Equal(t, "no-cache", rec.Header().Get("Cache-Control"))
	})

	t.Run("rewrites the ingress prefix in js and trims a trailing slash", func(t *testing.T) {
		rec := serve(t, root, "/app-1.js", "/api/hassio_ingress/abc123/")

		assert.Equal(t, `fetch("/api/hassio_ingress/abc123/page-data/index/page-data.json")`, rec.Body.String())
	})

	t.Run("unknown paths under /switches/ serve the client-side route page", func(t *testing.T) {
		for _, p := range []string{"/switches/Office", "/switches/Office/layouts/v1", "/switches/Living%20Room/layouts/v1/"} {
			rec := serve(t, root, p, "/api/hassio_ingress/abc123")

			require.Equal(t, http.StatusOK, rec.Code, p)
			assert.Equal(t, "switches page /api/hassio_ingress/abc123/app-1.js", rec.Body.String(), p)
			assert.True(t, strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html"), p)
		}
	})

	t.Run("unknown paths elsewhere are still not found", func(t *testing.T) {
		assert.Equal(t, http.StatusNotFound, serve(t, root, "/nope", "").Code)
		assert.Equal(t, http.StatusNotFound, serve(t, root, "/switchesfoo", "").Code)
	})

	t.Run("direct access uses no prefix", func(t *testing.T) {
		rec := serve(t, root, "/", "")

		assert.Equal(t, `<script src="/app-1.js"></script>`, rec.Body.String())
	})

	t.Run("a malformed ingress header is not injected into the page", func(t *testing.T) {
		rec := serve(t, root, "/", `/"><script>alert(1)</script>`)

		assert.Equal(t, `<script src="/app-1.js"></script>`, rec.Body.String())
	})

	t.Run("leaves binary files alone", func(t *testing.T) {
		rec := serve(t, root, "/logo.png", "/api/hassio_ingress/abc123")

		assert.Equal(t, "/__INGRESS_PREFIX__ binary", rec.Body.String())
	})

	t.Run("serves a directory index", func(t *testing.T) {
		rec := serve(t, root, "/404", "")

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "not found page", rec.Body.String())
	})

	for _, p := range []string{"/nope.js", "/../outside-the-site-root.js", "/%2e%2e/outside-the-site-root.js"} {
		t.Run("404 for "+p, func(t *testing.T) {
			rec := serve(t, root, p, "")

			assert.Equal(t, http.StatusNotFound, rec.Code)
		})
	}
}
