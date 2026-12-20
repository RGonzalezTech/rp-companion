import {render, screen, waitFor, fireEvent, act} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {describe, it, expect, vi, beforeEach, afterEach} from "vitest";
import SettingsPage from "./SettingsPage";
import {AppService} from "../../lib/api-adapter";

vi.mock("../../lib/api-adapter", () => ({
  AppService: {
    GetSettings: vi.fn(),
    UpdateSettings: vi.fn(),
  },
}));

const defaultSettings = {
  llmProvider: "openrouter",
  llmBaseUrl: "https://openrouter.ai/api/v1",
  llmApiKey: "",
  llmModel: "openai/gpt-4o-mini",
  llmTemperature: 0.7,
  llmMaxTokens: 256,
  hotkey: "Ctrl+Shift+T",
  alwaysOnTop: false,
  overlayMode: false,
  apiBaseUrl: "",
  autoStart: false,
  logLevel: "info",
};

describe("SettingsPage", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("renders the settings panel title", async () => {
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    render(<SettingsPage />);
    expect(await screen.findByText("Interface Options")).toBeInTheDocument();
  });

  it("renders LLM provider field with presets", async () => {
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    render(<SettingsPage />);
    const select = await screen.findByLabelText("Provider");
    expect(select).toBeInTheDocument();
    expect(screen.getByText("OpenRouter")).toBeInTheDocument();
  });

  it("shows loaded settings values", async () => {
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    render(<SettingsPage />);
    const modelInput = await screen.findByLabelText("Model");
    expect(modelInput).toHaveValue("openai/gpt-4o-mini");
  });

  it("renders API key field as password type", async () => {
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    render(<SettingsPage />);
    const keyInput = await screen.findByLabelText("API Key");
    expect(keyInput).toHaveAttribute("type", "password");
  });

  it("renders temperature slider", async () => {
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    render(<SettingsPage />);
    const slider = await screen.findByLabelText(/Temperature/);
    expect(slider).toBeInTheDocument();
    expect(slider).toHaveAttribute("type", "range");
  });

  it("renders max tokens number input", async () => {
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    render(<SettingsPage />);
    const input = await screen.findByLabelText("Max Tokens");
    expect(input).toBeInTheDocument();
    expect(input).toHaveAttribute("type", "number");
  });

  it("renders save button", async () => {
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    render(<SettingsPage />);
    expect(await screen.findByRole("button", {name: /save/i})).toBeInTheDocument();
  });

  it("saves settings and shows success feedback", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    vi.mocked(AppService.UpdateSettings).mockResolvedValue(undefined);
    render(<SettingsPage />);
    await screen.findByLabelText("Model");

    const saveBtn = screen.getByRole("button", {name: /save/i});
    await user.click(saveBtn);

    await waitFor(() => {
      expect(AppService.UpdateSettings).toHaveBeenCalled();
    });
    expect(await screen.findByText(/saved/i)).toBeInTheDocument();
  });

  it("shows a plain error message without a RuntimeError prefix", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    vi.mocked(AppService.UpdateSettings).mockRejectedValue(new Error("RuntimeError: disk full"));
    render(<SettingsPage />);

    await user.click(await screen.findByRole("button", {name: /save/i}));

    expect(await screen.findByText("Save error: disk full")).toBeInTheDocument();
    expect(screen.getByLabelText("Translation Hotkey")).toHaveValue("Ctrl+Shift+T");
  });

  it("shows error feedback on save failure", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    vi.mocked(AppService.UpdateSettings).mockRejectedValue(new Error("Save failed"));
    render(<SettingsPage />);

    const saveBtn = await screen.findByRole("button", {name: /save/i});
    await user.click(saveBtn);

    expect(await screen.findByText(/error/i)).toBeInTheDocument();
  });

  it("has a close button", async () => {
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    render(<SettingsPage />);
    expect(await screen.findByRole("button", {name: /close/i})).toBeInTheDocument();
  });

  it("calls onClose when close is clicked", async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    render(<SettingsPage onClose={onClose} />);
    const closeBtn = await screen.findByLabelText("Close settings");
    await user.click(closeBtn);
    expect(onClose).toHaveBeenCalled();
  });

  it("renders always-on-top toggle", async () => {
    vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
    render(<SettingsPage />);
    expect(await screen.findByLabelText("Always on Top")).toBeInTheDocument();
  });

  describe("overlay mode", () => {
    it("reflects overlayMode from settings", async () => {
      vi.mocked(AppService.GetSettings).mockResolvedValue({...defaultSettings, overlayMode: true});
      render(<SettingsPage />);
      expect(await screen.findByLabelText("Overlay mode")).toBeChecked();
    });

    it("saves overlayMode when toggled", async () => {
      const user = userEvent.setup();
      vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
      vi.mocked(AppService.UpdateSettings).mockResolvedValue(undefined);
      render(<SettingsPage />);
      await user.click(await screen.findByLabelText("Overlay mode"));
      await user.click(screen.getByRole("button", {name: /save/i}));
      await waitFor(() => {
        expect(AppService.UpdateSettings).toHaveBeenCalledWith(
          expect.objectContaining({overlayMode: true}),
        );
      });
    });

    it("shows the windowed/borderless hint", async () => {
      vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
      render(<SettingsPage />);
      expect(
        await screen.findByText(
          "Only works when WoW runs windowed or borderless, not exclusive fullscreen.",
        ),
      ).toBeInTheDocument();
    });
  });

  it("updates provider preset and base URL when changed", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetSettings).mockResolvedValue({
      ...defaultSettings,
      llmProvider: "openrouter",
      llmBaseUrl: "https://openrouter.ai/api/v1",
    });
    render(<SettingsPage />);
    const providerSelect = await screen.findByLabelText("Provider");
    await user.selectOptions(providerSelect, "OpenAI");
    const baseUrlInput = screen.getByLabelText("Base URL");
    expect(baseUrlInput).toHaveValue("https://api.openai.com/v1");
  });

  describe("hotkey capture", () => {
    async function openCapture() {
      const user = userEvent.setup();
      vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
      render(<SettingsPage />);
      await screen.findByLabelText("Model");
      await user.click(screen.getByRole("button", {name: /configure/i}));
      return user;
    }
    const press = (init: KeyboardEventInit) => fireEvent.keyDown(window, init);

    it("captures Ctrl+Shift+K from event.code and closes the dialog", async () => {
      await openCapture();
      expect(screen.getByText(/press esc to cancel/i)).toBeInTheDocument();
      press({code: "KeyK", ctrlKey: true, shiftKey: true});
      expect(screen.getByLabelText("Translation Hotkey")).toHaveValue("Ctrl+Shift+K");
      expect(screen.queryByText(/press esc to cancel/i)).not.toBeInTheDocument();
    });

    it("keeps capturing while only modifiers are held", async () => {
      await openCapture();
      press({code: "ControlLeft", ctrlKey: true});
      expect(screen.getByText(/press esc to cancel/i)).toBeInTheDocument();
      expect(screen.getByLabelText("Translation Hotkey")).toHaveValue("Ctrl+Shift+T");
    });

    it("Escape cancels and keeps the old value", async () => {
      await openCapture();
      press({code: "Escape"});
      expect(screen.queryByText(/press esc to cancel/i)).not.toBeInTheDocument();
      expect(screen.getByLabelText("Translation Hotkey")).toHaveValue("Ctrl+Shift+T");
    });

    it("shows an alert for a bare letter and stays open", async () => {
      await openCapture();
      press({code: "KeyT"});
      expect(await screen.findByRole("alert")).toHaveTextContent(
        "Add Ctrl, Alt or Win (Shift alone isn't enough)",
      );
      expect(screen.getByText(/press esc to cancel/i)).toBeInTheDocument();
      expect(screen.getByLabelText("Translation Hotkey")).toHaveValue("Ctrl+Shift+T");
    });

    it("saved message mentions the new hotkey and broadcasts settings-saved", async () => {
      const post = vi.fn();
      const close = vi.fn();
      class FakeBC {
        constructor(public name: string) {
          channels.push(name);
        }
        postMessage = post;
        close = close;
      }
      const channels: string[] = [];
      vi.stubGlobal("BroadcastChannel", FakeBC);
      try {
        const user = await openCapture();
        vi.mocked(AppService.UpdateSettings).mockResolvedValue(undefined);
        press({code: "KeyK", ctrlKey: true, shiftKey: true});
        await user.click(screen.getByRole("button", {name: /^save$/i}));
        expect(
          await screen.findByText("Settings saved — hotkey is now Ctrl+Shift+K"),
        ).toBeInTheDocument();
        // One long-lived listener (pin sync) plus the short-lived save poster.
        expect(channels).toEqual(["rp-companion", "rp-companion"]);
        expect(post).toHaveBeenCalledWith({type: "settings-saved"});
      } finally {
        vi.unstubAllGlobals();
      }
    });

    it("still reports success when broadcasting settings-saved fails", async () => {
      class ThrowingBC {
        constructor(public name: string) {}
        postMessage() {
          throw new Error("DataCloneError");
        }
        close() {}
      }
      vi.stubGlobal("BroadcastChannel", ThrowingBC);
      const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
      try {
        const user = await openCapture();
        vi.mocked(AppService.UpdateSettings).mockResolvedValue(undefined);
        press({code: "KeyK", ctrlKey: true, shiftKey: true});
        await user.click(screen.getByRole("button", {name: /^save$/i}));
        expect(
          await screen.findByText("Settings saved — hotkey is now Ctrl+Shift+K"),
        ).toBeInTheDocument();
        expect(screen.queryByText(/save error/i)).not.toBeInTheDocument();
        expect(warn).toHaveBeenCalled();
      } finally {
        warn.mockRestore();
        vi.unstubAllGlobals();
      }
    });

    it("treats an overlay-apply failure as saved: keeps the hotkey, broadcasts, shows the message", async () => {
      const post = vi.fn();
      class FakeBC {
        constructor(public name: string) {}
        postMessage = post;
        close() {}
      }
      vi.stubGlobal("BroadcastChannel", FakeBC);
      try {
        const user = await openCapture();
        vi.mocked(AppService.UpdateSettings).mockRejectedValue(
          new Error("RuntimeError: settings saved, but overlay mode could not be applied: no window"),
        );
        press({code: "KeyK", ctrlKey: true, shiftKey: true});
        await user.click(screen.getByRole("button", {name: /^save$/i}));
        const toast = await screen.findByText(
          "settings saved, but overlay mode could not be applied: no window",
        );
        expect(toast).toHaveClass("toast-inline", "error");
        expect(screen.queryByText(/save error/i)).not.toBeInTheDocument();
        expect(screen.getByLabelText("Translation Hotkey")).toHaveValue("Ctrl+Shift+K");
        expect(post).toHaveBeenCalledWith({type: "settings-saved"});
      } finally {
        vi.unstubAllGlobals();
      }
    });

    it("reverts the hotkey field to the saved value when the save fails", async () => {
      const user = await openCapture();
      vi.mocked(AppService.UpdateSettings).mockRejectedValue(
        new Error('hotkey "Ctrl+Shift+K" could not be registered'),
      );
      press({code: "KeyK", ctrlKey: true, shiftKey: true});
      expect(screen.getByLabelText("Translation Hotkey")).toHaveValue("Ctrl+Shift+K");
      await user.click(screen.getByRole("button", {name: /^save$/i}));
      expect(
        await screen.findByText(
          'Save error: hotkey "Ctrl+Shift+K" could not be registered — hotkey reverted to Ctrl+Shift+T',
        ),
      ).toBeInTheDocument();
      expect(screen.getByLabelText("Translation Hotkey")).toHaveValue("Ctrl+Shift+T");

      // A later save of other settings sends the saved hotkey, not the failed one.
      vi.mocked(AppService.UpdateSettings).mockResolvedValue(undefined);
      await user.click(screen.getByRole("button", {name: /^save$/i}));
      expect(await screen.findByText("Settings saved")).toBeInTheDocument();
      expect(vi.mocked(AppService.UpdateSettings).mock.lastCall?.[0].hotkey).toBe("Ctrl+Shift+T");
    });

    it("clears footer feedback when hotkey capture starts", async () => {
      const user = userEvent.setup();
      vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
      vi.mocked(AppService.UpdateSettings).mockResolvedValue(undefined);
      render(<SettingsPage />);
      await screen.findByLabelText("Model");
      await user.click(screen.getByRole("button", {name: /^save$/i}));
      expect(await screen.findByText("Settings saved")).toBeInTheDocument();
      await user.click(screen.getByRole("button", {name: /configure/i}));
      expect(screen.queryByText("Settings saved")).not.toBeInTheDocument();
    });

    it("shows the backend message when the hotkey cannot be registered", async () => {
      const user = await openCapture();
      vi.mocked(AppService.UpdateSettings).mockRejectedValue(
        new Error('hotkey "Ctrl+Shift+K" could not be registered'),
      );
      press({code: "KeyK", ctrlKey: true, shiftKey: true});
      await user.click(screen.getByRole("button", {name: /^save$/i}));
      expect(await screen.findByText(/Save error:.*could not be registered/)).toBeInTheDocument();
    });
  });

  describe("always-on-top sync", () => {
    const instances: FakeBC[] = [];
    class FakeBC {
      onmessage: ((e: {data: unknown}) => void) | null = null;
      close = vi.fn();
      postMessage = vi.fn();
      constructor(public name: string) {
        instances.push(this);
      }
    }

    beforeEach(() => {
      instances.length = 0;
      vi.stubGlobal("BroadcastChannel", FakeBC);
    });
    afterEach(() => {
      vi.unstubAllGlobals();
    });

    const listener = () => instances.find((c) => c.onmessage !== null)!;
    const deliver = (data: unknown) => act(() => listener().onmessage?.({data}));

    it("always-on-top-changed updates the checkbox without touching other edits", async () => {
      const user = userEvent.setup();
      vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
      render(<SettingsPage />);
      const model = await screen.findByLabelText("Model");
      await user.clear(model);
      await user.type(model, "my/model");

      deliver({type: "always-on-top-changed", enabled: true});

      expect(screen.getByLabelText("Always on Top")).toBeChecked();
      expect(screen.getByLabelText("Model")).toHaveValue("my/model");
      expect(listener().name).toBe("rp-companion");
    });

    it("save after pin change sends alwaysOnTop true", async () => {
      const user = userEvent.setup();
      vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
      vi.mocked(AppService.UpdateSettings).mockResolvedValue(undefined);
      render(<SettingsPage />);
      await screen.findByLabelText("Model");

      deliver({type: "always-on-top-changed", enabled: true});
      await user.click(screen.getByRole("button", {name: /^save$/i}));

      await waitFor(() => expect(AppService.UpdateSettings).toHaveBeenCalled());
      expect(vi.mocked(AppService.UpdateSettings).mock.lastCall?.[0].alwaysOnTop).toBe(true);
    });

    it("ignores other message types and non-boolean enabled", async () => {
      vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
      render(<SettingsPage />);
      await screen.findByLabelText("Model");

      deliver({type: "settings-saved"});
      deliver({type: "always-on-top-changed", enabled: "yes"});
      deliver(null);

      expect(screen.getByLabelText("Always on Top")).not.toBeChecked();
    });

    it("closes its channel on unmount", async () => {
      vi.mocked(AppService.GetSettings).mockResolvedValue(defaultSettings);
      const {unmount} = render(<SettingsPage />);
      await screen.findByLabelText("Model");
      const channel = listener();
      expect(channel.close).not.toHaveBeenCalled();
      unmount();
      expect(channel.close).toHaveBeenCalled();
    });
  });
});
