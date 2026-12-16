// The shop's connection pool, as a good engineer left it after incidents 01 and 07.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var pool = newPool()

func newPool() *pgxpool.Pool {
	cfg, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	// Size from Little's law: 300 req/s x ~22 ms per request ≈ 7 busy connections. 20 gives headroom,
	// and stays far below Postgres max_connections (100) even with a few app instances.
	cfg.MaxConns = 20
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "2000" // Postgres cancels any query running over 2 s
	cfg.ConnConfig.ConnectTimeout = 2 * time.Second            // a dial to a dead machine can hang for minutes: give up after 2 s
	cfg.ConnConfig.Tracer = waitCounter{}                      // counts requests waiting for a connection, for /dash (metrics.go)
	p, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		log.Fatal(err)
	}
	return p
}

// A row as column name -> value, e.g. row["price_cents"].
type Row = map[string]any

// acquire borrows a connection from the pool. Give it back with conn.Release().
func acquire(ctx context.Context) (*pgxpool.Conn, error) {
	wait, cancel := context.WithTimeout(ctx, time.Second) // wait at most 1 s for a free connection, then fail fast
	defer cancel()
	conn, err := pool.Acquire(wait)
	if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		// Pool exhausted: tell the client to retry soon instead of hanging until it times out.
		return nil, &httpError{503, "busy, retry soon"}
	}
	return conn, err
}

// query runs one statement on a borrowed connection and returns all its rows.
func query(ctx context.Context, sql string, args ...any) ([]Row, error) {
	conn, err := acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Release()
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second) // and the app gives up on it after 3 s
	defer cancel()
	rows, err := conn.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToMap)
}
