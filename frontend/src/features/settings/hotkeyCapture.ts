export type CaptureResult =
  | {kind: "combo"; combo: string}
  | {kind: "pending"} // only modifiers held so far
  | {kind: "cancel"} // bare Escape
  | {kind: "error"; message: string};

const MODIFIER_CODES = new Set([
  "ControlLeft",
  "ControlRight",
  "AltLeft",
  "AltRight",
  "ShiftLeft",
  "ShiftRight",
  "MetaLeft",
  "MetaRight",
  "OSLeft",
  "OSRight",
]);

const NAMED_KEYS: Record<string, string> = {
  Space: "Space",
  Tab: "Tab",
  Enter: "Enter",
  Backspace: "Backspace",
  Delete: "Delete",
  Insert: "Insert",
  Home: "Home",
  End: "End",
  PageUp: "PageUp",
  PageDown: "PageDown",
  ArrowUp: "Up",
  ArrowDown: "Down",
  ArrowLeft: "Left",
  ArrowRight: "Right",
};

// Maps a key event to the canonical key name understood by the Go parser
// (internal/platform/hotkey_parse.go), or undefined if unsupported.
//
// Letters come from KeyboardEvent.key when it is a single ASCII letter, so
// the combo matches the user's layout (QWERTZ/AZERTY): Windows registers
// letter hotkeys by virtual-key code, which follows the layout, not the
// physical position. Non-Latin layouts fall back to the physical key in
// KeyboardEvent.code. Everything else uses code, which is unaffected by
// Shift and the layout's symbols.
function keyName(code: string, key: string): string | undefined {
  if (/^[A-Za-z]$/.test(key)) return key.toUpperCase();
  let m = /^Key([A-Z])$/.exec(code);
  if (m) return m[1];
  m = /^Digit([0-9])$/.exec(code);
  if (m) return m[1];
  m = /^F([1-9]|1\d|2[0-4])$/.exec(code);
  if (m) return `F${m[1]}`;
  return NAMED_KEYS[code];
}

export function comboFromKeyEvent(
  e: Pick<KeyboardEvent, "code" | "key" | "ctrlKey" | "altKey" | "shiftKey" | "metaKey">,
): CaptureResult {
  if (MODIFIER_CODES.has(e.code)) return {kind: "pending"};

  const hasModifier = e.ctrlKey || e.altKey || e.shiftKey || e.metaKey;
  if (e.code === "Escape" && !hasModifier) return {kind: "cancel"};

  const key = keyName(e.code, e.key);
  if (!key) {
    if (e.code === "" || e.code === "Unidentified") {
      return {kind: "error", message: "That key can't be used as a hotkey"};
    }
    return {kind: "error", message: `${e.code} can't be used as a hotkey`};
  }

  // Shift alone isn't allowed except with F-keys: a registered hotkey
  // swallows its key system-wide, so Shift+T would block typing "T".
  const isFKey = /^F\d+$/.test(key);
  if (!(e.ctrlKey || e.altKey || e.metaKey) && !isFKey) {
    return {kind: "error", message: "Add Ctrl, Alt or Win (Shift alone isn't enough)"};
  }

  const parts: string[] = [];
  if (e.ctrlKey) parts.push("Ctrl");
  if (e.altKey) parts.push("Alt");
  if (e.shiftKey) parts.push("Shift");
  if (e.metaKey) parts.push("Win");
  parts.push(key);
  return {kind: "combo", combo: parts.join("+")};
}
