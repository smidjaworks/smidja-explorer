import { describe, expect, it, vi } from "vitest";
import type { ExtensionActReply } from "./api";
import { patched, place, refsOf, shownAfter, type PlaceShown } from "./extensionplace";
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

  it("names the files of a view", () => {
    expect(refsOf(VIEW)).toEqual([7]);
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
});
