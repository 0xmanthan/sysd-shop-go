// The LLM API (incident 09). You don't need to change this file.
//
//	text, err := complete(ctx, prompt)       -> the whole answer, after ~30 s
//	for token, err := range stream(ctx, prompt) {...}  -> one token at a time; the first after ~0.5 s
//
// Both stop when ctx is cancelled (e.g. context.WithTimeout, or cancel()), and then return its error.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"net/http"
	"os"
	"strings"
)

func llmRequest(ctx context.Context, prompt string, stream bool) (*http.Response, error) {
	url := os.Getenv("LLM_URL")
	if url == "" {
		url = "http://llm:8090"
	}
	body, _ := json.Marshal(map[string]any{"model": "shop-small", "stream": stream,
		"messages": []map[string]string{{"role": "user", "content": prompt}}})
	req, err := http.NewRequestWithContext(ctx, "POST", url+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("content-type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, fmt.Errorf("llm said %d", res.StatusCode)
	}
	return res, nil
}

func complete(ctx context.Context, prompt string) (string, error) {
	res, err := llmRequest(ctx, prompt, false)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var j struct {
		Choices []struct {
			Message struct{ Content string } `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(res.Body).Decode(&j); err != nil {
		return "", err
	}
	return j.Choices[0].Message.Content, nil
}

func stream(ctx context.Context, prompt string) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		res, err := llmRequest(ctx, prompt, true)
		if err != nil {
			yield("", err)
			return
		}
		defer res.Body.Close()
		sc := bufio.NewScanner(res.Body)
		for sc.Scan() { // server-sent events: "data: {...}" lines, then "data: [DONE]"
			line, ok := strings.CutPrefix(sc.Text(), "data: ")
			if !ok {
				continue
			}
			if line == "[DONE]" {
				return
			}
			var j struct {
				Choices []struct {
					Delta struct{ Content string } `json:"delta"`
				} `json:"choices"`
			}
			if err := json.Unmarshal([]byte(line), &j); err != nil {
				yield("", err)
				return
			}
			if !yield(j.Choices[0].Delta.Content, nil) {
				return
			}
		}
		if err := sc.Err(); err != nil {
			yield("", err)
		} else if ctx.Err() != nil {
			yield("", ctx.Err())
		} else {
			yield("", fmt.Errorf("llm stream ended without [DONE]"))
		}
	}
}
