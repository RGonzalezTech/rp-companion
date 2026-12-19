import {describe, it, expect} from "vitest";
import {comboFromKeyEvent} from "./hotkeyCapture";

type Mods = Partial<Record<"ctrlKey" | "altKey" | "shiftKey" | "metaKey", boolean>> & {key?: string};

const ev = (code: string, mods: Mods = {}) => ({
  code,
  key: "",
  ctrlKey: false,
  altKey: false,
  shiftKey: false,
  metaKey: false,
  ...mods,
});

describe("comboFromKeyEvent", () => {
  it.each([
    [ev("KeyT", {ctrlKey: true, shiftKey: true}), "Ctrl+Shift+T"],
    [ev("Digit1", {ctrlKey: true, shiftKey: true}), "Ctrl+Shift+1"],
    [ev("F5", {shiftKey: true}), "Shift+F5"],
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
      message: "Add Ctrl, Alt or Win (Shift alone isn't enough)",
    });
  });

  it.each([
    ev("KeyT", {shiftKey: true}),
    ev("Digit1", {shiftKey: true}),
    ev("ArrowUp", {shiftKey: true}),
  ])("errors on Shift alone with a non-F-key: %j", (e) => {
    expect(comboFromKeyEvent(e)).toEqual({
      kind: "error",
      message: "Add Ctrl, Alt or Win (Shift alone isn't enough)",
    });
  });

  describe("keyboard layouts", () => {
    it("uses the layout's letter on QWERTZ (physical Y types Z)", () => {
      expect(comboFromKeyEvent(ev("KeyY", {key: "z", ctrlKey: true, shiftKey: true}))).toEqual({
        kind: "combo",
        combo: "Ctrl+Shift+Z",
      });
    });

    it("uses the layout's letter on AZERTY (physical Q types A)", () => {
      expect(comboFromKeyEvent(ev("KeyQ", {key: "a", ctrlKey: true}))).toEqual({kind: "combo", combo: "Ctrl+A"});
    });

    it("uses the layout's letter for an AZERTY letter on a non-Key code (Semicolon types M)", () => {
      expect(comboFromKeyEvent(ev("Semicolon", {key: "m", ctrlKey: true}))).toEqual({kind: "combo", combo: "Ctrl+M"});
    });

    it("falls back to the physical key for non-Latin letters", () => {
      expect(comboFromKeyEvent(ev("KeyZ", {key: "я", ctrlKey: true}))).toEqual({kind: "combo", combo: "Ctrl+Z"});
    });

    it("keeps using code for digits even when key is a symbol", () => {
      expect(comboFromKeyEvent(ev("Digit1", {key: "&", ctrlKey: true}))).toEqual({kind: "combo", combo: "Ctrl+1"});
    });
  });

  it.each(["", "Unidentified"])("errors on an unidentified key code %j", (code) => {
    expect(comboFromKeyEvent(ev(code, {ctrlKey: true}))).toEqual({
      kind: "error",
      message: "That key can't be used as a hotkey",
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
