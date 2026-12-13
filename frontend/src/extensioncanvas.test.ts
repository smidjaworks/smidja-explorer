import { beforeEach, describe, expect, it, vi, type Mock } from "vitest";
import * as api from "./api";
import type { ExtensionActReply, ExtensionBridgeReply } from "./api";
import { canvasHost, DENIED_EVERY_MS, resetDenied, tellDenied, type CanvasOf } from "./extensioncanvas";
import { place } from "./extensionplace";
import { say } from "./notice";
import type { View } from "./ui/blocks/types";
import * as viewer from "./viewer";

vi.mock("./api", async () => {
  const { toApiError } = await import("./apiError");
  const { pictureBlob } = await import("./api/extensioncanvas");
  return {
    toApiError,
    pictureBlob,
    rows: vi.fn(() => Promise.resolve([])),
    extensionBridge: vi.fn(),
    extensionCanvasCall: vi.fn(),
    extensionCanvasOpens: vi.fn(),
    extensionCanvasGrew: vi.fn(() => Promise.resolve()),
  };
});
vi.mock("../bindings/reflib/internal/app/feature/extensions/extensionservice", () => ({}));
vi.mock("./notice", () => ({ say: vi.fn() }));
vi.mock("./searchfield", () => ({ typeText: vi.fn(), enter: vi.fn() }));
vi.mock("./viewer", () => ({ openInItsFolder: vi.fn() }));
vi.mock("./settings", () => ({ theme: () => "paper" }));
vi.mock("./extensionshown", () => ({ themeNow: () => "light" }));

const NOTHING = { added: 0, removed: 0, files: 0, made: [], claims: 0, step: 0 };

const bridged = (over: Partial<ExtensionBridgeReply>): ExtensionBridgeReply => ({
  value: null,
  error: "",
  permission: "",
  written: NOTHING,
  refused: [],
  ...over,
});

const acted = (over: Partial<ExtensionActReply>): ExtensionActReply => ({
  checks: {},
  failure: "",
  code: "",
  message: "",
  misfit: "",
  view: null,
  patch: [],
  close: false,
  errors: {},
  toast: "",
  openSearch: "",
  openFile: 0,
  data: null,
  knownTags: [],
  written: NOTHING,
  refused: [],
  ...over,
});

const VIEW: View = { id: "timer", blocks: [{ type: "canvas", component: "timer" }] };

/** A tab's place with its view shown, whose presses answer `reply`. */
function tabOf(reply: ExtensionActReply = acted({}), shown = "s1"): CanvasOf & { leave: Mock<() => void> } {
  const p = place({ send: () => Promise.resolve(reply), replied: vi.fn() });
  p.show(VIEW);
  return {
    shown: () => shown,
    extension: "gesture-timer",
    name: "Gesture timer",
    title: "Timer",
    place: p,
    item: 0,
    leave: vi.fn<() => void>(),
  };
}

beforeEach(() => {
  vi.clearAllMocks();
  resetDenied();
});

