import {describe, it, expect, vi, beforeEach} from "vitest";

const off = vi.fn();
const on = vi.fn((_name: string, _cb: (ev: {data: unknown}) => void) => off);

vi.mock("@wailsio/runtime", () => ({
  Events: {On: (name: string, cb: (ev: {data: unknown}) => void) => on(name, cb)},
}));
vi.mock("../../bindings/github.com/RGonzalezTech/rp-companion/internal/bridge/index.js", () => ({
  AppService: {},
}));

import {onOverlayState, OVERLAY_STATE_EVENT} from "./api-adapter";

describe("onOverlayState", () => {
  beforeEach(() => {
    on.mockClear();
    off.mockClear();
  });

  it("subscribes to the overlay:state event", () => {
    onOverlayState(() => {});
    expect(OVERLAY_STATE_EVENT).toBe("overlay:state");
    expect(on).toHaveBeenCalledWith("overlay:state", expect.any(Function));
  });

  it.each(["off", "passive", "interactive"])("forwards %s", (state) => {
    const cb = vi.fn();
    onOverlayState(cb);
    on.mock.calls[0][1]({data: state});
    expect(cb).toHaveBeenCalledWith(state);
  });

  it("ignores payloads that are not a known state", () => {
    const cb = vi.fn();
    onOverlayState(cb);
    const handler = on.mock.calls[0][1];
    handler({data: "bogus"});
    handler({data: 42});
    handler({data: undefined});
    expect(cb).not.toHaveBeenCalled();
  });

  it("returns the unsubscribe function", () => {
    const unsub = onOverlayState(() => {});
    unsub();
    expect(off).toHaveBeenCalledTimes(1);
  });
});
