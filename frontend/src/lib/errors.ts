/** Text of llm.ErrAPIKeyRequired (internal/core/llm/client.go). */
const API_KEY_REQUIRED = "API key required";

/**
 * Message for a failed LLM call: tells the user to add a key when that is the
 * cause, otherwise returns fallback.
 */
export function llmErrorMessage(err: unknown, fallback: string): string {
  return String(err).includes(API_KEY_REQUIRED)
    ? "Add your API key in Settings (the gear icon) first."
    : fallback;
}
