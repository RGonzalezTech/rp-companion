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
  return text.slice(0, max - 1) + "…";
}

export default function HistoryList() {
  const [expanded, setExpanded] = useState(false);
  const [entries, setEntries] = useState<TranslationDTO[]>([]);

  const load = useCallback(async () => {
    const result = await AppService.GetHistory();
    setEntries((result ?? []).slice(0, 50));
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const handleClear = useCallback(async () => {
    if (!window.confirm("Clear all translation history?")) return;
    await AppService.ClearHistory();
    setEntries([]);
  }, []);

  return (
    <div className="history-list">
      <button
        type="button"
        className="history-toggle"
        onClick={() => setExpanded((prev) => !prev)}
      >
        {expanded ? "▼" : "▶"} History ({entries.length})
      </button>

      {expanded && (
        <div className="history-content">
          {entries.length === 0 ? (
            <div className="empty-state">No history yet</div>
          ) : (
            <>
              <div className="history-entries">
                {entries.map((entry) => (
                  <div
                    key={entry.id}
                    className="history-entry"
                    onDoubleClick={() => {
                      navigator.clipboard.writeText(entry.translatedText);
                    }}
                    title="Double-click to copy translated text"
                  >
                    <span className="history-time">
                      [{formatTime(entry.createdAt)}]
                    </span>{" "}
                    <span className="history-name">
                      {entry.characterName}:
                    </span>{" "}
                    <span className="history-original">
                      {truncate(entry.originalText)}
                    </span>{" "}
                    <span className="history-arrow">→</span>{" "}
                    <span className="history-translated">
                      {truncate(entry.translatedText)}
                    </span>
                  </div>
                ))}
              </div>
              <button
                type="button"
                className="clear-history-btn"
                onClick={handleClear}
              >
                Clear History
              </button>
            </>
          )}
        </div>
      )}
    </div>
  );
}
