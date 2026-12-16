// The back office's order list, newest first, 20 per page.
//
//	GET /admin/orders                   -> the newest 20 orders, and `next`
//	GET /admin/orders?after=<next>      -> the 20 after those (pass back the `next` you got)
//	GET /admin/orders?from=2025-03-14   -> start at that day: the newest 20 orders placed on or before it
//
// `next` is yours to design: the back office only passes it back. null means there is nothing older.
package main

import (
	"net/http"
	"strconv"
)

const pageSize = 20

func adminRoutes() {
	handle("GET", "/admin/orders", func(w http.ResponseWriter, r *http.Request) error {
		q := r.URL.Query()
		page := 0
		if q.Get("after") != "" {
			page = atoi(q.Get("after"))
		}
		if from := q.Get("from"); from != "" {
			// Which page is that day on? Count the newer orders.
			newer, err := query(r.Context(), "SELECT count(*)::int AS n FROM orders WHERE created_at >= $1::date + 1", from)
			if err != nil {
				return err
			}
			page = int(newer[0]["n"].(int32)) / pageSize
		}
		// TODO(08): page 1 takes a few ms. A page from last spring takes seconds. Why, when both return 20 rows?
		rows, err := query(r.Context(),
			"SELECT id, user_id, product_id, total_cents, created_at FROM orders ORDER BY created_at DESC, id DESC LIMIT $1 OFFSET $2",
			pageSize, page*pageSize)
		if err != nil {
			return err
		}
		var next any // null
		if len(rows) == pageSize {
			next = strconv.Itoa(page + 1)
		}
		return writeJSON(w, 200, map[string]any{"orders": rows, "next": next})
	})
}
