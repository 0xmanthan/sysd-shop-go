// Product pages and price changes.
// (Redis is running for this incident. See cache.go for how to use it.)
package main

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func productRoutes() {
	// Product page: one call to product_page() builds the whole page in Postgres
	// (product + review count, average and star histogram). Every page view runs it.
	// TODO(03): the same 100 pages are built thousands of times a minute. Does it have to be?
	handle("GET", "/products/:id", func(w http.ResponseWriter, r *http.Request) error {
		rows, err := query(r.Context(), "SELECT product_page($1) AS page", r.PathValue("id"))
		if err != nil {
			return err
		}
		page := rows[0]["page"]
		if page == nil {
			return writeJSON(w, 404, map[string]any{"error": "not found"})
		}
		return writeJSON(w, 200, page)
	})

	// A shop manager changes a price. The old price is kept in price_history.
	// TODO(03): if pages are kept somewhere else too, what must happen here, and in which order?
	handle("PUT", "/products/:id/price", func(w http.ResponseWriter, r *http.Request) error {
		id := r.PathValue("id")
		var body struct {
			PriceCents int `json:"price_cents"`
		}
		if err := readJSON(r, &body); err != nil {
			return err
		}
		ctx := r.Context()
		conn, err := acquire(ctx)
		if err != nil {
			return err
		}
		defer conn.Release()
		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx) // does nothing after Commit
		var old int
		if err := tx.QueryRow(ctx, "SELECT price_cents FROM products WHERE id = $1 FOR UPDATE", id).Scan(&old); errors.Is(err, pgx.ErrNoRows) {
			return writeJSON(w, 404, map[string]any{"error": "not found"})
		} else if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE products SET price_cents = $2 WHERE id = $1", id, body.PriceCents); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO price_history (product_id, old_cents, new_cents) VALUES ($1, $2, $3)",
			id, old, body.PriceCents); err != nil {
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		return writeJSON(w, 200, map[string]any{"id": atoi(id), "price_cents": body.PriceCents})
	})
}
