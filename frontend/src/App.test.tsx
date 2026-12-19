import {render, screen, act, waitFor} from "@testing-library/react";
import {describe, it, expect, vi, beforeAll, beforeEach} from "vitest";
import App from "./App";
import {AppService} from "./lib/api-adapter";

// jsdom lacks BroadcastChannel — stub it globally and track instances
const channels: Array<{onmessage: ((e: MessageEvent) => void) | null}> = [];
beforeAll(() => {
  (globalThis as any).BroadcastChannel = class {
    postMessage = vi.fn();
    close = vi.fn();
    onmessage: ((e: MessageEvent) => void) | null = null;
    constructor() {
      channels.push(this);
    }
  };
});

beforeEach(() => {
  channels.length = 0;
  vi.mocked(AppService.GetSettings).mockReset();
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

  it("shows the default hotkey until settings load", () => {
    vi.mocked(AppService.GetSettings).mockReturnValue(new Promise(() => {}) as any);
    render(<App />);
    expect(screen.getByText("Global hotkey: Ctrl+Shift+T")).toBeInTheDocument();
  });

  it("shows the configured hotkey in the status bar", async () => {
    vi.mocked(AppService.GetSettings).mockResolvedValue({hotkey: "Alt+F9"} as any);
    render(<App />);
    expect(await screen.findByText("Global hotkey: Alt+F9")).toBeInTheDocument();
  });

  it("keeps the default hotkey when GetSettings fails", async () => {
    vi.mocked(AppService.GetSettings).mockRejectedValue(new Error("boom"));
    render(<App />);
    await waitFor(() => expect(AppService.GetSettings).toHaveBeenCalled());
    expect(screen.getByText("Global hotkey: Ctrl+Shift+T")).toBeInTheDocument();
  });

  it("re-fetches the hotkey after a settings-saved message", async () => {
    vi.mocked(AppService.GetSettings).mockResolvedValue({hotkey: "Alt+F9"} as any);
    render(<App />);
    await screen.findByText("Global hotkey: Alt+F9");

    vi.mocked(AppService.GetSettings).mockResolvedValue({hotkey: "Ctrl+Win+Space"} as any);
    await act(async () => {
      channels.forEach((c) => c.onmessage?.({data: {type: "settings-saved"}} as MessageEvent));
    });
    expect(await screen.findByText("Global hotkey: Ctrl+Win+Space")).toBeInTheDocument();
  });
});
