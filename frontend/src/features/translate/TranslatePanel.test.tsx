import {render, screen, waitFor} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {describe, it, expect, vi, beforeEach} from "vitest";
import TranslatePanel from "./TranslatePanel";
import {AppService} from "../../lib/api-adapter";

vi.mock("../../lib/api-adapter", () => ({
  AppService: {
    Translate: vi.fn(),
  },
}));

describe("TranslatePanel", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.useRealTimers();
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
