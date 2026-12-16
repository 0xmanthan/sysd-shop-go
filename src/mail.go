// The email provider's API (incident 05). You don't need to change this file.
//
//	err := sendWelcome(ctx, "ana@example.com", "")            -> sends, takes ~800 ms
//	err := sendWelcome(ctx, "ana@example.com", "welcome:42")  -> with an idempotency key: the provider sends
//	                                                             each key at most once, however often you call
//
// On failure it returns a *MailError. err.Retry is true for "try again later" (503), false for "never works" (4xx):
//
//	var me *MailError
//	if errors.As(err, &me) && me.Retry { ... }
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type MailError struct {
	Status int
	Retry  bool
	msg    string
}

func (e *MailError) Error() string { return e.msg }

var mailClient = &http.Client{Timeout: 10 * time.Second}

func sendWelcome(ctx context.Context, to, key string) error {
	url := os.Getenv("MAILER_URL")
	if url == "" {
		url = "http://mailer:8025"
	}
	body, _ := json.Marshal(map[string]string{"to": to, "subject": "Welcome to the shop"})
	req, err := http.NewRequestWithContext(ctx, "POST", url+"/send", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("content-type", "application/json")
	if key != "" {
		req.Header.Set("idempotency-key", key)
	}
	res, err := mailClient.Do(req)
	if err != nil {
		return &MailError{0, true, "mailer unreachable: " + err.Error()}
	}
	defer res.Body.Close()
	if res.StatusCode < 300 {
		return nil
	}
	return &MailError{res.StatusCode, res.StatusCode >= 500, fmt.Sprintf("mailer said %d", res.StatusCode)}
}
