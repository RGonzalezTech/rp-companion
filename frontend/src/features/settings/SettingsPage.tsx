import {useState, useEffect, useCallback, useRef} from "react";
import {AppService, SettingsDTO} from "../../lib/api-adapter";
import {postAppMessage, subscribeAppMessages} from "../../lib/app-channel";
import {comboFromKeyEvent} from "./hotkeyCapture";

interface Props {
  onClose?: () => void;
  isStandalone?: boolean;
}

type ProviderPreset = "openrouter" | "openai" | "ollama" | "custom";

const PROVIDERS: {value: ProviderPreset; label: string; url: string}[] = [
  {value: "openrouter", label: "OpenRouter", url: "https://openrouter.ai/api/v1"},
  {value: "openai", label: "OpenAI", url: "https://api.openai.com/v1"},
  {value: "ollama", label: "Ollama", url: "http://localhost:11434/v1"},
  {value: "custom", label: "Custom", url: ""},
];

// OVERLAY_PARTIAL_SAVE_PREFIX starts the error UpdateSettings returns when
// the settings were saved but overlay mode could not be applied live
// (internal/bridge/app_service.go UpdateSettings).
const OVERLAY_PARTIAL_SAVE_PREFIX = "settings saved, but overlay mode could not be applied";

// errorMessage extracts a readable message from a rejected backend call,
// dropping the "RuntimeError: " prefix the Wails runtime may add.
function errorMessage(err: unknown): string {
  const msg = err instanceof Error ? err.message : String(err);
  return msg.replace(/^RuntimeError: /, "");
}

