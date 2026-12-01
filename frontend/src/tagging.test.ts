import { describe, expect, it, vi } from "vitest";
import type { Tag, TagInView } from "./api";
import * as tagging from "./tagging";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const tag = (id: number, name: string, count: number, aliases: string[] = []): Tag => ({
  id,
  name,
  type: "general",
  series: [],
  characters: 0,
  otherNames: [],
  count,
  suggested: 0,
  aliases,
  description: "",
  media: "any",
});

// Most used first, as the Go side lists them.
const prim = tag(3, "prim", 3, ["prim_"]);
const dusk = tag(4, "dusk", 2);
const vocabulary = [tag(1, "rim light", 212), tag(2, "rimuru tempest", 14), prim, dusk];

describe("the field's list", () => {
  it("offers the tags that hold the text, most used first, found by an alias too", () => {
    expect(tagging.offered("rim", vocabulary, new Set()).map((t) => t.id)).toEqual([1, 2, 3]);
    expect(tagging.offered("prim_", vocabulary, new Set()).map((t) => t.id)).toEqual([3]);
    expect(tagging.aliasHolding(prim, "prim_")).toBe("prim_");
    expect(tagging.aliasHolding(prim, "prim")).toBeUndefined();
  });

  it("leaves out the tags already on, an empty text, and keeps to the limit", () => {
    expect(tagging.offered("rim", vocabulary, new Set([1])).map((t) => t.id)).toEqual([2, 3]);
    expect(tagging.offered("  ", vocabulary, new Set())).toEqual([]);
    expect(tagging.offered("i", vocabulary, new Set(), 2).map((t) => t.id)).toEqual([1, 2]);
  });

  it("knows when the text names a tag exactly, ignoring case and spaces", () => {
    expect(tagging.named("  Rim   Light ", vocabulary)?.id).toBe(1);
    expect(tagging.named("PRIM_", vocabulary)?.id).toBe(3);
    expect(tagging.named("rim", vocabulary)).toBeUndefined();
  });
});

describe("the tags of a selection", () => {
  it("are split into those on all the files and those on some", () => {
    const { all, some } = tagging.split(
      [
        { tag: 1, count: 3 },
        { tag: 4, count: 1 },
        { tag: 99, count: 3 },
      ],
      vocabulary,
      3,
    );
    expect(all.map((h) => h.tag.id)).toEqual([1]);
    expect(some).toEqual([{ tag: dusk, count: 1 }]);
  });
});

describe("the tags in view", () => {
  it("shows the newest count when an older one answers after it", async () => {
    vi.resetModules();
    const api = vi.mocked(await import("./api"));
    const { controlsOf } = await import("./test/fakeApi");
    controlsOf(api).reset();
    const s = await import("./state");
    const fresh = await import("./tagging");
    await s.openDir(4);
    let answerOld: (counts: TagInView[]) => void = () => undefined;
    api.tagsInView.mockImplementationOnce(() => new Promise((done) => (answerOld = done)));
    api.tagsInView.mockImplementationOnce(async () => [{ tag: 4, kind: "general", count: 2, suggested: 1 }]);
    const older = fresh.readInView();
    await fresh.readInView();
    answerOld([{ tag: 3, kind: "general", count: 9, suggested: 0 }]);
    await older;
    expect(fresh.inView.value).toEqual([{ tag: 4, kind: "general", count: 2, suggested: 1 }]);
  });

  it("groups the tags by kind in the order they came, the kind order", async () => {
    const { inViewGroups } = await import("./tagging");
    const use = (tag: number, kind: string): TagInView => ({ tag, kind, count: 1, suggested: 0 });
    expect(inViewGroups([use(1, "character"), use(2, "character"), use(3, "general")])).toEqual([
      { kind: "character", tags: [use(1, "character"), use(2, "character")] },
      { kind: "general", tags: [use(3, "general")] },
    ]);
    expect(inViewGroups([])).toEqual([]);
  });
});
