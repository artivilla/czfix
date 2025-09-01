package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/net/http2"
)

/*
	czfix – rewrite free-form commit text to Conventional-Commit format

	Build:   go build -ldflags "-s -w" -o czfix
	Usage:   czfix <free-form sentence>
	Example: czfix "fixed bright blue cars"
	         # prints →  fix: bright blue cars
*/

const (
	openAIURL = "https://api.openai.com/v1/chat/completions"
	model     = "gpt-4o-mini"
	timeout   = 20 * time.Second
)

/* ---------- OpenAI payload structs ---------- */
type openAIRequest struct {
	Model       string                   `json:"model"`
	Temperature float64                  `json:"temperature"`
	Messages    []map[string]interface{} `json:"messages"`
}

type choice struct{ Message struct{ Content string } }
type openAIResponse struct{ Choices []choice }

/* ---------- Ask GPT-4o-mini and return the line ---------- */
func convert(ctx context.Context, token, sentence string) (string, error) {
	sys := `Return ONLY one Conventional-Commit subject line.
Allowed types: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert.`

	reqBody := openAIRequest{
		Model:       model,
		Temperature: 0,
		Messages: []map[string]interface{}{
			{"role": "system", "content": sys},
			{"role": "user", "content": fmt.Sprintf(`Convert to Conventional Commit: "%s"`, sentence)},
		},
	}
	j, _ := json.Marshal(reqBody)

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, openAIURL, strings.NewReader(string(j)))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	// ----- safe transport creation (avoids nil type-assert panic) -----
	tr := &http.Transport{}
	_ = http2.ConfigureTransport(tr) // enable HTTP/2 if available
	client := &http.Client{
		Timeout:   timeout,
		Transport: tr,
	}
	// ------------------------------------------------------------------

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var res openAIResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", err
	}
	if len(res.Choices) == 0 {
		return "", fmt.Errorf("empty response from model")
	}
	return strings.TrimSpace(res.Choices[0].Message.Content), nil
}

/* ---------- main ---------- */
func main() {
	if len(os.Args) < 2 {
		log.Fatalf("Usage: %s <free-form sentence>", os.Args[0])
	}

	sentence := strings.Join(os.Args[1:], " ")
	token := os.Getenv("OPENAI_API_KEY")
	if token == "" {
		log.Fatal("env OPENAI_API_KEY not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	out, err := convert(ctx, token, sentence)
	if err != nil {
		log.Fatalf("czfix error: %v", err)
	}

	fmt.Println(out)
}
