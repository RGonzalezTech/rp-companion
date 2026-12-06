import {render, screen, waitFor} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {describe, it, expect, vi, beforeEach} from "vitest";
import CharacterSelect from "./CharacterSelect";
import {AppService, type CharacterDTO} from "../../lib/api-adapter";

vi.mock("../../lib/api-adapter", () => ({
  AppService: {
    GetCharacters: vi.fn(),
  },
}));

const makeChar = (id: number, name: string): CharacterDTO => ({
  id,
  name,
  race: "Human",
  class: "Warrior",
  backstory: "",
  notes: "",
  voiceExamples: [],
});

describe("CharacterSelect", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  const noop = vi.fn();

  it("renders loading state initially", () => {
    vi.mocked(AppService.GetCharacters).mockReturnValue(
      new Promise(() => {
        /* never resolves */
      }) as any,
    );
    render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
        onEditCharacter={noop}
      />,
    );
    expect(screen.getByText("Loading characters…")).toBeInTheDocument();
  });

  it("renders dropdown with characters after loading", async () => {
    const user = userEvent.setup();
    const chars = [makeChar(1, "Thrall"), makeChar(2, "Jaina")];
    vi.mocked(AppService.GetCharacters).mockResolvedValue(chars);
    render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
        onEditCharacter={noop}
      />,
    );
    await waitFor(() => {
      expect(screen.queryByText("Loading characters…")).not.toBeInTheDocument();
    });
    // Open the dropdown
    await user.click(screen.getByRole("button", {name: /select a character/i}));
    expect(screen.getByRole("option", {name: /thrall/i})).toBeInTheDocument();
    expect(screen.getByRole("option", {name: /jaina/i})).toBeInTheDocument();
  });

  it("renders empty selection and New Character option", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetCharacters).mockResolvedValue([makeChar(1, "Thrall")]);
    render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
        onEditCharacter={noop}
      />,
    );
    await waitFor(() => {
      expect(screen.queryByText("Loading characters…")).not.toBeInTheDocument();
    });
    // Trigger shows placeholder when nothing selected
    expect(screen.getByText("Select a character")).toBeInTheDocument();
    // Open dropdown to reveal New Character button
    await user.click(screen.getByRole("button", {name: /select a character/i}));
    expect(screen.getByText("+ New Character…")).toBeInTheDocument();
  });

  it("calls onChange with selected character", async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    const chars = [makeChar(1, "Thrall")];
    vi.mocked(AppService.GetCharacters).mockResolvedValue(chars);
    render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={onChange}
        onManageCharacters={vi.fn()}
        onEditCharacter={noop}
      />,
    );
    await waitFor(() => {
      expect(screen.queryByText("Loading characters…")).not.toBeInTheDocument();
    });
    // Open dropdown and click Thrall
    await user.click(screen.getByRole("button", {name: /select a character/i}));
    await user.click(screen.getByRole("option", {name: /thrall/i}));
    expect(onChange).toHaveBeenCalledWith(chars[0]);
  });

  it("calls onManageCharacters when 'New Character…' is clicked", async () => {
    const user = userEvent.setup();
    const onManage = vi.fn();
    vi.mocked(AppService.GetCharacters).mockResolvedValue([makeChar(1, "Thrall")]);
    render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={onManage}
        onEditCharacter={noop}
      />,
    );
    await waitFor(() => {
      expect(screen.queryByText("Loading characters…")).not.toBeInTheDocument();
    });
    // Open dropdown and click New Character button
    await user.click(screen.getByRole("button", {name: /select a character/i}));
    await user.click(screen.getByText("+ New Character…"));
    expect(onManage).toHaveBeenCalled();
  });

  it("shows selected character details when one is selected", async () => {
    const chars = [makeChar(1, "Thrall")];
    vi.mocked(AppService.GetCharacters).mockResolvedValue(chars);
    render(
      <CharacterSelect
        selectedCharacterId={1}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
        onEditCharacter={noop}
      />,
    );
    await waitFor(() => {
      expect(screen.queryByText("Loading characters…")).not.toBeInTheDocument();
    });
    // Trigger shows character name and race/class in separate elements
    expect(screen.getByText("Thrall")).toBeInTheDocument();
    expect(screen.getByText("Human Warrior")).toBeInTheDocument();
  });

  it("shows error state with retry button on fetch failure", async () => {
    vi.mocked(AppService.GetCharacters).mockRejectedValue(new Error("Network error"));
    render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
        onEditCharacter={noop}
      />,
    );
    await waitFor(() => {
      expect(screen.getByText("Failed to load characters")).toBeInTheDocument();
    });
    expect(screen.getByText("Retry")).toBeInTheDocument();
  });

  it("retries fetch when retry button is clicked", async () => {
    const user = userEvent.setup();
    vi.mocked(AppService.GetCharacters)
      .mockRejectedValueOnce(new Error("Network error"))
      .mockResolvedValueOnce([makeChar(1, "Thrall")]);

    render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
        onEditCharacter={noop}
      />,
    );

    await waitFor(() => {
      expect(screen.getByText("Failed to load characters")).toBeInTheDocument();
    });

    await user.click(screen.getByText("Retry"));

    // After retry, trigger shows placeholder (no character selected)
    await waitFor(() => {
      expect(screen.getByText("Select a character")).toBeInTheDocument();
    });
    expect(AppService.GetCharacters).toHaveBeenCalledTimes(2);
  });

  it("re-fetches characters when refreshKey changes", async () => {
    const user = userEvent.setup();
    const chars1 = [makeChar(1, "Thrall")];
    const chars2 = [makeChar(1, "Thrall"), makeChar(2, "Jaina")];
    vi.mocked(AppService.GetCharacters).mockResolvedValue(chars1);

    const {rerender} = render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
        onEditCharacter={noop}
        refreshKey={0}
      />,
    );

    await waitFor(() => {
      expect(screen.getByText("Select a character")).toBeInTheDocument();
    });
    expect(AppService.GetCharacters).toHaveBeenCalledTimes(1);

    vi.mocked(AppService.GetCharacters).mockResolvedValue(chars2);
    rerender(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
        onEditCharacter={noop}
        refreshKey={1}
      />,
    );

    // Open dropdown to verify Jaina appeared after re-fetch
    await user.click(screen.getByRole("button", {name: /select a character/i}));
    await waitFor(() => {
      expect(screen.getByRole("option", {name: /jaina/i})).toBeInTheDocument();
    });
    expect(AppService.GetCharacters).toHaveBeenCalledTimes(2);
  });

  it("calls onEditCharacter when edit button is clicked on a character", async () => {
    const user = userEvent.setup();
    const onEdit = vi.fn();
    const chars = [makeChar(1, "Thrall")];
    vi.mocked(AppService.GetCharacters).mockResolvedValue(chars);
    render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
        onEditCharacter={onEdit}
      />,
    );
    await waitFor(() => {
      expect(screen.queryByText("Loading characters…")).not.toBeInTheDocument();
    });
    // Open dropdown
    await user.click(screen.getByRole("button", {name: /select a character/i}));
    // Click the edit button on Thrall
    await user.click(screen.getByLabelText("Edit Thrall"));
    expect(onEdit).toHaveBeenCalledWith(chars[0]);
  });
});
