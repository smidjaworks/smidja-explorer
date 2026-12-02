// Which tags show where (ADR 0054, board 59): the setting read with its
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
});

const use = (id: number, kind: string): TagInView => ({ tag: id, kind, count: 1, suggested: 0 });

/** The defaults with some kinds changed. */
const withKinds = (change: Partial<Record<string, Partial<show.KindShow>>>): show.Display => {
  const d = show.displayOf(null);
  return show.displayOf(Object.fromEntries(Object.entries(d).map(([k, v]) => [k, { ...v, ...change[k] }])));
};

describe("the setting", () => {
  it("is as before until changed: every kind in the sidebar, none on the tiles, suggested too in the viewer", () => {
    const d = show.displayOf(null);
    expect(Object.keys(d)).toEqual(["character", "series", "person", "artist", "medium", "subject", "general", "meta"]);
    expect(d.artist).toEqual({ sidebar: "all", tiles: "none", viewer: "suggested" });
    expect(show.isDefault(d)).toBe(true);
    expect(show.tilesHaveChips(d)).toBe(false);
  });

  it("reads a value no longer offered as the default, and a kind left out as the default", () => {
    const d = show.displayOf({
      artist: { sidebar: "pinned", tiles: "all", viewer: "confirmed" },
      meta: { sidebar: "some", tiles: "none", viewer: "confirmed" },
    });
    expect(d.artist).toEqual({ sidebar: "pinned", tiles: "none", viewer: "confirmed" });
    expect(d.meta).toEqual({ sidebar: "all", tiles: "none", viewer: "confirmed" });
    expect(d.general).toEqual(show.DEFAULT_SHOW);
    expect(show.isDefault(d)).toBe(false);
  });
});

describe("the sidebar's tags in view", () => {
  const list = [use(1, "character"), use(2, "artist"), use(3, "general"), use(4, "general"), use(5, "meta")];

  it("lists the pinned tags first in the owner's order, and not again under their kind", () => {
    const out = show.inViewLayout(list, show.displayOf(null), [4, 9, 2], false);
    expect(out.pinned.map((u) => u.tag)).toEqual([4, 2]);
    expect(out.groups.map((g) => [g.kind, g.tags.map((u) => u.tag)])).toEqual([
      ["character", [1]],
      ["general", [3]],
      ["meta", [5]],
    ]);
    expect(out.groups.every((g) => !g.pinnedOnly)).toBe(true);
    expect(out.hidden).toEqual([]);
  });

  it("keeps the heading of a kind set to Pinned only, with its pinned tags alone, in the owner's order", () => {
    const more = [...list, use(6, "general")];
    const d = withKinds({ general: { sidebar: "pinned" } });
    const out = show.inViewLayout(more, d, [6, 1, 4], false);
    expect(out.pinned.map((u) => u.tag)).toEqual([1]);
    expect(out.groups.map((g) => [g.kind, g.tags.map((u) => u.tag), g.pinnedOnly])).toEqual([
      ["artist", [2], false],
      ["general", [6, 4], true],
      ["meta", [5], false],
    ]);
    expect(out.hidden).toEqual([]);
  });

  it("keeps the heading of a kind set to Pinned only when none of its tags here is pinned", () => {
    const d = withKinds({ general: { sidebar: "pinned" } });
    const out = show.inViewLayout(list, d, [], false);
    expect(out.groups.find((g) => g.kind === "general")).toEqual({ kind: "general", tags: [], pinnedOnly: true });
  });

  it("names the kinds set to Off, and lists them only while shown for now", () => {
    const d = withKinds({ artist: { sidebar: "off" }, meta: { sidebar: "off" }, series: { sidebar: "off" } });
    const out = show.inViewLayout(list, d, [], false);
    expect(out.groups.map((g) => g.kind)).toEqual(["character", "general"]);
    expect(out.hidden).toEqual(["artist", "meta"]);
    const now = show.inViewLayout(list, d, [], true);
    expect(now.groups.map((g) => g.kind)).toEqual(["character", "artist", "general", "meta"]);
    expect(now.hidden).toEqual(["artist", "meta"]);
  });

  it("leaves out the pinned tags of a kind set to Off too, and lists them under it while shown for now", () => {
    const d = withKinds({ artist: { sidebar: "off" } });
    const out = show.inViewLayout(list, d, [2, 1], false);
    expect(out.pinned.map((u) => u.tag)).toEqual([1]);
    expect(out.groups.map((g) => g.kind)).toEqual(["general", "meta"]);
    expect(out.hidden).toEqual(["artist"]);
    const now = show.inViewLayout(list, d, [2, 1], true);
    expect(now.groups.find((g) => g.kind === "artist")?.tags.map((u) => u.tag)).toEqual([2]);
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
  });

  it("pin and unpin tags with their own call, in order", async () => {
    const { api } = await startedApp(async (fake) => {
      await fake.addNewTag([102], "dusk");
      await fake.addNewTag([103], "pose");
    });
    const fresh = await import("./tagdisplay");
    await fresh.togglePin(2);
    await fresh.togglePin(1);
    expect(fresh.pinned()).toEqual([2, 1]);
    expect(fresh.isPinned(1)).toBe(true);
    await fresh.togglePin(2);
    expect(api.saveSidebarTags).toHaveBeenLastCalledWith([1]);
    expect(fresh.pinned()).toEqual([1]);
  });
});
