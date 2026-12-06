import {useState, useCallback, useRef} from "react";
import SettingsPage from "./features/settings/SettingsPage";
import CharacterSelect from "./features/characters/CharacterSelect";
import CharacterEditor from "./features/characters/CharacterEditor";
import TranslatePanel from "./features/translate/TranslatePanel";
import QuickPhrases from "./features/translate/QuickPhrases";
import HistoryList from "./features/history/HistoryList";
import {AppService, type CharacterDTO} from "./lib/api-adapter";

function App() {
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

  if (settingsOpen) {
    return (
      <main className="container">
        <SettingsPage onClose={() => setSettingsOpen(false)} />
      </main>
    );
  }

  if (editorOpen) {
    return (
      <main className="container">
        <CharacterEditor
          character={editingCharacter}
          onClose={handleEditorClose}
          onSaved={handleCharacterSaved}
        />
      </main>
    );
  }

  return (
    <main className="container">
      <button
        className="gear-btn"
        aria-label="Open settings"
        type="button"
        onClick={() => setSettingsOpen(true)}
      >
        ⚙
      </button>

      <h1 className="title">RP Companion</h1>
      <p className="subtitle">Your WoW roleplay companion</p>

      <CharacterSelect
        selectedCharacterId={selectedCharacterId}
        onChange={handleCharacterChange}
        onManageCharacters={handleManageCharacters}
        refreshKey={refreshKey}
      />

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
    </main>
  );
}

export default App;
