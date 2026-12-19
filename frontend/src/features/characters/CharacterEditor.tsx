import {useState, useEffect, useCallback, useRef} from "react";
import {AppService, type CharacterDTO, type VoiceExampleDTO} from "../../lib/api-adapter";
import VoiceExamplesEditor from "./VoiceExamplesEditor";

interface Props {
  character?: CharacterDTO | null; // null = create new
  characterId?: number;            // ID to fetch (used in window mode instead of character prop)
  onClose: () => void;
  onSaved: () => void;
  windowMode?: boolean;            // when true, render without modal-overlay
}

const WOW_CLASSES = [
  "Warrior",
  "Paladin",
  "Hunter",
  "Rogue",
  "Priest",
  "Death Knight",
  "Shaman",
  "Mage",
  "Warlock",
  "Monk",
  "Druid",
  "Demon Hunter",
  "Evoker",
];

const emptyChar = (): CharacterDTO => ({
  id: 0,
  name: "",
  race: "",
  class: "",
  backstory: "",
  notes: "",
  voiceExamples: [],
});

export default function CharacterEditor({
  character,
  characterId,
  onClose,
  onSaved,
  windowMode = false,
}: Props) {
  const [form, setForm] = useState<CharacterDTO>(character ?? emptyChar());
  const [voiceExamples, setVoiceExamples] = useState<VoiceExampleDTO[]>(
    character?.voiceExamples ?? [],
  );
  const [saving, setSaving] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [fetchingId, setFetchingId] = useState(false);
  const tempIdCounter = useRef(-1);

  // Fetch character by ID when character is not provided but characterId is
  useEffect(() => {
    if (character || !characterId || characterId === 0) return;
    let cancelled = false;
    setFetchingId(true);
    AppService.GetCharacters()
      .then((chars) => {
        if (cancelled) return;
        const found = (chars ?? []).find((c) => c.id === characterId);
        if (found) {
          setForm(found);
          setVoiceExamples(found.voiceExamples ?? []);
        } else {
          setError(`Character with ID ${characterId} not found.`);
        }
      })
      .catch((e: unknown) => {
        if (cancelled) return;
        setError(e instanceof Error ? e.message : "Failed to load character");
      })
      .finally(() => {
        if (!cancelled) setFetchingId(false);
      });
    return () => {
      cancelled = true;
    };
  }, [character, characterId]);

  useEffect(() => {
    if (character) {
      setForm(character);
      setVoiceExamples(character.voiceExamples ?? []);
    } else if (!characterId) {
      setForm(emptyChar());
      setVoiceExamples([]);
    }
  }, [character, characterId]);

  const update = useCallback(
    <K extends keyof CharacterDTO>(key: K, value: CharacterDTO[K]) => {
      setForm((prev) => ({...prev, [key]: value}));
    },
    [],
  );

  const handleSave = async () => {
    if (!form.name.trim() || !form.race.trim() || !form.class) {
      setError("Name, Race, and Class are required.");
      return;
    }
    setSaving(true);
    setError(null);
    try {
      const dto = {...form, voiceExamples};
      if (dto.id === 0) {
        await AppService.CreateCharacter(dto);
      } else {
        await AppService.UpdateCharacter(dto);
      }
      onSaved();
    } catch (e) {
      setError(`Save failed: ${e}`);
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async () => {
    if (form.id === 0) return;
    setDeleting(true);
    setError(null);
    try {
      await AppService.DeleteCharacter(form.id);
      onSaved();
    } catch (e) {
      setError(`Delete failed: ${e}`);
    } finally {
      setDeleting(false);
    }
  };

  const handleAddVoiceExample = async (
    before: string,
    after: string,
  ): Promise<VoiceExampleDTO> => {
    if (form.id === 0) {
      // Unsaved character: add locally with monotonically decreasing temp ID.
      const tempId = tempIdCounter.current;
      tempIdCounter.current--;
      const newEx: VoiceExampleDTO = {
        id: tempId,
        beforeText: before,
        afterText: after,
      };
      setVoiceExamples((prev) => [...prev, newEx]);
      return newEx;
    }
    const result = await AppService.AddVoiceExample(form.id, before, after);
    setVoiceExamples((prev) => [...prev, result]);
    return result;
  };

  const handleRemoveVoiceExample = async (id: number) => {
    if (id < 0) {
      setVoiceExamples((prev) => prev.filter((e) => e.id !== id));
      return;
    }
    await AppService.RemoveVoiceExample(id);
    setVoiceExamples((prev) => prev.filter((e) => e.id !== id));
  };

  const handleUpdateVoiceExample = async (
    id: number,
    before: string,
    after: string,
  ) => {
    // Unsaved character: purely local update, nothing to persist.
    if (form.id === 0) {
      setVoiceExamples((prev) =>
        prev.map((e) =>
          e.id === id ? {...e, beforeText: before, afterText: after} : e,
        ),
      );
      return;
    }
    // Saved character. Temp ID (id < 0) means no DB row exists yet —
    // just insert. Real ID means atomic SQL UPDATE via UpdateVoiceExample.
    if (id < 0) {
      const result = await AppService.AddVoiceExample(form.id, before, after);
      setVoiceExamples((prev) =>
        prev.map((e) => (e.id === id ? result : e)),
      );
    } else {
      await AppService.UpdateVoiceExample(id, before, after);
      // ID stays the same, just update the local state.
      setVoiceExamples((prev) =>
        prev.map((e) =>
          e.id === id ? {...e, beforeText: before, afterText: after} : e,
        ),
      );
    }
  };

  const handleGenerateExamples = async (): Promise<VoiceExampleDTO[]> => {
    let examples: VoiceExampleDTO[];
    if (form.id === 0) {
      // Unsaved character: generate from profile fields directly.
      const result = await AppService.GenerateVoiceExamplesFromProfile(
        form.name, form.race, form.class, form.backstory, form.notes,
      );
      examples = result.examples ?? [];
    } else {
      const result = await AppService.GenerateVoiceExamples(form.id);
      examples = result.examples ?? [];
    }
    // Assign unique temp IDs to generated examples that have ID=0
    // (the LLM returns them all with zero IDs, which breaks React keys
    // and makes edit mode match every row simultaneously).
    examples = examples.map((ex) =>
      ex.id === 0
        ? {...ex, id: tempIdCounter.current--}
        : ex,
    );
    setVoiceExamples(examples);
    return examples;
  };

  const handleSuggestAfter = (before: string): Promise<string> =>
    AppService.GenerateVoiceExampleAfter({...form, voiceExamples}, before);

  const isNew = form.id === 0;

  if (fetchingId) {
    return (
      <div className="loading-state">Loading character…</div>
    );
  }

  const content = (
    <>
      <div className="wow-titlebar">
        <h2 className="font-display">{isNew ? "Create Character" : "Edit Character"}</h2>
        <button
          className="modal-close-btn"
          aria-label="Close"
          onClick={onClose}
          type="button"
        >
          ✕
        </button>
      </div>

      <div className="modal-body">
        {error && <div className="feedback-error">{error}</div>}

        <div className="ce-grid-3col">
          <div className="form-group">
            <label htmlFor="char-name">Name *</label>
            <input
              id="char-name"
              type="text"
              value={form.name}
              onChange={(e) => update("name", e.target.value)}
              required
            />
          </div>

          <div className="form-group">
            <label htmlFor="char-race">Race *</label>
            <input
              id="char-race"
              type="text"
              value={form.race}
              onChange={(e) => update("race", e.target.value)}
              required
            />
          </div>

          <div className="form-group">
            <label htmlFor="char-class">Class *</label>
            <select
              id="char-class"
              className={form.class ? undefined : "is-placeholder"}
              value={form.class}
              onChange={(e) => update("class", e.target.value)}
              required
            >
              <option value="">-- Select class --</option>
              {WOW_CLASSES.map((c) => (
                <option key={c} value={c}>
                  {c}
                </option>
              ))}
            </select>
          </div>
        </div>

        <div className="ce-grid-2col">
          <div className="form-group">
            <label htmlFor="char-backstory">Backstory</label>
            <p className="form-help">
              Character history and background. Gives the translator depth
              and context for how your character speaks.
            </p>
            <textarea
              id="char-backstory"
              value={form.backstory}
              onChange={(e) => update("backstory", e.target.value)}
              rows={4}
            />
          </div>

          <div className="form-group">
            <label htmlFor="char-notes">Notes</label>
            <p className="form-help">
              Behavioral rules for how this character speaks. Use directives
              like &ldquo;Always references the Light&rdquo; or &ldquo;Speaks
              in short, gruff sentences.&rdquo; These override any conflicting
              voice example patterns.
            </p>
            <textarea
              id="char-notes"
              value={form.notes}
              onChange={(e) => update("notes", e.target.value)}
              rows={4}
            />
          </div>
        </div>

        <VoiceExamplesEditor
          examples={voiceExamples}
          characterId={form.id === 0 ? null : form.id}
          characterName={form.name || ""}
          onAdd={handleAddVoiceExample}
          onRemove={handleRemoveVoiceExample}
          onUpdate={handleUpdateVoiceExample}
          onGenerate={handleGenerateExamples}
          onSuggestAfter={handleSuggestAfter}
        />
      </div>

      <div className="modal-footer">
        <div className="modal-footer-left">
          {!isNew && (
            <>
              {showDeleteConfirm ? (
                <div className="delete-confirm">
                  <span>Are you sure?</span>
                  <button
                    type="button"
                    className="btn btn-danger"
                    onClick={handleDelete}
                    disabled={deleting}
                  >
                    {deleting ? "Deleting…" : "Yes, delete"}
                  </button>
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    onClick={() => setShowDeleteConfirm(false)}
                  >
                    Cancel
                  </button>
                </div>
              ) : (
                <button
                  type="button"
                  className="btn btn-danger"
                  onClick={() => setShowDeleteConfirm(true)}
                >
                  Delete Character
                </button>
              )}
            </>
          )}
        </div>
        <div className="modal-footer-right">
          <button type="button" className="btn btn-secondary" onClick={onClose}>
            Cancel
          </button>
          <button
            type="button"
            className="btn-gold"
            onClick={handleSave}
            disabled={saving}
          >
            {saving ? "Saving…" : "Save"}
          </button>
        </div>
      </div>
    </>
  );

  if (windowMode) {
    return <div className="settings-panel standalone">{content}</div>;
  }

  return (
    <div className="modal-overlay" role="dialog" aria-label={isNew ? "Create Character" : "Edit Character"}>
      <div className="modal">{content}</div>
    </div>
  );
}
