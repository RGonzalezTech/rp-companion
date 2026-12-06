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
      />,
    );
    expect(screen.getByText("Loading characters…")).toBeInTheDocument();
  });

  it("renders dropdown with characters after loading", async () => {
    const chars = [makeChar(1, "Thrall"), makeChar(2, "Jaina")];
    vi.mocked(AppService.GetCharacters).mockResolvedValue(chars);
    render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
      />,
    );
    await waitFor(() => {
      expect(screen.queryByText("Loading characters…")).not.toBeInTheDocument();
    });
    expect(screen.getByText("Thrall")).toBeInTheDocument();
    expect(screen.getByText("Jaina")).toBeInTheDocument();
  });

  it("renders empty selection and Manage Characters option", async () => {
    vi.mocked(AppService.GetCharacters).mockResolvedValue([makeChar(1, "Thrall")]);
    render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
      />,
    );
    await waitFor(() => {
      expect(screen.queryByText("Loading characters…")).not.toBeInTheDocument();
    });
    expect(screen.getByText("-- Select a character --")).toBeInTheDocument();
    expect(screen.getByText("Manage Characters…")).toBeInTheDocument();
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
      />,
    );
    await waitFor(() => {
      expect(screen.queryByText("Loading characters…")).not.toBeInTheDocument();
    });
    await user.selectOptions(screen.getByRole("combobox"), "1");
    expect(onChange).toHaveBeenCalledWith(chars[0]);
  });

  it("calls onManageCharacters when 'Manage Characters…' is selected", async () => {
    const user = userEvent.setup();
    const onManage = vi.fn();
    vi.mocked(AppService.GetCharacters).mockResolvedValue([makeChar(1, "Thrall")]);
    render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={onManage}
      />,
    );
    await waitFor(() => {
      expect(screen.queryByText("Loading characters…")).not.toBeInTheDocument();
    });
    await user.selectOptions(screen.getByRole("combobox"), "__manage__");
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
      />,
    );
    await waitFor(() => {
      expect(screen.queryByText("Loading characters…")).not.toBeInTheDocument();
    });
    expect(screen.getByText("Thrall — Human Warrior")).toBeInTheDocument();
  });

  it("shows error state with retry button on fetch failure", async () => {
    vi.mocked(AppService.GetCharacters).mockRejectedValue(new Error("Network error"));
    render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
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
      />,
    );

    await waitFor(() => {
      expect(screen.getByText("Failed to load characters")).toBeInTheDocument();
    });

    await user.click(screen.getByText("Retry"));

    await waitFor(() => {
      expect(screen.getByText("Thrall")).toBeInTheDocument();
    });
    expect(AppService.GetCharacters).toHaveBeenCalledTimes(2);
  });

  it("re-fetches characters when refreshKey changes", async () => {
    const chars1 = [makeChar(1, "Thrall")];
    const chars2 = [makeChar(1, "Thrall"), makeChar(2, "Jaina")];
    vi.mocked(AppService.GetCharacters).mockResolvedValue(chars1);

    const {rerender} = render(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
        refreshKey={0}
      />,
    );

    await waitFor(() => {
      expect(screen.getByText("Thrall")).toBeInTheDocument();
    });
    expect(AppService.GetCharacters).toHaveBeenCalledTimes(1);

    vi.mocked(AppService.GetCharacters).mockResolvedValue(chars2);
    rerender(
      <CharacterSelect
        selectedCharacterId={null}
        onChange={vi.fn()}
        onManageCharacters={vi.fn()}
        refreshKey={1}
      />,
    );

    await waitFor(() => {
      expect(screen.getByText("Jaina")).toBeInTheDocument();
    });
    expect(AppService.GetCharacters).toHaveBeenCalledTimes(2);
  });
});
