import { describe, expect, it, vi } from "vitest";
import * as api from "./api";
import type { Extension, ExtensionActReply, ExtensionShown } from "./api";
import { list } from "./extensionlist";
import { partsOpen, placesIn, setPartOpen, shownPlace, widensTab, type ShownSpec } from "./extensionshown";
import * as meta from "./metadata";
import { extensionFixture } from "./test/fakeExtensions";
import type { View } from "./ui/blocks/types";
import { flush } from "./test/flush";

vi.mock("./api", async (importOriginal) => {
  const { toApiError, failInto } = await import("./apiError");
  return {
    ...(await importOriginal<typeof import("./api")>()),
    toApiError,
    failInto,
    rows: vi.fn(() => Promise.resolve([])),
    showExtensionPlace: vi.fn(),
    extensionAct: vi.fn(),
    closeExtensionDialog: vi.fn(() => Promise.resolve()),
    reachExtension: vi.fn(),
    savePanel: vi.fn(() => Promise.resolve()),
  };
});
vi.mock("./notice", () => ({ say: vi.fn() }));
vi.mock("./searchfield", () => ({ typeText: vi.fn(), enter: vi.fn() }));
vi.mock("./viewer", () => ({ openInItsFolder: vi.fn() }));

const START: View = {
  id: "start",
  blocks: [
    { type: "empty", title: "Not looked up yet" },
    { type: "actions", items: [{ id: "find", label: "Find source online", variant: "primary" }] },
  ],
};

const SPEC: ShownSpec = {
  extension: "source-lookup",
  place: "source",
  in: "viewer",
  aim: "",
  names: () => ({ name: "Source lookup", title: "Source" }),
};

const shown = (over: Partial<ExtensionShown>): ExtensionShown => ({
  shown: "",
  view: null,
  held: false,
  outside: false,
  failure: "",
  code: "",
  message: "",
  misfit: false,
  missingComponent: "",
  missingEntry: "",
  ...over,
});

/** The next asks answer these, in turn; each with its own give-up. */
function answers(...got: (ExtensionShown | Promise<ExtensionShown>)[]): ReturnType<typeof vi.fn>[] {
  const cancels = got.map(() => vi.fn());
  let i = 0;
  vi.mocked(api.showExtensionPlace).mockImplementation(() => {
    const at = i++;
    return { done: Promise.resolve(got[at] ?? shown({})), cancel: cancels[at] ?? vi.fn() };
  });
  return cancels;
}

/** A reply to a press that changes nothing. */
const actReply = (): ExtensionActReply => ({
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
  data: null,
  openFile: 0,
  knownTags: [],
  written: { added: 0, removed: 0, files: 0, made: [], claims: 0, step: 0 },
  refused: [],
});

