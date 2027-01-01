import {act, render, screen, waitFor} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {describe, it, expect, vi, beforeEach} from "vitest";
import VoiceExamplesEditor from "./VoiceExamplesEditor";
import type {VoiceExampleDTO} from "../../lib/api-adapter";

const makeExample = (id: number, before: string, after: string): VoiceExampleDTO => ({
  id,
  beforeText: before,
  afterText: after,
});

describe("VoiceExamplesEditor", () => {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  let onAdd: any;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  let onRemove: any;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  let onUpdate: any;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  let onGenerate: any;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  let onSuggestAfter: any;

  beforeEach(() => {
    onAdd = vi.fn();
    onRemove = vi.fn();
    onUpdate = vi.fn();
    onGenerate = vi.fn();
    onSuggestAfter = vi.fn();
  });

  const renderEditor = (overrides = {}) =>
    render(
      <VoiceExamplesEditor
        examples={[]}
        characterId={1}
        characterName="Thrall"
        onAdd={onAdd}
        onRemove={onRemove}
        onUpdate={onUpdate}
        onGenerate={onGenerate}
        onSuggestAfter={onSuggestAfter}
        {...overrides}
      />,
    );

  it("renders empty state message when no examples", () => {
    renderEditor();
    expect(
      screen.getByText("No voice examples yet. Add some or generate."),
    ).toBeInTheDocument();
  });

  it("renders existing examples with before/after text", () => {
    const examples = [makeExample(1, "Hello", "Hola")];
    renderEditor({examples});
    expect(screen.getByText("Hello")).toBeInTheDocument();
    expect(screen.getByText("Hola")).toBeInTheDocument();
  });

  it("calls onRemove when remove button is clicked", async () => {
    const user = userEvent.setup();
    const examples = [makeExample(5, "Hi", "Salut")];
    onRemove.mockResolvedValue(undefined);
    renderEditor({examples});
    await user.click(screen.getByLabelText("Remove example"));
    expect(onRemove).toHaveBeenCalledWith(5);
  });

  it("calls onAdd when the Add button is clicked with filled inputs", async () => {
    const user = userEvent.setup();
    onAdd.mockResolvedValue(makeExample(10, "Yeah", "Oui"));
    renderEditor();
    await user.type(screen.getByLabelText("Before text"), "Yeah");
    await user.type(screen.getByLabelText("After text"), "Oui");
    await user.click(screen.getByRole("button", {name: "Add"}));
    await waitFor(() => {
      expect(onAdd).toHaveBeenCalledWith("Yeah", "Oui");
    });
  });

  it("disables Add button when inputs are empty", () => {
    renderEditor();
    expect(screen.getByRole("button", {name: "Add"})).toBeDisabled();
  });

  it("calls onGenerate when Generate button is clicked", async () => {
    const user = userEvent.setup();
    onGenerate.mockResolvedValue([]);
    renderEditor();
    await user.click(screen.getByRole("button", {name: "Generate Examples"}));
    expect(onGenerate).toHaveBeenCalled();
  });

  it("Generate button is enabled even when characterId is null (pre-save generation)", () => {
    renderEditor({characterId: null, characterName: "Jaina"});
    expect(
      screen.getByRole("button", {name: "Generate Examples"}),
    ).not.toBeDisabled();
    expect(
      screen.getByText("Generate examples for Jaina"),
    ).toBeInTheDocument();
  });

  it("disables Generate and shows prompt when characterName is empty and no characterId", () => {
    renderEditor({characterId: null, characterName: ""});
    expect(
      screen.getByRole("button", {name: "Generate Examples"}),
    ).toBeDisabled();
    expect(
      screen.getByText("Fill in name, race, and class first"),
    ).toBeInTheDocument();
  });

  it("shows error when add fails", async () => {
    const user = userEvent.setup();
    onAdd.mockRejectedValue(new Error("boom"));
    renderEditor();
    await user.type(screen.getByLabelText("Before text"), "x");
    await user.type(screen.getByLabelText("After text"), "y");
    await user.click(screen.getByRole("button", {name: "Add"}));
    expect(await screen.findByText(/Failed to add/)).toBeInTheDocument();
  });

  it("shows error when generate fails", async () => {
    const user = userEvent.setup();
    onGenerate.mockRejectedValue(new Error("boom"));
    renderEditor();
    await user.click(screen.getByRole("button", {name: "Generate Examples"}));
    expect(
      await screen.findByText(/Generation failed/),
    ).toBeInTheDocument();
  });

  it("tells the user to add a key when generate fails without one", async () => {
    const user = userEvent.setup();
    onGenerate.mockRejectedValue(new Error("generate voice examples: API key required"));
    renderEditor();
    await user.click(screen.getByRole("button", {name: "Generate Examples"}));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      /^Add your API key in Settings \(the gear icon\) first\.$/,
    );
  });

  it("enters edit mode when example row is clicked", async () => {
    const user = userEvent.setup();
    const examples = [makeExample(7, "Hi", "Hey")];
    renderEditor({examples});
    // Click the editable span to enter edit mode
    await user.click(screen.getByText("Hi"));
    // Edit inputs should appear
    expect(screen.getByLabelText("Edit before text")).toHaveValue("Hi");
    expect(screen.getByLabelText("Edit after text")).toHaveValue("Hey");
  });

  it("calls onUpdate when editing an example and clicking Save", async () => {
    const user = userEvent.setup();
    const examples = [makeExample(8, "Old", "Nouveau")];
    onUpdate.mockResolvedValue(undefined);
    renderEditor({examples});
    // Enter edit mode
    await user.click(screen.getByText("Old"));
    // Change the values
    const beforeInput = screen.getByLabelText("Edit before text");
    const afterInput = screen.getByLabelText("Edit after text");
    await user.clear(beforeInput);
    await user.type(beforeInput, "NewBefore");
    await user.clear(afterInput);
    await user.type(afterInput, "NewAfter");
    // Save
    await user.click(screen.getByRole("button", {name: "Save"}));
    await waitFor(() => {
      expect(onUpdate).toHaveBeenCalledWith(8, "NewBefore", "NewAfter");
    });
  });

  it("cancels edit mode when cancel is clicked", async () => {
    const user = userEvent.setup();
    const examples = [makeExample(9, "A", "B")];
    renderEditor({examples});
    await user.click(screen.getByText("A"));
    // Cancel
    await user.click(screen.getByLabelText("Cancel edit"));
    // Should be back to display mode
    expect(screen.queryByLabelText("Edit before text")).not.toBeInTheDocument();
  });

  describe("Suggest after", () => {
    it("is disabled with empty before and enabled after typing", async () => {
      const user = userEvent.setup();
      renderEditor();
      const btn = screen.getByRole("button", {name: "Suggest after text"});
      expect(btn).toBeDisabled();
      await user.type(screen.getByLabelText("Before text"), "gj");
      expect(btn).toBeEnabled();
    });

    it("fills the after input with the suggestion without adding", async () => {
      const user = userEvent.setup();
      onSuggestAfter.mockResolvedValue("Well fought!");
      renderEditor();
      await user.type(screen.getByLabelText("Before text"), "  gj  ");
      await user.click(screen.getByRole("button", {name: "Suggest after text"}));
      await waitFor(() => {
        expect(screen.getByLabelText("After text")).toHaveValue("Well fought!");
      });
      expect(onSuggestAfter).toHaveBeenCalledWith("gj");
      expect(onAdd).not.toHaveBeenCalled();
    });

    it("shows Suggesting… and disables while pending", async () => {
      const user = userEvent.setup();
      let resolve!: (v: string) => void;
      onSuggestAfter.mockReturnValue(
        new Promise<string>((r) => {
          resolve = r;
        }),
      );
      renderEditor();
      await user.type(screen.getByLabelText("Before text"), "gj");
      await user.click(screen.getByRole("button", {name: "Suggest after text"}));
      const btn = screen.getByRole("button", {name: "Suggest after text"});
      expect(btn).toHaveTextContent("Suggesting…");
      expect(btn).toBeDisabled();
      await act(async () => {
        resolve("ok");
      });
      await waitFor(() => expect(btn).toHaveTextContent("Suggest"));
      expect(btn).not.toHaveTextContent("Suggesting…");
    });

    it("shows an error and keeps the after input on rejection", async () => {
      const user = userEvent.setup();
      onSuggestAfter.mockRejectedValue(new Error("boom"));
      renderEditor();
      await user.type(screen.getByLabelText("Before text"), "gj");
      await user.type(screen.getByLabelText("After text"), "keep me");
      await user.click(screen.getByRole("button", {name: "Suggest after text"}));
      expect(
        await screen.findByText(/Failed to suggest: .*boom/),
      ).toBeInTheDocument();
      expect(screen.getByLabelText("After text")).toHaveValue("keep me");
      expect(onAdd).not.toHaveBeenCalled();
    });

    const deferred = () => {
      let resolve!: (v: string) => void;
      let reject!: (e: unknown) => void;
      const promise = new Promise<string>((res, rej) => {
        resolve = res;
        reject = rej;
      });
      return {promise, resolve, reject};
    };

    it("tells the user to add a key when suggest fails without one", async () => {
      const user = userEvent.setup();
      onSuggestAfter.mockRejectedValue(new Error("suggest: API key required"));
      renderEditor();
      await user.type(screen.getByLabelText("Before text"), "gj");
      await user.click(screen.getByRole("button", {name: "Suggest after text"}));
      expect(await screen.findByRole("alert")).toHaveTextContent(
        /^Add your API key in Settings \(the gear icon\) first\.$/,
      );
    });

    it("stays disabled for a whitespace-only before", async () => {
      const user = userEvent.setup();
      renderEditor();
      await user.type(screen.getByLabelText("Before text"), "   ");
      expect(
        screen.getByRole("button", {name: "Suggest after text"}),
      ).toBeDisabled();
    });

    it("does not call onSuggestAfter twice on a second click while pending", async () => {
      const user = userEvent.setup();
      const d = deferred();
      onSuggestAfter.mockReturnValue(d.promise);
      renderEditor();
      await user.type(screen.getByLabelText("Before text"), "gj");
      const btn = screen.getByRole("button", {name: "Suggest after text"});
      await user.click(btn);
      await user.click(btn);
      expect(onSuggestAfter).toHaveBeenCalledTimes(1);
      await act(async () => {
        d.resolve("ok");
      });
    });

    it("discards a late suggestion if the user typed in After meanwhile", async () => {
      const user = userEvent.setup();
      const d = deferred();
      onSuggestAfter.mockReturnValue(d.promise);
      renderEditor();
      await user.type(screen.getByLabelText("Before text"), "gj");
      await user.click(screen.getByRole("button", {name: "Suggest after text"}));
      await user.type(screen.getByLabelText("After text"), "mine");
      await act(async () => {
        d.resolve("suggested");
      });
      expect(screen.getByLabelText("After text")).toHaveValue("mine");
    });

    it("discards a late suggestion if Before was edited meanwhile", async () => {
      const user = userEvent.setup();
      const d = deferred();
      onSuggestAfter.mockReturnValue(d.promise);
      renderEditor();
      await user.type(screen.getByLabelText("Before text"), "gj");
      await user.click(screen.getByRole("button", {name: "Suggest after text"}));
      await user.type(screen.getByLabelText("Before text"), "!");
      await act(async () => {
        d.resolve("suggested");
      });
      expect(screen.getByLabelText("After text")).toHaveValue("");
    });

    it("discards a late error if the user edited meanwhile", async () => {
      const user = userEvent.setup();
      const d = deferred();
      onSuggestAfter.mockReturnValue(d.promise);
      renderEditor();
      await user.type(screen.getByLabelText("Before text"), "gj");
      await user.click(screen.getByRole("button", {name: "Suggest after text"}));
      await user.type(screen.getByLabelText("Before text"), "!");
      await act(async () => {
        d.reject(new Error("boom"));
      });
      expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    });

    it("does not refill After after Add was clicked while pending", async () => {
      const user = userEvent.setup();
      const d = deferred();
      onSuggestAfter.mockReturnValue(d.promise);
      onAdd.mockResolvedValue(makeExample(1, "gj", "mine"));
      renderEditor();
      await user.type(screen.getByLabelText("Before text"), "gj");
      await user.type(screen.getByLabelText("After text"), "mine");
      await user.click(screen.getByRole("button", {name: "Suggest after text"}));
      await user.click(screen.getByRole("button", {name: "Add"}));
      await waitFor(() =>
        expect(screen.getByLabelText("After text")).toHaveValue(""),
      );
      await act(async () => {
        d.resolve("suggested");
      });
      expect(screen.getByLabelText("After text")).toHaveValue("");
    });

    it("announces suggestion failures with role=alert", async () => {
      const user = userEvent.setup();
      onSuggestAfter.mockRejectedValue(new Error("boom"));
      renderEditor();
      await user.type(screen.getByLabelText("Before text"), "gj");
      await user.click(screen.getByRole("button", {name: "Suggest after text"}));
      expect(await screen.findByRole("alert")).toHaveTextContent(
        /Failed to suggest: .*boom/,
      );
    });

    it("moves focus to the After input once a suggestion is applied", async () => {
      const user = userEvent.setup();
      onSuggestAfter.mockResolvedValue("Well fought!");
      renderEditor();
      await user.type(screen.getByLabelText("Before text"), "gj");
      await user.click(screen.getByRole("button", {name: "Suggest after text"}));
      await waitFor(() =>
        expect(screen.getByLabelText("After text")).toHaveFocus(),
      );
    });

    it("has a helpful title that depends on whether Before is filled", async () => {
      const user = userEvent.setup();
      renderEditor();
      const btn = screen.getByRole("button", {name: "Suggest after text"});
      expect(btn).toHaveAttribute("title", "Type a Before first");
      await user.type(screen.getByLabelText("Before text"), "gj");
      expect(btn).toHaveAttribute(
        "title",
        "Draft the After in this character's voice",
      );
    });
  });
});
