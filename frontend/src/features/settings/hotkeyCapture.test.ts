import {describe, it, expect} from "vitest";
import {comboFromKeyEvent} from "./hotkeyCapture";

const ev = (code: string, mods: Partial<Record<"ctrlKey" | "altKey" | "shiftKey" | "metaKey", boolean>> = {}) => ({
  code,
  ctrlKey: false,
  altKey: false,
  shiftKey: false,
  metaKey: false,
  ...mods,
});

describe("comboFromKeyEvent", () => {
  it.each([
    [ev("KeyT", {ctrlKey: true, shiftKey: true}), "Ctrl+Shift+T"],
    [ev("Digit1", {shiftKey: true}), "Shift+1"],
    [ev("Space", {ctrlKey: true, metaKey: true}), "Ctrl+Win+Space"],
    [ev("KeyK", {metaKey: true, altKey: true, shiftKey: true, ctrlKey: true}), "Ctrl+Alt+Shift+Win+K"],
    [ev("ArrowUp", {altKey: true}), "Alt+Up"],
    [ev("ArrowDown", {altKey: true}), "Alt+Down"],
    [ev("ArrowLeft", {altKey: true}), "Alt+Left"],
    [ev("ArrowRight", {altKey: true}), "Alt+Right"],
    [ev("F5"), "F5"],
    [ev("F24", {ctrlKey: true}), "Ctrl+F24"],
    [ev("PageUp", {ctrlKey: true}), "Ctrl+PageUp"],
    [ev("Delete", {ctrlKey: true}), "Ctrl+Delete"],
    [ev("Enter", {altKey: true}), "Alt+Enter"],
  ])("maps %j to %s", (e, combo) => {
    expect(comboFromKeyEvent(e)).toEqual({kind: "combo", combo});
  });

  it.each(["ControlLeft", "ControlRight", "AltLeft", "AltRight", "ShiftLeft", "ShiftRight", "MetaLeft", "MetaRight", "OSLeft", "OSRight"])(
    "treats %s as pending",
    (code) => {
      expect(comboFromKeyEvent(ev(code, {ctrlKey: true}))).toEqual({kind: "pending"});
    },
  );

  it("cancels on bare Escape", () => {
    expect(comboFromKeyEvent(ev("Escape"))).toEqual({kind: "cancel"});
  });

  it("errors on a bare letter", () => {
    expect(comboFromKeyEvent(ev("KeyT"))).toEqual({
      kind: "error",
      message: "Add a modifier: Ctrl, Alt, Shift or Win",
    });
  });

  it("errors on unsupported codes", () => {
    expect(comboFromKeyEvent(ev("NumpadAdd", {ctrlKey: true}))).toEqual({
      kind: "error",
      message: "NumpadAdd can't be used as a hotkey",
    });
  });

  it("errors on Escape with a modifier", () => {
    expect(comboFromKeyEvent(ev("Escape", {ctrlKey: true})).kind).toBe("error");
  });
});
