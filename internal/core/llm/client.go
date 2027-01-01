// Package llm provides an OpenAI-compatible LLM client for text
// translation. It wraps github.com/sashabaranov/go-openai with a
// 30s HTTP timeout, configurable base URL (for local or third-party
// providers), and input sanitization (API key trimming).
package llm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/sashabaranov/go-openai"
)

// ErrAPIKeyRequired is returned by Translate when a hosted provider is
// configured without an API key. The frontend matches on its text.
var ErrAPIKeyRequired = errors.New("API key required")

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

// requiresAPIKey reports whether baseURL points at a hosted provider that
// rejects keyless requests. Local and custom endpoints may not need a key.
func requiresAPIKey(baseURL string) bool {
	u, err := url.Parse(baseURL)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "openrouter.ai", "api.openai.com":
		return true
	}
	return false
}

// Translate sends a chat completion request with the given system
// prompt and user message, then returns the assistant's response
// content with whitespace trimmed. It returns ErrAPIKeyRequired without
// sending anything when a hosted provider has no API key.
func (c *Client) Translate(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	if c.cfg.APIKey == "" && requiresAPIKey(c.cfg.BaseURL) {
		return "", ErrAPIKeyRequired
	}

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