export default function SettingsPage({onClose, isStandalone}: Props) {
  const [settings, setSettings] = useState<SettingsDTO | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [feedback, setFeedback] = useState<{type: "success" | "error"; text: string} | null>(null);
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState<"ok" | "fail" | null>(null);

  // Hotkey capture state
  const [capturingHotkey, setCapturingHotkey] = useState(false);
  const [captureError, setCaptureError] = useState<string | null>(null);
  // Last hotkey known to be persisted (loaded or successfully saved).
  const savedHotkeyRef = useRef("");

  useEffect(() => {
    let cancelled = false;
    AppService.GetSettings()
      .then((s) => {
        if (!cancelled) {
          setSettings(s);
          savedHotkeyRef.current = s.hotkey;
          setLoading(false);
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setFeedback({type: "error", text: `Failed to load settings: ${err}`});
          setLoading(false);
        }
      });
    return () => {
      cancelled = true;
    };
  }, []);

  // The main window's pin changes alwaysOnTop behind this form's back; mirror
  // it so a later Save doesn't send the stale value and undo the pin.
  useEffect(() => {
    return subscribeAppMessages((msg) => {
      if (msg.type !== "always-on-top-changed") return;
      setSettings((prev) => (prev ? {...prev, alwaysOnTop: msg.enabled} : prev));
    });
  }, []);

  const update = useCallback(
    <K extends keyof SettingsDTO>(key: K, value: SettingsDTO[K]) => {
      setSettings((prev) => (prev ? {...prev, [key]: value} : prev));
    },
    [],
  );

  const handleProviderChange = useCallback(
    (value: string) => {
      const preset = PROVIDERS.find((p) => p.value === value);
      if (!preset || !settings) return;
      update("llmProvider", preset.value as ProviderPreset);
      update("llmBaseUrl", preset.url);
    },
    [settings, update],
  );

  const handleTestConnection = useCallback(async () => {
    setTesting(true);
    setTestResult(null);
    try {
      // Verify backend connectivity by fetching current settings
      await AppService.GetSettings();
      setTestResult("ok");
    } catch {
      setTestResult("fail");
    } finally {
      setTesting(false);
    }
  }, []);

  const handleSave = useCallback(async () => {
    if (!settings) return;
    setSaving(true);
    setFeedback(null);
    // Set when the backend saved everything but could not apply overlay mode
    // live: that is still a successful save, shown with the backend's message.
    let overlayWarning: string | null = null;
    try {
      await AppService.UpdateSettings(settings);
    } catch (err) {
      const msg = errorMessage(err);
      if (msg.startsWith(OVERLAY_PARTIAL_SAVE_PREFIX)) {
        overlayWarning = msg;
      } else {
        let text = `Save error: ${msg}`;
        // Don't leave a hotkey the backend rejected in the form, or every later
        // save of other settings would keep failing on it.
        const saved = savedHotkeyRef.current;
        if (settings.hotkey !== saved) {
          setSettings((prev) => (prev ? {...prev, hotkey: saved} : prev));
          text += saved ? ` — hotkey reverted to ${saved}` : " — hotkey change undone";
        }
        setFeedback({type: "error", text});
        setSaving(false);
        return;
      }
    }

    const changed = settings.hotkey !== savedHotkeyRef.current;
    savedHotkeyRef.current = settings.hotkey;
    // There is no warning toast kind; the overlay message uses the error
    // style with the backend text as-is.
    setFeedback(
      overlayWarning !== null
        ? {type: "error", text: overlayWarning}
        : {
            type: "success",
            text: changed ? `Settings saved — hotkey is now ${settings.hotkey}` : "Settings saved",
          },
    );
    setSaving(false);

    // Best-effort notification of other windows; the save itself succeeded.
    postAppMessage({type: "settings-saved"});
  }, [settings]);

  const startHotkeyCapture = useCallback(() => {
    setCaptureError(null);
    setFeedback(null);
    setCapturingHotkey(true);
  }, []);

  const cancelHotkeyCapture = useCallback(() => {
    setCaptureError(null);
    setCapturingHotkey(false);
  }, []);

  const hotkeyDialogRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!capturingHotkey) return;
    const handler = (e: KeyboardEvent) => {
      e.preventDefault();
      e.stopPropagation();
      const result = comboFromKeyEvent(e);
      switch (result.kind) {
        case "pending":
          return;
        case "cancel":
          cancelHotkeyCapture();
          return;
        case "error":
          setCaptureError(result.message);
          return;
        case "combo":
          update("hotkey", result.combo);
          setCaptureError(null);
          setCapturingHotkey(false);
          return;
      }
    };
    window.addEventListener("keydown", handler, true);
    return () => window.removeEventListener("keydown", handler, true);
  }, [capturingHotkey, update, cancelHotkeyCapture]);

  if (loading) {
    return isStandalone ? (
      <div className="loading-state">Loading settings…</div>
    ) : (
      <div className="modal-overlay" role="dialog" aria-label="Settings">
        <div className="modal">
          <div className="modal-body">
            <div className="loading-state">Loading settings…</div>
          </div>
        </div>
      </div>
    );
  }

  const content = (
    <>
      <div className="wow-titlebar">
        <h2 className="font-display">Interface Options</h2>
        <button
          className="modal-close-btn"
          aria-label="Close settings"
          onClick={onClose}
          type="button"
        >
          ✕
        </button>
      </div>

        <div className="modal-body">
          {/* LLM Provider */}
          <div className="form-section">
            <div className="form-section-title">LLM Provider</div>
            <div className="form-group">
              <label htmlFor="provider-select">Provider</label>
              <select
                id="provider-select"
                value={settings?.llmProvider ?? ""}
                onChange={(e) => handleProviderChange(e.target.value)}
              >
                {PROVIDERS.map((p) => (
                  <option key={p.value} value={p.value}>
                    {p.label}
                  </option>
                ))}
              </select>
            </div>
            <div className="form-group">
              <label htmlFor="base-url">Base URL</label>
              <input
                id="base-url"
                type="text"
                value={settings?.llmBaseUrl ?? ""}
                onChange={(e) => update("llmBaseUrl", e.target.value)}
              />
            </div>
            <div className="form-group">
              <label htmlFor="api-key">API Key</label>
              <div className="input-row">
                <input
                  id="api-key"
                  type="password"
                  value={settings?.llmApiKey ?? ""}
                  onChange={(e) => update("llmApiKey", e.target.value)}
                  placeholder="sk-…"
                />
                <button
                  type="button"
                  className="btn btn-sm"
                  onClick={handleTestConnection}
                  disabled={testing}
                >
                  {testing ? "Testing…" : "Test"}
                </button>
              </div>
              {testResult === "ok" && <span className="feedback-ok">✓ Connected</span>}
              {testResult === "fail" && <span className="feedback-fail">✗ Failed</span>}
            </div>
            <div className="form-group">
              <label htmlFor="model">Model</label>
              <input
                id="model"
                type="text"
                value={settings?.llmModel ?? ""}
                onChange={(e) => update("llmModel", e.target.value)}
              />
            </div>
          </div>

          {/* Generation Parameters */}
          <div className="form-section">
            <div className="form-section-title">Generation</div>
            <div className="form-group">
              <label htmlFor="temperature">
                Temperature: {settings?.llmTemperature?.toFixed(1) ?? "0.7"}
              </label>
              <input
                id="temperature"
                type="range"
                min="0"
                max="2"
                step="0.1"
                value={settings?.llmTemperature ?? 0.7}
                onChange={(e) => update("llmTemperature", parseFloat(e.target.value))}
              />
            </div>
            <div className="form-group">
              <label htmlFor="max-tokens">Max Tokens</label>
              <input
                id="max-tokens"
                type="number"
                min="1"
                max="32768"
                value={settings?.llmMaxTokens ?? 256}
                onChange={(e) => update("llmMaxTokens", parseInt(e.target.value, 10) || 256)}
              />
            </div>
          </div>

          {/* Hotkey */}
          <div className="form-section">
            <div className="form-section-title">Hotkey</div>
            <div className="form-group">
              <label htmlFor="hotkey-display">Translation Hotkey</label>
              <div className="input-row">
                <input
                  id="hotkey-display"
                  type="text"
                  readOnly
                  value={settings?.hotkey ?? ""}
                  className="hotkey-display"
                />
                <button type="button" className="btn btn-sm" onClick={startHotkeyCapture}>
                  Configure
                </button>
              </div>
            </div>
          </div>

          {/* Always on Top */}
          <div className="form-section">
            <div className="form-section-title">Window</div>
            <div className="form-group">
              <label className="checkbox-label" htmlFor="always-on-top">
                <input
                  id="always-on-top"
                  type="checkbox"
                  checked={settings?.alwaysOnTop ?? false}
                  onChange={(e) => update("alwaysOnTop", e.target.checked)}
                />
                Always on Top
              </label>
            </div>
            <div className="form-group">
              <label className="checkbox-label" htmlFor="overlay-mode">
                <input
                  id="overlay-mode"
                  type="checkbox"
                  checked={settings?.overlayMode ?? false}
                  onChange={(e) => update("overlayMode", e.target.checked)}
                />
                Overlay mode
              </label>
              <p className="form-help">
                Only works when WoW runs windowed or borderless, not exclusive fullscreen.
              </p>
            </div>
          </div>
        </div>

        <div className="modal-footer">
          <div className="modal-footer-left">
            {feedback && (
              <span className={`toast-inline ${feedback.type}`}>{feedback.text}</span>
            )}
          </div>
          <div className="modal-footer-right">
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

      {/* Hotkey Capture Dialog */}
      {capturingHotkey && (
        <div className="hotkey-overlay" ref={hotkeyDialogRef}>
          <div className="hotkey-dialog">
            <p>Press key combination…</p>
            <p className="hotkey-hint">Example: Ctrl+Shift+T. Press Esc to cancel.</p>
            {captureError && (
              <p className="hotkey-error" role="alert">
                {captureError}
              </p>
            )}
            <button
              type="button"
              className="btn btn-sm"
              onClick={cancelHotkeyCapture}
            >
              Cancel
            </button>
          </div>
        </div>
      )}
    </>
  );

  if (isStandalone) {
    return <div className="settings-panel standalone">{content}</div>;
  }

  return (
    <div className="modal-overlay" role="dialog" aria-label="Settings">
      <div className="modal">{content}</div>
    </div>
  );
}
