// The tag manager's possible duplicates (board 38) over a fake API: the
// pairs grouped by why, the order a pair is shown in, which tag the first
// merge keeps, and "Not the same".

import { describe, expect, it, vi } from "vitest";
import type { Tag, TagPair } from "./api";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const tag = (id: number, name: string, count: number, suggested = 0, type = "general"): Tag => ({
  id,
  name,
  type,
  series: [],
  characters: 0,
  otherNames: [],
  count,
  suggested,
  aliases: [],
  description: "",
  media: "any",
  byFace: false,
  foundByFace: 0,
  builtin: "",
  links: [],
});

describe("the pairs", () => {
  it("groups them by why, alike first, and leaves out a reason with none", async () => {
    const pairing = await import("./tagpairs");
    const list: TagPair[] = [
      { a: 5, b: 6, reason: "alias" },
      { a: 1, b: 2, reason: "alike" },
      { a: 3, b: 4, reason: "alike" },
    ];
    expect(pairing.grouped(list).map((g) => [g.reason, g.pairs.length])).toEqual([
      ["alike", 2],
      ["alias", 1],
    ]);
    expect(pairing.ordered(list).map(pairing.pairKey)).toEqual(["1:2", "3:4", "5:6"]);
  });

  it("shows the tag on fewer files first, an other name's tag first, and keeps the one on more files", async () => {
    const pairing = await import("./tagpairs");
    const tags = new Map([
      [1, tag(1, "rim light", 212)],
      [2, tag(2, "rim lite", 3, 5)],
      [3, tag(3, "from behind", 9)],
      [4, tag(4, "back view", 71)],
    ]);
    const byId = (id: number): Tag | undefined => tags.get(id);
    const alike = pairing.shown({ a: 1, b: 2, reason: "alike" }, byId);
    expect([alike?.first.name, alike?.second.name]).toEqual(["rim lite", "rim light"]);
    if (!alike) throw new Error("no pair");
    expect(pairing.keeper(alike).keep.name).toBe("rim light");
    const aliased = pairing.shown({ a: 4, b: 3, reason: "alias" }, byId);
    expect([aliased?.first.name, aliased?.second.name]).toEqual(["back view", "from behind"]);
    expect(pairing.shown({ a: 1, b: 99, reason: "alike" }, byId)).toBeUndefined();
  });

  it("keeps the medium when an older tag of its name is on more files (plan 4c, AI-generated)", async () => {
    const pairing = await import("./tagpairs");
    const medium = tag(1, "AI-generated", 4, 0, "medium");
    const older = tag(2, "ai-generated", 380, 0, "general");
    const kept = pairing.keeper({ first: medium, second: older });
    expect([kept.keep.name, kept.other.name]).toEqual(["AI-generated", "ai-generated"]);
    expect(pairing.keeper({ first: older, second: medium }).keep.type).toBe("medium");
  });

  it("reads the pairs, chooses one, steps, and forgets one answered Not the same", async () => {
    const { api } = await freshApi();
    await api.addNewTag([1], "hatsune_miku");
    await api.addNewTag([2, 3], "hatsune-miku");
    await api.addNewTag([], "armour");
    const pairing = await import("./tagpairs");
    await pairing.load();
    expect(pairing.pairs.value).toEqual([{ a: 1, b: 2, reason: "alike" }]);
    expect(pairing.current()).toEqual({ a: 1, b: 2, reason: "alike" });
    pairing.step(1);
    expect(pairing.chosen.value).toBe("1:2"); // the end stops it
    expect(await pairing.notTheSame()).toBe(true);
    expect(api.notDuplicates).toHaveBeenCalledWith(1, 2);
    expect(pairing.pairs.value).toEqual([]);
    expect(await pairing.notTheSame()).toBe(false);
  });
});
