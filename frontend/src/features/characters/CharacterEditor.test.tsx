import {render, screen, waitFor} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {describe, it, expect, vi, beforeEach} from "vitest";
import CharacterEditor from "./CharacterEditor";
import {AppService, type CharacterDTO, type VoiceExampleDTO} from "../../lib/api-adapter";

vi.mock("../../lib/api-adapter", () => ({
  AppService: {
    CreateCharacter: vi.fn(),
    UpdateCharacter: vi.fn(),
    DeleteCharacter: vi.fn(),
    GetCharacters: vi.fn(),
    AddVoiceExample: vi.fn(),
    RemoveVoiceExample: vi.fn(),
    UpdateVoiceExample: vi.fn(),
    GenerateVoiceExamples: vi.fn(),
    GenerateVoiceExamplesFromProfile: vi.fn(),
    GenerateVoiceExampleAfter: vi.fn(),
  },
}));

const makeChar = (overrides: Partial<CharacterDTO> = {}): CharacterDTO => ({
  id: 0,
  name: "",
  race: "",
  class: "",
  backstory: "",
  notes: "",
  voiceExamples: [],
  ...overrides,
});

describe("CharacterEditor", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  describe("create mode (character=null)", () => {
    it("renders form with empty fields", () => {
      const onClose = vi.fn();
      const onSaved = vi.fn();
      render(
        <CharacterEditor character={null} onClose={onClose} onSaved={onSaved} />,
      );
      expect(screen.getByText("Create Character")).toBeInTheDocument();
      expect(screen.getByLabelText("Name *")).toHaveValue("");
      expect(screen.getByLabelText("Race *")).toHaveValue("");
      expect(screen.getByLabelText("Class *")).toHaveValue("");
      expect(screen.getByLabelText("Backstory")).toHaveValue("");
      expect(screen.getByLabelText("Notes")).toHaveValue("");
    });

    it("renders all WoW class options", () => {
      render(
        <CharacterEditor
          character={null}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      expect(screen.getByText("Warrior")).toBeInTheDocument();
      expect(screen.getByText("Demon Hunter")).toBeInTheDocument();
      expect(screen.getByText("Evoker")).toBeInTheDocument();
    });

    it("validates required fields and shows error", async () => {
      const user = userEvent.setup();
      const onSaved = vi.fn();
      render(
        <CharacterEditor
          character={null}
          onClose={vi.fn()}
          onSaved={onSaved}
        />,
      );
      await user.click(screen.getByRole("button", {name: "Save"}));
      expect(
        await screen.findByText("Name, Race, and Class are required."),
      ).toBeInTheDocument();
      expect(onSaved).not.toHaveBeenCalled();
    });

    it("calls CreateCharacter on save with filled fields", async () => {
      const user = userEvent.setup();
      const onSaved = vi.fn();
      vi.mocked(AppService.CreateCharacter).mockResolvedValue(
        makeChar({id: 5, name: "Thrall", race: "Orc", class: "Shaman"}),
      );
      render(
        <CharacterEditor
          character={null}
          onClose={vi.fn()}
          onSaved={onSaved}
        />,
      );
      await user.type(screen.getByLabelText("Name *"), "Thrall");
      await user.type(screen.getByLabelText("Race *"), "Orc");
      await user.selectOptions(screen.getByLabelText("Class *"), "Shaman");
      await user.click(screen.getByRole("button", {name: "Save"}));

      await waitFor(() => {
        expect(AppService.CreateCharacter).toHaveBeenCalledWith(
          expect.objectContaining({
            name: "Thrall",
            race: "Orc",
            class: "Shaman",
            id: 0,
          }),
        );
      });
      expect(onSaved).toHaveBeenCalled();
    });

    it("shows error on save failure", async () => {
      const user = userEvent.setup();
      vi.mocked(AppService.CreateCharacter).mockRejectedValue(
        new Error("boom"),
      );
      render(
        <CharacterEditor
          character={null}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      await user.type(screen.getByLabelText("Name *"), "Thrall");
      await user.type(screen.getByLabelText("Race *"), "Orc");
      await user.selectOptions(screen.getByLabelText("Class *"), "Shaman");
      await user.click(screen.getByRole("button", {name: "Save"}));
      expect(await screen.findByText(/Save failed/)).toBeInTheDocument();
    });

    it("calls onClose when Cancel is clicked", async () => {
      const user = userEvent.setup();
      const onClose = vi.fn();
      render(
        <CharacterEditor
          character={null}
          onClose={onClose}
          onSaved={vi.fn()}
        />,
      );
      await user.click(screen.getByRole("button", {name: "Cancel"}));
      expect(onClose).toHaveBeenCalled();
    });

    it("does not show delete button in create mode", () => {
      render(
        <CharacterEditor
          character={null}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      expect(
        screen.queryByRole("button", {name: "Delete Character"}),
      ).not.toBeInTheDocument();
    });
  });

  describe("edit mode (character provided)", () => {
    const existingChar: CharacterDTO = {
      id: 42,
      name: "Medivh",
      race: "Human",
      class: "Mage",
      backstory: "Guardian of Tirisfal",
      notes: "mysterious",
      voiceExamples: [],
    };

    it("populates form with character data", () => {
      render(
        <CharacterEditor
          character={existingChar}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      expect(screen.getByText("Edit Character")).toBeInTheDocument();
      expect(screen.getByLabelText("Name *")).toHaveValue("Medivh");
      expect(screen.getByLabelText("Race *")).toHaveValue("Human");
      expect(screen.getByLabelText("Class *")).toHaveValue("Mage");
      expect(screen.getByLabelText("Backstory")).toHaveValue(
        "Guardian of Tirisfal",
      );
      expect(screen.getByLabelText("Notes")).toHaveValue("mysterious");
    });

    it("calls UpdateCharacter on save", async () => {
      const user = userEvent.setup();
      const onSaved = vi.fn();
      vi.mocked(AppService.UpdateCharacter).mockResolvedValue(undefined);
      render(
        <CharacterEditor
          character={existingChar}
          onClose={vi.fn()}
          onSaved={onSaved}
        />,
      );
      await user.click(screen.getByRole("button", {name: "Save"}));
      await waitFor(() => {
        expect(AppService.UpdateCharacter).toHaveBeenCalledWith(
          expect.objectContaining({id: 42, name: "Medivh"}),
        );
      });
      expect(onSaved).toHaveBeenCalled();
    });

    it("shows delete button and confirmation flow", async () => {
      const user = userEvent.setup();
      const onSaved = vi.fn();
      vi.mocked(AppService.DeleteCharacter).mockResolvedValue(undefined);
      render(
        <CharacterEditor
          character={existingChar}
          onClose={vi.fn()}
          onSaved={onSaved}
        />,
      );
      // Click delete
      await user.click(
        screen.getByRole("button", {name: "Delete Character"}),
      );
      expect(screen.getByText("Are you sure?")).toBeInTheDocument();
      // Confirm
      await user.click(screen.getByRole("button", {name: "Yes, delete"}));
      await waitFor(() => {
        expect(AppService.DeleteCharacter).toHaveBeenCalledWith(42);
      });
      expect(onSaved).toHaveBeenCalled();
    });

    it("can cancel delete confirmation", async () => {
      const user = userEvent.setup();
      render(
        <CharacterEditor
          character={existingChar}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      await user.click(
        screen.getByRole("button", {name: "Delete Character"}),
      );
      // Click Cancel inside the delete-confirm div, not the modal-actions Cancel
      const confirmCancel = screen
        .getByText("Are you sure?")
        .closest(".delete-confirm")!
        .querySelector("button:not(.btn-danger)")!;
      await user.click(confirmCancel);
      expect(screen.queryByText("Are you sure?")).not.toBeInTheDocument();
    });

    it("shows error on delete failure", async () => {
      const user = userEvent.setup();
      vi.mocked(AppService.DeleteCharacter).mockRejectedValue(
        new Error("boom"),
      );
      render(
        <CharacterEditor
          character={existingChar}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      await user.click(
        screen.getByRole("button", {name: "Delete Character"}),
      );
      await user.click(screen.getByRole("button", {name: "Yes, delete"}));
      expect(
        await screen.findByText(/Delete failed/),
      ).toBeInTheDocument();
    });
  });

  describe("voice examples integration", () => {
    const existingChar: CharacterDTO = {
      id: 42,
      name: "Medivh",
      race: "Human",
      class: "Mage",
      backstory: "",
      notes: "",
      voiceExamples: [
        {id: 1, beforeText: "Hello", afterText: "Greetings"},
      ],
    };

    it("renders existing voice examples from character", () => {
      render(
        <CharacterEditor
          character={existingChar}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      expect(screen.getByText("Hello")).toBeInTheDocument();
      expect(screen.getByText("Greetings")).toBeInTheDocument();
    });

    it("calls AppService.AddVoiceExample when adding to existing character", async () => {
      const user = userEvent.setup();
      const newEx: VoiceExampleDTO = {
        id: 99,
        beforeText: "Bye",
        afterText: "Farewell",
      };
      vi.mocked(AppService.AddVoiceExample).mockResolvedValue(newEx);
      render(
        <CharacterEditor
          character={existingChar}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      await user.type(screen.getByLabelText("Before text"), "Bye");
      await user.type(screen.getByLabelText("After text"), "Farewell");
      await user.click(screen.getByRole("button", {name: "Add"}));
      await waitFor(() => {
        expect(AppService.AddVoiceExample).toHaveBeenCalledWith(
          42,
          "Bye",
          "Farewell",
        );
      });
    });

    it("calls AppService.RemoveVoiceExample when removing", async () => {
      const user = userEvent.setup();
      vi.mocked(AppService.RemoveVoiceExample).mockResolvedValue(undefined);
      render(
        <CharacterEditor
          character={existingChar}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      const removeButtons = screen.getAllByLabelText("Remove example");
      await user.click(removeButtons[0]);
      expect(AppService.RemoveVoiceExample).toHaveBeenCalledWith(1);
    });

    it("calls AppService.GenerateVoiceExamples", async () => {
      const user = userEvent.setup();
      const genResult = {
        examples: [
          {id: 10, beforeText: "Hi", afterText: "Hey"},
          {id: 11, beforeText: "Bye", afterText: "Later"},
        ],
      };
      vi.mocked(AppService.GenerateVoiceExamples).mockResolvedValue(genResult);
      render(
        <CharacterEditor
          character={existingChar}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      await user.click(
        screen.getByRole("button", {name: "Generate Examples"}),
      );
      expect(AppService.GenerateVoiceExamples).toHaveBeenCalledWith(42);
    });
  });

  describe("window mode", () => {
    it("renders without modal-overlay when windowMode is true", () => {
      const onClose = vi.fn();
      const onSaved = vi.fn();
      render(
        <CharacterEditor
          character={null}
          onClose={onClose}
          onSaved={onSaved}
          windowMode
        />,
      );
      // Should NOT have modal-overlay
      expect(
        document.querySelector(".modal-overlay"),
      ).not.toBeInTheDocument();
      // Should have settings-panel instead
      expect(document.querySelector(".settings-panel")).toBeInTheDocument();
      expect(screen.getByText("Create Character")).toBeInTheDocument();
    });

    it("the close button calls onClose in window mode", async () => {
      const user = userEvent.setup();
      const onClose = vi.fn();
      render(
        <CharacterEditor
          character={null}
          onClose={onClose}
          onSaved={vi.fn()}
          windowMode
        />,
      );
      await user.click(screen.getByLabelText("Close"));
      expect(onClose).toHaveBeenCalled();
    });
  });

  describe("characterId fetch", () => {
    it("fetches and displays character by characterId when character is null", async () => {
      const chars: CharacterDTO[] = [
        makeChar({id: 7, name: "Garrosh", race: "Orc", class: "Warrior"}),
      ];
      vi.mocked(AppService.GetCharacters).mockResolvedValue(chars);
      const onClose = vi.fn();
      const onSaved = vi.fn();
      render(
        <CharacterEditor
          character={null}
          characterId={7}
          onClose={onClose}
          onSaved={onSaved}
        />,
      );
      // Should show loading state briefly then populate
      await waitFor(() => {
        expect(screen.getByLabelText("Name *")).toHaveValue("Garrosh");
      });
      expect(AppService.GetCharacters).toHaveBeenCalled();
    });

    it("shows error when characterId not found", async () => {
      vi.mocked(AppService.GetCharacters).mockResolvedValue([]);
      render(
        <CharacterEditor
          character={null}
          characterId={999}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      await waitFor(() => {
        expect(
          screen.getByText(/Character with ID 999 not found/),
        ).toBeInTheDocument();
      });
    });

    it("does not fetch when character prop is provided", () => {
      vi.mocked(AppService.GetCharacters).mockResolvedValue([]);
      render(
        <CharacterEditor
          character={makeChar({id: 3, name: "Jaina"})}
          characterId={3}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      // Should use character prop directly, not fetch
      expect(AppService.GetCharacters).not.toHaveBeenCalled();
      expect(screen.getByLabelText("Name *")).toHaveValue("Jaina");
    });
  });
  describe("suggest voice example after", () => {
    it("sends the current form and examples and fills the after input", async () => {
      const user = userEvent.setup();
      vi.mocked(AppService.GenerateVoiceExampleAfter).mockResolvedValue(
        "Lok'tar ogar!",
      );
      const existing = {id: 7, beforeText: "hi", afterText: "Greetings"};
      render(
        <CharacterEditor
          character={makeChar({id: 4, name: "Thrall", voiceExamples: [existing]})}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      );
      await user.type(screen.getByLabelText("Before text"), "gj team");
      await user.click(screen.getByRole("button", {name: "Suggest after text"}));
      await waitFor(() => {
        expect(screen.getByLabelText("After text")).toHaveValue("Lok'tar ogar!");
      });
      expect(AppService.GenerateVoiceExampleAfter).toHaveBeenCalledWith(
        expect.objectContaining({name: "Thrall", voiceExamples: [existing]}),
        "gj team",
      );
    });
  });
});
