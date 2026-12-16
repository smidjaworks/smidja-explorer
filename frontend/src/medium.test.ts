// The medium filter and badge (board 58): the groups Go counted, a click
// in the section as a chip of the search field, and the badge of a tile as
// Settings › Tags sets the medium kind's tiles.

import { describe, expect, it, vi } from "vitest";
import type { Tag } from "./api";
import { none, type Filter } from "./filter";
import * as medium from "./medium";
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

const vocab = new Map([
  [1, tag(1, "photo", "medium")],
  [2, tag(2, "sketch", "medium")],
  [3, tag(3, "illustration", "medium")],
  [4, tag(4, "night", "general")],
  [5, tag(5, "painting", "medium")],
]);
const tagOf = (id: number): Tag | undefined => vocab.get(id);

const groups = medium.groupsOf([
  { key: "photo", count: 3, tags: [{ tag: 1, count: 3 }] },
  {
    key: "art",
    count: 5,
    tags: [
      { tag: 3, count: 4 },
      { tag: 2, count: 1 },
    ],
  },
  { key: "ai", count: 0, tags: [] },
  { key: "screenshot", count: 0, tags: [] },
  { key: "video", count: 2, tags: [] },
  { key: "collage", count: 9, tags: [] },
]);

const withMedium = (tiles: show.TileShow): show.Display => {
  const d = show.displayOf(null);
  return { ...d, medium: { ...d.medium, tiles } };
};

describe("the groups", () => {
  it("are those Go counted that this UI knows, in its order; none in view is every one at 0", () => {
    expect(groups.map((g) => g.key)).toEqual(["photo", "art", "ai", "screenshot", "video"]);
    expect(medium.noneYet(groups)).toBe(false);
    expect(medium.noneYet(groups.map((g) => ({ ...g, count: g.key === "video" ? 2 : 0 })))).toBe(true);
    expect(medium.groupOfTag(groups, 2)).toBe("art");
    expect(medium.groupOfTag(groups, 5)).toBeUndefined();
  });
});

describe("a click in the section", () => {
  const typed: Filter = { ...none, terms: [{ key: "tag", value: "night", negated: false }] };

  it("puts the group in the field as a chip, beside the other chips", () => {
    const art = medium.choose(typed, "art", false);
    expect(art.terms).toEqual([...typed.terms, { key: "medium", value: "art", negated: false }]);
    expect(medium.isChosen(art, "ART")).toBe(true);
  });

  it("takes the place of the medium chosen, or with Ctrl comes beside it", () => {
    const art = medium.choose(typed, "art", false);
    expect(medium.chosen(medium.choose(art, "photo", false)).map((t) => t.value)).toEqual(["photo"]);
    expect(medium.chosen(medium.choose(art, "photo", true)).map((t) => t.value)).toEqual(["art", "photo"]);
  });

  it("takes out a medium chosen already, and leaves one typed with a minus alone", () => {
    const minus: Filter = { ...none, terms: [{ key: "medium", value: "sketch", negated: true }] };
    const art = medium.choose(minus, "art", false);
    expect(art.terms).toHaveLength(2);
    expect(medium.choose(art, "art", false).terms).toEqual(minus.terms);
  });
});

describe("the badge on a tile", () => {
  const sketchy = { kind: "image", tags: [4, 2], suggested: [1] };
  const suggestedOnly = { kind: "image", tags: [4], suggested: [3, 1] };

  it("is the medium confirmed, or the one suggested while none is", () => {
    expect(medium.mediumOf(sketchy, tagOf)).toEqual({ tag: vocab.get(2), suggested: false });
    expect(medium.mediumOf(suggestedOnly, tagOf)).toEqual({ tag: vocab.get(3), suggested: true });
    expect(medium.mediumOf({ kind: "image", tags: [4], suggested: null }, tagOf)).toBeUndefined();
  });

  it("follows the medium kind's tiles: none, the confirmed ones, or the suggested ones too", () => {
    expect(medium.badgeOf(sketchy, tagOf, withMedium("none"), groups)).toBeNull();
    expect(medium.badgeOf(sketchy, tagOf, withMedium("confirmed"), groups)).toEqual({
      label: "Art",
      state: "confirmed",
      title: "Art: sketch, confirmed",
    });
    expect(medium.badgeOf(suggestedOnly, tagOf, withMedium("confirmed"), groups)).toBeNull();
    expect(medium.badgeOf(suggestedOnly, tagOf, withMedium("suggested"), groups)).toEqual({
      label: "Art",
      state: "suggested",
      title: "Art: illustration, suggested",
    });
  });

  it("names a medium in no group by its own name", () => {
    const own = medium.badgeOf({ kind: "image", tags: [5], suggested: [] }, tagOf, withMedium("confirmed"), groups);
    expect(own?.label).toBe("painting");
  });
});
