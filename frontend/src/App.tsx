import {useState} from "react";
import SettingsPage from "./features/settings/SettingsPage";

function App() {
  const [settingsOpen, setSettingsOpen] = useState(false);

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

      {settingsOpen ? (
        <SettingsPage onClose={() => setSettingsOpen(false)} />
      ) : (
        <>
          <h1 className="title">RP Companion</h1>
          <p className="subtitle">Your WoW roleplay companion</p>
        </>
      )}
    </main>
  );
}

export default App;
