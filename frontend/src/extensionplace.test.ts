import { describe, expect, it, vi } from "vitest";
import type { ExtensionActReply } from "./api";
import {
  isOffRefusal,
  patched,
  place,
  refsOf,
  sent,
  shownAfter,
  toastReplied,
  type PlaceShown,
} from "./extensionplace";
import { say } from "./notice";
import type { Press } from "./ui/blocks/host";
import type { Block, View } from "./ui/blocks/types";

vi.mock("./api", async () => {
  const { toApiError } = await import("./apiError");
  return { toApiError, rows: vi.fn(() => Promise.resolve([{ id: 7, name: "knight.jpg", thumbV: "v1" }])) };
});
vi.mock("./notice", () => ({ say: vi.fn() }));
vi.mock("./searchfield", () => ({ typeText: vi.fn(), enter: vi.fn() }));
vi.mock("./viewer", () => ({ openInItsFolder: vi.fn() }));

const VIEW: View = {
  id: "new-rule",
  blocks: [
    { type: "form", id: "rule", fields: [{ name: "name", kind: "text", label: "Name" }] },
    { type: "section", id: "more", title: "More", blocks: [{ type: "notice", id: "preview", text: "Check first." }] },
    { type: "files", refs: [7] },
  ],
};

const reply = (over: Partial<ExtensionActReply>): ExtensionActReply => ({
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
  ...over,
});

const SHOWN: PlaceShown = { view: VIEW, viewCount: 0, errors: {}, problem: null };
const PRESS: Press = { action: "save", values: {}, key: "save" };
const FACTS: Block = { type: "facts", id: "preview", items: [{ label: "Would tag", value: "2" }] };

describe("a place's replies", () => {
  it("patches a block inside a section, keeping the forms (the same view count)", () => {
    const after = shownAfter(SHOWN, reply({ patch: [{ id: "preview", block: FACTS }], knownTags: ["cat"] }), PRESS);
    expect(after.viewCount).toBe(0);
    expect(after.view.blocks[1]).toEqual({ type: "section", id: "more", title: "More", blocks: [FACTS] });
    expect(after.view.knownTags).toEqual(["cat"]);
    expect(patched(VIEW.blocks, [])).toEqual(VIEW.blocks);
  });

  it("counts a whole view, shows Go's checks and the tool's errors in words, keeps the view on a failure", () => {
    const next: View = { id: "new-rule", blocks: [] };
    expect(shownAfter(SHOWN, reply({ view: next }), PRESS).viewCount).toBe(1);
    const checked = shownAfter(
      SHOWN,
      reply({ checks: { "rule.name": "pattern" }, errors: { "rule.x": "Taken." } }),
      PRESS,
    );
    expect(checked.errors).toEqual({ "rule.name": "Enter it in the form this field asks for.", "rule.x": "Taken." });
    const failed = shownAfter(SHOWN, reply({ failure: "timed_out" }), PRESS);
    expect(failed.view).toBe(VIEW);
    expect(failed.problem).toMatchObject({ kind: "failed", failure: "timed_out", retry: PRESS });
    expect(shownAfter(SHOWN, reply({ misfit: "patch" }), PRESS).problem).toEqual({ kind: "misfit" });
  });

  it("says each limit Go checked in the field's own numbers, inside a group too", () => {
    const form: Block = {
      type: "form",
      id: "f",
      fields: [
        { name: "both", kind: "number", label: "A", min: 50, max: 100 },
        { name: "least", kind: "number", label: "B", min: 2 },
        { name: "most", kind: "number", label: "C", max: 9, step: 3 },
        { name: "text", kind: "text", label: "D", maxLength: 4 },
        { name: "tags", kind: "tag", label: "E", max: 2 },
      ],
    };
    const view: View = { id: "v", blocks: [{ type: "card", id: "c", blocks: [form] }] };
    const words = (key: string, code: ExtensionActReply["checks"][string]): string | undefined =>
      shownAfter({ ...SHOWN, view }, reply({ checks: { [key]: code } }), PRESS).errors[key];
    expect(words("f.both", "range")).toBe("Enter a number from 50 to 100.");
    expect(words("f.least", "range")).toBe("Enter a number of 2 or more.");
    expect(words("f.most", "range")).toBe("Enter a number of 9 or less.");
    expect(words("f.most", "step")).toBe("Enter a number in steps of 3.");
    expect(words("f.text", "length")).toBe("Use at most 4 characters.");
    expect(words("f.tags", "tags")).toBe("Choose at most 2 tags.");
    expect(words("f.both", "number")).toBe("Enter a number.");
  });

  it("names the files of a view", () => {
    expect(refsOf(VIEW)).toEqual([7]);
  });

  it("names the files an image's hotspots name, for their previews, inside a group too", () => {
    const image: Block = {
      type: "image",
      mime: "image/png",
      src: "/ext/x/image/t",
      width: 10,
      height: 10,
      alt: "A",
      hotspots: [
        { shape: "rect", coords: [0, 0, 5, 5], label: "a", ref: 12 },
        { shape: "rect", coords: [5, 5, 9, 9], label: "b", action: "go" },
      ],
    };
    expect(refsOf({ id: "v", blocks: [{ type: "card", id: "c", blocks: [image] }] })).toEqual([12]);
  });

  it("sends a press's point only when it has one", () => {
    expect(sent({ action: "a", values: { item: "r" }, key: "a@r" })).toEqual({ action: "a", values: { item: "r" } });
    expect(sent({ action: "map", values: {}, key: "map", point: { x: 1.5, y: 2 } })).toEqual({
      action: "map",
      values: {},
      point: { x: 1.5, y: 2 },
    });
  });
});

