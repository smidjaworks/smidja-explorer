// Which tags show where (ADR 0054, boards 59 and 89): the setting read with its
// defaults, what the sidebar, the tiles and the viewer make of it, and
// the changes stored over a fake API.

import { describe, expect, it, vi } from "vitest";
import type { Tag, TagInView } from "./api";
import { startedApp } from "./test/app";
import * as show from "./tagdisplay";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const tag = (id: number, name: string, type: string): Tag => ({
  id,
  name,
  type,
  series: [],
  characters: 0,
  otherNames: [],
  count: 1,
  suggested: 0,
  aliases: [],
  description: "",
  media: "any",
  byFace: false,
  foundByFace: 0,
  builtin: "",
  links: [],
});

const use = (id: number, kind: string, count = 1, suggested = 0): TagInView => ({ tag: id, kind, count, suggested });

/** The defaults with some kinds changed. */
const withKinds = (change: Partial<Record<string, Partial<show.KindShow>>>): show.Display => {
  const d = show.displayOf(null);
  return show.displayOf(Object.fromEntries(Object.entries(d).map(([k, v]) => [k, { ...v, ...change[k] }])));
};

describe("the setting", () => {
  it("is at first every kind but meta among the most used, none on the tiles, suggested too in the viewer", () => {
    const d = show.displayOf(null);
    expect(Object.keys(d)).toEqual(["character", "series", "person", "artist", "medium", "subject", "general", "meta"]);
    expect(d.artist).toEqual({ sidebar: "all", tiles: "none", viewer: "suggested" });
    expect(d.meta).toEqual({ sidebar: "off", tiles: "none", viewer: "suggested" });
    expect(show.amongMostUsed(d, "artist")).toBe(true);
    expect(show.amongMostUsed(d, "meta")).toBe(false);
    expect(show.amongMostUsed(d, "medium")).toBe(false);
    expect(show.isDefault(d)).toBe(true);
    expect(show.tilesHaveChips(d)).toBe(false);
  });

  it("reads the old pinned only as off, a value no longer offered as the default, and a kind left out as the default", () => {
    const d = show.displayOf({
      artist: { sidebar: "pinned", tiles: "all", viewer: "confirmed" },
      meta: { sidebar: "some", tiles: "none", viewer: "confirmed" },
    });
    expect(d.artist).toEqual({ sidebar: "off", tiles: "none", viewer: "confirmed" });
    expect(d.meta).toEqual({ sidebar: "off", tiles: "none", viewer: "confirmed" });
    expect(d.general).toEqual(show.DEFAULT_SHOW);
    expect(show.isDefault(d)).toBe(false);
  });
});

