import {act, render, screen, waitFor} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {describe, it, expect, vi, beforeEach} from "vitest";
import TranslatePanel from "./TranslatePanel";
import {AppService, onFocusInput} from "../../lib/api-adapter";

vi.mock("../../lib/api-adapter", () => ({
  AppService: {
    Translate: vi.fn(),
  },
  onFocusInput: vi.fn(() => () => {}),
}));

describe("TranslatePanel", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.useRealTimers();
    vi.mocked(onFocusInput).mockImplementation(() => () => {});
  });

  it("focuses the textarea on mount", () => {
    render(<TranslatePanel selectedCharacterId={1} />);
    expect(screen.getByPlaceholderText(/enter text to translate/i)).toHaveFocus();
  });

  it("focuses and selects all input text when the focus-input signal fires", async () => {
    const user = userEvent.setup();
    let signal: () => void = () => {};
    vi.mocked(onFocusInput).mockImplementation((cb) => {
      signal = cb;
      return () => {};
    });
    render(<TranslatePanel selectedCharacterId={1} />);
    const textarea = screen.getByPlaceholderText(
      /enter text to translate/i,
    ) as HTMLTextAreaElement;
    await user.type(textarea, "Hello there");
    screen.getByRole("button", {name: /^\/em$/}).focus();
    expect(textarea).not.toHaveFocus();

    act(() => signal());

    expect(textarea).toHaveFocus();
    expect(textarea.selectionStart).toBe(0);
    expect(textarea.selectionEnd).toBe("Hello there".length);
  });

  it("defers the focus-input signal while translating and focuses when it ends", async () => {
    const user = userEvent.setup();
    let signal: () => void = () => {};
    vi.mocked(onFocusInput).mockImplementation((cb) => {
      signal = cb;
      return () => {};
    });
    let resolveTranslate: (v: unknown) => void = () => {};
    vi.mocked(AppService.Translate).mockReturnValue(
      new Promise((resolve) => {
        resolveTranslate = resolve;
      }) as any,
    );
    render(<TranslatePanel selectedCharacterId={1} />);
    const textarea = screen.getByPlaceholderText(
      /enter text to translate/i,
    ) as HTMLTextAreaElement;
    await user.type(textarea, "Hello there");
    await user.click(screen.getByRole("button", {name: /translate/i}));
    expect(textarea).toBeDisabled();
    expect(textarea).not.toHaveFocus();

    act(() => signal());
    expect(textarea).not.toHaveFocus();

    await act(async () => {
      resolveTranslate({translatedText: "Bonjour", isEmote: false});
    });

    await waitFor(() => expect(textarea).toHaveFocus());
    expect(textarea.selectionStart).toBe(0);
    expect(textarea.selectionEnd).toBe("Hello there".length);
  });

  it("does not grab focus when a translation ends without a focus-input signal", async () => {
    const user = userEvent.setup();
    let resolveTranslate: (v: unknown) => void = () => {};
    vi.mocked(AppService.Translate).mockReturnValue(
      new Promise((resolve) => {
        resolveTranslate = resolve;
      }) as any,
    );
    render(<TranslatePanel selectedCharacterId={1} />);
    const textarea = screen.getByPlaceholderText(/enter text to translate/i);
    await user.type(textarea, "Hello");
    await user.click(screen.getByRole("button", {name: /translate/i}));

    await act(async () => {
      resolveTranslate({translatedText: "Bonjour", isEmote: false});
    });

    expect(await screen.findByText("Bonjour")).toBeInTheDocument();
    expect(textarea).not.toHaveFocus();
  });

  it("unsubscribes from the focus-input signal on unmount", () => {
    const unsubscribe = vi.fn();
    vi.mocked(onFocusInput).mockImplementation(() => unsubscribe);
    const {unmount} = render(<TranslatePanel selectedCharacterId={1} />);
    expect(unsubscribe).not.toHaveBeenCalled();
    unmount();
    expect(unsubscribe).toHaveBeenCalledTimes(1);
  });

  it("disables translate button when no character selected", () => {
    render(<TranslatePanel selectedCharacterId={null} />);
    const btn = screen.getByRole("button", {name: /translate/i});
    expect(btn).toBeDisabled();
  });

  it("disables translate button when input is empty", () => {
    render(<TranslatePanel selectedCharacterId={1} />);
    const btn = screen.getByRole("button", {name: /translate/i});
    expect(btn).toBeDisabled();
  });

  it("enables translate button when character and input are present", async () => {
    const user = userEvent.setup();
    render(<TranslatePanel selectedCharacterId={1} />);
    const textarea = screen.getByPlaceholderText(/enter text to translate/i);
    await user.type(textarea, "Hello");
    const btn = screen.getByRole("button", {name: /translate/i});
    expect(btn).toBeEnabled();
  });

  it("triggers translate on Ctrl+Enter when input is valid", async () => {
    const user = userEvent.setup();
    const result = {translatedText: "Olá", isEmote: false};
    vi.mocked(AppService.Translate).mockResolvedValue(result as any);

    render(<TranslatePanel selectedCharacterId={1} />);
    const textarea = screen.getByPlaceholderText(/enter text to translate/i);
    await user.type(textarea, "Hello");
    textarea.focus();
    await user.keyboard("{Control>}{Enter}{/Control}");

    await waitFor(() => {
      expect(AppService.Translate).toHaveBeenCalledWith(1, "Hello");
    });
  });

  it("shows translated result after successful translate", async () => {
    const user = userEvent.setup();
    const result = {translatedText: "Bonjour le monde", isEmote: false};
    vi.mocked(AppService.Translate).mockResolvedValue(result as any);

    render(<TranslatePanel selectedCharacterId={1} />);
    const textarea = screen.getByPlaceholderText(/enter text to translate/i);
    await user.type(textarea, "Hello world");
    await user.click(screen.getByRole("button", {name: /translate/i}));

    await waitFor(() => {
      expect(screen.getByText("Bonjour le monde")).toBeInTheDocument();
    });
  });

  it("shows loading spinner during translation", async () => {
    const user = userEvent.setup();
    // Never resolve to show loading
    vi.mocked(AppService.Translate).mockReturnValue(
      new Promise(() => {}) as any,
    );

    render(<TranslatePanel selectedCharacterId={1} />);
    const textarea = screen.getByPlaceholderText(/enter text to translate/i);
    await user.type(textarea, "Hello");
    await user.click(screen.getByRole("button", {name: /translate/i}));

    expect(screen.getByRole("status")).toBeInTheDocument();
  });

  it("shows error message on translation failure", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.Translate).mockRejectedValue(new Error("API error"));

    render(<TranslatePanel selectedCharacterId={1} />);
    const textarea = screen.getByPlaceholderText(/enter text to translate/i);
    await user.type(textarea, "Hello");
    await user.click(screen.getByRole("button", {name: /translate/i}));

    await waitFor(() => {
      expect(screen.getByText(/translation failed/i)).toBeInTheDocument();
    });
  });

  it("tells the user to add a key when translate fails without one", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.Translate).mockRejectedValue(
      new Error("translate: API key required"),
    );
    render(<TranslatePanel selectedCharacterId={1} />);
    await user.type(screen.getByPlaceholderText(/enter text to translate/i), "Hello");
    await user.click(screen.getByRole("button", {name: /translate/i}));
    expect(
      await screen.findByText("Add your API key in Settings (the gear icon) first."),
    ).toBeInTheDocument();
  });

  it("tells the user to add a key when a quick phrase fails without one", async () => {
    vi.mocked(AppService.Translate).mockRejectedValue(
      new Error("translate: API key required"),
    );
    render(<TranslatePanel selectedCharacterId={1} quickPhrase="1::Hello" />);
    expect(
      await screen.findByText("Add your API key in Settings (the gear icon) first."),
    ).toBeInTheDocument();
  });

  it("keeps the generic message when a quick phrase fails for another reason", async () => {
    vi.mocked(AppService.Translate).mockRejectedValue(new Error("API error"));
    render(<TranslatePanel selectedCharacterId={1} quickPhrase="1::Hello" />);
    expect(
      await screen.findByText("Translation failed. Please try again."),
    ).toBeInTheDocument();
  });

  it("copies result to clipboard and shows 'Copied!' toast", async () => {
    const user = userEvent.setup();
    const result = {translatedText: "Hola", isEmote: false};
    vi.mocked(AppService.Translate).mockResolvedValue(result as any);

    render(<TranslatePanel selectedCharacterId={1} />);
    const textarea = screen.getByPlaceholderText(/enter text to translate/i);
    await user.type(textarea, "Hello");
    await user.click(screen.getByRole("button", {name: /translate/i}));

    await waitFor(() => {
      expect(screen.getByText("Hola")).toBeInTheDocument();
    });

    await user.click(screen.getByRole("button", {name: /copy/i}));
    expect(screen.getByText("Copied!")).toBeInTheDocument();

    // Toast should disappear after 1.5s
    await waitFor(
      () => {
        expect(screen.queryByText("Copied!")).not.toBeInTheDocument();
      },
      {timeout: 2000},
    );
  });

  it("shows emote badge when input starts with /em", async () => {
    const user = userEvent.setup();
    const result = {translatedText: "Thrall waves", isEmote: true};
    vi.mocked(AppService.Translate).mockResolvedValue(result as any);

    render(<TranslatePanel selectedCharacterId={1} />);
    const textarea = screen.getByPlaceholderText(/enter text to translate/i);
    await user.type(textarea, "/em waves at the crowd");
    await user.click(screen.getByRole("button", {name: /translate/i}));

    await waitFor(() => {
      expect(screen.getByText("Thrall waves")).toBeInTheDocument();
    });
    expect(screen.getByText("Emote")).toBeInTheDocument();
  });

  it("shows emote badge when input starts with /me", async () => {
    const user = userEvent.setup();
    const result = {translatedText: "/me smiles warmly", isEmote: true};
    vi.mocked(AppService.Translate).mockResolvedValue(result as any);

    render(<TranslatePanel selectedCharacterId={1} />);
    const textarea = screen.getByPlaceholderText(/enter text to translate/i);
    await user.type(textarea, "/me smiles warmly");
    await user.click(screen.getByRole("button", {name: /translate/i}));

    await waitFor(() => {
      expect(screen.getByText("Emote")).toBeInTheDocument();
    });
  });
});
