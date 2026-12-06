import {render, screen, waitFor} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {describe, it, expect, vi, beforeEach} from "vitest";
import QuickPhrases from "./QuickPhrases";
import {AppService} from "../../lib/api-adapter";

vi.mock("../../lib/api-adapter", () => ({
  AppService: {
    GetQuickPhrases: vi.fn(),
    CreateQuickPhrase: vi.fn(),
    UpdateQuickPhrase: vi.fn(),
    DeleteQuickPhrase: vi.fn(),
  },
}));

const makePhrase = (overrides: Partial<{
  id: number; characterId: number; label: string; phrase: string; sortOrder: number;
}> = {}) => ({
  id: 1,
  characterId: 1,
  label: "Greeting",
  phrase: "Hello there",
  sortOrder: 0,
  ...overrides,
});

describe("QuickPhrases", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("shows 'No quick phrases yet' when list is empty", async () => {
    vi.mocked(AppService.GetQuickPhrases).mockResolvedValue([]);
    render(
      <QuickPhrases
        selectedCharacterId={1}
        onSelect={vi.fn()}
      />,
    );
    await waitFor(() => {
      expect(screen.getByText("No quick phrases yet")).toBeInTheDocument();
    });
  });

  it("renders phrase buttons in a grid", async () => {
    vi.mocked(AppService.GetQuickPhrases).mockResolvedValue([
      makePhrase({id: 1, label: "Hello", phrase: "Hi there"}),
      makePhrase({id: 2, label: "Goodbye", phrase: "Bye now"}),
    ]);
    render(
      <QuickPhrases
        selectedCharacterId={1}
        onSelect={vi.fn()}
      />,
    );
    await waitFor(() => {
      expect(screen.getByText("Hello")).toBeInTheDocument();
      expect(screen.getByText("Goodbye")).toBeInTheDocument();
    });
  });

  it("clicking a phrase fills input and triggers translate callback", async () => {
    const user = userEvent.setup();
    const onSelect = vi.fn();
    const phrase = makePhrase({label: "Greet", phrase: "Hello friend"});
    vi.mocked(AppService.GetQuickPhrases).mockResolvedValue([phrase]);

    render(
      <QuickPhrases
        selectedCharacterId={1}
        onSelect={onSelect}
      />,
    );
    await waitFor(() => {
      expect(screen.getByText("Greet")).toBeInTheDocument();
    });

    await user.click(screen.getByText("Greet"));
    expect(onSelect).toHaveBeenCalledWith("Hello friend");
  });

  it("does not fetch phrases when no character selected", () => {
    render(
      <QuickPhrases
        selectedCharacterId={null}
        onSelect={vi.fn()}
      />,
    );
    expect(AppService.GetQuickPhrases).not.toHaveBeenCalled();
  });

  it("shows add button when fewer than 8 phrases", async () => {
    vi.mocked(AppService.GetQuickPhrases).mockResolvedValue([
      makePhrase({id: 1}),
    ]);
    render(
      <QuickPhrases
        selectedCharacterId={1}
        onSelect={vi.fn()}
      />,
    );
    await waitFor(() => {
      expect(screen.getByText("+ Slot")).toBeInTheDocument();
    });
  });

  it("disables add button when 8 phrases exist", async () => {
    const phrases = Array.from({length: 8}, (_, i) =>
      makePhrase({id: i + 1, label: `Phrase ${i + 1}`}),
    );
    vi.mocked(AppService.GetQuickPhrases).mockResolvedValue(phrases);
    render(
      <QuickPhrases
        selectedCharacterId={1}
        onSelect={vi.fn()}
      />,
    );
    await waitFor(() => {
      expect(screen.getByText("Phrase 8")).toBeInTheDocument();
    });
    const addBtn = screen.getByText("Full");
    expect(addBtn).toBeDisabled();
  });

  it("enters inline edit mode when adding a new phrase", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetQuickPhrases).mockResolvedValue([]);
    render(
      <QuickPhrases
        selectedCharacterId={1}
        onSelect={vi.fn()}
      />,
    );
    await waitFor(() => {
      expect(screen.getByText("+ Slot")).toBeInTheDocument();
    });

    await user.click(screen.getByText("+ Slot"));
    expect(screen.getByPlaceholderText("Label")).toBeInTheDocument();
    expect(screen.getByPlaceholderText("Phrase")).toBeInTheDocument();
    expect(screen.getByText("Save")).toBeInTheDocument();
    expect(screen.getByText("Cancel")).toBeInTheDocument();
  });

  it("saves a new phrase via inline edit form", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetQuickPhrases).mockResolvedValue([]);
    const newPhrase = makePhrase({id: 99, label: "New", phrase: "New text"});
    vi.mocked(AppService.CreateQuickPhrase).mockResolvedValue(newPhrase);

    render(
      <QuickPhrases
        selectedCharacterId={1}
        onSelect={vi.fn()}
      />,
    );
    await waitFor(() => {
      expect(screen.getByText("+ Slot")).toBeInTheDocument();
    });

    await user.click(screen.getByText("+ Slot"));
    await user.type(screen.getByPlaceholderText("Label"), "New");
    await user.type(screen.getByPlaceholderText("Phrase"), "New text");
    await user.click(screen.getByText("Save"));

    await waitFor(() => {
      expect(AppService.CreateQuickPhrase).toHaveBeenCalledWith(
        expect.objectContaining({
          characterId: 1,
          label: "New",
          phrase: "New text",
        }),
      );
    });
    // After save, the new phrase should appear as a button
    await waitFor(() => {
      expect(screen.getByText("New")).toBeInTheDocument();
    });
  });

  it("cancels inline edit without saving", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetQuickPhrases).mockResolvedValue([]);

    render(
      <QuickPhrases
        selectedCharacterId={1}
        onSelect={vi.fn()}
      />,
    );
    await waitFor(() => {
      expect(screen.getByText("+ Slot")).toBeInTheDocument();
    });

    await user.click(screen.getByText("+ Slot"));
    await user.type(screen.getByPlaceholderText("Label"), "Stuff");
    await user.click(screen.getByText("Cancel"));

    expect(AppService.CreateQuickPhrase).not.toHaveBeenCalled();
    expect(screen.queryByPlaceholderText("Label")).not.toBeInTheDocument();
  });

  it("deletes a phrase on right-click Delete", async () => {
    const user = userEvent.setup();
    const phrase = makePhrase({id: 1, label: "Greet"});
    vi.mocked(AppService.GetQuickPhrases).mockResolvedValue([phrase]);
    vi.mocked(AppService.DeleteQuickPhrase).mockResolvedValue(undefined);

    render(
      <QuickPhrases
        selectedCharacterId={1}
        onSelect={vi.fn()}
      />,
    );
    await waitFor(() => {
      expect(screen.getByText("Greet")).toBeInTheDocument();
    });

    // Right-click the phrase button
    await user.pointer({keys: "[MouseRight]", target: screen.getByText("Greet")});
    // Context menu should appear with Delete option
    await waitFor(() => {
      expect(screen.getByText("Delete")).toBeInTheDocument();
    });

    await user.click(screen.getByText("Delete"));
    await waitFor(() => {
      expect(AppService.DeleteQuickPhrase).toHaveBeenCalledWith(1);
    });
    // Phrase should be removed from the list
    await waitFor(() => {
      expect(screen.queryByText("Greet")).not.toBeInTheDocument();
    });
  });
});
