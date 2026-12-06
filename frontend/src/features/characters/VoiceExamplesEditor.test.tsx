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
  let onGenerate: any;

  beforeEach(() => {
    onAdd = vi.fn();
    onRemove = vi.fn();
    onGenerate = vi.fn();
  });

  it("renders empty state message when no examples", () => {
    render(
      <VoiceExamplesEditor
        examples={[]}
        characterId={1}
        onAdd={onAdd}
        onRemove={onRemove}
        onGenerate={onGenerate}
      />,
    );
    expect(
      screen.getByText("No voice examples yet. Add some or generate."),
    ).toBeInTheDocument();
  });

  it("renders existing examples with before/after text", () => {
    const examples = [makeExample(1, "Hello", "Hola")];
    render(
      <VoiceExamplesEditor
        examples={examples}
        characterId={1}
        onAdd={onAdd}
        onRemove={onRemove}
        onGenerate={onGenerate}
      />,
    );
    expect(screen.getByText("Hello")).toBeInTheDocument();
    expect(screen.getByText("Hola")).toBeInTheDocument();
  });

  it("calls onRemove when remove button is clicked", async () => {
    const user = userEvent.setup();
    const examples = [makeExample(5, "Hi", "Salut")];
    onRemove.mockResolvedValue(undefined);
    render(
      <VoiceExamplesEditor
        examples={examples}
        characterId={1}
        onAdd={onAdd}
        onRemove={onRemove}
        onGenerate={onGenerate}
      />,
    );
    await user.click(screen.getByLabelText("Remove example"));
    expect(onRemove).toHaveBeenCalledWith(5);
  });

  it("calls onAdd when the Add button is clicked with filled inputs", async () => {
    const user = userEvent.setup();
    onAdd.mockResolvedValue(makeExample(10, "Yeah", "Oui"));
    render(
      <VoiceExamplesEditor
        examples={[]}
        characterId={1}
        onAdd={onAdd}
        onRemove={onRemove}
        onGenerate={onGenerate}
      />,
    );
    await user.type(screen.getByLabelText("Before text"), "Yeah");
    await user.type(screen.getByLabelText("After text"), "Oui");
    await user.click(screen.getByRole("button", {name: "Add"}));
    await waitFor(() => {
      expect(onAdd).toHaveBeenCalledWith("Yeah", "Oui");
    });
  });

  it("disables Add button when inputs are empty", () => {
    render(
      <VoiceExamplesEditor
        examples={[]}
        characterId={1}
        onAdd={onAdd}
        onRemove={onRemove}
        onGenerate={onGenerate}
      />,
    );
    expect(screen.getByRole("button", {name: "Add"})).toBeDisabled();
  });

  it("calls onGenerate when Generate button is clicked", async () => {
    const user = userEvent.setup();
    onGenerate.mockResolvedValue([]);
    render(
      <VoiceExamplesEditor
        examples={[]}
        characterId={1}
        onAdd={onAdd}
        onRemove={onRemove}
        onGenerate={onGenerate}
      />,
    );
    await user.click(screen.getByRole("button", {name: "Generate Examples"}));
    expect(onGenerate).toHaveBeenCalled();
  });

  it("disables Generate button when characterId is null", () => {
    render(
      <VoiceExamplesEditor
        examples={[]}
        characterId={null}
        onAdd={onAdd}
        onRemove={onRemove}
        onGenerate={onGenerate}
      />,
    );
    expect(
      screen.getByRole("button", {name: "Generate Examples"}),
    ).toBeDisabled();
  });

  it("shows error when add fails", async () => {
    const user = userEvent.setup();
    onAdd.mockRejectedValue(new Error("boom"));
    render(
      <VoiceExamplesEditor
        examples={[]}
        characterId={1}
        onAdd={onAdd}
        onRemove={onRemove}
        onGenerate={onGenerate}
      />,
    );
    await user.type(screen.getByLabelText("Before text"), "x");
    await user.type(screen.getByLabelText("After text"), "y");
    await user.click(screen.getByRole("button", {name: "Add"}));
    expect(await screen.findByText(/Failed to add/)).toBeInTheDocument();
  });

  it("shows error when generate fails", async () => {
    const user = userEvent.setup();
    onGenerate.mockRejectedValue(new Error("boom"));
    render(
      <VoiceExamplesEditor
        examples={[]}
        characterId={1}
        onAdd={onAdd}
        onRemove={onRemove}
        onGenerate={onGenerate}
      />,
    );
    await user.click(screen.getByRole("button", {name: "Generate Examples"}));
    expect(
      await screen.findByText(/Generation failed/),
    ).toBeInTheDocument();
  });
});
