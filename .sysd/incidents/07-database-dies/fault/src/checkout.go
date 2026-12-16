// Checkout: a buyer orders one product. client_ref is the order's id from the buyer's phone:
// the phone makes one up per purchase and sends it again if it has to try again.
package main

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

type buy struct {
	UserID    int64  `json:"user_id"`
	ProductID int64  `json:"product_id"`
	Qty       int    `json:"qty"`
	ClientRef string `json:"client_ref"`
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

		// TODO(07): the database can disappear for a few seconds (failover). What should this request do then?
		// TODO(07): the phone gives up after 3 s and sends the same purchase again. What if the first one still lands?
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
		var price int
		err = tx.QueryRow(ctx, "UPDATE products SET stock = stock - $2 WHERE id = $1 AND stock >= $2 RETURNING price_cents",
			b.ProductID, b.Qty).Scan(&price)
		if errors.Is(err, pgx.ErrNoRows) {
			return writeJSON(w, 409, map[string]any{"error": "sold out"})
		} else if err != nil {
			return err
		}
		var orderID int64
		err = tx.QueryRow(ctx, "INSERT INTO orders (user_id, product_id, qty, total_cents, client_ref) VALUES ($1, $2, $3, $4, $5) RETURNING id",
			b.UserID, b.ProductID, b.Qty, price*b.Qty, b.ClientRef).Scan(&orderID)
		if err != nil {
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		return writeJSON(w, 201, map[string]any{"order_id": orderID})
	})
}
