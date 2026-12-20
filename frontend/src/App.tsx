import {useState, useCallback, useRef, useEffect} from "react";
import SettingsPage from "./features/settings/SettingsPage";
import CharacterSelect from "./features/characters/CharacterSelect";
import CharacterEditor from "./features/characters/CharacterEditor";
import TranslatePanel from "./features/translate/TranslatePanel";
import QuickPhrases from "./features/translate/QuickPhrases";
import HistoryList from "./features/history/HistoryList";
import {
  AppService,
  onOverlayState,
  quitApp,
  type CharacterDTO,
  type OverlayState,
} from "./lib/api-adapter";
import {postAppMessage, subscribeAppMessages} from "./lib/app-channel";

const DEFAULT_HOTKEY = "Ctrl+Shift+T";

function App() {
  const [pinned, setPinned] = useState(false);
  const [pinPending, setPinPending] = useState(false);
  const [isSettingsWindow, setIsSettingsWindow] = useState(false);
  const [isCharacterWindow, setIsCharacterWindow] = useState(false);
  const [characterWindowId, setCharacterWindowId] = useState(0);
  const [selectedCharacterId, setSelectedCharacterId] = useState<number | null>(null);
  const [quickPhrase, setQuickPhrase] = useState<string | null>(null);
  const [refreshKey, setRefreshKey] = useState(0);
  const [historyRefreshKey, setHistoryRefreshKey] = useState(0);
  const [version, setVersion] = useState("");
  const [hotkey, setHotkey] = useState(DEFAULT_HOTKEY);
  const [overlayState, setOverlayState] = useState<OverlayState>("off");
  // Only the main window (no ?window= param) takes part in overlay mode. Read
  // synchronously so settings/character windows never subscribe, even briefly.
  const [isMainWindow] = useState(() => !new URLSearchParams(window.location.search).get("window"));
  const overlayStateRef = useRef(overlayState);
  overlayStateRef.current = overlayState;
  const quickPhraseKeyRef = useRef(0);
  const selectedCharacterIdRef = useRef(selectedCharacterId);
  selectedCharacterIdRef.current = selectedCharacterId;

  // Detect if this instance is the settings or character editor window
  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const windowType = params.get("window");
    setIsSettingsWindow(windowType === "settings");
    if (windowType === "character") {
      setIsCharacterWindow(true);
      setCharacterWindowId(parseInt(params.get("id") || "0", 10));
    }
  }, []);

  // Bumped by every settings load and every pin toggle; a load only applies its
  // pin value if no toggle happened while it was in flight.
  const pinSeqRef = useRef(0);
  const pinInFlightRef = useRef(false);
  const pinnedRef = useRef(pinned);
  pinnedRef.current = pinned;

  const loadSettings = useCallback(async () => {
    const seq = ++pinSeqRef.current;
    try {
      const settings = await AppService.GetSettings();
      if (settings?.hotkey) setHotkey(settings.hotkey);
      if (settings && seq === pinSeqRef.current) setPinned(!!settings.alwaysOnTop);
    } catch (e) {
      // Keep whatever is currently shown
      console.warn("Failed to load settings:", e);
    }
  }, []);

  useEffect(() => {
    loadSettings();
  }, [loadSettings]);

  // Overlay state: initial value on mount, then pushed updates from the backend.
  useEffect(() => {
    if (!isMainWindow) return;
    let pushed = false;
    const unsubscribe = onOverlayState((state) => {
      pushed = true;
      setOverlayState(state);
    });
    AppService.GetOverlayState()
      .then((state) => {
        // A pushed state is newer than the initial fetch.
        if (!pushed && (state === "off" || state === "passive" || state === "interactive")) {
          setOverlayState(state);
        }
      })
      .catch((e) => console.warn("Failed to load overlay state:", e));
    return unsubscribe;
  }, [isMainWindow]);

  // Esc hands the overlay back to the game. An Esc already consumed by a child
  // (e.g. the open character dropdown) arrives with defaultPrevented set.
  useEffect(() => {
    if (!isMainWindow) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || e.defaultPrevented) return;
      if (overlayStateRef.current !== "interactive") return;
      AppService.DismissOverlay().catch((err) => console.warn("DismissOverlay failed:", err));
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [isMainWindow]);

  const handleTogglePin = useCallback(async () => {
    if (pinInFlightRef.current) return;
    pinInFlightRef.current = true;
    const next = !pinnedRef.current;
    pinSeqRef.current++;
    setPinPending(true);
    try {
      await AppService.SetAlwaysOnTop(next);
      setPinned(next);
      // Best-effort: tell the settings window so its checkbox stays in sync
      postAppMessage({type: "always-on-top-changed", enabled: next});
    } catch (e) {
      console.warn("Failed to toggle always-on-top:", e);
    } finally {
      pinInFlightRef.current = false;
      setPinPending(false);
    }
  }, []);

  // Listen for cross-window events from the character editor and settings windows
  useEffect(() => {
    return subscribeAppMessages(async (msg) => {
      if (msg.type === "settings-saved") {
        loadSettings();
      } else if (msg.type === "character-saved") {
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
      }
    });
  }, [loadSettings]);

  // Fetch app version on mount
  useEffect(() => {
    AppService.GetVersion()
      .then(setVersion)
      .catch(() => setVersion("unknown"));
  }, []);

  const handleCharacterChange = useCallback((character: CharacterDTO | null) => {
    setSelectedCharacterId(character?.id ?? null);
  }, []);

  const handleManageCharacters = useCallback(async () => {
    try {
      await AppService.OpenCharacterEditor(0);
    } catch (e) {
      console.error("Failed to open character editor:", e);
    }
  }, []);

  const handleEditCharacter = useCallback(async (character: CharacterDTO) => {
    try {
      await AppService.OpenCharacterEditor(character.id);
    } catch (e) {
      console.error("Failed to open character editor:", e);
    }
  }, []);

  const handleCharacterWindowClose = useCallback(async () => {
    // Notify the main window that a character was potentially saved/deleted
    postAppMessage({type: "character-saved"});
    try {
      await AppService.CloseCharacterEditor();
    } catch (e) {
      console.debug("CloseCharacterEditor:", e);
    }
  }, []);

  const handleQuickPhraseSelect = useCallback((phrase: string) => {
    quickPhraseKeyRef.current += 1;
    setQuickPhrase(`${quickPhraseKeyRef.current}::${phrase}`);
  }, []);

  const handleQuickPhraseConsumed = useCallback(() => {
    setQuickPhrase(null);
  }, []);

  const handleTranslationComplete = useCallback(() => {
    setHistoryRefreshKey((k) => k + 1);
  }, []);

  const handleOpenSettings = useCallback(async () => {
    try {
      await AppService.OpenSettingsWindow();
    } catch (e) {
      console.error("Failed to open settings window:", e);
    }
  }, []);

  // The overlay window is frameless, so this is its close button.
  const handleQuit = useCallback(async () => {
    try {
      await quitApp();
    } catch (e) {
      console.warn("Failed to quit:", e);
    }
  }, []);

  const handleSettingsClose = useCallback(async () => {
    try {
      await AppService.CloseSettingsWindow();
    } catch (e) {
      console.debug("CloseSettingsWindow:", e);
    }
  }, []);

  // Before-unload handler for the character editor window
  useEffect(() => {
    if (!isCharacterWindow) return;
    const notifyMain = () => postAppMessage({type: "character-saved"});
    window.addEventListener("beforeunload", notifyMain);
    return () => window.removeEventListener("beforeunload", notifyMain);
  }, [isCharacterWindow]);

  // Settings window mode: render only the settings page
  if (isSettingsWindow) {
    return (
      <div
        className="app-window"
        style={{border: "none", borderRadius: 0, boxShadow: "none", outline: "none"}}
      >
        <div
          className="wow-body-surface"
          style={{padding: 0, display: "flex", flexDirection: "column", overflow: "hidden"}}
        >
          <SettingsPage onClose={handleSettingsClose} isStandalone />
        </div>
      </div>
    );
  }

  // Character editor window mode: render only the character editor
  if (isCharacterWindow) {
    return (
      <div
        className="app-window"
        style={{border: "none", borderRadius: 0, boxShadow: "none", outline: "none"}}
      >
        <div
          className="wow-body-surface"
          style={{padding: 0, display: "flex", flexDirection: "column", overflow: "hidden"}}
        >
          <CharacterEditor
            character={null}
            characterId={characterWindowId}
            onClose={handleCharacterWindowClose}
            onSaved={handleCharacterWindowClose}
            windowMode
          />
        </div>
      </div>
    );
  }

  return (
    <div
      className={`app-window${pinned ? " pinned" : ""}${overlayState !== "off" ? ` overlay-${overlayState}` : ""}`}
    >
      <div className="wow-titlebar">
        <span className="font-display">RP Translator</span>
        <div className="wow-titlebar-actions">
          {overlayState === "off" && (
            <button
              className="pin-btn"
              title="Toggle Always-on-Top"
              aria-label="Always on top"
              type="button"
              aria-pressed={pinned}
              disabled={pinPending}
              onClick={handleTogglePin}
            >
              {pinned ? "📍" : "📌"}
            </button>
          )}
          <button
            className="gear-btn"
            aria-label="Open settings"
            type="button"
            onClick={handleOpenSettings}
          >
            ⚙
          </button>
          {overlayState !== "off" && (
            <button
              className="close-btn"
              type="button"
              aria-label="Quit RP Companion"
              title="Quit"
              onClick={handleQuit}
            >
              ✕
            </button>
          )}
        </div>
      </div>

      <div className="character-bar">
        <CharacterSelect
          selectedCharacterId={selectedCharacterId}
          onChange={handleCharacterChange}
          onManageCharacters={handleManageCharacters}
          onEditCharacter={handleEditCharacter}
          refreshKey={refreshKey}
        />
      </div>

      <div className="wow-body-surface">
        <TranslatePanel
          selectedCharacterId={selectedCharacterId}
          quickPhrase={quickPhrase}
          onQuickPhraseConsumed={handleQuickPhraseConsumed}
          onTranslationComplete={handleTranslationComplete}
        />
        <QuickPhrases
          selectedCharacterId={selectedCharacterId}
          onSelect={handleQuickPhraseSelect}
        />
        <HistoryList refreshKey={historyRefreshKey} />
      </div>

      <div className="status-bar">
        <span>Global hotkey: {hotkey}</span>
        <span>OpenRouter · Ready</span>
        <span className="status-bar__version">v{version}</span>
      </div>
    </div>
  );
}

export default App;
