// Package llm provides an OpenAI-compatible LLM client for text
// translation. It wraps github.com/sashabaranov/go-openai with a
// 30s HTTP timeout, configurable base URL (for local or third-party
// providers), and input sanitization (API key trimming).
package llm

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/sashabaranov/go-openai"
)

// ClientConfig holds the parameters needed to construct an LLM client.
type ClientConfig struct {
	BaseURL     string
	APIKey      string
	Model       string
	Temperature float64
	MaxTokens   int
}

// Client wraps an OpenAI-compatible chat completion client.
type Client struct {
	inner *openai.Client
	cfg   ClientConfig
}

// NewClient creates a Client configured for the given provider.
// The API key is trimmed of surrounding whitespace before use.
// The underlying HTTP client has a 30-second timeout.
func NewClient(cfg ClientConfig) *Client {
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)

	ocfg := openai.DefaultConfig(cfg.APIKey)
	ocfg.BaseURL = cfg.BaseURL
	ocfg.HTTPClient = &http.Client{Timeout: 30 * time.Second}

	return &Client{
		inner: openai.NewClientWithConfig(ocfg),
		cfg:   cfg,
	}
}

// Translate sends a chat completion request with the given system
// prompt and user message, then returns the assistant's response
// content with whitespace trimmed.
func (c *Client) Translate(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	resp, err := c.inner.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: c.cfg.Model,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
			{Role: openai.ChatMessageRoleUser, Content: userMessage},
		},
		Temperature: float32(c.cfg.Temperature),
		MaxTokens:   c.cfg.MaxTokens,
	})
	if err != nil {
		return "", fmt.Errorf("chat completion: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", nil
	}

	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}
