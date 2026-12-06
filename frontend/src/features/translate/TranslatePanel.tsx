import {useState, useCallback, useEffect, useRef} from "react";
import {AppService} from "../../lib/api-adapter";

interface Props {
  selectedCharacterId: number | null;
  quickPhrase?: string | null;
  onQuickPhraseConsumed?: () => void;
}

export default function TranslatePanel({
  selectedCharacterId,
  quickPhrase,
  onQuickPhraseConsumed,
}: Props) {
  const [input, setInput] = useState("");
  const [result, setResult] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const copyTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const isEmoteInput =
    input.startsWith("/em ") || input.startsWith("/e ") || input.startsWith("/me ");

  const canTranslate = selectedCharacterId !== null && input.trim().length > 0;

  const handleTranslate = useCallback(async () => {
    if (!canTranslate) return;
    setLoading(true);
    setError(null);
    setResult(null);
    try {
      const res = await AppService.Translate(selectedCharacterId!, input);
      setResult(res.translatedText);
    } catch {
      setError("Translation failed. Please try again.");
    } finally {
      setLoading(false);
    }
  }, [canTranslate, selectedCharacterId, input]);

  const handleCopy = useCallback(async () => {
    if (!result) return;
    await navigator.clipboard.writeText(result);
    setCopied(true);
    if (copyTimeoutRef.current) clearTimeout(copyTimeoutRef.current);
    copyTimeoutRef.current = setTimeout(() => setCopied(false), 1500);
  }, [result]);

  // Cleanup timeout on unmount
  useEffect(() => {
    return () => {
      if (copyTimeoutRef.current) clearTimeout(copyTimeoutRef.current);
    };
  }, []);

  // Auto-fill and translate when quickPhrase changes
  useEffect(() => {
    if (!quickPhrase || selectedCharacterId === null) return;
    // Strip the nonce prefix App.tsx prepends (e.g., "1::Hello" → "Hello")
    const cleanPhrase = quickPhrase.replace(/^\d+::/, "");
    setInput(cleanPhrase);
    setResult(null);
    setError(null);
    // Trigger translate after state is set
    const doTranslate = async () => {
      setLoading(true);
      try {
        const res = await AppService.Translate(selectedCharacterId, cleanPhrase);
        setResult(res.translatedText);
      } catch {
        setError("Translation failed. Please try again.");
      } finally {
        setLoading(false);
      }
    };
    doTranslate();
    onQuickPhraseConsumed?.();
  }, [quickPhrase, selectedCharacterId, onQuickPhraseConsumed]);

  // Ctrl+Enter shortcut
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.ctrlKey && e.key === "Enter") {
        // Only trigger if textarea is focused
        if (document.activeElement === textareaRef.current) {
          e.preventDefault();
          handleTranslate();
        }
      }
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [handleTranslate]);

  return (
    <div className="translate-panel">
      <div className="translate-input-area">
        <textarea
          ref={textareaRef}
          placeholder="Enter text to translate…"
          rows={3}
          value={input}
          onChange={(e) => setInput(e.target.value)}
          disabled={loading}
        />
        <div className="input-meta">
          {isEmoteInput && <span className="emote-badge">Emote</span>}
          <span className="char-count">{input.length}</span>
        </div>
        <button
          type="button"
          className="translate-btn"
          disabled={!canTranslate || loading}
          onClick={handleTranslate}
        >
          {loading ? "Translating…" : "Translate"}
        </button>
      </div>

      {loading && (
        <div role="status" className="loading-spinner">
          Translating…
        </div>
      )}

      {error && <div className="translate-error">{error}</div>}

      {result && !loading && (
        <div className="translate-result">
          <div className="result-text">{result}</div>
          <div className="result-actions">
            <button type="button" onClick={handleCopy}>
              Copy
            </button>
            {copied && <span className="copied-toast">Copied!</span>}
          </div>
        </div>
      )}
    </div>
  );
}
