package api

import (
	"bytes"
	"io"
	"maps"
	"mime"
	"net/http"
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

func SiteMiddleware(local bool) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, apiPrefix) {
				next.ServeHTTP(w, r)
				return
			}

			subpath := r.URL.Path
			// The Gatsby dev server serves "/" but 404s on "/index.html"
			if !local && (subpath == "" || subpath == "/") {
				subpath = "/index.html"
			}

			if local {
				localSite := util.GetEnv(envDevSiteURL, defaultDevSiteURL)

				proxyRequest, err := http.NewRequest(
					r.Method,
					localSite+subpath,
					r.Body,
				)

				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte(err.Error()))
					return
				}

				res, err := http.DefaultClient.Do(proxyRequest)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte(err.Error()))
					return
				}

				responseBody, err := io.ReadAll(res.Body)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte(err.Error()))
					return
				}

				maps.Copy(w.Header(), res.Header)
				w.Header().Del("Content-Length")
				w.Header().Del("Transfer-Encoding")
				w.WriteHeader(res.StatusCode)
				w.Write(responseBody)
				return
			} else {
				serveSite(w, r, siteFolder)
			}

			return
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
