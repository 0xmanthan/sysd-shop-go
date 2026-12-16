// Limits for the public API (incident 06). This runs before every request; it only looks at /api/ ones.
// Each partner sends its own key in the x-api-key header.
package main

import (
	"net/http"
	"strings"
)

func rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		key := r.Header.Get("x-api-key")
		if key == "" {
			key = "anonymous"
		}

		// TODO(06): every partner shares this app and its database. One of them now sends 20x its usual traffic.
		// Each key may make 40 requests a second, with bursts of up to 40. Over that: answer 429 with a
		// Retry-After header, cheaply, without touching the database.
		_ = key

		next.ServeHTTP(w, r)
	})
}
