import {useState} from "react";
import type {VoiceExampleDTO} from "../../lib/api-adapter";

interface Props {
  examples: VoiceExampleDTO[];
  characterId: number | null;
  onAdd: (before: string, after: string) => Promise<VoiceExampleDTO>;
  onRemove: (id: number) => Promise<void>;
  onGenerate: () => Promise<VoiceExampleDTO[]>;
}

export default function VoiceExamplesEditor({
  examples,
  characterId,
  onAdd,
  onRemove,
  onGenerate,
}: Props) {
  const [newBefore, setNewBefore] = useState("");
  const [newAfter, setNewAfter] = useState("");
  const [generating, setGenerating] = useState(false);
  const [adding, setAdding] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleAdd = async () => {
    if (!newBefore.trim() || !newAfter.trim()) return;
    setAdding(true);
    setError(null);
    try {
      await onAdd(newBefore.trim(), newAfter.trim());
      setNewBefore("");
      setNewAfter("");
    } catch (e) {
      setError(`Failed to add: ${e}`);
    } finally {
      setAdding(false);
    }
  };

  const handleGenerate = async () => {
    setGenerating(true);
    setError(null);
    try {
      await onGenerate();
    } catch (e) {
      setError(`Generation failed: ${e}`);
    } finally {
      setGenerating(false);
    }
  };

  return (
    <div className="voice-examples-editor">
      <div className="voice-examples-toolbar">
        <button
          type="button"
          className="btn-gold btn-sm"
          onClick={handleGenerate}
          disabled={generating || !characterId}
        >
          <span className="ve-wand-icon" aria-hidden="true">✦</span>
          {generating ? "Generating…" : "Generate Examples"}
        </button>
        <span className="section-sub">
          {!characterId ? "Save character first to generate" : "AI-generated voice samples"}
        </span>
      </div>

      {error && <div className="feedback-error">{error}</div>}

      {examples.length === 0 && (
        <p className="empty-hint">No voice examples yet. Add some or generate.</p>
      )}

      <ul className="voice-examples-list">
        {examples.map((ex) => (
          <li key={ex.id} className="voice-example-row">
            <span className="ve-before">{ex.beforeText}</span>
            <span className="ve-arrow">→</span>
            <span className="ve-after">{ex.afterText}</span>
            <button
              type="button"
              className="btn-icon ve-remove-btn"
              aria-label="Remove example"
              onClick={() => onRemove(ex.id)}
            >
              ✕
            </button>
          </li>
        ))}
      </ul>

      <div className="voice-example-add">
        <div className="ve-input-row">
          <input
            type="text"
            placeholder="Before (original text)"
            value={newBefore}
            onChange={(e) => setNewBefore(e.target.value)}
            aria-label="Before text"
            className="input-shell"
          />
          <span className="ve-arrow">→</span>
          <input
            type="text"
            placeholder="After (translated text)"
            value={newAfter}
            onChange={(e) => setNewAfter(e.target.value)}
            aria-label="After text"
            className="input-shell"
          />
          <button
            type="button"
            className="btn-gold btn-sm"
            onClick={handleAdd}
            disabled={adding || !newBefore.trim() || !newAfter.trim()}
          >
            {adding ? "Adding…" : "Add"}
          </button>
        </div>
      </div>
    </div>
  );
}
