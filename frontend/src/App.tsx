import {useState, useCallback} from "react";
import SettingsPage from "./features/settings/SettingsPage";
import CharacterSelect from "./features/characters/CharacterSelect";
import CharacterEditor from "./features/characters/CharacterEditor";
import type {CharacterDTO} from "./lib/api-adapter";

function App() {
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [selectedCharacterId, setSelectedCharacterId] = useState<number | null>(null);
  const [editorOpen, setEditorOpen] = useState(false);
  const [editingCharacter, setEditingCharacter] = useState<CharacterDTO | null>(null);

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

  const handleCharacterSaved = useCallback(() => {
    setEditorOpen(false);
    setEditingCharacter(null);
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
      />
    </main>
  );
}

export default App;
