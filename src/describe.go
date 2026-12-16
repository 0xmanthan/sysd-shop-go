// "Describe this product": an LLM writes a friendly description. The page shows whatever this returns.
package main

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func describeRoutes() {
	handle("GET", "/products/:id/describe", func(w http.ResponseWriter, r *http.Request) error {
		ctx := r.Context()
		conn, err := acquire(ctx)
		if err != nil {
			return err
		}
		defer conn.Release()
		var name, blurb string
		err = conn.QueryRow(ctx, "SELECT name, blurb FROM products WHERE id = $1", r.PathValue("id")).Scan(&name, &blurb)
		if errors.Is(err, pgx.ErrNoRows) {
			return writeJSON(w, 404, map[string]any{"error": "not found"})
		} else if err != nil {
			return err
		}

		// TODO(09): the user stares at a blank box until all 600 tokens are written (~30 s).
		// TODO(09): sometimes the LLM API stops answering at all. What happens to this request, and to everyone else's?
		text, err := complete(ctx, "Describe "+name+" for a shopper in 100 words.")
		if err != nil {
			return err
		}
		return writeJSON(w, 200, map[string]any{"text": text})
	})
}
