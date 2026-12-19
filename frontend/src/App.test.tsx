import {render, screen, act, waitFor, fireEvent} from "@testing-library/react";
import {describe, it, expect, vi, beforeAll, beforeEach} from "vitest";
import App from "./App";
import {AppService} from "./lib/api-adapter";

// jsdom lacks BroadcastChannel — stub it globally and track instances
const channels: Array<{onmessage: ((e: MessageEvent) => void) | null}> = [];
let postShouldThrow = false;
beforeAll(() => {
  (globalThis as any).BroadcastChannel = class {
    postMessage = vi.fn(() => {
      if (postShouldThrow) throw new Error("broadcast failed");
    });
    close = vi.fn();
    onmessage: ((e: MessageEvent) => void) | null = null;
    constructor() {
      channels.push(this);
    }
  };
});

beforeEach(() => {
  channels.length = 0;
  postShouldThrow = false;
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
    SetAlwaysOnTop: vi.fn(),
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
    const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
    vi.mocked(AppService.GetSettings).mockRejectedValue(new Error("boom"));
    render(<App />);
    await waitFor(() => expect(warn).toHaveBeenCalled());
    expect(screen.getByText("Global hotkey: Ctrl+Shift+T")).toBeInTheDocument();
    warn.mockRestore();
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

  describe("pin button", () => {
    const getPin = () => screen.getByTitle("Toggle Always-on-Top");

    beforeEach(() => {
      vi.mocked(AppService.SetAlwaysOnTop).mockReset();
    });

    it("starts pressed when settings.alwaysOnTop is true", async () => {
      vi.mocked(AppService.GetSettings).mockResolvedValue({alwaysOnTop: true} as any);
      render(<App />);
      await waitFor(() => expect(getPin()).toHaveAttribute("aria-pressed", "true"));
    });

    it("calls SetAlwaysOnTop(true) and shows pinned on success", async () => {
      vi.mocked(AppService.GetSettings).mockResolvedValue({alwaysOnTop: false} as any);
      vi.mocked(AppService.SetAlwaysOnTop).mockResolvedValue(undefined);
      render(<App />);
      await waitFor(() => expect(AppService.GetSettings).toHaveBeenCalled());
      expect(getPin()).toHaveAttribute("aria-pressed", "false");

      await act(async () => {
        getPin().click();
      });
      expect(AppService.SetAlwaysOnTop).toHaveBeenCalledWith(true);
      await waitFor(() => expect(getPin()).toHaveAttribute("aria-pressed", "true"));
    });

    it("stays unpinned when SetAlwaysOnTop rejects", async () => {
      const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
      vi.mocked(AppService.GetSettings).mockResolvedValue({alwaysOnTop: false} as any);
      vi.mocked(AppService.SetAlwaysOnTop).mockRejectedValue(new Error("boom"));
      render(<App />);
      await waitFor(() => expect(AppService.GetSettings).toHaveBeenCalled());

      await act(async () => {
        getPin().click();
      });
      expect(AppService.SetAlwaysOnTop).toHaveBeenCalledWith(true);
      expect(getPin()).toHaveAttribute("aria-pressed", "false");
      expect(getPin()).not.toBeDisabled();
      expect(warn).toHaveBeenCalled();
      warn.mockRestore();
    });

    it("is disabled while the request is pending", async () => {
      vi.mocked(AppService.GetSettings).mockResolvedValue({alwaysOnTop: false} as any);
      let resolve!: () => void;
      vi.mocked(AppService.SetAlwaysOnTop).mockReturnValue(
        new Promise<void>((r) => {
          resolve = r;
        }) as any,
      );
      render(<App />);
      await waitFor(() => expect(AppService.GetSettings).toHaveBeenCalled());

      await act(async () => {
        getPin().click();
      });
      expect(getPin()).toBeDisabled();
      await act(async () => {
        getPin().click();
      });
      expect(AppService.SetAlwaysOnTop).toHaveBeenCalledTimes(1);

      await act(async () => {
        resolve();
      });
      await waitFor(() => expect(getPin()).not.toBeDisabled());
    });

    it("has an accessible name", async () => {
      vi.mocked(AppService.GetSettings).mockResolvedValue({alwaysOnTop: false} as any);
      render(<App />);
      await waitFor(() => expect(AppService.GetSettings).toHaveBeenCalled());
      expect(screen.getByRole("button", {name: "Always on top"})).toBeInTheDocument();
    });

    it("ignores a second click before React re-renders (guard does not rely on disabled)", async () => {
      vi.mocked(AppService.GetSettings).mockResolvedValue({alwaysOnTop: false} as any);
      let resolve!: () => void;
      vi.mocked(AppService.SetAlwaysOnTop).mockReturnValue(
        new Promise<void>((r) => {
          resolve = r;
        }) as any,
      );
      render(<App />);
      await waitFor(() => expect(AppService.GetSettings).toHaveBeenCalled());

      await act(async () => {
        fireEvent.click(getPin());
        fireEvent.click(getPin());
      });
      expect(AppService.SetAlwaysOnTop).toHaveBeenCalledTimes(1);

      await act(async () => {
        resolve();
      });
      await waitFor(() => expect(getPin()).not.toBeDisabled());
    });

    it("stays pinned when the broadcast throws", async () => {
      const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
      vi.mocked(AppService.GetSettings).mockResolvedValue({alwaysOnTop: false} as any);
      vi.mocked(AppService.SetAlwaysOnTop).mockResolvedValue(undefined);
      render(<App />);
      await waitFor(() => expect(AppService.GetSettings).toHaveBeenCalled());

      postShouldThrow = true;
      await act(async () => {
        getPin().click();
      });
      await waitFor(() => expect(getPin()).toHaveAttribute("aria-pressed", "true"));
      expect(getPin()).not.toBeDisabled();
      expect(warn).toHaveBeenCalled();
      warn.mockRestore();
    });

    it("does not let a stale settings reload overwrite a newer toggle", async () => {
      vi.mocked(AppService.GetSettings).mockResolvedValueOnce({alwaysOnTop: false} as any);
      vi.mocked(AppService.SetAlwaysOnTop).mockResolvedValue(undefined);
      render(<App />);
      await waitFor(() => expect(AppService.GetSettings).toHaveBeenCalledTimes(1));
      expect(getPin()).toHaveAttribute("aria-pressed", "false");

      // A settings-saved reload starts, but its response is held back.
      let resolveStale!: (v: unknown) => void;
      vi.mocked(AppService.GetSettings).mockReturnValueOnce(
        new Promise((r) => {
          resolveStale = r;
        }) as any,
      );
      await act(async () => {
        channels.forEach((c) => c.onmessage?.({data: {type: "settings-saved"}} as MessageEvent));
      });
      expect(AppService.GetSettings).toHaveBeenCalledTimes(2);

      // The user toggles the pin while that reload is in flight.
      await act(async () => {
        getPin().click();
      });
      await waitFor(() => expect(getPin()).toHaveAttribute("aria-pressed", "true"));

      // The stale reload finally answers with the pre-toggle value.
      await act(async () => {
        resolveStale({alwaysOnTop: false});
      });
      expect(getPin()).toHaveAttribute("aria-pressed", "true");
    });

    it("warns and keeps state when loading settings fails", async () => {
      const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
      vi.mocked(AppService.GetSettings).mockRejectedValue(new Error("boom"));
      render(<App />);
      await waitFor(() => expect(warn).toHaveBeenCalled());
      expect(getPin()).toHaveAttribute("aria-pressed", "false");
      warn.mockRestore();
    });

    it("broadcasts always-on-top-changed after a successful toggle", async () => {
      vi.mocked(AppService.GetSettings).mockResolvedValue({alwaysOnTop: false} as any);
      vi.mocked(AppService.SetAlwaysOnTop).mockResolvedValue(undefined);
      render(<App />);
      await waitFor(() => expect(AppService.GetSettings).toHaveBeenCalled());
      const before = channels.length;

      await act(async () => {
        getPin().click();
      });
      await waitFor(() => expect(getPin()).toHaveAttribute("aria-pressed", "true"));
      const posted = channels
        .slice(before)
        .flatMap((c) => (c as any).postMessage.mock.calls.map((call: unknown[]) => call[0]));
      expect(posted).toContainEqual({type: "always-on-top-changed", enabled: true});
    });

    it("re-syncs after a settings-saved message", async () => {
      vi.mocked(AppService.GetSettings).mockResolvedValue({alwaysOnTop: false} as any);
      render(<App />);
      await waitFor(() => expect(AppService.GetSettings).toHaveBeenCalled());
      expect(getPin()).toHaveAttribute("aria-pressed", "false");

      vi.mocked(AppService.GetSettings).mockResolvedValue({alwaysOnTop: true} as any);
      await act(async () => {
        channels.forEach((c) => c.onmessage?.({data: {type: "settings-saved"}} as MessageEvent));
      });
      await waitFor(() => expect(getPin()).toHaveAttribute("aria-pressed", "true"));
    });
  });
});
