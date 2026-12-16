// Checkout: a buyer orders one product. The stock goes down and an order is written.
package main

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

type buy struct {
	UserID    int64 `json:"user_id"`
	ProductID int64 `json:"product_id"`
	Qty       int   `json:"qty"`
}

func checkoutRoutes() {
	handle("POST", "/checkout", func(w http.ResponseWriter, r *http.Request) error {
		var b buy
		if err := readJSON(r, &b); err != nil {
			return err
		}
		if b.Qty == 0 {
			b.Qty = 1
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
		defer tx.Rollback(ctx) // undoes everything unless we reach Commit

		// Look at the stock, then decide.
		// TODO(04): 500 buyers run this at once. Two of them can both read "1 left". What happens next?
		var stock, price int
		err = tx.QueryRow(ctx, "SELECT stock, price_cents FROM products WHERE id = $1", b.ProductID).Scan(&stock, &price)
		if errors.Is(err, pgx.ErrNoRows) {
			return writeJSON(w, 404, map[string]any{"error": "no such product"})
		} else if err != nil {
			return err
		}
		if stock < b.Qty {
			return writeJSON(w, 409, map[string]any{"error": "sold out"})
		}

		if _, err := tx.Exec(ctx, "UPDATE products SET stock = $2 WHERE id = $1", b.ProductID, stock-b.Qty); err != nil {
			return err
		}
		var orderID int64
		err = tx.QueryRow(ctx, "INSERT INTO orders (user_id, product_id, qty, total_cents) VALUES ($1, $2, $3, $4) RETURNING id",
			b.UserID, b.ProductID, b.Qty, price*b.Qty).Scan(&orderID)
		if err != nil {
			return err
		}

		if err := tx.Commit(ctx); err != nil {
			return err
		}
		return writeJSON(w, 201, map[string]any{"order_id": orderID})
	})
}