describe("the sidebar's tags in view", () => {
  const list = [
    use(1, "character", 5, 1),
    use(2, "artist", 1, 0),
    use(3, "general", 2, 8),
    use(4, "general", 3, 0),
    use(5, "meta", 50, 0),
    use(6, "medium", 90, 0),
  ];
  const at = (change: Partial<show.InViewChoices> = {}): show.InViewChoices => ({
    display: show.displayOf(null),
    chosen: [],
    fill: "top",
    leftOut: [],
    all: false,
    ...change,
  });
  const ids = (us: readonly TagInView[]): number[] => us.map((u) => u.tag);

  it("lists the most used first, by the files a press shows, without meta at first and never a medium", () => {
    const out = show.inViewLayout(list, at());
    expect(ids(out.chosen)).toEqual([]);
    expect(ids(out.rest)).toEqual([3, 1, 4, 2]);
    expect(out.total).toBe(5);
    expect(out.more).toBe(true);
  });

  it("lists the chosen tags first, in the owner's order and whatever their kind, then the most used, 10 rows in all", () => {
    const many = [...list, ...Array.from({ length: 12 }, (_, i) => use(100 + i, "general", 1, 0))];
    const out = show.inViewLayout(many, at({ chosen: [5, 9, 2] }));
    expect(ids(out.chosen)).toEqual([5, 2]);
    expect(out.rest).toHaveLength(show.MOST_USED - 2);
    expect(ids(out.rest).slice(0, 3)).toEqual([3, 1, 4]);
  });

  it("lists only the chosen ones when nothing else is asked for", () => {
    const out = show.inViewLayout(list, at({ chosen: [4], fill: "none" }));
    expect(ids(out.chosen)).toEqual([4]);
    expect(out.rest).toEqual([]);
    expect(out.more).toBe(true);
  });

  it("leaves out the kinds not among the most used and the tags left out", () => {
    const d = withKinds({ general: { sidebar: "off" }, meta: { sidebar: "all" } });
    const out = show.inViewLayout(list, at({ display: d, leftOut: [2] }));
    expect(ids(out.rest)).toEqual([5, 1]);
  });

  it("lists every tag here but the media with Show all, the chosen ones first", () => {
    const out = show.inViewLayout(list, at({ chosen: [2], fill: "none", all: true }));
    expect(ids(out.chosen)).toEqual([2]);
    expect(ids(out.rest)).toEqual([5, 3, 1, 4]);
    expect(out.more).toBe(false);
  });

  it("orders the most used by name when the owner asked, after taking them by count (board 123)", () => {
    const names: Record<number, string> = { 1: "Yae Miko", 2: "zeronis", 3: "long hair", 4: "Armor" };
    const out = show.inViewLayout(list, at({ restBy: "name", nameOf: (id) => names[id] ?? "" }));
    expect(ids(out.rest)).toEqual([4, 3, 1, 2]);
  });
});

describe("the tags on a tile", () => {
  const vocab = new Map([
    [1, tag(1, "miku", "character")],
    [2, tag(2, "xyz", "artist")],
    [3, tag(3, "sketch", "medium")],
    [4, tag(4, "night", "general")],
    [5, tag(5, "raiden", "character")],
  ]);
  const tagOf = (id: number): Tag | undefined => vocab.get(id);
  const row = { tags: [4, 2, 1, 3], suggested: [5, 2, 99] };

  it("are none until a kind is set to show them", () => {
    expect(show.tileTags(row, tagOf, show.displayOf(null))).toEqual([]);
  });

  it("are the confirmed ones of the kinds set to show them, then the suggested ones of those set to suggested too, each in the kind order", () => {
    const d = withKinds({
      character: { tiles: "confirmed" },
      artist: { tiles: "suggested" },
      general: { tiles: "confirmed" },
    });
    expect(show.tilesHaveChips(d)).toBe(true);
    expect(show.tileTags(row, tagOf, d)).toEqual([
      { id: 1, name: "miku", suggested: false },
      { id: 2, name: "xyz", suggested: false },
      { id: 4, name: "night", suggested: false },
      { id: 2, name: "xyz", suggested: true },
    ]);
  });

  it("leave the medium to its badge", () => {
    const d = withKinds({ medium: { tiles: "suggested" } });
    expect(show.tilesHaveChips(d)).toBe(false);
    expect(show.tileTags(row, tagOf, d)).toEqual([]);
  });
});

describe("the viewer", () => {
  const entries = [
    { kind: "suggested", type: "general" },
    { kind: "unsure", type: "general" },
    { kind: "conflict", type: "general" },
    { kind: "suggested", type: "artist" },
  ];

  it("leaves out the suggested and Not sure items of a kind shown confirmed only; conflicts and other kinds stay", () => {
    const d = withKinds({ general: { viewer: "confirmed" } });
    expect(show.forViewer(entries, d)).toEqual([entries[2], entries[3]]);
    expect(show.forViewer(entries, show.displayOf(null))).toEqual(entries);
  });
});

