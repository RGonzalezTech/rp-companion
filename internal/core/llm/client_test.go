package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sashabaranov/go-openai"
)

func TestTranslate_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(openai.ChatCompletionResponse{
			Choices: []openai.ChatCompletionChoice{{
				Message: openai.ChatCompletionMessage{
					Content: "The Light protects us!",
				},
			}},
		})
	}))
	defer srv.Close()

	client := NewClient(ClientConfig{
		BaseURL:     srv.URL,
		APIKey:      "test-key",
		Model:       "test-model",
		Temperature: 0.7,
		MaxTokens:   256,
	})
	result, err := client.Translate(context.Background(), "You are a paladin.", "gj team")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if result != "The Light protects us!" {
		t.Errorf("got %q, want %q", result, "The Light protects us!")
	}
}

func TestTranslate_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := NewClient(ClientConfig{
		BaseURL:     srv.URL,
		APIKey:      "test-key",
		Model:       "test-model",
		Temperature: 0.7,
		MaxTokens:   256,
	})
	_, err := client.Translate(context.Background(), "system", "user")
	if err == nil {
		t.Fatal("expected error for 500 response, got nil")
	}
}

func TestTranslate_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
	}))
	defer srv.Close()

	client := NewClient(ClientConfig{
		BaseURL:     srv.URL,
		APIKey:      "test-key",
		Model:       "test-model",
		Temperature: 0.7,
		MaxTokens:   256,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := client.Translate(ctx, "system", "user")
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

func TestTranslate_TrimsKey(t *testing.T) {
	var receivedKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedKey = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(openai.ChatCompletionResponse{
			Choices: []openai.ChatCompletionChoice{{
				Message: openai.ChatCompletionMessage{
					Content: "ok",
				},
			}},
		})
	}))
	defer srv.Close()

	client := NewClient(ClientConfig{
		BaseURL:     srv.URL,
		APIKey:      "  padded-key  ",
		Model:       "test-model",
		Temperature: 0.7,
		MaxTokens:   256,
	})
	_, err := client.Translate(context.Background(), "system", "user")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	expected := "Bearer padded-key"
	if receivedKey != expected {
		t.Errorf("got auth header %q, want %q", receivedKey, expected)
	}
}

func TestTranslate_EmptyResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(openai.ChatCompletionResponse{
			Choices: []openai.ChatCompletionChoice{{
				Message: openai.ChatCompletionMessage{
					Content: "",
				},
			}},
		})
	}))
	defer srv.Close()

	client := NewClient(ClientConfig{
		BaseURL:     srv.URL,
		APIKey:      "test-key",
		Model:       "test-model",
		Temperature: 0.7,
		MaxTokens:   256,
	})
	result, err := client.Translate(context.Background(), "system", "user")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if result != "" {
		t.Errorf("got %q, want empty string", result)
	}
}

// roundTripFunc adapts a function to http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTranslate_HostedProviderWithoutKey_FailsWithoutRequest(t *testing.T) {
	requests := 0
	orig := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		requests++
		return nil, errors.New("unexpected request")
	})
	defer func() { http.DefaultTransport = orig }()

	for _, baseURL := range []string{
		"https://openrouter.ai/api/v1",
		"https://api.openai.com/v1",
		"https://OpenRouter.ai:443/api/v1",
	} {
		client := NewClient(ClientConfig{BaseURL: baseURL, APIKey: "  ", Model: "test-model"})
		if _, err := client.Translate(context.Background(), "system", "user"); !errors.Is(err, ErrAPIKeyRequired) {
			t.Errorf("%s: got %v, want ErrAPIKeyRequired", baseURL, err)
		}
	}
	if requests != 0 {
		t.Errorf("sent %d requests, want 0", requests)
	}
}

// The frontend recognizes the error by this text (frontend/src/lib/errors.ts).
func TestErrAPIKeyRequired_Text(t *testing.T) {
	if got := ErrAPIKeyRequired.Error(); got != "API key required" {
		t.Errorf("got %q; update frontend/src/lib/errors.ts too", got)
	}
}

func TestTranslate_LocalEndpointWithoutKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth, ok := r.Header["Authorization"]; ok {
			t.Errorf("unexpected Authorization header %q", auth)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(openai.ChatCompletionResponse{
			Choices: []openai.ChatCompletionChoice{{
				Message: openai.ChatCompletionMessage{Content: "ok"},
			}},
		})
	}))
	defer srv.Close()

	client := NewClient(ClientConfig{BaseURL: srv.URL, Model: "test-model"})
	result, err := client.Translate(context.Background(), "system", "user")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if result != "ok" {
		t.Errorf("got %q, want %q", result, "ok")
	}
}
