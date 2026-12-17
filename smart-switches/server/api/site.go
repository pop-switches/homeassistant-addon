package api

import (
	"bytes"
	"mime"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gabriel-vasile/mimetype"

	"github.com/pop-switches/homeassistant-addon/smart-switches/util"
)

const (
	siteFolder = "/smartswitches/site/public"

	// In local mode, non-API requests are proxied to the Gatsby dev server.
	// DEV_SITE_URL overrides where it is (e.g. http://127.0.0.1:7128 when the
	// server runs outside Docker).
	envDevSiteURL     = "DEV_SITE_URL"
	defaultDevSiteURL = "http://host.docker.internal:7128"
	apiPrefix         = "/api"

	// The site is built with this as its path prefix (gatsby --prefix-paths).
	// It is swapped for the real prefix when files are served: the Home Assistant
	// ingress path (sent in ingressPathHeader), or nothing for direct access.
	sitePrefixPlaceholder = "/__INGRESS_PREFIX__"
	ingressPathHeader     = "X-Ingress-Path"

	// Everything under this path is a client-side route (see gatsby-node.js): the site has
	// a single built page for it, which reads the switch and layout from the URL.
	clientRoutePrefix = "/switches/"
	clientRoutePage   = "/switches/index.html"
)

var validIngressPath = regexp.MustCompile(`^/[A-Za-z0-9/_.\-]*$`)

// Files in which the prefix placeholder may appear
var rewritableExtensions = map[string]bool{
	".html": true,
	".js":   true,
	".json": true,
	".css":  true,
}

// devSiteProxy returns a reverse proxy to the Gatsby dev server at target.
func devSiteProxy(target string) *httputil.ReverseProxy {
	u, err := url.Parse(target)
	if err != nil {
		return &httputil.ReverseProxy{Director: func(*http.Request) {}, ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(w, "invalid "+envDevSiteURL+": "+err.Error(), http.StatusInternalServerError)
		}}
	}

	return httputil.NewSingleHostReverseProxy(u)
}

func SiteMiddleware(local bool) func(next http.Handler) http.Handler {
	// Reverse proxy to the Gatsby dev server. Unlike a buffered copy, it streams
	// responses and upgrades websockets, which hot reload needs (/__webpack_hmr
	// is an event stream, /socket.io is a websocket).
	var devSite *httputil.ReverseProxy
	if local {
		devSite = devSiteProxy(util.GetEnv(envDevSiteURL, defaultDevSiteURL))
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, apiPrefix) {
				next.ServeHTTP(w, r)
				return
			}

			if local {
				devSite.ServeHTTP(w, r)
				return
			}

			serveSite(w, r, siteFolder)
		})
	}
}

// ingressPrefix returns the path prefix the site is being served under, without
// a trailing slash. Empty for direct access or an unrecognized header value.
func ingressPrefix(r *http.Request) string {
	prefix := strings.TrimRight(r.Header.Get(ingressPathHeader), "/")
	if prefix == "" || !validIngressPath.MatchString(prefix) {
		return ""
	}

	return prefix
}

// serveSite serves a file from the built site, substituting the ingress prefix
func serveSite(w http.ResponseWriter, r *http.Request, root string) {
	subpath := path.Clean("/" + r.URL.Path)
	filePath := filepath.Join(root, filepath.FromSlash(subpath))

	if info, err := os.Stat(filePath); err == nil && info.IsDir() {
		subpath = path.Join(subpath, "index.html")
		filePath = filepath.Join(root, filepath.FromSlash(subpath))
	}

	fileBytes, err := os.ReadFile(filePath)
	if os.IsNotExist(err) && strings.HasPrefix(subpath, clientRoutePrefix) {
		// A client-side route such as /switches/<name>: serve the page that renders it
		subpath = clientRoutePage
		filePath = filepath.Join(root, filepath.FromSlash(subpath))
		fileBytes, err = os.ReadFile(filePath)
	}
	if err != nil {
		if os.IsNotExist(err) {
			http.NotFound(w, r)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	ext := path.Ext(subpath)
	if rewritableExtensions[ext] {
		fileBytes = bytes.ReplaceAll(fileBytes, []byte(sitePrefixPlaceholder), []byte(ingressPrefix(r)))
	}

	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		contentType = mimetype.Detect(fileBytes).String()
	}
	w.Header().Set("Content-Type", contentType)

	// Entry points and page data reference hashed assets; don't let them go stale
	if ext == ".html" || strings.HasPrefix(subpath, "/page-data/") || subpath == "/chunk-map.json" {
		w.Header().Set("Cache-Control", "no-cache")
	}

	w.Write(fileBytes)
}
