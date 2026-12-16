// Prometheus metrics. Grafana (http://localhost:3000) and /dash graph these. You don't need to edit this file.
package main

import (
	"context"
	"net/http"
	"sync/atomic"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var registry = prometheus.NewRegistry()

var httpDuration = promauto(prometheus.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "http_request_duration_seconds",
	Help:    "HTTP request time, by route and status",
	Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
}, []string{"route", "status"}))

// The connection pool, read at every scrape.
var inFlight, poolWaiting atomic.Int64

func init() {
	poolGauge := func(state string, f func() float64) {
		promauto(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "db_pool_connections", Help: "Connections in the pool: total open, idle, and requests waiting for one",
			ConstLabels: prometheus.Labels{"state": state},
		}, f))
	}
	poolGauge("total", func() float64 { return float64(pool.Stat().TotalConns()) })
	poolGauge("idle", func() float64 { return float64(pool.Stat().IdleConns()) })
	poolGauge("waiting", func() float64 { return float64(poolWaiting.Load()) })
	promauto(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "http_requests_in_flight", Help: "Requests the app is working on right now",
	}, func() float64 { return float64(inFlight.Load()) }))
}

// Incident 09: count every time your circuit breaker opens (llmBreakerOpens.Inc()). The grader reads it.
var llmBreakerOpens = promauto(prometheus.NewCounter(prometheus.CounterOpts{
	Name: "llm_breaker_opens_total", Help: "Times the LLM circuit breaker went from closed (or half-open) to open",
}))

func metricsHandler() http.Handler { return promhttp.HandlerFor(registry, promhttp.HandlerOpts{}) }

func promauto[C prometheus.Collector](c C) C { registry.MustRegister(c); return c }

// waitCounter is told by the pool when a request starts and stops waiting for a connection.
type waitCounter struct{}

func (waitCounter) TraceAcquireStart(ctx context.Context, _ *pgxpool.Pool, _ pgxpool.TraceAcquireStartData) context.Context {
	poolWaiting.Add(1)
	return ctx
}
func (waitCounter) TraceAcquireEnd(context.Context, *pgxpool.Pool, pgxpool.TraceAcquireEndData) {
	poolWaiting.Add(-1)
}
func (waitCounter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return ctx
}
func (waitCounter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}