describe("a canvas's calls", () => {
  it("asks Go for the view kept now and hands the value on", async () => {
    vi.mocked(api.extensionBridge).mockResolvedValue(bridged({ value: { name: "a.png" } }));
    const host = canvasHost(tabOf());
    expect(await host.call("file.detail", { ref: 7 })).toEqual({ value: { name: "a.png" } });
    expect(api.extensionBridge).toHaveBeenCalledWith("s1", "file.detail", { ref: 7 });
    expect(say).not.toHaveBeenCalled();
  });

  it("makes a picture a Blob, and fails one that is no picture", async () => {
    vi.mocked(api.extensionBridge).mockResolvedValue(bridged({ value: { mime: "image/webp", data: btoa("abc") } }));
    const host = canvasHost(tabOf());
    const got = await host.call("file.thumbnail", { ref: 7 });
    expect("value" in got && got.value instanceof Blob && got.value.type === "image/webp" && got.value.size === 3).toBe(
      true,
    );
    vi.mocked(api.extensionBridge).mockResolvedValue(bridged({ value: { mime: "text/html", data: btoa("<p>") } }));
    expect(await host.call("file.preview", { ref: 7 })).toEqual({ error: "failed" });
    vi.mocked(api.extensionBridge).mockResolvedValue(bridged({ value: { mime: "image/png", data: "not base64!" } }));
    expect(await host.call("file.preview", { ref: 7 })).toEqual({ error: "failed" });
  });

  it("tells the component denied and the owner which permission, once a minute per extension", async () => {
    vi.mocked(api.extensionBridge).mockResolvedValue(bridged({ error: "denied", permission: "tags.add" }));
    const host = canvasHost(tabOf());
    expect(await host.call("tags.add", { refs: [7], names: ["pose"] })).toEqual({ error: "denied" });
    expect(await host.call("tags.add", { refs: [7], names: ["pose"] })).toEqual({ error: "denied" });
    expect(say).toHaveBeenCalledTimes(1);
    expect(say).toHaveBeenCalledWith({
      kind: "canvasDenied",
      id: "gesture-timer",
      name: "Gesture timer",
      permission: "tags.add",
    });
  });

  it("says a refusal again after a minute, and another extension's at once", () => {
    expect(tellDenied("a", "A", "tags.add", 1000)).toBe(true);
    expect(tellDenied("a", "A", "file.preview", 1000 + DENIED_EVERY_MS - 1)).toBe(false);
    expect(tellDenied("b", "B", "tags.add", 1001)).toBe(true);
    expect(tellDenied("a", "A", "tags.add", 1000 + DENIED_EVERY_MS)).toBe(true);
  });

  it("says a write with its step, as a place's reply is said", async () => {
    const written = { ...NOTHING, added: 1, files: 2, step: 9 };
    vi.mocked(api.extensionBridge).mockResolvedValue(bridged({ value: { files: 2 }, written }));
    const host = canvasHost(tabOf());
    expect(await host.call("tags.add", { refs: [7, 8], names: ["pose"] })).toEqual({ value: { files: 2 } });
    expect(say).toHaveBeenCalledWith({
      kind: "placeReplied",
      reply: { toast: "", written, refused: [] },
      extension: "Gesture timer",
      command: "Timer",
    });
  });

  it("answers a code, never throws: no view kept, or Go refused before the call", async () => {
    const none = canvasHost(tabOf(acted({}), ""));
    expect(await none.call("search", {})).toEqual({ error: "cancelled" });
    expect(await none.tool("timer", "tick", null)).toEqual({ error: "cancelled" });
    expect(api.extensionBridge).not.toHaveBeenCalled();
    vi.mocked(api.extensionBridge).mockRejectedValue(new Error("gone"));
    vi.mocked(api.extensionCanvasCall).mockRejectedValue(new Error("off"));
    const host = canvasHost(tabOf());
    expect(await host.call("search", {})).toEqual({ error: "failed" });
    expect(await host.tool("timer", "tick", null)).toEqual({ error: "failed" });
  });

  it("calls the component's own tool and hands its reply or its failure on", async () => {
    vi.mocked(api.extensionCanvasCall).mockResolvedValue(bridged({ value: { image: "data:," } }));
    const host = canvasHost(tabOf());
    expect(await host.tool("compare", "match-preview", { item: "m1" })).toEqual({ value: { image: "data:," } });
    expect(api.extensionCanvasCall).toHaveBeenCalledWith("s1", "compare", "match-preview", { item: "m1" });
    vi.mocked(api.extensionCanvasCall).mockResolvedValue(bridged({ error: "limit" }));
    expect(await host.tool("compare", "match-preview", {})).toEqual({ error: "limit" });
  });
});

describe("a canvas's action", () => {
  it("is a press of the place: the reply's data is the answer and is handed to the place's canvases", async () => {
    const of = tabOf(acted({ data: { step: 2 } }));
    expect(await canvasHost(of).action("next", { pose: 3 })).toEqual({ value: { step: 2 } });
    expect(of.place.handed.value).toEqual({ count: 1, data: { step: 2 } });
    expect(canvasHost(of).handed).toEqual({ count: 1, data: { step: 2 } });
    expect(await canvasHost(of).action("next", {})).toEqual({ value: { step: 2 } });
    expect(of.place.handed.value?.count).toBe(2);
  });

  it("answers failed for a call that failed or a reply that did not fit, cancelled for one given up", async () => {
    expect(await canvasHost(tabOf(acted({ failure: "timeout" }))).action("next", {})).toEqual({ error: "failed" });
    expect(await canvasHost(tabOf(acted({ misfit: "view" }))).action("next", {})).toEqual({ error: "failed" });
    expect(await canvasHost(tabOf(acted({ failure: "cancelled" }))).action("next", {})).toEqual({ error: "cancelled" });
    const cleared = tabOf();
    cleared.place.clear();
    expect(await canvasHost(cleared).action("next", {})).toEqual({ error: "cancelled" });
  });
});

describe("a canvas's open and toast", () => {
  it("opens a file only once Go said it may, leaving the dialog first", async () => {
    const of = tabOf();
    vi.mocked(api.extensionCanvasOpens).mockResolvedValue(false);
    canvasHost(of).open(7);
    await vi.waitFor(() => expect(api.extensionCanvasOpens).toHaveBeenCalledWith("s1", 7));
    expect(viewer.openInItsFolder).not.toHaveBeenCalled();
    vi.mocked(api.extensionCanvasOpens).mockResolvedValue(true);
    canvasHost(of).open(8);
    await vi.waitFor(() => expect(viewer.openInItsFolder).toHaveBeenCalledWith(8));
    expect(of.leave).toHaveBeenCalledTimes(1);
    vi.mocked(api.extensionCanvasOpens).mockRejectedValue(new Error("gone"));
    canvasHost(of).open(9);
    await Promise.resolve();
    expect(viewer.openInItsFolder).toHaveBeenCalledTimes(1);
  });

  it("says the component's words with the extension named", () => {
    canvasHost(tabOf()).toast("Session done: 20 pictures.");
    expect(say).toHaveBeenCalledWith({
      kind: "canvasSaid",
      text: "Session done: 20 pictures.",
      extension: "Gesture timer",
    });
  });

  it("tells Go the component grew past its place", () => {
    canvasHost(tabOf()).overgrown(980);
    expect(api.extensionCanvasGrew).toHaveBeenCalledWith("s1", 980);
  });
});
