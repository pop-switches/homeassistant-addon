package api

import (
	"context"
	"net/http"
)

// surface identifies which listener a request arrived on. The server listens on two
// ports with the same router, and the surface decides what each one may serve:
//
//   - surfaceDevice is the port published to the LAN (PORT, 8124). Switches talk to it,
//     so it only serves the routes in deviceRoutes.
//   - surfaceAdmin is the ingress port (ADMIN_PORT, 8125). It is not published in
//     config.yml, so only the Home Assistant Supervisor can reach it from outside the
//     add-on. It serves everything.
type surface string

const (
	surfaceDevice surface = "device"
	surfaceAdmin  surface = "admin"
)

type surfaceKey struct{}

// withSurface returns a copy of ctx tagged with the listener's surface.
func withSurface(ctx context.Context, s surface) context.Context {
	return context.WithValue(ctx, surfaceKey{}, s)
}

// surfaceFrom returns the surface a request arrived on, or "" if it was never tagged.
func surfaceFrom(ctx context.Context) surface {
	s, _ := ctx.Value(surfaceKey{}).(surface)
	return s
}

// deviceRoutes is the only part of the API served on the published (device) port,
// keyed by "METHOD /path". Adding a route here is the deliberate act of exposing it
// to the LAN: every other route, including the UI, the OpenAPI docs and the config
// endpoints, is admin-only by default.
var deviceRoutes = map[string]bool{
	"POST /api/press":    true,
	"POST /api/metadata": true,
}

// RestrictSurface answers 404 for requests the listener they arrived on may not serve.
// The surface comes from http.Server.BaseContext, set by the server itself, and is never
// derived from client input such as the Host or X-Forwarded-For headers. A request whose
// listener is unknown is refused, so a misconfigured server fails closed.
func RestrictSurface(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch surfaceFrom(r.Context()) {
		case surfaceAdmin:
			// everything is allowed
		case surfaceDevice:
			if !deviceRoutes[r.Method+" "+r.URL.Path] {
				http.NotFound(w, r)
				return
			}
		default:
			http.NotFound(w, r)
			return
		}

		next.ServeHTTP(w, r)
	})
}
