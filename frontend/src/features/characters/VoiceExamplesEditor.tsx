import {useRef, useState} from "react";
import type {VoiceExampleDTO} from "../../lib/api-adapter";
import {llmErrorMessage} from "../../lib/errors";

interface Props {
  examples: VoiceExampleDTO[];
  characterId: number | null;
  characterName: string;       // for the "save first" tooltip on unsaved chars
  onAdd: (before: string, after: string) => Promise<VoiceExampleDTO>;
  onRemove: (id: number) => Promise<void>;
  onUpdate: (id: number, before: string, after: string) => Promise<void>;
  onGenerate: () => Promise<VoiceExampleDTO[]>;
  onSuggestAfter: (before: string) => Promise<string>;
}

export default function VoiceExamplesEditor({
  examples,
  characterId,
  characterName,
  onAdd,
  onRemove,
  onUpdate,
  onGenerate,
  onSuggestAfter,
}: Props) {
  const [newBefore, setNewBefore] = useState("");
  const [newAfter, setNewAfter] = useState("");
  const [generating, setGenerating] = useState(false);
  const [adding, setAdding] = useState(false);
  const [suggesting, setSuggesting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [editBefore, setEditBefore] = useState("");
  const [editAfter, setEditAfter] = useState("");
  const [saving, setSaving] = useState(false);
  // Bumped on every Suggest click and on any user change to the add row, so a
  // late suggestion that no longer matches what the user sees is discarded.
  const suggestTokenRef = useRef(0);
  const afterInputRef = useRef<HTMLInputElement>(null);

  const handleAdd = async () => {
    if (!newBefore.trim() || !newAfter.trim()) return;
    setAdding(true);
    setError(null);
    try {
      await onAdd(newBefore.trim(), newAfter.trim());
      suggestTokenRef.current++;
      setNewBefore("");
      setNewAfter("");
    } catch (e) {
      setError(`Failed to add: ${e}`);
    } finally {
      setAdding(false);
    }
  };

  const handleSuggest = async () => {
    if (!newBefore.trim()) return;
    const token = ++suggestTokenRef.current;
    setSuggesting(true);
    setError(null);
    try {
      const result = await onSuggestAfter(newBefore.trim());
      if (token === suggestTokenRef.current) {
        setNewAfter(result);
        afterInputRef.current?.focus();
      }
    } catch (e) {
      if (token === suggestTokenRef.current) {
        setError(llmErrorMessage(e, `Failed to suggest: ${e}`));
      }
    } finally {
      setSuggesting(false);
    }
  };

  const handleGenerate = async () => {
    // Close any open edit before generating to prevent stale edit state
    // pointing to examples that will be replaced.
    setEditingId(null);
    setEditBefore("");
    setEditAfter("");
    setGenerating(true);
    setError(null);
    try {
      await onGenerate();
    } catch (e) {
      setError(llmErrorMessage(e, `Generation failed: ${e}`));
    } finally {
      setGenerating(false);
    }
  };

  const startEdit = (ex: VoiceExampleDTO) => {
    setEditingId(ex.id);
    setEditBefore(ex.beforeText);
    setEditAfter(ex.afterText);
    setError(null);
  };

  const cancelEdit = () => {
    setEditingId(null);
    setEditBefore("");
    setEditAfter("");
  };

  const saveEdit = async () => {
    if (editingId == null) return;
    if (!editBefore.trim() || !editAfter.trim()) return;
    setSaving(true);
    setError(null);
    try {
      await onUpdate(editingId, editBefore.trim(), editAfter.trim());
      setEditingId(null);
    } catch (e) {
      setError(`Failed to save: ${e}`);
    } finally {
      setSaving(false);
    }
  };

  // Disable Generate when character is unsaved AND no name is filled in,
  // since the LLM needs profile data to produce meaningful examples.
  const genDisabled = generating || (!characterId && !characterName);
  const genTooltip = generating
    ? "Generating…"
    : !characterId && !characterName
      ? "Fill in name, race, and class first"
      : `Generate examples for ${characterName || "this character"}`;

  return (
    <div className="voice-examples-editor">
      <div className="voice-examples-toolbar">
        <button
          type="button"
          className="btn-gold btn-sm"
          onClick={handleGenerate}
          disabled={genDisabled}
        >
          <span className="ve-wand-icon" aria-hidden="true">✦</span>
          {generating ? "Generating…" : "Generate Examples"}
        </button>
        <span className="section-sub">{genTooltip}</span>
      </div>

      {error && <div className="feedback-error" role="alert">{error}</div>}

      {examples.length === 0 && (
        <p className="empty-hint">No voice examples yet. Add some or generate.</p>
      )}

      <ul className="voice-examples-list">
        {examples.map((ex) =>
          editingId === ex.id ? (
            <li key={ex.id} className="voice-example-row voice-example-edit-row">
              <input
                type="text"
                className="input-shell ve-edit-input"
                value={editBefore}
                onChange={(e) => setEditBefore(e.target.value)}
                aria-label="Edit before text"
              />
              <span className="ve-arrow">→</span>
              <input
                type="text"
                className="input-shell ve-edit-input"
                value={editAfter}
                onChange={(e) => setEditAfter(e.target.value)}
                aria-label="Edit after text"
              />
              <button
                type="button"
                className="btn-gold btn-sm"
                onClick={saveEdit}
                disabled={saving || !editBefore.trim() || !editAfter.trim()}
              >
                {saving ? "Saving…" : "Save"}
              </button>
              <button
                type="button"
                className="btn-icon"
                aria-label="Cancel edit"
                onClick={cancelEdit}
              >
                ✕
              </button>
            </li>
          ) : (
            <li key={ex.id} className="voice-example-row">
              <span
                className="ve-before ve-editable"
                role="button"
                tabIndex={0}
                aria-label={`Edit example: ${ex.beforeText} → ${ex.afterText}`}
                onClick={() => startEdit(ex)}
                onKeyDown={(e) => {
                  if (e.key === "Enter" || e.key === " ") startEdit(ex);
                }}
              >
                <span className="ve-before-text">{ex.beforeText}</span>
                <span className="ve-arrow">→</span>
                <span className="ve-after-text">{ex.afterText}</span>
              </span>
              <button
                type="button"
                className="btn-icon ve-remove-btn"
                aria-label="Remove example"
                onClick={() => onRemove(ex.id)}
              >
                ✕
              </button>
            </li>
          ),
        )}
      </ul>

      <div className="voice-example-add">
        <div className="ve-input-row">
          <input
            type="text"
            placeholder="Before (original text)"
            value={newBefore}
            onChange={(e) => {
              suggestTokenRef.current++;
              setNewBefore(e.target.value);
            }}
            aria-label="Before text"
            className="input-shell"
          />
          <span className="ve-arrow">→</span>
          <input
            type="text"
            placeholder="After (translated text)"
            value={newAfter}
            ref={afterInputRef}
            onChange={(e) => {
              suggestTokenRef.current++;
              setNewAfter(e.target.value);
            }}
            aria-label="After text"
            className="input-shell"
          />
          <button
            type="button"
            className="btn-secondary btn-sm"
            onClick={handleSuggest}
            disabled={suggesting || !newBefore.trim()}
            aria-label="Suggest after text"
            title={
              newBefore.trim()
                ? "Draft the After in this character's voice"
                : "Type a Before first"
            }
          >
            {suggesting ? "Suggesting…" : "Suggest"}
          </button>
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
