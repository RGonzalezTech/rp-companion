import {render, screen, waitFor} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {describe, it, expect, vi, beforeEach} from "vitest";
import HistoryList from "./HistoryList";
import {AppService} from "../../lib/api-adapter";

vi.mock("../../lib/api-adapter", () => ({
  AppService: {
    GetHistory: vi.fn(),
    ClearHistory: vi.fn(),
  },
}));

const makeEntry = (overrides: Partial<{
  id: number; characterId: number | null; characterName: string;
  originalText: string; translatedText: string; createdAt: string;
}> = {}) => ({
  id: 1,
  characterId: 1,
  characterName: "Thrall",
  originalText: "Hello",
  translatedText: "Lok'tar",
  createdAt: "2025-12-05T12:00:00Z",
  ...overrides,
});

describe("HistoryList", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("shows section label with count badge", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1}),
    ]);
    render(<HistoryList />);
    await waitFor(() => {
      expect(screen.getByText(/Chat Log History/)).toBeInTheDocument();
    });
    expect(screen.getByText(/\(1\)/)).toBeInTheDocument();
  });

  it("shows count badge of 0 when empty", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([]);
    render(<HistoryList />);
    await waitFor(() => {
      expect(screen.getByText(/Chat Log History/)).toBeInTheDocument();
    });
    expect(screen.getByText(/\(0\)/)).toBeInTheDocument();
  });

  it("shows 'No history yet' when empty", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([]);
    render(<HistoryList />);
    await waitFor(() => {
      expect(screen.getByText("No history yet")).toBeInTheDocument();
    });
  });

  it("renders history entries newest first", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 2, originalText: "Goodbye", characterName: "Jaina", createdAt: "2025-12-05T12:00:00Z"}),
      makeEntry({id: 1, originalText: "Hello", characterName: "Thrall", createdAt: "2025-12-05T11:00:00Z"}),
    ]);
    render(<HistoryList />);

    expect(await screen.findByText(/Goodbye/)).toBeInTheDocument();
    expect(screen.getByText(/Hello/)).toBeInTheDocument();

    const rows = document.querySelectorAll(".history-row");
    expect(rows.length).toBe(2);
    expect(rows[0].textContent).toContain("Goodbye");
    expect(rows[1].textContent).toContain("Hello");
  });

  it("displays timestamp in HH:MM format", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1, createdAt: "2025-12-05T14:30:00Z"}),
    ]);
    render(<HistoryList />);

    const prefix = await screen.findByText(/^\[\d{2}:\d{2}\]/);
    expect(prefix).toBeInTheDocument();
  });

  it("shows character name and arrow between original and translated", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1, characterName: "Thrall", originalText: "Hi", translatedText: "Lok"}),
    ]);
    render(<HistoryList />);

    expect(await screen.findByText(/Thrall/)).toBeInTheDocument();
    expect(screen.getByText("\u2192")).toBeInTheDocument();
    const row = document.querySelector(".history-row");
    expect(row!.textContent).toContain("Hi");
    expect(row!.textContent).toContain("Lok");
  });

  it("renders emote lines in orange italic", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1, characterName: "Thrall", originalText: "/em waves", translatedText: "/em waves"}),
    ]);
    render(<HistoryList />);

    await waitFor(() => {
      const emoteSpan = document.querySelector(".history-row span") as HTMLSpanElement | null;
      expect(emoteSpan).not.toBeNull();
      expect(emoteSpan!.style.color).toBe("rgb(255, 128, 64)");
      expect(emoteSpan!.style.fontStyle).toBe("italic");
    });
  });

  it("shows full text in tooltip on hover", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1, originalText: "Hello world", translatedText: "Lok'tar ogar"}),
    ]);
    render(<HistoryList />);

    await waitFor(() => {
      const row = document.querySelector(".history-row");
      expect(row).not.toBeNull();
      expect(row!.getAttribute("title")).toBe("Hello world \u2192 Lok'tar ogar");
    });
  });

  it("shows 'Clear' button that triggers confirmation", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1, characterName: "Thrall"}),
    ]);
    window.confirm = vi.fn().mockReturnValue(true);
    vi.mocked(AppService.ClearHistory).mockResolvedValue(undefined);

    render(<HistoryList />);

    await waitFor(() => {
      expect(screen.getByText("Clear")).toBeInTheDocument();
    });

    await userEvent.setup().click(screen.getByText("Clear"));
    expect(window.confirm).toHaveBeenCalled();
    await waitFor(() => {
      expect(AppService.ClearHistory).toHaveBeenCalled();
    });
  });

  it("does not clear history when confirmation is cancelled", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1, characterName: "Thrall"}),
    ]);
    window.confirm = vi.fn().mockReturnValue(false);

    render(<HistoryList />);

    await waitFor(() => {
      expect(screen.getByText("Clear")).toBeInTheDocument();
    });

    await userEvent.setup().click(screen.getByText("Clear"));
    expect(window.confirm).toHaveBeenCalled();
    expect(AppService.ClearHistory).not.toHaveBeenCalled();
  });

  it("shows hint text for double-click to copy", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1}),
    ]);
    render(<HistoryList />);

    await waitFor(() => {
      expect(screen.getByText("Double-click to copy")).toBeInTheDocument();
    });
  });

  it("re-fetches history when refreshKey changes", async () => {
    vi.mocked(AppService.GetHistory)
      .mockResolvedValueOnce([makeEntry({id: 1, originalText: "first"})])
      .mockResolvedValueOnce([makeEntry({id: 2, originalText: "second"})]);

    const {rerender} = render(<HistoryList refreshKey={0} />);
    await waitFor(() => {
      expect(screen.getByText(/first/)).toBeInTheDocument();
    });

    rerender(<HistoryList refreshKey={1} />);
    await waitFor(() => {
      expect(screen.getByText(/second/)).toBeInTheDocument();
    });

    expect(AppService.GetHistory).toHaveBeenCalledTimes(2);
  });
});
