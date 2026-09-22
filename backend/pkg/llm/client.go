package llm

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Message represents a single chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Model represents a single model from the provider
type Model struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

// ModelsResponse represents the response from /v1/models endpoint
type ModelsResponse struct {
	Object string  `json:"object"`
	Data   []Model `json:"data"`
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
	Model     string    `json:"model"`
	Messages  []Message `json:"messages"`
	Stream    bool      `json:"stream"`
	MaxTokens int       `json:"max_tokens,omitempty"` // Optional: 0 = unlimited
}

// StreamResponse represents a chunk from the SSE stream
type StreamResponse struct {
	Choices []struct {
		Delta struct {
			Content   string `json:"content"`
			Reasoning string `json:"reasoning"` // For thinking models like Gemini 3 Pro
		} `json:"delta"`
	} `json:"choices"`
}

// ChatStream sends a request and streams the response via a channel.
// It returns a channel that yields content chunks, and an error channel.
// maxTokens: 0 = unlimited, >0 = limit response length
func (c *Client) ChatStream(messages []Message, maxTokens int) (<-chan string, <-chan error) {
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

		reqBody := ChatRequest{
			Model:     c.config.Model,
			Messages:  messages,
			Stream:    true,
			MaxTokens: maxTokens,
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
			fmt.Printf("[LLM] HTTP call failed for %s: %v\n", c.config.Model, err)
			errChan <- fmt.Errorf("http call failed: %v", err)
			return
		}
		defer resp.Body.Close()

		fmt.Printf("[LLM] Response status for %s: %d\n", c.config.Model, resp.StatusCode)
		if resp.StatusCode != 200 {
			fmt.Printf("[LLM] Non-200 status from %s: %d\n", c.config.Model, resp.StatusCode)
			errChan <- fmt.Errorf("api returned non-200 status: %d", resp.StatusCode)
			return
		}

		scanner := bufio.NewScanner(resp.Body)
		// Increase buffer size to handle long lines with citations/metadata
		buf := make([]byte, 0, 64*1024) // 64KB buffer
		scanner.Buffer(buf, 1024*1024)  // 1MB max line length
		lineCount := 0
		dataLineCount := 0
		for scanner.Scan() {
			line := scanner.Text()
			lineCount++

			// SSE lines start with "data: "
			if !strings.HasPrefix(line, "data: ") {
				continue
			}

			dataLineCount++
			data := strings.TrimPrefix(line, "data: ")

			// Debug: Log ALL data lines to see complete response structure
			preview := data
			if len(preview) > 400 {
				preview = preview[:400] + "..."
			}
			fmt.Printf("[LLM DEBUG] %s data[%d]: %s\n", c.config.Model, dataLineCount, preview)

			if data == "[DONE]" {
				fmt.Printf("[LLM DEBUG] %s received [DONE] after %d data lines\n", c.config.Model, dataLineCount)
				return
			}

			var chunk StreamResponse
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				// Log parse errors for debugging
				fmt.Printf("[LLM DEBUG] %s JSON parse error: %v, data: %s\n", c.config.Model, err, data[:min(len(data), 200)])
				continue
			}

			// Debug: Log chunk structure for first few
			if dataLineCount <= 3 && len(chunk.Choices) > 0 {
				fmt.Printf("[LLM DEBUG] %s parsed content: '%s'\n", c.config.Model, chunk.Choices[0].Delta.Content)
			}

			if len(chunk.Choices) > 0 {
				// Only use content field, ignore reasoning (thinking process)
				content := chunk.Choices[0].Delta.Content

				if content != "" {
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
		}

		if err := scanner.Err(); err != nil {
			errChan <- fmt.Errorf("stream reading error: %v", err)
		}
	}()

	return out, errChan
}

// GetModels fetches the list of available models from the provider
func (c *Client) GetModels() ([]Model, error) {
	// Build URL for models endpoint
	url := c.config.BaseURL
	if !strings.HasSuffix(url, "/models") {
		if strings.HasSuffix(url, "/") {
			url += "models"
		} else {
			url += "/models"
		}
	}

	// Create request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// Set headers
	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	req.Header.Set("Content-Type", "application/json")
	// OpenRouter specific headers
	req.Header.Set("HTTP-Referer", "http://localhost:4200")
	req.Header.Set("X-Title", "LLM-Arena")

	// Make request
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http call failed: %v", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("api returned status %d", resp.StatusCode)
	}

	// Parse response
	var modelsResp ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&modelsResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return modelsResp.Data, nil
}