describe("a place's round trip", () => {
  it("sends a press once while it waits, takes the reply, reads the files, and tries again after a failure", async () => {
    let answer: (r: ExtensionActReply) => void = () => undefined;
    const send = vi.fn(() => new Promise<ExtensionActReply>((resolve) => (answer = resolve)));
    const replied = vi.fn();
    const p = place({ send, replied });
    p.show(VIEW);
    p.press(PRESS);
    p.press(PRESS);
    expect(send).toHaveBeenCalledTimes(1);
    expect(p.busy.value.has("save")).toBe(true);
    answer(reply({ failure: "timed_out" }));
    await vi.waitFor(() => expect(p.busy.value.size).toBe(0));
    expect(p.shown.value?.problem?.kind).toBe("failed");
    expect(p.files.value.get(7)).toEqual({ name: "knight.jpg", src: "/thumb/7?v=v1" });
    p.retry();
    expect(send).toHaveBeenCalledTimes(2);
    answer(reply({ patch: [{ id: "preview", block: FACTS }] }));
    await vi.waitFor(() => expect(p.shown.value?.problem).toBeNull());
    expect(replied).toHaveBeenCalledTimes(2);
  });

  it("shows switched off when the press was refused for it", async () => {
    const send = vi.fn(() =>
      Promise.reject(new Error("off", { cause: { code: "unavailable", reason: "extension_off", message: "off" } })),
    );
    const p = place({ send, replied: vi.fn() });
    p.show(VIEW);
    p.press(PRESS);
    await vi.waitFor(() => expect(p.shown.value?.problem).toEqual({ kind: "off" }));
  });

  it("drops a reply to a view shown anew or cleared since, and is no longer busy with it", async () => {
    const answers: ((r: ExtensionActReply) => void)[] = [];
    const send = vi.fn(() => new Promise<ExtensionActReply>((resolve) => answers.push(resolve)));
    const replied = vi.fn();
    const p = place({ send, replied });
    p.show(VIEW);
    p.press(PRESS);
    p.show({ id: "other", blocks: [] });
    expect(p.busy.value.size).toBe(0);
    answers[0]?.(reply({ view: { id: "late", blocks: [] } }));
    await Promise.resolve();
    await Promise.resolve();
    expect(p.shown.value?.view.id).toBe("other");
    p.press(PRESS);
    p.clear();
    expect(p.busy.value.size).toBe(0);
    answers[1]?.(reply({ failure: "timed_out" }));
    await Promise.resolve();
    await Promise.resolve();
    expect(p.shown.value).toBeNull();
    expect(replied).not.toHaveBeenCalled();
  });

  it("takes a call the app gave up as no problem", async () => {
    const replied = vi.fn();
    const p = place({ send: () => Promise.resolve(reply({ failure: "cancelled" })), replied });
    p.show(VIEW);
    p.press(PRESS);
    await vi.waitFor(() => expect(p.busy.value.size).toBe(0));
    expect(p.shown.value?.problem).toBeNull();
    expect(replied).not.toHaveBeenCalled();
    expect(shownAfter(SHOWN, reply({ failure: "cancelled" }), PRESS)).toBe(SHOWN);
  });

  it("still tells the toast of a dropped reply that wrote, with its Undo; one that wrote nothing is not told", async () => {
    const answers: ((r: ExtensionActReply) => void)[] = [];
    const send = vi.fn(() => new Promise<ExtensionActReply>((resolve) => answers.push(resolve)));
    const told = vi.fn();
    const p = place({ send, replied: vi.fn(), told });
    p.show(VIEW);
    p.press(PRESS);
    p.press({ ...PRESS, key: "other" });
    p.clear();
    const wrote = reply({ written: { added: 2, removed: 0, files: 2, made: [], claims: 0, step: 4 } });
    answers[0]?.(wrote);
    answers[1]?.(reply({}));
    await vi.waitFor(() => expect(told).toHaveBeenCalledWith(wrote));
    expect(told).toHaveBeenCalledOnce();
  });

  it("asks the view again when Go no longer keeps it, if the place can; else shows it gone and stopped", async () => {
    const gone = (): Promise<ExtensionActReply> =>
      Promise.reject(new Error("gone", { cause: { code: "not_found", reason: "extension_dialog_gone", message: "" } }));
    const again = vi.fn();
    const shown = place({ send: gone, replied: vi.fn(), gone: again });
    shown.show(VIEW);
    shown.press(PRESS);
    await vi.waitFor(() => expect(again).toHaveBeenCalledOnce());
    expect(shown.shown.value?.problem).toBeNull();
    const dialog = place({ send: gone, replied: vi.fn() });
    dialog.show(VIEW);
    dialog.press(PRESS);
    await vi.waitFor(() =>
      expect(dialog.shown.value?.problem).toMatchObject({
        kind: "refused",
        error: { reason: "extension_dialog_gone" },
      }),
    );
  });

  it("reads an off refusal once, and toasts a reply as a place's, not a run's", () => {
    expect(isOffRefusal({ code: "refused", reason: "extensions_off", message: "" })).toBe(true);
    expect(isOffRefusal({ code: "refused", reason: "extension_start", message: "" })).toBe(false);
    toastReplied(reply({ toast: "Saved." }), "Rules", "New rule");
    expect(say).toHaveBeenCalledWith({
      kind: "placeReplied",
      reply: { toast: "Saved.", written: reply({}).written, refused: [] },
      extension: "Rules",
      command: "New rule",
    });
  });
});
