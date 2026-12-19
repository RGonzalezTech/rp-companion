import { describe, expect, it } from "vitest";
import themeCss from "../../styles/theme.css?raw";

// `body` sets `--wails-draggable: drag`, and the property inherits. Wails starts
// a native window drag on the first mousemove after mousedown on a draggable
// element, which swallows the mouseup — so a click with any jitter never fires.
// Interactive controls must opt out with `no-drag`. jsdom has no Wails drag
// runtime, so we guard the stylesheet itself.
function declarationsFor(selector: string): string | undefined {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const css = themeCss.replace(/\/\*[\s\S]*?\*\//g, "");
  const match = css.match(new RegExp(`(?:^|\\})\\s*${escaped}\\s*\\{([^}]*)\\}`, "m"));
  return match?.[1];
}

describe("CharacterSelect drag region", () => {
  it("loads the real stylesheet, where body is the drag region", () => {
    expect(declarationsFor("body")).toMatch(/--wails-draggable:\s*drag/);
  });

  it("opts the whole character select out of the Wails window-drag region", () => {
    const decls = declarationsFor(".character-select");
    expect(decls, "expected a .character-select rule in theme.css").toBeDefined();
    expect(decls).toMatch(/--wails-draggable:\s*no-drag/);
  });
});
