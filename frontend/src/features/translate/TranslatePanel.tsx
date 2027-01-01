import {useState, useCallback, useEffect, useRef} from "react";
import {AppService, onFocusInput} from "../../lib/api-adapter";
import {llmErrorMessage} from "../../lib/errors";

interface Props {
  selectedCharacterId: number | null;
  quickPhrase?: string | null;
  onQuickPhraseConsumed?: () => void;
  onTranslationComplete?: () => void;
}

export default function TranslatePanel({
  selectedCharacterId,
  quickPhrase,
  onQuickPhraseConsumed,
  onTranslationComplete,
}: Props) {
  const [input, setInput] = useState("");
  const [result, setResult] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const [isEmoteOutput, setIsEmoteOutput] = useState(false);
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const copyTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const isEmoteInput =
    input.startsWith("/em ") || input.startsWith("/e ") || input.startsWith("/me ");

  const canTranslate = selectedCharacterId !== null && input.trim().length > 0;

  // Copy text to clipboard — best-effort: never throws up into translate error state.
  const autoCopy = useCallback((text: string) => {
    navigator.clipboard.writeText(text).then(
      () => {
        setCopied(true);
        if (copyTimeoutRef.current) clearTimeout(copyTimeoutRef.current);
        copyTimeoutRef.current = setTimeout(() => setCopied(false), 1500);
      },
      () => {
        // Clipboard unavailable — translation already succeeded; silently ignore.
      },
    );
  }, []);

  const handleTranslate = useCallback(async () => {
    if (!canTranslate) return;
    setLoading(true);
    setError(null);
    setResult(null);
    setIsEmoteOutput(false);
    setCopied(false);
    try {
      const res = await AppService.Translate(selectedCharacterId!, input);
      setResult(res.translatedText);
      setIsEmoteOutput(res.isEmote);
      autoCopy(res.translatedText);
      onTranslationComplete?.();
    } catch (err) {
      setError(llmErrorMessage(err, "Translation failed. Please try again."));
    } finally {
      setLoading(false);
    }
  }, [canTranslate, selectedCharacterId, input, onTranslationComplete, autoCopy]);

  const handleCopy = useCallback(async () => {
    if (!result) return;
    autoCopy(result);
  }, [result, autoCopy]);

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
    setIsEmoteOutput(false);
    setCopied(false);
    // Trigger translate after state is set
    const doTranslate = async () => {
      setLoading(true);
      try {
        const res = await AppService.Translate(selectedCharacterId, cleanPhrase);
        setResult(res.translatedText);
        setIsEmoteOutput(res.isEmote);
        autoCopy(res.translatedText);
        onTranslationComplete?.();
      } catch (err) {
        setError(llmErrorMessage(err, "Translation failed. Please try again."));
      } finally {
        setLoading(false);
      }
    };
    doTranslate();
    onQuickPhraseConsumed?.();
  }, [quickPhrase, selectedCharacterId, onQuickPhraseConsumed, onTranslationComplete, autoCopy]);

  // Focus the input on first mount, and whenever the backend summons the window.
  // A disabled textarea (translation in progress) can't take focus, so the
  // request is remembered and honoured once loading ends.
  const pendingFocusRef = useRef(false);
  const focusAndSelect = useCallback(() => {
    const ta = textareaRef.current;
    if (!ta) return;
    if (ta.disabled) {
      pendingFocusRef.current = true;
      return;
    }
    pendingFocusRef.current = false;
    ta.focus();
    ta.select();
  }, []);

  useEffect(() => {
    focusAndSelect();
    return onFocusInput(focusAndSelect);
  }, [focusAndSelect]);

  useEffect(() => {
    if (!loading && pendingFocusRef.current) focusAndSelect();
  }, [loading, focusAndSelect]);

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

  // Insert chip text at cursor position
  const insertChip = useCallback(
    (text: string) => {
      const ta = textareaRef.current;
      if (!ta) return;
      const start = ta.selectionStart;
      const end = ta.selectionEnd;
      const newValue = input.slice(0, start) + text + input.slice(end);
      setInput(newValue);
      requestAnimationFrame(() => {
        ta.focus();
        ta.setSelectionRange(start + text.length, start + text.length);
      });
    },
    [input],
  );

  // Token hint: show placeholder or "Preserving %t %f %n" when tokens found
  const tokenHint = (() => {
    const hasTokens = /%[tfn]/.test(input);
    if (hasTokens) {
      const found: string[] = [];
      if (/%t/.test(input)) found.push("%t");
      if (/%f/.test(input)) found.push("%f");
      if (/%n/.test(input)) found.push("%n");
      return `Preserving ${found.join(" ")}`;
    }
    return "/em · %t %f %n";
  })();

  const outputCardClass = [
    "output-card",
    result && "has-result",
    isEmoteOutput && "is-emote",
    error && "is-error",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <div className="translate-panel">
      {/* Section label + emote pill badge */}
      <div
        style={{
          display: "flex",
          alignItems: "center",
          gap: "8px",
          marginBottom: "4px",
        }}
      >
        <span className="section-label">Chat Intent</span>
        {isEmoteInput && (
          <span
            style={{
              fontSize: "10px",
              fontWeight: 700,
              textTransform: "uppercase",
              color: "#ff8030",
              background: "rgba(255,128,48,0.15)",
              border: "1px solid rgba(255,128,48,0.35)",
              borderRadius: "999px",
              padding: "1px 8px",
              letterSpacing: "0.03em",
            }}
          >
            Emote
          </span>
        )}
      </div>

      {/* Token hint */}
      <div className="section-sub" style={{marginBottom: "6px"}}>
        {tokenHint}
      </div>

      {/* Input shell */}
      <div className={`input-shell${isEmoteInput ? " emote-active" : ""}`}>
        <textarea
          ref={textareaRef}
          placeholder="Enter text to translate…"
          rows={3}
          value={input}
          onChange={(e) => setInput(e.target.value)}
          disabled={loading}
          style={{
            display: "block",
            width: "100%",
            background: "transparent",
            border: "none",
            color: "inherit",
            resize: "none",
            padding: "10px 12px",
            fontFamily: "inherit",
            fontSize: "14px",
            lineHeight: "1.5",
            outline: "none",
            boxSizing: "border-box",
          }}
        />

        {/* Bottom bar inside input shell */}
        <div
          style={{
            display: "flex",
            alignItems: "center",
            gap: "8px",
            padding: "6px 12px",
            borderTop: "1px solid rgba(255,255,255,0.06)",
          }}
        >
          <button
            type="button"
            className="phrase-btn"
            onClick={() => insertChip("/em ")}
          >
            /em
          </button>
          <button
            type="button"
            className="phrase-btn"
            onClick={() => insertChip("%t")}
          >
            %t
          </button>
          <span
            className="section-sub"
            style={{marginLeft: "auto", marginRight: "8px"}}
          >
            Ctrl+Enter
          </span>
          <button
            type="button"
            className="btn-gold"
            disabled={!canTranslate || loading}
            onClick={handleTranslate}
          >
            {loading ? "Translating…" : "Translate"}
          </button>
        </div>
      </div>

      {/* Loading spinner */}
      {loading && (
        <div role="status" className="loading-spinner">
          Translating…
        </div>
      )}

      {/* Output card */}
      {!loading && (result || error) && (
        <div className={outputCardClass}>
          {/* Output card header */}
          <div
            style={{
              display: "flex",
              alignItems: "center",
              gap: "8px",
              padding: "8px 12px",
              borderBottom: "1px solid rgba(255,255,255,0.06)",
            }}
          >
            <span className="section-label">In-Character Output</span>
            {copied && (
              <span
                style={{
                  fontSize: "10px",
                  fontWeight: 600,
                  color: "#4caf50",
                  background: "rgba(76,175,80,0.12)",
                  border: "1px solid rgba(76,175,80,0.3)",
                  borderRadius: "999px",
                  padding: "1px 8px",
                }}
              >
                Copied!
              </span>
            )}
            <button
              type="button"
              style={{marginLeft: "auto"}}
              onClick={handleCopy}
            >
              Copy
            </button>
          </div>

          {/* Output text */}
          <div
            className="font-lore"
            style={{
              padding: "10px 12px",
              whiteSpace: "pre-wrap",
              wordBreak: "break-word",
              minHeight: "60px",
            }}
          >
            {result || error}
          </div>
        </div>
      )}
    </div>
  );
}
