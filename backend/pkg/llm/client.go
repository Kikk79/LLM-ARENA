package llm

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"backend/pkg/security"
)

// Message represents a single chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Config holds the settings for an LLM provider
type Config struct {
	BaseURL string
	APIKey  string
	Model   string
}

// Client is the LLM API client
type Client struct {
	config Config
	http   *http.Client
}

// NewClient creates a new LLM client
func NewClient(cfg Config) *Client {
	return &Client{
		config: cfg,
		http:   &http.Client{},
	}
}

// ChatRequest represents the OpenAI API request payload
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

// StreamResponse represents a chunk from the SSE stream
type StreamResponse struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
}

// ChatStream sends a request and streams the response via a channel.
// It returns a channel that yields content chunks, and an error channel.
func (c *Client) ChatStream(messages []Message) (<-chan string, <-chan error) {
	out := make(chan string)
	errChan := make(chan error, 1)

	go func() {
		defer close(out)
		defer close(errChan)

		// Ensure BaseURL ends with /v1 or is the full path?
		// Convention: User provides base like "http://localhost:1234/v1"
		url := c.config.BaseURL
		if !strings.HasSuffix(url, "/chat/completions") {
			if strings.HasSuffix(url, "/") {
				url += "chat/completions"
			} else {
				url += "/chat/completions"
			}
		}

		if !security.IsSafeURL(url) {
			errChan <- fmt.Errorf("url is not allowed: %s", url)
			return
		}

		reqBody := ChatRequest{
			Model:    c.config.Model,
			Messages: messages,
			Stream:   true,
		}

		jsonBody, err := json.Marshal(reqBody)
		if err != nil {
			errChan <- fmt.Errorf("failed to marshal request: %v", err)
			return
		}

		req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
		if err != nil {
			errChan <- fmt.Errorf("failed to create request: %v", err)
			return
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
		// For OpenRouter specifically, they like Referer/Title headers, but optional.
		req.Header.Set("HTTP-Referer", "http://localhost:4200")
		req.Header.Set("X-Title", "LLM-Arena")

		resp, err := c.http.Do(req)
		if err != nil {
			errChan <- fmt.Errorf("http call failed: %v", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			errChan <- fmt.Errorf("api returned non-200 status: %d", resp.StatusCode)
			return
		}

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()

			// SSE lines start with "data: "
			if !strings.HasPrefix(line, "data: ") {
				continue
			}

			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				return
			}

			var chunk StreamResponse
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				// Just skip bad chunks
				continue
			}

			if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
				content := chunk.Choices[0].Delta.Content
				// Filter out common special tokens and prefixes
				content = strings.ReplaceAll(content, "<s>", "")
				content = strings.ReplaceAll(content, "</s>", "")
				content = strings.ReplaceAll(content, "<|endoftext|>", "")
				content = strings.ReplaceAll(content, "<|im_start|>", "")
				content = strings.ReplaceAll(content, "<|im_end|>", "")
				content = strings.ReplaceAll(content, "[BOT]", "")
				content = strings.ReplaceAll(content, "[INST]", "")
				content = strings.ReplaceAll(content, "[/INST]", "")

				if content != "" {
					out <- content
				}
			}
		}

		if err := scanner.Err(); err != nil {
			errChan <- fmt.Errorf("stream reading error: %v", err)
		}
	}()

	return out, errChan
}
