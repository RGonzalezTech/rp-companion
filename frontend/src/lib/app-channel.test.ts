import {describe, it, expect, vi, afterEach} from "vitest";
import {APP_CHANNEL, postAppMessage, subscribeAppMessages} from "./app-channel";

type Instance = {
  name: string;
  postMessage: ReturnType<typeof vi.fn>;
  close: ReturnType<typeof vi.fn>;
  onmessage: ((e: MessageEvent) => void) | null;
};

function stubChannel(opts: {throwOnConstruct?: boolean; throwOnPost?: boolean} = {}) {
  const instances: Instance[] = [];
  class FakeBC implements Instance {
    name: string;
    postMessage = vi.fn(() => {
      if (opts.throwOnPost) throw new Error("post failed");
    });
    close = vi.fn();
    onmessage: ((e: MessageEvent) => void) | null = null;
    constructor(name: string) {
      if (opts.throwOnConstruct) throw new Error("construct failed");
      this.name = name;
      instances.push(this);
    }
  }
  vi.stubGlobal("BroadcastChannel", FakeBC);
  return instances;
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("app-channel", () => {
  it("uses the rp-companion channel name", () => {
    expect(APP_CHANNEL).toBe("rp-companion");
  });

  it("posts a message on the shared channel and closes it", () => {
    const instances = stubChannel();
    postAppMessage({type: "always-on-top-changed", enabled: true});
    expect(instances).toHaveLength(1);
    expect(instances[0].name).toBe("rp-companion");
    expect(instances[0].postMessage).toHaveBeenCalledWith({
      type: "always-on-top-changed",
      enabled: true,
    });
    expect(instances[0].close).toHaveBeenCalled();
  });

  it("does nothing when BroadcastChannel is undefined", () => {
    vi.stubGlobal("BroadcastChannel", undefined);
    expect(() => postAppMessage({type: "settings-saved"})).not.toThrow();
  });

  it("swallows and warns when posting throws", () => {
    const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
    const instances = stubChannel({throwOnPost: true});
    expect(() => postAppMessage({type: "character-saved"})).not.toThrow();
    expect(warn).toHaveBeenCalled();
    expect(instances[0].close).toHaveBeenCalled();
  });

  it("swallows and warns when the constructor throws", () => {
    const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
    stubChannel({throwOnConstruct: true});
    expect(() => postAppMessage({type: "settings-saved"})).not.toThrow();
    expect(warn).toHaveBeenCalled();
  });

  it("delivers incoming messages to the handler", () => {
    const instances = stubChannel();
    const handler = vi.fn();
    subscribeAppMessages(handler);
    instances[0].onmessage?.({data: {type: "settings-saved"}} as MessageEvent);
    expect(handler).toHaveBeenCalledWith({type: "settings-saved"});
  });

  it("ignores messages that are not known app messages", () => {
    const instances = stubChannel();
    const handler = vi.fn();
    subscribeAppMessages(handler);
    instances[0].onmessage?.({data: {type: "nope"}} as MessageEvent);
    instances[0].onmessage?.({data: null} as MessageEvent);
    instances[0].onmessage?.({data: {type: "always-on-top-changed", enabled: "yes"}} as MessageEvent);
    expect(handler).not.toHaveBeenCalled();
  });

  it("closes the channel on unsubscribe", () => {
    const instances = stubChannel();
    const unsubscribe = subscribeAppMessages(vi.fn());
    unsubscribe();
    expect(instances[0].close).toHaveBeenCalled();
  });

  it("returns a no-op unsubscribe when BroadcastChannel is undefined", () => {
    vi.stubGlobal("BroadcastChannel", undefined);
    const unsubscribe = subscribeAppMessages(vi.fn());
    expect(() => unsubscribe()).not.toThrow();
  });
});
