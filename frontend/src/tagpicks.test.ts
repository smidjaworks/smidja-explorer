// The tags picked in the tag manager (board 74): the order, the tag kept,
// the name typed, and what the merge will do.

import { describe, expect, it, vi } from "vitest";
import type { Tag } from "./api";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const tag = (id: number, name: string, count: number, more: Partial<Tag> = {}): Tag => ({
  id,
  name,
  type: "character",
  series: [],
  characters: 0,
  otherNames: [],
  count,
  suggested: 0,
  aliases: [],
  description: "",
  media: "any",
  byFace: false,
  foundByFace: 0,
  builtin: "",
  links: [],
  ...more,
});

const shogun = tag(1, "raiden shogun", 180, { series: [9], suggested: 12 });
const ei = tag(2, "raiden ei", 24, { series: [8], suggested: 3, description: "A braid." });
const baal = tag(3, "baal", 9);
const mei = tag(4, "raiden mei", 7);
const genshin = tag(9, "genshin impact", 0, { type: "series" });
const honkai = tag(8, "honkai impact", 0, { type: "series" });
const all = [baal, ei, shogun, mei, genshin, honkai];

describe("the tags picked", () => {
  it("lists them most files first, only two or more, and keeps the one on most files unless asked", async () => {
    const picks = await import("./tagpicks");
    expect(picks.pickedTags(all, new Set([3]))).toEqual([]);
    const list = picks.pickedTags(all, new Set([3, 1, 2]));
    expect(list.map((t) => t.name)).toEqual(["raiden shogun", "raiden ei", "baal"]);
    expect(picks.kept(list, 0)).toBe(shogun);
    expect(picks.kept(list, 3)).toBe(baal);
    expect(picks.kindsOf([...list, genshin])).toEqual(["character", "series"]);
  });

  it("tells what the merge does: files at most, other names, every series, the description kept, suggestions", async () => {
    const picks = await import("./tagpicks");
    const list = [shogun, ei, baal];
    expect(picks.afterMerge(list, shogun, "raiden shogun", all)).toEqual({
      files: 213,
      suggested: 15,
      names: ["raiden ei", "baal"],
      series: ["genshin impact", "honkai impact"],
      description: ei,
    });
    expect(picks.afterMerge(list, shogun, "raiden", all).names).toEqual(["raiden shogun", "raiden ei", "baal"]);
  });

  it("finds the tag of the kind, not picked, that has the name typed", async () => {
    const picks = await import("./tagpicks");
    const list = [shogun, ei];
    picks.typeName("  Raiden  Mei ");
    expect(picks.takenBy(list, all)).toBe(mei);
    expect(picks.finalName(list)).toBe("Raiden Mei");
    picks.typeName("Raiden Ei");
    expect(picks.takenBy(list, all)).toBeUndefined();
    picks.typeName(null);
    expect(picks.finalName(list)).toBe("raiden shogun");
  });
});
