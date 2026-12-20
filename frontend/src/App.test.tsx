import {render, screen, act, waitFor, fireEvent} from "@testing-library/react";
import {describe, it, expect, vi, beforeAll, beforeEach} from "vitest";
import App from "./App";
import {AppService, onOverlayState, quitApp} from "./lib/api-adapter";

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
  vi.mocked(AppService.GetOverlayState).mockReset().mockResolvedValue("off");
  vi.mocked(AppService.DismissOverlay).mockReset().mockResolvedValue(undefined);
  vi.mocked(onOverlayState).mockClear();
  vi.mocked(quitApp).mockReset().mockResolvedValue(undefined);
});

vi.mock("./lib/api-adapter", () => ({
  onFocusInput: vi.fn(() => () => {}),
  onOverlayState: vi.fn(() => () => {}),
  quitApp: vi.fn().mockResolvedValue(undefined),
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
    GetOverlayState: vi.fn().mockResolvedValue("off"),
    DismissOverlay: vi.fn().mockResolvedValue(undefined),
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
  describe("overlay mode", () => {
    const appWindow = () => document.querySelector(".app-window") as HTMLElement;
    const pushOverlay = async (state: "off" | "passive" | "interactive") => {
      const cb = vi.mocked(onOverlayState).mock.calls[0][0];
      await act(async () => {
        cb(state);
      });
    };
    const esc = (target: Element | Window = window) =>
      fireEvent.keyDown(target, {key: "Escape"});

    beforeEach(() => {
      vi.mocked(AppService.GetSettings).mockResolvedValue({alwaysOnTop: false} as any);
      vi.mocked(AppService.GetCharacters).mockResolvedValue([]);
    });

    it("applies the initial state from GetOverlayState", async () => {
      vi.mocked(AppService.GetOverlayState).mockResolvedValue("passive");
      render(<App />);
      await waitFor(() => expect(appWindow()).toHaveClass("overlay-passive"));
    });

    it("follows pushed overlay states", async () => {
      render(<App />);
      await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
      await pushOverlay("passive");
      expect(appWindow()).toHaveClass("overlay-passive");
      await pushOverlay("interactive");
      expect(appWindow()).toHaveClass("overlay-interactive");
      expect(appWindow()).not.toHaveClass("overlay-passive");
      await pushOverlay("off");
      expect(appWindow()).not.toHaveClass("overlay-passive");
      expect(appWindow()).not.toHaveClass("overlay-interactive");
    });

    it("unsubscribes on unmount", async () => {
      const unsub = vi.fn();
      vi.mocked(onOverlayState).mockReturnValueOnce(unsub);
      const {unmount} = render(<App />);
      await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
      unmount();
      expect(unsub).toHaveBeenCalled();
    });

    it("Esc while interactive calls DismissOverlay once", async () => {
      render(<App />);
      await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
      await pushOverlay("interactive");
      esc();
      expect(AppService.DismissOverlay).toHaveBeenCalledTimes(1);
    });

    it("Esc while off or passive does not call DismissOverlay", async () => {
      render(<App />);
      await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
      esc();
      await pushOverlay("passive");
      esc();
      expect(AppService.DismissOverlay).not.toHaveBeenCalled();
    });

    it("other keys do not dismiss", async () => {
      render(<App />);
      await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
      await pushOverlay("interactive");
      fireEvent.keyDown(window, {key: "Enter"});
      expect(AppService.DismissOverlay).not.toHaveBeenCalled();
    });

    it("Esc that closes the character dropdown does not dismiss", async () => {
      vi.mocked(AppService.GetCharacters).mockResolvedValue([
        {id: 1, name: "Thrall", class: "Shaman"},
      ] as any);
      render(<App />);
      await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
      await pushOverlay("interactive");

      fireEvent.click(await screen.findByRole("button", {expanded: false, name: /thrall|select/i}));
      const option = await screen.findByRole("option");
      esc(option);
      expect(screen.queryByRole("option")).not.toBeInTheDocument();
      expect(AppService.DismissOverlay).not.toHaveBeenCalled();

      // dropdown closed: the next Esc dismisses
      esc();
      expect(AppService.DismissOverlay).toHaveBeenCalledTimes(1);
    });

    it("a completed translation does not dismiss", async () => {
      vi.mocked(AppService.GetCharacters).mockResolvedValue([
        {id: 1, name: "Thrall", class: "Shaman"},
      ] as any);
      vi.mocked(AppService.Translate).mockResolvedValue({
        translatedText: "For the Horde",
        isEmote: false,
      } as any);
      render(<App />);
      await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
      await pushOverlay("interactive");

      fireEvent.click(await screen.findByRole("button", {expanded: false, name: /thrall|select/i}));
      fireEvent.click(await screen.findByRole("option"));
      fireEvent.change(screen.getByPlaceholderText("Enter text to translate…"), {
        target: {value: "hello"},
      });
      await act(async () => {
        fireEvent.click(screen.getByRole("button", {name: "Translate"}));
      });
      await waitFor(() => expect(AppService.Translate).toHaveBeenCalled());
      await screen.findByText("For the Horde");
      expect(AppService.DismissOverlay).not.toHaveBeenCalled();
      expect(appWindow()).toHaveClass("overlay-interactive");
    });

    it("renders the pin button only while off", async () => {
      render(<App />);
      await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
      expect(screen.getByTitle("Toggle Always-on-Top")).toBeInTheDocument();
      await pushOverlay("passive");
      expect(screen.queryByTitle("Toggle Always-on-Top")).not.toBeInTheDocument();
      await pushOverlay("interactive");
      expect(screen.queryByTitle("Toggle Always-on-Top")).not.toBeInTheDocument();
      await pushOverlay("off");
      expect(screen.getByTitle("Toggle Always-on-Top")).toBeInTheDocument();
    });

    describe("quit button", () => {
      const quitBtn = () => screen.queryByRole("button", {name: "Quit RP Companion"});

      it("is hidden while overlay is off", async () => {
        render(<App />);
        await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
        expect(quitBtn()).not.toBeInTheDocument();
      });

      it("is shown while passive", async () => {
        render(<App />);
        await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
        await pushOverlay("passive");
        expect(quitBtn()).toBeInTheDocument();
        expect(quitBtn()).toHaveAttribute("title", "Quit");
      });

      it("is shown while interactive", async () => {
        render(<App />);
        await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
        await pushOverlay("interactive");
        expect(quitBtn()).toBeInTheDocument();
      });

      it("is hidden again after overlay turns off", async () => {
        render(<App />);
        await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
        await pushOverlay("interactive");
        expect(quitBtn()).toBeInTheDocument();
        await pushOverlay("off");
        expect(quitBtn()).not.toBeInTheDocument();
      });

      it("calls quitApp once when clicked", async () => {
        render(<App />);
        await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
        await pushOverlay("interactive");
        await act(async () => {
          fireEvent.click(quitBtn()!);
        });
        expect(quitApp).toHaveBeenCalledTimes(1);
      });

      it("survives a rejected quitApp", async () => {
        const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
        try {
          vi.mocked(quitApp).mockRejectedValueOnce(new Error("quit failed"));
          render(<App />);
          await waitFor(() => expect(onOverlayState).toHaveBeenCalled());
          await pushOverlay("interactive");
          await act(async () => {
            fireEvent.click(quitBtn()!);
          });
          expect(quitApp).toHaveBeenCalledTimes(1);
          await waitFor(() => expect(warn).toHaveBeenCalled());
          expect(quitBtn()).toBeInTheDocument();
        } finally {
          warn.mockRestore();
        }
      });
    });

    it("the settings window neither subscribes nor dismisses", async () => {
      window.history.pushState({}, "", "/?window=settings");
      try {
        vi.mocked(AppService.GetSettings).mockResolvedValue({} as any);
        render(<App />);
        await waitFor(() => expect(AppService.GetSettings).toHaveBeenCalled());
        esc();
        expect(onOverlayState).not.toHaveBeenCalled();
        expect(AppService.GetOverlayState).not.toHaveBeenCalled();
        expect(AppService.DismissOverlay).not.toHaveBeenCalled();
        expect(appWindow().className).not.toMatch(/overlay-/);
      } finally {
        window.history.pushState({}, "", "/");
      }
    });
  });
});
