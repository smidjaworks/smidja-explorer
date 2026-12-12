import { describe, expect, it } from "vitest";
import type { ReviewGroup, Tag } from "./api";
import { aliasKey, bracketed, keepAllowed, mapRefused, proposedSeries, takenBy } from "./newname";
import { reviewGroup } from "./test/fakeReview";

const tag = (id: number, name: string, type: string): Tag => ({
  id,
  name,
  type,
  series: [],
  characters: 0,
  otherNames: [],
  count: 0,
  suggested: 0,
  aliases: [],
  description: "",
  media: "any",
  byFace: false,
  foundByFace: 0,
  builtin: "",
  links: [],
});

const stated = (type: string, key: string): ReviewGroup =>
  reviewGroup("unresolved", key, { name: key, type, kindSource: "stated" });

describe("the New name panel", () => {
  it("folds a key as Go keeps an other name", () => {
    expect(aliasKey("#Shen_He ")).toBe("shen he");
  });

  it("finds the tag of the kind that has the name, never one of another kind", () => {
    const vocab = [tag(1, "Shenhe", "character"), tag(2, "xyz", "artist")];
    expect(takenBy(" shenhe", "character", vocab)?.id).toBe(1);
    expect(takenBy("shenhe", "artist", vocab)).toBeUndefined();
    expect(takenBy("", "character", vocab)).toBeUndefined();
  });

  it("allows keeping the key when it differs and the kind is stated or a guess", () => {
    const g = stated("character", "shenhe (genshin impact)");
    expect(keepAllowed(g, "Shenhe", "character")).toBe(true);
    expect(keepAllowed(g, "Shenhe", "artist")).toBe(false);
    expect(keepAllowed(g, "Shenhe (Genshin_Impact)", "character")).toBe(false);
    expect(keepAllowed({ ...g, kindSource: "guessed" }, "Shenhe", "artist")).toBe(true);
    expect(keepAllowed({ ...g, kindSource: "" }, "Shenhe", "character")).toBe(false);
  });

  it("refuses another name across a stated kind, within the descriptive family not", () => {
    expect(mapRefused(stated("artist", "xyz"), tag(1, "Shenhe", "character"))).toBe(true);
    expect(mapRefused(stated("medium", "photo"), tag(1, "photograph", "general"))).toBe(false);
    expect(mapRefused({ ...stated("artist", "xyz"), kindSource: "guessed" }, tag(1, "Shenhe", "character"))).toBe(
      false,
    );
  });

  it("reads the series in brackets and proposes each series once", () => {
    expect(bracketed("shenhe (genshin impact)")).toBe("genshin impact");
    expect(bracketed("shenhe")).toBe("");
    expect(proposedSeries(reviewGroup("unresolved", "a", { series: [" Genshin ", "Genshin", ""] }))).toEqual([
      "Genshin",
    ]);
  });
});
