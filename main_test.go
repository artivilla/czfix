package main

import (
	"context"
	"encoding/json"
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
			got, err := convert(context.Background(), apiConfig{groqURL, model, "test-key"}, "use Groq")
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

func TestProviderRequests(t *testing.T) {
	for _, tt := range []struct {
		name, groqKey, openaiKey string
		want                     apiConfig
	}{
		{"Groq", "gsk-test", "", apiConfig{groqURL, model, "gsk-test"}},
		{"legacy OpenAI", "", "sk-test", apiConfig{openaiURL, "gpt-4.1-mini", "sk-test"}},
		{"project OpenAI", "", "sk-proj-test", apiConfig{openaiURL, "gpt-4.1-mini", "sk-proj-test"}},
		{"service account OpenAI", "", "sk-svcacct-test", apiConfig{openaiURL, "gpt-4.1-mini", "sk-svcacct-test"}},
		{"opaque OpenAI", "", "future-key-format", apiConfig{openaiURL, "gpt-4.1-mini", "future-key-format"}},
		{"Groq precedence", "gsk-test", "sk-proj-test", apiConfig{groqURL, model, "gsk-test"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GROQ_API_KEY", tt.groqKey)
			t.Setenv("OPENAI_API_KEY", tt.openaiKey)
			config, err := loadConfig()
			if err != nil || config != tt.want {
				t.Fatalf("got %+v, %v; want %+v", config, err, tt.want)
			}
			original := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = original })
			http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				var body chatRequest
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if r.URL.String() != tt.want.url || r.Header.Get("Authorization") != "Bearer "+tt.want.token || body.Model != tt.want.model {
					t.Fatal("incorrect provider endpoint, key or model")
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"fix: example"}}]}`))}, nil
			})
			if _, err := convert(context.Background(), config, "example"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestMissingKeys(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")
	if _, err := loadConfig(); err == nil {
		t.Fatal("expected an error when neither provider has a key")
	}
}
