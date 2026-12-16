// The sysd shop: products, users, orders, checkout.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	if os.Getenv("ROLE") == "worker" { // the background worker (05) is the same program, run with ROLE=worker
		runWorker()
		return
	}

	handle("GET", "/health", func(w http.ResponseWriter, r *http.Request) error {
		return writeJSON(w, 200, map[string]any{"ok": true})
	})

	// The public API (incident 06): partners call it with their own key in the x-api-key header.
	handle("GET", "/api/products/:id", func(w http.ResponseWriter, r *http.Request) error {
		id := r.PathValue("id")
		p, err := query(r.Context(), "SELECT id, name, price_cents, stock FROM products WHERE id = $1", id)
		if err != nil {
			return err
		}
		if len(p) == 0 {
			return writeJSON(w, 404, map[string]any{"error": "not found"})
		}
		rv, err := query(r.Context(), "SELECT count(*)::int AS reviews FROM reviews WHERE product_id = $1", id)
		if err != nil {
			return err
		}
		p[0]["reviews"] = rv[0]["reviews"]
		return writeJSON(w, 200, p[0])
	})

	dash, err := os.ReadFile("public/dash.html")
	if err != nil {
		log.Fatal(err)
	}
	handle("GET", "/dash", func(w http.ResponseWriter, r *http.Request) error { // live graphs, no Grafana needed
		w.Header().Set("content-type", "text/html")
		_, err := w.Write(dash)
		return err
	})
	mux.Handle("GET /metrics", metricsHandler())

	handle("GET", "/products", func(w http.ResponseWriter, r *http.Request) error {
		limit := 20
		if s := r.URL.Query().Get("limit"); s != "" {
			if n, err := strconv.Atoi(s); err == nil {
				limit = n
			}
		}
		rows, err := query(r.Context(), "SELECT id, name, price_cents FROM products ORDER BY id LIMIT $1", min(limit, 100))
		if err != nil {
			return err
		}
		return writeJSON(w, 200, rows)
	})

	productRoutes()
	checkoutRoutes()
	signupRoutes()
	adminRoutes()
	describeRoutes()
	ordersRoutes()

	// The supplier's price import (incident 03). Another system that writes prices straight into the database
	// and knows nothing about your cache. Not yours to change: the load test uses it to see how stale pages get.
	handle("POST", "/internal/import-price", func(w http.ResponseWriter, r *http.Request) error {
		var b struct {
			ID         int64 `json:"id"`
			PriceCents int   `json:"price_cents"`
		}
		if err := readJSON(r, &b); err != nil {
			return err
		}
		if _, err := query(r.Context(), "UPDATE products SET price_cents = $2 WHERE id = $1", b.ID, b.PriceCents); err != nil {
			return err
		}
		return writeJSON(w, 200, map[string]any{"id": b.ID, "price_cents": b.PriceCents})
	})

	log.Println("shop listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", track(rateLimit(mux))))
}

// ---- Plumbing: routes, JSON and errors. You don't need to change anything below. ----

var mux = http.NewServeMux()
var routeLabel = map[string]string{} // Go pattern -> route name in the metrics, e.g. "/products/:id"

// handle adds a route. The path uses :name for parameters (read them with r.PathValue("name")).
// A handler returns an error instead of writing one: serve turns it into a status code.
func handle(method, path string, h func(w http.ResponseWriter, r *http.Request) error) {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		if strings.HasPrefix(p, ":") {
			parts[i] = "{" + p[1:] + "}"
		}
	}
	pattern := method + " " + strings.Join(parts, "/")
	routeLabel[pattern] = path
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) { serve(w, r, h) })
}

// httpError is an error that carries its HTTP status, e.g. &httpError{503, "busy, retry soon"}.
type httpError struct {
	status int
	msg    string
}

func (e *httpError) Error() string { return e.msg }

func serve(w http.ResponseWriter, r *http.Request, h func(http.ResponseWriter, *http.Request) error) {
	if err := h(w, r); err != nil {
		writeError(w, r, err)
	}
}

// Errors that carry a status (e.g. 503) are sent as that status; anything else is a 500.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, msg := 500, "server error"
	var he *httpError
	if errors.As(err, &he) {
		status, msg = he.status, he.msg
	}
	if status >= 500 && !errors.Is(err, context.Canceled) { // Canceled: the client hung up, nothing to report
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	}
	if status == 503 {
		w.Header().Set("Retry-After", "1")
	}
	writeJSON(w, status, map[string]any{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}

// atoi reads a number from a path parameter (0 if it isn't one).
func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

func readJSON(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return &httpError{400, "bad JSON body: " + err.Error()}
	}
	return nil
}

// track counts every request in the metrics: how long it took, by route and status.
func track(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t0 := time.Now()
		inFlight.Add(1)
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		defer func() {
			inFlight.Add(-1)
			route, ok := routeLabel[r.Pattern]
			if !ok {
				route = "unknown"
			}
			httpDuration.WithLabelValues(route, strconv.Itoa(rec.status)).Observe(time.Since(t0).Seconds())
		}()
		next.ServeHTTP(rec, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int)        { s.status = code; s.ResponseWriter.WriteHeader(code) }
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter } // lets http.ResponseController flush
