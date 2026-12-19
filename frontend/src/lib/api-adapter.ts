/**
 * API Adapter — thin re-export layer for generated Wails bindings.
 * UI components import from here so Vitest can mock backend responses
 * without importing raw generated bindings directly.
 */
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

import {Events} from "@wailsio/runtime";

/** Custom event the backend emits after bringing the window to the front. */
export const FOCUS_INPUT_EVENT = "translate:focus-input";

/** Subscribe to the backend's "focus the input" signal. Returns an unsubscribe fn. */
export function onFocusInput(cb: () => void): () => void {
  return Events.On(FOCUS_INPUT_EVENT, () => cb());
}
