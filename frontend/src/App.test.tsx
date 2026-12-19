import {render, screen} from "@testing-library/react";
import {describe, it, expect, vi, beforeAll} from "vitest";
import App from "./App";

// jsdom lacks BroadcastChannel — stub it globally
beforeAll(() => {
  (globalThis as any).BroadcastChannel = class {
    postMessage = vi.fn();
    close = vi.fn();
    onmessage: ((e: MessageEvent) => void) | null = null;
  };
});

vi.mock("./lib/api-adapter", () => ({
  onFocusInput: vi.fn(() => () => {}),
  AppService: {
    GetSettings: vi.fn(),
    UpdateSettings: vi.fn(),
    GetCharacters: vi.fn().mockResolvedValue([]),
    CreateCharacter: vi.fn(),
    UpdateCharacter: vi.fn(),
    DeleteCharacter: vi.fn(),
    AddVoiceExample: vi.fn(),
    RemoveVoiceExample: vi.fn(),
    UpdateVoiceExample: vi.fn(),
    GenerateVoiceExamples: vi.fn(),
    GenerateVoiceExamplesFromProfile: vi.fn(),
    GetHistory: vi.fn().mockResolvedValue([]),
    ClearHistory: vi.fn(),
    Translate: vi.fn(),
    GetQuickPhrases: vi.fn().mockResolvedValue([]),
    CreateQuickPhrase: vi.fn(),
    UpdateQuickPhrase: vi.fn(),
    DeleteQuickPhrase: vi.fn(),
    OpenSettingsWindow: vi.fn().mockResolvedValue(undefined),
    GetVersion: vi.fn().mockResolvedValue("dev"),
    CloseSettingsWindow: vi.fn().mockResolvedValue(undefined),
    OpenCharacterEditor: vi.fn().mockResolvedValue(undefined),
    CloseCharacterEditor: vi.fn().mockResolvedValue(undefined),
  },
}));

describe("App", () => {
  it("renders the RP Translator title in the titlebar", () => {
    render(<App />);
    expect(screen.getByText("RP Translator")).toBeInTheDocument();
  });

  it("renders the gear button", () => {
    render(<App />);
    expect(screen.getByLabelText("Open settings")).toBeInTheDocument();
  });
});
