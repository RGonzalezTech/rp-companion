import {useState, useEffect, useCallback, useRef} from "react";
import {
  AppService,
  type QuickPhraseDTO,
} from "../../lib/api-adapter";

interface Props {
  selectedCharacterId: number | null;
  onSelect: (phraseText: string) => void;
}

interface EditState {
  id: number | null; // null = new
  label: string;
  phrase: string;
  sortOrder: number;
}

const MAX_SLOTS = 8;

export default function QuickPhrases({
  selectedCharacterId,
  onSelect,
}: Props) {
  const [phrases, setPhrases] = useState<QuickPhraseDTO[]>([]);
  const [edit, setEdit] = useState<EditState | null>(null);
  const [contextMenu, setContextMenu] = useState<{
    x: number;
    y: number;
    phrase: QuickPhraseDTO;
  } | null>(null);
  const menuRef = useRef<HTMLDivElement>(null);

  const loadPhrases = useCallback(async () => {
    if (selectedCharacterId === null) {
      setPhrases([]);
      return;
    }
    const result = await AppService.GetQuickPhrases(selectedCharacterId);
    setPhrases(result ?? []);
  }, [selectedCharacterId]);

  useEffect(() => {
    loadPhrases();
  }, [loadPhrases]);

  // Close context menu on outside click
  useEffect(() => {
    if (!contextMenu) return;
    const handler = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setContextMenu(null);
      }
    };
    document.addEventListener("click", handler);
    return () => document.removeEventListener("click", handler);
  }, [contextMenu]);

  const handleClick = useCallback(
    (phrase: QuickPhraseDTO) => {
      onSelect(phrase.phrase);
    },
    [onSelect],
  );

  const handleContextMenu = useCallback(
    (e: React.MouseEvent, phrase: QuickPhraseDTO) => {
      e.preventDefault();
      setContextMenu({x: e.clientX, y: e.clientY, phrase});
    },
    [],
  );

  const handleEdit = useCallback((phrase: QuickPhraseDTO) => {
    setContextMenu(null);
    setEdit({id: phrase.id, label: phrase.label, phrase: phrase.phrase, sortOrder: phrase.sortOrder});
  }, []);

  const handleDelete = useCallback(
    async (phrase: QuickPhraseDTO) => {
      setContextMenu(null);
      await AppService.DeleteQuickPhrase(phrase.id);
      setPhrases((prev) => prev.filter((p) => p.id !== phrase.id));
    },
    [],
  );

  const handleAdd = useCallback(() => {
    setEdit({id: null, label: "", phrase: "", sortOrder: phrases.length});
  }, [phrases.length]);

  const handleSave = useCallback(async () => {
    if (!edit || !edit.label.trim() || !edit.phrase.trim()) return;
    if (edit.id === null) {
      // Create new
      const dto = {
        id: 0,
        characterId: selectedCharacterId!,
        label: edit.label.trim(),
        phrase: edit.phrase.trim(),
        sortOrder: edit.sortOrder,
      };
      const created = await AppService.CreateQuickPhrase(dto);
      setPhrases((prev) => [...prev, created]);
    } else {
      // Update existing
      const existing = phrases.find((p) => p.id === edit.id);
      if (!existing) return;
      const dto = {
        ...existing,
        label: edit.label.trim(),
        phrase: edit.phrase.trim(),
        sortOrder: edit.sortOrder,
      };
      await AppService.UpdateQuickPhrase(dto);
      setPhrases((prev) =>
        prev.map((p) =>
          p.id === edit.id ? {...p, label: dto.label, phrase: dto.phrase, sortOrder: dto.sortOrder} : p,
        ),
      );
    }
    setEdit(null);
  }, [edit, selectedCharacterId, phrases]);

  const handleCancelEdit = useCallback(() => {
    setEdit(null);
  }, []);

  if (selectedCharacterId === null) {
    return null;
  }

  const atMax = phrases.length >= MAX_SLOTS;

  return (
    <div className="quick-phrases">
      <div className="section-label">
        Macro Phrases{" "}
        <span className="count-badge">{phrases.length}/{MAX_SLOTS}</span>
      </div>
      <div className="section-sub">Click to cast · Right-click to edit</div>
      <div className="quick-phrases-grid">
        {phrases.length === 0 && !edit && (
          <div className="empty-state">No quick phrases yet</div>
        )}
        {phrases.length > 0 && Array.from({length: MAX_SLOTS}, (_, i) => {
          const phrase = phrases[i] ?? null;
          const slotNum = i + 1;

          if (phrase) {
            return (
              <button
                key={phrase.id}
                type="button"
                className="phrase-btn"
                onClick={() => handleClick(phrase)}
                onContextMenu={(e) => handleContextMenu(e, phrase)}
              >
                <span className="phrase-label">{phrase.label}</span>
                <span className="phrase-slot-num">{slotNum}</span>
              </button>
            );
          }

          // Empty placeholder slot (non-interactive)
          return (
            <div
              key={`empty-${i}`}
              className="phrase-btn phrase-btn--empty"
              style={{opacity: 0.25, cursor: "default", pointerEvents: "none"}}
            />
          );
        })}
        {edit && (
          <div className="phrase-edit-form">
            <input
              placeholder="Label"
              value={edit.label}
              onChange={(e) => setEdit({...edit, label: e.target.value})}
            />
            <input
              placeholder="Phrase"
              value={edit.phrase}
              onChange={(e) => setEdit({...edit, phrase: e.target.value})}
            />
            <input
              type="number"
              placeholder="Sort Order"
              value={edit.sortOrder}
              onChange={(e) =>
                setEdit({...edit, sortOrder: parseInt(e.target.value, 10) || 0})
              }
            />
            <button type="button" className="btn-gold" onClick={handleSave}>
              Save
            </button>
            <button type="button" onClick={handleCancelEdit}>
              Cancel
            </button>
          </div>
        )}
      </div>
      {!edit && (
        <button
          type="button"
          className="add-phrase-btn"
          disabled={atMax}
          onClick={handleAdd}
        >
          {atMax ? "Full" : "+ Slot"}
        </button>
      )}
      {contextMenu && (
        <div
          ref={menuRef}
          className="context-menu"
          style={{position: "fixed", left: contextMenu.x, top: contextMenu.y}}
        >
          <button
            type="button"
            className="context-menu-item"
            onClick={() => handleEdit(contextMenu.phrase)}
          >
            Edit
          </button>
          <button
            type="button"
            className="context-menu-item danger"
            onClick={() => handleDelete(contextMenu.phrase)}
          >
            Delete
          </button>
        </div>
      )}
    </div>
  );
}
