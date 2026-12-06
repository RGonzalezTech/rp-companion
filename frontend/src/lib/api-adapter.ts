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
