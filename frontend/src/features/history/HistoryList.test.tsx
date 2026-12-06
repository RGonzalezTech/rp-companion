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

  it("shows 'No history yet' when empty", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetHistory).mockResolvedValue([]);
    render(<HistoryList />);
    const toggle = screen.getByText(/History/i);
    await user.click(toggle);
    await waitFor(() => {
      expect(screen.getByText("No history yet")).toBeInTheDocument();
    });
  });

  it("renders history entries newest first", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 2, originalText: "Goodbye", characterName: "Jaina", createdAt: "2025-12-05T12:00:00Z"}),
      makeEntry({id: 1, originalText: "Hello", characterName: "Thrall", createdAt: "2025-12-05T11:00:00Z"}),
    ]);
    render(<HistoryList />);
    const toggle = await screen.findByText(/History/);
    await user.click(toggle);

    expect(await screen.findByText(/Goodbye/)).toBeInTheDocument();
    expect(screen.getByText(/Hello/)).toBeInTheDocument();

    // Entries should be rendered newest first
    const allEntries = screen.getAllByText(/^\[\d{2}:\d{2}\]/);
    // The first time-stamped entry should be from the newer entry (12:00)
    // 12:00 UTC → depends on timezone, but newer entry appears first in DOM
    expect(allEntries.length).toBe(2);
    // Verify the first entry shown is the newer one (id=2, 12:00 UTC)
    // We validate by checking the entry div order: first div should contain Goodbye
    const entryDivs = document.querySelectorAll(".history-entry");
    expect(entryDivs[0].textContent).toContain("Goodbye");
    expect(entryDivs[1].textContent).toContain("Hello");
  });

  it("displays timestamp in HH:MM format", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1, createdAt: "2025-12-05T14:30:00Z"}),
    ]);
    render(<HistoryList />);
    const toggle = await screen.findByText(/History/);
    await user.click(toggle);

    // HH:MM format — but timezone-dependent. Check that it has colon-separated time.
    const prefix = await screen.findByText(/^\[\d{2}:\d{2}\]/);
    expect(prefix).toBeInTheDocument();
  });

  it("shows character name and arrow between original and translated", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1, characterName: "Thrall", originalText: "Hi", translatedText: "Lok"}),
    ]);
    render(<HistoryList />);
    const toggle = await screen.findByText(/History/);
    await user.click(toggle);

    expect(await screen.findByText(/Thrall/)).toBeInTheDocument();
    const allHi = screen.getAllByText(/Hi/);
    // At least one "Hi" should be in a history-entry (not the "History" toggle)
    expect(allHi.some((el) => el.textContent === "Hi")).toBeTruthy();
    const allLok = screen.getAllByText(/Lok/);
    expect(allLok.length).toBeGreaterThanOrEqual(1);
    expect(screen.getByText("→")).toBeInTheDocument();
  });

  it("has a collapsible section with toggle", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([]);
    render(<HistoryList />);
    const toggle = screen.getByText(/History/i);
    expect(toggle).toBeInTheDocument();
  });

  it("is collapsed by default", async () => {
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1}),
    ]);
    render(<HistoryList />);
    // Content should not be visible when collapsed
    expect(screen.queryByText(/Thrall/)).not.toBeInTheDocument();
  });

  it("expands and shows entries when toggle clicked", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1, characterName: "Thrall"}),
    ]);
    render(<HistoryList />);

    const toggle = screen.getByText(/History/i);
    await user.click(toggle);

    await waitFor(() => {
      expect(screen.getByText(/Thrall/)).toBeInTheDocument();
    });
  });

  it("shows 'Clear History' button that triggers confirmation", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1, characterName: "Thrall"}),
    ]);
    window.confirm = vi.fn().mockReturnValue(true);
    vi.mocked(AppService.ClearHistory).mockResolvedValue(undefined);

    render(<HistoryList />);

    // Expand first
    const toggle = screen.getByText(/History/i);
    await user.click(toggle);

    await waitFor(() => {
      expect(screen.getByText("Clear History")).toBeInTheDocument();
    });

    await user.click(screen.getByText("Clear History"));
    expect(window.confirm).toHaveBeenCalled();
    await waitFor(() => {
      expect(AppService.ClearHistory).toHaveBeenCalled();
    });
  });

  it("does not clear history when confirmation is cancelled", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetHistory).mockResolvedValue([
      makeEntry({id: 1, characterName: "Thrall"}),
    ]);
    window.confirm = vi.fn().mockReturnValue(false);

    render(<HistoryList />);
    const toggle = screen.getByText(/History/i);
    await user.click(toggle);

    await waitFor(() => {
      expect(screen.getByText("Clear History")).toBeInTheDocument();
    });

    await user.click(screen.getByText("Clear History"));
    expect(window.confirm).toHaveBeenCalled();
    expect(AppService.ClearHistory).not.toHaveBeenCalled();
  });
});
