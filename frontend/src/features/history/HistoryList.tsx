import {useState, useEffect, useCallback} from "react";
import {AppService, type TranslationDTO} from "../../lib/api-adapter";

function formatTime(iso: string): string {
  const d = new Date(iso);
  const hh = String(d.getHours()).padStart(2, "0");
  const mm = String(d.getMinutes()).padStart(2, "0");
  return `${hh}:${mm}`;
}

function truncate(text: string, max = 80): string {
  if (text.length <= max) return text;
  return text.slice(0, max - 1) + "\u2026";
}

interface Props {
  refreshKey?: number;
}

export default function HistoryList({refreshKey}: Props = {}) {
  const [entries, setEntries] = useState<TranslationDTO[]>([]);

  const load = useCallback(async () => {
    const result = await AppService.GetHistory();
    setEntries((result ?? []).slice(0, 50));
  }, []);

  useEffect(() => {
    load();
  }, [load, refreshKey]);

  const handleClear = useCallback(async () => {
    if (!window.confirm("Clear all translation history?")) return;
    await AppService.ClearHistory();
    setEntries([]);
  }, []);

  return (
    <div className="history-list">
      <div
        style={{
          display: "flex",
          alignItems: "center",
          gap: "8px",
          marginBottom: "8px",
        }}
      >
        <span className="section-label">
          Chat Log History ({entries.length})
        </span>
        <span className="section-sub">Double-click to copy</span>
        <div style={{flex: 1}} />
        <button
          type="button"
          className="clear-history-btn"
          onClick={handleClear}
          disabled={entries.length === 0}
        >
          Clear
        </button>
      </div>

      {entries.length === 0 ? (
        <div className="empty-state">No history yet</div>
      ) : (
        <div style={{maxHeight: "300px", overflowY: "auto"}}>
          {entries.map((entry) => {
            const isEmote = entry.originalText.startsWith("/em ") || entry.originalText.startsWith("/e ") || entry.originalText.startsWith("/me ");
            const tooltip = `${entry.originalText} \u2192 ${entry.translatedText}`;

            return (
              <div
                key={entry.id}
                className="history-row"
                onDoubleClick={() => {
                  navigator.clipboard.writeText(entry.translatedText);
                }}
                title={tooltip}
                style={{marginBottom: "4px"}}
              >
                {isEmote ? (
                  <span style={{color: "#FF8040", fontStyle: "italic"}}>
                    [{formatTime(entry.createdAt)}] {entry.characterName}:{" "}
                    {truncate(entry.originalText)} {"\u2192"}{" "}
                    {truncate(entry.translatedText)}
                  </span>
                ) : (
                  <>
                    <span>[{formatTime(entry.createdAt)}]</span>{" "}
                    <span className="history-char">
                      {entry.characterName}:
                    </span>{" "}
                    <span className="history-orig">
                      {truncate(entry.originalText)}
                    </span>{" "}
                    <span>{"\u2192"}</span>{" "}
                    <span className="history-trans">
                      {truncate(entry.translatedText)}
                    </span>
                  </>
                )}
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
