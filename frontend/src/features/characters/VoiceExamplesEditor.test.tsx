import {render, screen, waitFor} from "@testing-library/react";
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

  beforeEach(() => {
    onAdd = vi.fn();
    onRemove = vi.fn();
    onUpdate = vi.fn();
    onGenerate = vi.fn();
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
});
