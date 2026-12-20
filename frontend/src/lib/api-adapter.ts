/**
 * API Adapter — thin re-export layer for generated Wails bindings.
 * UI components import from here so Vitest can mock backend responses
 * without importing raw generated bindings directly.
 */
import {Application, Events} from "@wailsio/runtime";

export {AppService} from "../../bindings/github.com/RGonzalezTech/rp-companion/internal/bridge/index.js";
export type {
  CharacterDTO,
  GenerateExamplesResultDTO,
  QuickPhraseDTO,
  SettingsDTO,
  TranslateResultDTO,
  TranslationDTO,
  VoiceExampleDTO,
} from "../../bindings/github.com/RGonzalezTech/rp-companion/internal/bridge/models.js";

/** Custom event the backend emits after bringing the window to the front. */
export const FOCUS_INPUT_EVENT = "translate:focus-input";

/** Subscribe to the backend's "focus the input" signal. Returns an unsubscribe fn. */
export function onFocusInput(cb: () => void): () => void {
  return Events.On(FOCUS_INPUT_EVENT, () => cb());
}

/** Quit the whole app (same as tray → Quit). */
export function quitApp(): Promise<void> {
  return Application.Quit();
}

export type OverlayState = "off" | "passive" | "interactive";

/** Event the backend emits whenever the overlay state changes. */
export const OVERLAY_STATE_EVENT = "overlay:state";

const OVERLAY_STATES: readonly string[] = ["off", "passive", "interactive"];

/**
 * Subscribe to overlay state changes. Payloads that aren't one of the three
 * known states are ignored. Returns an unsubscribe fn.
 */
export function onOverlayState(cb: (state: OverlayState) => void): () => void {
  return Events.On(OVERLAY_STATE_EVENT, (ev: {data: unknown}) => {
    if (typeof ev.data === "string" && OVERLAY_STATES.includes(ev.data)) {
      cb(ev.data as OverlayState);
    }
  });
}