describe("a place shown", () => {
  it("asks its view with the file, keeps it, sends a press to the view Go kept, and lets Go forget it when hidden", async () => {
    answers(shown({ shown: "v1", view: START }));
    const s = shownPlace(SPEC);
    s.show("shown", 7);
    expect(s.state.value.kind).toBe("loading");
    await flush();
    expect(api.showExtensionPlace).toHaveBeenCalledWith(
      expect.objectContaining({ extension: "source-lookup", place: "source", file: 7, why: "shown", width: 360 }),
    );
    expect(s.state.value.kind).toBe("ready");
    expect(s.place.shown.value?.view.id).toBe("start");
    vi.mocked(api.extensionAct).mockReturnValue(new Promise(() => undefined));
    s.place.press({ action: "find", values: {}, key: "find" });
    expect(api.extensionAct).toHaveBeenCalledWith({ dialog: "v1", view: "start", action: "find", values: {} });
    s.hide();
    expect(api.closeExtensionDialog).toHaveBeenCalledWith("v1");
    expect(s.place.shown.value).toBeNull();
  });

  it("gives up the ask under way when the file changes, and never takes its late answer", async () => {
    let first: (v: ExtensionShown) => void = () => undefined;
    const late = new Promise<ExtensionShown>((r) => (first = r));
    const cancels = answers(late, shown({ shown: "v2", view: { id: "matches", blocks: [] } }));
    const s = shownPlace(SPEC);
    s.show("shown", 7);
    s.show("file", 8);
    expect(cancels[0]).toHaveBeenCalled();
    await flush();
    first(shown({ shown: "v1", view: START }));
    await flush();
    expect(s.place.shown.value?.view.id).toBe("matches");
    expect(s.file.value).toBe(8);
    expect(vi.mocked(api.showExtensionPlace).mock.calls[1]?.[0].why).toBe("file");
  });

  it("sends no press of the last file's view while another file's is on its way", async () => {
    let second: (v: ExtensionShown) => void = () => undefined;
    answers(shown({ shown: "v1", view: START }), new Promise<ExtensionShown>((r) => (second = r)));
    const s = shownPlace(SPEC);
    s.show("shown", 7);
    await flush();
    s.show("file", 8);
    const find = { action: "find", values: {}, key: "find" };
    vi.mocked(api.extensionAct).mockClear().mockResolvedValue(actReply());
    s.place.press(find);
    expect(api.extensionAct).not.toHaveBeenCalled();
    expect(s.file.value).toBe(7); // the view shown is still file 7's
    second(shown({ shown: "v2", view: START }));
    await flush();
    expect(s.file.value).toBe(8);
    s.place.press(find);
    expect(api.extensionAct).toHaveBeenCalledWith(expect.objectContaining({ dialog: "v2" }));
  });

  it("shows no view of the last file when the ask for another was given up", async () => {
    answers(shown({ shown: "v1", view: START }), shown({ failure: "cancelled" }));
    const s = shownPlace(SPEC);
    s.show("shown", 7);
    await flush();
    s.show("file", 8);
    await flush();
    expect(s.place.shown.value).toBeNull();
    expect(s.state.value.kind).toBe("idle");
  });

  it("says a file held back, a tool not reachable, a failure, and the extension off", async () => {
    const off = Promise.reject(new Error("off", { cause: { code: "refused", message: "", reason: "extension_off" } }));
    off.catch(() => undefined); // taken only by the last ask
    answers(shown({ held: true }), shown({ failure: "refused" }), shown({ failure: "timed_out" }), off);
    const s = shownPlace(SPEC);
    const kinds: string[] = [];
    for (const why of ["shown", "again", "again", "again"] as const) {
      s.show(why, 7);
      await flush();
      kinds.push(s.state.value.kind);
    }
    expect(kinds).toEqual(["held", "unreachable", "failed", "off"]);
  });

  it("goes back to its view, or to not asked, when the ask under way answers cancelled", async () => {
    answers(shown({ shown: "v1", view: START }), shown({ failure: "cancelled" }));
    const s = shownPlace(SPEC);
    s.show("shown", 7);
    await flush();
    s.show("again", 7);
    await flush();
    expect(s.state.value.kind).toBe("ready");
    expect(s.place.shown.value?.view.id).toBe("start");
    answers(shown({ failure: "cancelled" }));
    const fresh = shownPlace(SPEC);
    fresh.show("shown", 7);
    await flush();
    expect(fresh.state.value.kind).toBe("idle");
  });

  it("asks its view again when a press finds it gone in Go", async () => {
    answers(shown({ shown: "v1", view: START }), shown({ shown: "v2", view: START }));
    vi.mocked(api.extensionAct).mockRejectedValue(
      new Error("gone", { cause: { code: "not_found", reason: "extension_dialog_gone", message: "" } }),
    );
    const s = shownPlace(SPEC);
    s.show("shown", 7);
    await flush();
    s.place.press({ action: "find", values: {}, key: "find" });
    await flush();
    await flush();
    expect(vi.mocked(api.showExtensionPlace).mock.calls.map((c) => c[0].why)).toEqual(["shown", "again"]);
    expect(s.place.shown.value?.problem).toBeNull();
  });

  it("asks again after the view's refresh, while shown", async () => {
    vi.useFakeTimers();
    answers(shown({ shown: "v1", view: { ...START, refresh: 5 } }), shown({ shown: "v2", view: START }));
    const s = shownPlace({ ...SPEC, in: "tab", aim: "Refs" });
    s.show("shown");
    await vi.advanceTimersByTimeAsync(0);
    await vi.advanceTimersByTimeAsync(5000);
    const second = vi.mocked(api.showExtensionPlace).mock.calls[1]?.[0];
    expect(second).toEqual(expect.objectContaining({ why: "refresh", aim: "Refs", width: 820 }));
    s.hide();
  });

  it("does not refresh while a press waits, and plans the refresh anew once it is done", async () => {
    vi.useFakeTimers();
    answers(shown({ shown: "v1", view: { ...START, refresh: 5 } }), shown({ shown: "v1", view: START }));
    let answer: (r: ExtensionActReply) => void = () => undefined;
    vi.mocked(api.extensionAct).mockReturnValue(new Promise((r) => (answer = r)));
    const s = shownPlace({ ...SPEC, in: "tab" });
    s.show("shown");
    await vi.advanceTimersByTimeAsync(0);
    s.place.press({ action: "find", values: {}, key: "find" });
    await vi.advanceTimersByTimeAsync(6000);
    expect(api.showExtensionPlace).toHaveBeenCalledTimes(1);
    answer(actReply());
    await vi.advanceTimersByTimeAsync(0);
    expect(s.place.shown.value?.view.id).toBe("start");
    await vi.advanceTimersByTimeAsync(5000);
    expect(vi.mocked(api.showExtensionPlace).mock.calls[1]?.[0].why).toBe("refresh");
    s.hide();
  });

  it("gives up a refresh on its way for a press, takes the press's reply, and plans the refresh anew", async () => {
    vi.useFakeTimers();
    const refreshing: View = { ...START, refresh: 5 };
    let late: (v: ExtensionShown) => void = () => undefined;
    const cancels = answers(shown({ shown: "v1", view: refreshing }), new Promise<ExtensionShown>((r) => (late = r)));
    let answer: (r: ExtensionActReply) => void = () => undefined;
    vi.mocked(api.extensionAct)
      .mockClear()
      .mockReturnValue(new Promise((r) => (answer = r)));
    const s = shownPlace({ ...SPEC, in: "tab" });
    s.show("shown");
    await vi.advanceTimersByTimeAsync(0);
    await vi.advanceTimersByTimeAsync(5000);
    expect(s.state.value.kind).toBe("loading");
    s.place.press({ action: "find", values: {}, key: "find" });
    expect(cancels[1]).toHaveBeenCalledTimes(1);
    expect(s.state.value.kind).toBe("ready");
    expect(api.extensionAct).toHaveBeenCalledWith(expect.objectContaining({ dialog: "v1", action: "find" }));
    late(shown({ shown: "v2", view: { id: "late", blocks: [] } }));
    await vi.advanceTimersByTimeAsync(0);
    expect(s.place.shown.value?.view.id).toBe("start");
    answer({ ...actReply(), view: { ...refreshing, id: "found" } });
    await vi.advanceTimersByTimeAsync(0);
    expect(s.place.shown.value?.view.id).toBe("found");
    await vi.advanceTimersByTimeAsync(5000);
    expect(api.showExtensionPlace).toHaveBeenCalledTimes(3);
    s.hide();
  });

  it("asks and says nothing after Start again when it was hidden before the tool answered", async () => {
    answers(shown({ shown: "v1", view: START }));
    let started: (e: Extension) => void = () => undefined;
    let refuse: (err: unknown) => void = () => undefined;
    vi.mocked(api.reachExtension)
      .mockReturnValueOnce(new Promise((r) => (started = r)))
      .mockReturnValueOnce(new Promise((_, r) => (refuse = r)));
    const s = shownPlace(SPEC);
    s.wake("start");
    s.hide();
    expect(s.waking.value).toBe(false);
    s.wake("start");
    started(extensionFixture());
    await flush();
    expect(api.showExtensionPlace).not.toHaveBeenCalled();
    expect(s.waking.value).toBe(true); // the second one's, which the first's end leaves
    s.hide();
    refuse(new Error("no start"));
    await flush();
    expect(s.state.value.kind).toBe("idle");
  });
});

