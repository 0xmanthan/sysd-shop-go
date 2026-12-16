// Signup: create the account, send the welcome email, answer.
// (RabbitMQ is running for this incident. See queue.go.)
package main

import "net/http"

func signupRoutes() {
	handle("POST", "/signup", func(w http.ResponseWriter, r *http.Request) error {
		var b struct {
			Email string `json:"email"`
		}
		if err := readJSON(r, &b); err != nil {
			return err
		}
		u, err := query(r.Context(), "INSERT INTO users (email) VALUES ($1) RETURNING id", b.Email)
		if err != nil {
			return err
		}
		id := u[0]["id"]

		// TODO(05): the new user waits here for the email provider (800 ms, and only 10 at a time).
		// Does the user need to wait for their welcome email?
		if err := sendWelcome(r.Context(), b.Email, ""); err != nil {
			return err
		}

		return writeJSON(w, 201, map[string]any{"user_id": id})
	})
}
