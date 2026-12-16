// How the shop talks to Postgres: one shared connection pool.
// Every request borrows a connection, runs its queries, and gives it back.
package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var pool = newPool()

func newPool() *pgxpool.Pool {
	cfg, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	cfg.MaxConns = 2
	// TODO(01): what happens when all connections are busy and request #3 arrives?
	// TODO(01): what happens if one query never finishes?
	cfg.ConnConfig.Tracer = waitCounter{} // counts requests waiting for a connection, for /dash (metrics.go)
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
	return pool.Acquire(ctx)
}

// query runs one statement on a borrowed connection and returns all its rows.
func query(ctx context.Context, sql string, args ...any) ([]Row, error) {
	conn, err := acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Release()
	rows, err := conn.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToMap)
}