describe("the places an extension draws", () => {
  const e = extensionFixture({
    granted: ["ui.viewer"],
    places: [
      { id: "source", in: "viewer", title: { en: "Source" }, kinds: ["image"] },
      { id: "map", in: "tab", title: { en: "Map" }, kinds: [] },
    ],
  });

  it("draws a viewer place for the kinds it names, only granted, and none while every extension is off", () => {
    expect(placesIn([e], true, "viewer", "image").map((p) => p.place.id)).toEqual(["source"]);
    expect(placesIn([e], true, "viewer", "video")).toEqual([]);
    expect(placesIn([e], true, "tab")).toEqual([]);
    expect(placesIn([{ ...e, granted: ["ui.tab"] }], true, "tab").map((p) => p.place.id)).toEqual(["map"]);
    expect(placesIn([e], false, "viewer", "image")).toEqual([]);
  });
});

describe("a viewer part's fold", () => {
  it("is kept with the panel's folds and survives a reload of the setting, a removed extension's dropped", async () => {
    const e = extensionFixture({ id: "source-lookup" });
    list.value = { on: true, extensions: [e], notice: null, profile: [], minLevel: "any" };
    meta.takePanel({ ...meta.defaultPanel(), extensions: ["gone/part"] });
    setPartOpen("source-lookup", "source", true);
    const saved = vi.mocked(api.savePanel).mock.lastCall?.[0];
    expect(saved?.extensions).toEqual(["source-lookup/source"]);
    meta.takePanel(meta.defaultPanel());
    expect(partsOpen.value.has("source-lookup/source")).toBe(false);
    meta.takePanel(saved);
    expect(partsOpen.value.has("source-lookup/source")).toBe(true);
    setPartOpen("source-lookup", "source", false);
    await vi.waitFor(() => expect(vi.mocked(api.savePanel).mock.lastCall?.[0].extensions).toEqual([]));
  });
});

describe("a tab's width", () => {
  const view = (...types: ("image" | "table" | "heading")[]): View => ({
    id: "v",
    blocks: types.map((type) =>
      type === "image"
        ? { type, mime: "image/png", data: "QUJD", width: 2, height: 2, alt: "A" }
        : type === "table"
          ? { type, columns: [{ id: "a", label: "A" }], rows: [] }
          : { type, text: "Hi" },
    ),
  });

  it("is the tab's when the first block is an image or a table, else measure", () => {
    expect(widensTab(view("image", "heading"))).toBe(true);
    expect(widensTab(view("table"))).toBe(true);
    expect(widensTab(view("heading", "image"))).toBe(false);
    expect(widensTab(view())).toBe(false);
    expect(widensTab(undefined)).toBe(false);
  });
});
