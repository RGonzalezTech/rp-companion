// Cross-window messaging between the main, settings and character windows.
// Wire format (channel name and message shapes) is shared by every window, so
// keep it stable.

export const APP_CHANNEL = "rp-companion";

export type AppMessage =
  | {type: "settings-saved"}
  | {type: "character-saved"}
  | {type: "always-on-top-changed"; enabled: boolean};

function isAppMessage(data: unknown): data is AppMessage {
  if (typeof data !== "object" || data === null) return false;
  const msg = data as {type?: unknown; enabled?: unknown};
  switch (msg.type) {
    case "settings-saved":
    case "character-saved":
      return true;
    case "always-on-top-changed":
      return typeof msg.enabled === "boolean";
    default:
      return false;
  }
}

/** Best-effort broadcast to the other windows; never throws. */
export function postAppMessage(msg: AppMessage): void {
  if (typeof BroadcastChannel === "undefined") return;
  let channel: BroadcastChannel | undefined;
  try {
    channel = new BroadcastChannel(APP_CHANNEL);
    channel.postMessage(msg);
  } catch (e) {
    console.warn(`Failed to broadcast ${msg.type}:`, e);
  } finally {
    try {
      channel?.close();
    } catch {
      // nothing useful to do
    }
  }
}

/** Listen for app messages from other windows. Returns an unsubscribe function. */
export function subscribeAppMessages(handler: (msg: AppMessage) => void): () => void {
  if (typeof BroadcastChannel === "undefined") return () => {};
  const channel = new BroadcastChannel(APP_CHANNEL);
  channel.onmessage = (e: MessageEvent) => {
    if (isAppMessage(e.data)) handler(e.data);
  };
  return () => channel.close();
}
