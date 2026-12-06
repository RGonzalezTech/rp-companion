# ADR-002: LLM Client Library — go-openai

**Date:** 2025-12-05
**Status:** Accepted

## Context

RP Companion translates user messages through an LLM. The app must support multiple providers (OpenRouter, OpenAI, Ollama, custom endpoints) without provider-specific code paths. We needed a Go client library that handles streaming, error handling, and the OpenAI Chat Completions wire format.

Alternatives considered: multi-library abstraction (langchaingo, go-llm), raw HTTP with `net/http`.

## Decision

**Use `github.com/sashabaranov/go-openai` as the single LLM client library.**

The OpenAI Chat Completions format has become the de facto standard for LLM APIs. Every provider we need supports it:

- OpenRouter (translates to any model, including Anthropic Claude)
- OpenAI natively
- Ollama with its `/v1` compatibility endpoint
- Custom endpoints (vLLM, LocalAI, Groq, DeepSeek, together.ai, etc.)

### Why not a multi-library abstraction?
Libraries like `langchaingo` or `go-llm` wrap multiple provider SDKs behind a common interface. They add dependencies, increase surface area for breakage, and provide no benefit when every target provider already speaks OpenAI-compatible. The only major provider that doesn't is native Anthropic — but Anthropic is available through OpenRouter, so we don't need a separate Anthropic SDK.

### Why not raw HTTP?
Raw `net/http` would require reimplementing streaming SSE parsing, chat completion response deserialization, error mapping, and token counting — all of which `go-openai` provides out of the box. The library has 3,500+ GitHub stars and is actively maintained.

## Consequences

- **Positive:** Single dependency — clean `go.mod`, no transitive sprawl
- **Positive:** Custom base URL support (`WithBaseURL()`) makes it provider-agnostic
- **Positive:** Built-in streaming, error types, and request/response structs
- **Positive:** Well-tested — used by many Go LLM projects
- **Negative:** Tied to OpenAI's API evolution. If OpenAI makes breaking changes, we must update the library
- **Negative:** No built-in Anthropic-native support, but OpenRouter bridges this gap
