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

// Maps KeyboardEvent.code to the canonical key name understood by the Go
// parser (internal/platform/hotkey_parse.go), or undefined if unsupported.
function keyName(code: string): string | undefined {
  let m = /^Key([A-Z])$/.exec(code);
  if (m) return m[1];
  m = /^Digit([0-9])$/.exec(code);
  if (m) return m[1];
  m = /^F([1-9]|1\d|2[0-4])$/.exec(code);
  if (m) return `F${m[1]}`;
  return NAMED_KEYS[code];
}

export function comboFromKeyEvent(
  e: Pick<KeyboardEvent, "code" | "ctrlKey" | "altKey" | "shiftKey" | "metaKey">,
): CaptureResult {
  if (MODIFIER_CODES.has(e.code)) return {kind: "pending"};

  const hasModifier = e.ctrlKey || e.altKey || e.shiftKey || e.metaKey;
  if (e.code === "Escape" && !hasModifier) return {kind: "cancel"};

  const key = keyName(e.code);
  if (!key) return {kind: "error", message: `${e.code} can't be used as a hotkey`};

  const isFKey = /^F\d+$/.test(key);
  if (!hasModifier && !isFKey) {
    return {kind: "error", message: "Add a modifier: Ctrl, Alt, Shift or Win"};
  }

  const parts: string[] = [];
  if (e.ctrlKey) parts.push("Ctrl");
  if (e.altKey) parts.push("Alt");
  if (e.shiftKey) parts.push("Shift");
  if (e.metaKey) parts.push("Win");
  parts.push(key);
  return {kind: "combo", combo: parts.join("+")};
}
