// Product pages and price changes.
package main

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func productRoutes() {
	// Product page: the product and its review summary.
	handle("GET", "/products/:id", func(w http.ResponseWriter, r *http.Request) error {
		id := r.PathValue("id")
		product, err := query(r.Context(), "SELECT id, name, price_cents, stock FROM products WHERE id = $1", id)
		if err != nil {
			return err
		}
		if len(product) == 0 {
			return writeJSON(w, 404, map[string]any{"error": "not found"})
		}
		reviews, err := query(r.Context(),
			"SELECT count(*)::int AS count, coalesce(round(avg(rating), 1), 0)::float AS avg FROM reviews WHERE product_id = $1", id)
		if err != nil {
			return err
		}
		product[0]["reviews"] = reviews[0]
		return writeJSON(w, 200, product[0])
	})

	// A shop manager changes a price. The old price is kept in price_history.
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
