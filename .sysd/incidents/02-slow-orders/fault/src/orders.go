// The "My orders" page: a user's 20 most recent orders, each with its product name.
package main

import "net/http"

func ordersRoutes() {
	handle("GET", "/users/:id/orders", func(w http.ResponseWriter, r *http.Request) error {
		userID := atoi(r.PathValue("id"))

		// TODO(02): how does Postgres find this user's orders among 3 million rows?
		orders, err := query(r.Context(),
			"SELECT id, product_id, qty, total_cents, created_at FROM orders WHERE user_id = $1 ORDER BY created_at DESC LIMIT 20",
			userID)
		if err != nil {
			return err
		}

		// TODO(02): how many trips to the database does this page make?
		for _, o := range orders {
			p, err := query(r.Context(), "SELECT name FROM products WHERE id = $1", o["product_id"])
			if err != nil {
				return err
			}
			if len(p) > 0 {
				o["product_name"] = p[0]["name"]
			}
		}
		return writeJSON(w, 200, map[string]any{"user_id": userID, "orders": orders})
	})
}
