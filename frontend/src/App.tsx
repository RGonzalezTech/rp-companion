import {useState, useCallback, useRef} from "react";
import SettingsPage from "./features/settings/SettingsPage";
import CharacterSelect from "./features/characters/CharacterSelect";
import CharacterEditor from "./features/characters/CharacterEditor";
import TranslatePanel from "./features/translate/TranslatePanel";
import QuickPhrases from "./features/translate/QuickPhrases";
import HistoryList from "./features/history/HistoryList";
import {AppService, type CharacterDTO} from "./lib/api-adapter";

function App() {
  const [pinned, setPinned] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [selectedCharacterId, setSelectedCharacterId] = useState<number | null>(null);
  const [editorOpen, setEditorOpen] = useState(false);
  const [editingCharacter, setEditingCharacter] = useState<CharacterDTO | null>(null);
  const [quickPhrase, setQuickPhrase] = useState<string | null>(null);
  const [refreshKey, setRefreshKey] = useState(0);
  const quickPhraseKeyRef = useRef(0);
  const selectedCharacterIdRef = useRef(selectedCharacterId);
  selectedCharacterIdRef.current = selectedCharacterId;

  const handleCharacterChange = useCallback((character: CharacterDTO | null) => {
    setSelectedCharacterId(character?.id ?? null);
  }, []);

  const handleManageCharacters = useCallback(() => {
    setEditingCharacter(null);
    setEditorOpen(true);
  }, []);

  const handleEditorClose = useCallback(() => {
    setEditorOpen(false);
    setEditingCharacter(null);
  }, []);

  const handleCharacterSaved = useCallback(async () => {
    setEditorOpen(false);
    setEditingCharacter(null);
    setRefreshKey((k) => k + 1);
    // Verify the selected character still exists after save/delete
    try {
      const chars = await AppService.GetCharacters();
      const currentId = selectedCharacterIdRef.current;
      if (currentId !== null && !(chars ?? []).some((c) => c.id === currentId)) {
        setSelectedCharacterId(null);
      }
    } catch {
      // If re-fetch fails, leave selection as-is
    }
  }, []);

  const handleQuickPhraseSelect = useCallback((phrase: string) => {
    quickPhraseKeyRef.current += 1;
    setQuickPhrase(`${quickPhraseKeyRef.current}::${phrase}`);
  }, []);

  const handleQuickPhraseConsumed = useCallback(() => {
    setQuickPhrase(null);
  }, []);

  return (
    <div className={`app-window${pinned ? " pinned" : ""}`}>
      <div className="wow-titlebar">
        <span className="font-display">RP Translator</span>
        <div>
          <button className="pin-btn" title="Toggle Always-on-Top" type="button" onClick={() => setPinned((p) => !p)}>
            {pinned ? "📍" : "📌"}
          </button>
          <button
            className="gear-btn"
            aria-label="Open settings"
            type="button"
            onClick={() => setSettingsOpen(true)}
          >
            ⚙
          </button>
        </div>
      </div>

      {!settingsOpen && !editorOpen && (
        <div className="character-bar">
          <CharacterSelect
            selectedCharacterId={selectedCharacterId}
            onChange={handleCharacterChange}
            onManageCharacters={handleManageCharacters}
            refreshKey={refreshKey}
          />
        </div>
      )}

      <div className="wow-body-surface">
        {settingsOpen ? (
          <SettingsPage onClose={() => setSettingsOpen(false)} />
        ) : editorOpen ? (
          <CharacterEditor
            character={editingCharacter}
            onClose={handleEditorClose}
            onSaved={handleCharacterSaved}
          />
        ) : (
          <>
            <TranslatePanel
              selectedCharacterId={selectedCharacterId}
              quickPhrase={quickPhrase}
              onQuickPhraseConsumed={handleQuickPhraseConsumed}
            />
            <QuickPhrases
              selectedCharacterId={selectedCharacterId}
              onSelect={handleQuickPhraseSelect}
            />
            <HistoryList />
          </>
        )}
      </div>

      <div className="status-bar">
        <span>Global hotkey: Ctrl+Shift+T</span>
        <span>OpenRouter · Ready</span>
      </div>
    </div>
  );
}

export default App;
