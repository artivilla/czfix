package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

/*
	czfix – convert free-form text and create a Conventional-Commit git commit

	Build:   go build -ldflags "-s -w" -o czfix
	Usage:   czfix <free-form sentence>
	Example: czfix "fixed bright blue cars"
	         # runs git commit -m "fix: bright blue cars"
*/

const (
	groqURL = "https://api.groq.com/openai/v1/chat/completions"
	model   = "openai/gpt-oss-120b"
	timeout = 20 * time.Second
)

/* ---------- Chat completion payload structs ---------- */
type chatRequest struct {
	Model       string                   `json:"model"`
	Temperature float64                  `json:"temperature"`
	Messages    []map[string]interface{} `json:"messages"`
}

type choice struct {
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
	FinishReason string `json:"finish_reason"`
}
type chatResponse struct{ Choices []choice }

/* ---------- Ask Groq and return the line ---------- */
func convert(ctx context.Context, token, sentence string) (string, error) {
	sys := `Return ONLY one Conventional-Commit subject line.
Allowed types: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert.`

	reqBody := chatRequest{
		Model:       model,
		Temperature: 0,
		Messages: []map[string]interface{}{
			{"role": "system", "content": sys},
			{"role": "user", "content": fmt.Sprintf(`Convert to Conventional Commit: "%s"`, sentence)},
		},
	}
	j, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("encode Groq request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, groqURL, strings.NewReader(string(j)))
	if err != nil {
		return "", fmt.Errorf("create Groq request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	// Use the default transport so system proxy and TLS settings are respected.
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("read Groq response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("Groq API returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}

	var res chatResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return "", fmt.Errorf("decode Groq response: %w", err)
	}
	if len(res.Choices) == 0 {
		return "", fmt.Errorf("Groq response contained no choices: %s", strings.TrimSpace(string(body)))
	}
	content := strings.TrimSpace(res.Choices[0].Message.Content)
	if content == "" {
		return "", fmt.Errorf("model returned an empty message (finish reason: %s)", res.Choices[0].FinishReason)
	}
	return content, nil
}

/* ---------- main ---------- */
func main() {
	if len(os.Args) < 2 {
		log.Fatalf("Usage: %s <free-form sentence>", os.Args[0])
	}

	sentence := strings.Join(os.Args[1:], " ")
	token := os.Getenv("GROQ_API_KEY")
	if token == "" {
		log.Fatal("env GROQ_API_KEY not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	out, err := convert(ctx, token, sentence)
	if err != nil {
		log.Fatalf("czfix error: %v", err)
	}

	cmd := exec.Command("git", "commit", "-m", out)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.ExitCode())
		}
		log.Fatalf("czfix error: run git commit: %v", err)
	}
}