describe("changes", () => {
  it("store one kind with the others as they are, and go back to the defaults", async () => {
    const { api } = await startedApp();
    const fresh = await import("./tagdisplay");
    await fresh.setKind("artist", { sidebar: "off" });
    await fresh.setKind("general", { tiles: "suggested" });
    const stored = vi.mocked(api.saveSettings).mock.lastCall?.[0].tagDisplay;
    expect(stored?.["artist"]).toEqual({ sidebar: "off", tiles: "none", viewer: "suggested" });
    expect(stored?.["general"]).toEqual({ sidebar: "all", tiles: "suggested", viewer: "suggested" });
    expect(fresh.display().artist.sidebar).toBe("off");
    await fresh.resetDefaults();
    expect(fresh.isDefault(fresh.display())).toBe(true);
    expect((await import("./notice")).notice.value).toEqual({ kind: "defaultsBack", what: "tagDisplay" });
    await fresh.putBack(); // the toast's Put back (UX I5)
    expect(fresh.display().artist.sidebar).toBe("off");
    expect(fresh.display().general.tiles).toBe("suggested");
  });

  it("choose tags to show first with their own call, in order, and move one", async () => {
    const { api } = await startedApp(async (fake) => {
      await fake.addNewTag([102], "dusk");
      await fake.addNewTag([103], "pose");
    });
    const fresh = await import("./tagdisplay");
    await fresh.togglePin(2);
    await fresh.togglePin(1);
    expect(fresh.pinned()).toEqual([2, 1]);
    expect(fresh.isPinned(1)).toBe(true);
    await fresh.movePinnedTo(1, 0);
    expect(fresh.pinned()).toEqual([1, 2]);
    await fresh.movePinnedTo(1, 1);
    expect(fresh.pinned()).toEqual([2, 1]);
    await fresh.movePinnedTo(1, 2); // past the end: nothing
    expect(fresh.pinned()).toEqual([2, 1]);
    await fresh.movePinnedTo(1, -1);
    expect(fresh.pinned()).toEqual([2, 1]);
    await fresh.togglePin(2);
    expect(api.saveSidebarTags).toHaveBeenLastCalledWith([1]);
    expect(fresh.pinned()).toEqual([1]);
  });

  it("store what follows the chosen tags, and the tags left out with their own call", async () => {
    const { api } = await startedApp(async (fake) => {
      await fake.addNewTag([102], "dusk");
    });
    const fresh = await import("./tagdisplay");
    expect(fresh.fill()).toBe("top");
    await fresh.setFill("none");
    expect(fresh.fill()).toBe("none");
    await fresh.toggleLeftOut(1);
    expect(api.saveSidebarTagsOut).toHaveBeenLastCalledWith([1]);
    expect(fresh.isLeftOut(1)).toBe(true);
    await fresh.toggleLeftOut(1);
    expect(fresh.leftOut()).toEqual([]);
  });

  it("keep each other when made close together: the second list has the first tag too", async () => {
    const { api } = await startedApp();
    const fresh = await import("./tagdisplay");
    await Promise.all([fresh.togglePin(2), fresh.togglePin(1)]);
    expect(api.saveSidebarTags).toHaveBeenLastCalledWith([2, 1]);
    expect(fresh.pinned()).toEqual([2, 1]);
    await Promise.all([fresh.toggleLeftOut(3), fresh.toggleLeftOut(4)]);
    expect(api.saveSidebarTagsOut).toHaveBeenLastCalledWith([3, 4]);
    expect(fresh.leftOut()).toEqual([3, 4]);
    await Promise.all([fresh.setKind("artist", { sidebar: "off" }), fresh.setKind("artist", { tiles: "suggested" })]);
    expect(fresh.display().artist).toEqual({ sidebar: "off", tiles: "suggested", viewer: "suggested" });
  });

  it("show the list as it was again when Go refuses it", async () => {
    const { fake } = await startedApp();
    const fresh = await import("./tagdisplay");
    await fresh.togglePin(2);
    fake.refuse("busy");
    const refused = fresh.togglePin(1);
    expect(fresh.pinned()).toEqual([2, 1]); // at once
    await refused;
    expect(fresh.pinned()).toEqual([2]);
  });
});
