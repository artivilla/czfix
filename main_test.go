package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestConvertResponses(t *testing.T) {
	for _, tt := range []struct {
		name, body, want, wantError string
		status                      int
	}{
		{"success", `{"choices":[{"message":{"content":" fix: use Groq "},"finish_reason":"stop"}]}`, "fix: use Groq", "", 200},
		{"invalid key", `{"error":{"message":"Invalid API Key"}}`, "", "401 Unauthorized", 401},
		{"no choices", `{"choices":[]}`, "", "no choices", 200},
		{"empty content", `{"choices":[{"message":{"content":""},"finish_reason":"length"}]}`, "", "finish reason: length", 200},
	} {
		t.Run(tt.name, func(t *testing.T) {
			original := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = original })
			http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.String() != groqURL || r.Header.Get("Authorization") != "Bearer test-key" {
					t.Fatal("incorrect endpoint or authorization")
				}
				return &http.Response{StatusCode: tt.status, Status: fmt.Sprintf("%d %s", tt.status, http.StatusText(tt.status)), Body: io.NopCloser(strings.NewReader(tt.body))}, nil
			})
			got, err := convert(context.Background(), "test-key", "use Groq")
			if tt.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantError) {
					t.Fatalf("expected error containing %q, got %v", tt.wantError, err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}
