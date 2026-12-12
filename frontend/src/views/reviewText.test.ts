// What the review screen writes of a group and an item, from the codes and
// numbers Go sends (board 4).

import { describe, expect, it } from "vitest";
import type { ReviewEntry, Tag } from "../api";
import { names } from "../modelnames";
import { vocabulary } from "../tagging";
import { reviewFiles, reviewGroup } from "../test/fakeReview";
import { groupCells } from "./ReviewGroups";
import { entryKind, entryName, entryScore, evidenceLabel, evidenceValue, groupBody, whyRows } from "./reviewText";

const ignored: ReviewEntry = {
  kind: "ignored",
  key: "highres",
  item: 0,
  type: "",
  name: "highres",
  score: 0,
  candidates: [],
  disagreed: [],
};

describe("the review screen's text", () => {
  it("gives the range of a group", () => {
    const g = reviewGroup("suggested", ",30,", { tags: [30] });
    const files = [...reviewFiles([1], 0.94, ["sidecar"]), ...reviewFiles([2], 0.8, ["sidecar"])];
    expect(groupBody(g, files)).toBe("Suggested for 2 files, 80% to 94%.");
    expect(groupBody(g, reviewFiles([1], 0.8, []))).toBe("Suggested for 1 file, 80%.");
  });

  it("gives a group its percentage, and a new name its kind, series and site", () => {
    const tag = reviewGroup("suggested", ",30,", { tags: [30], name: "x", files: 1234, score: 0.874 });
    expect(groupCells(tag).slice(1)).toEqual([
      { text: "87%", mono: true },
      { text: "1,234", mono: true },
    ]);
    const name = reviewGroup("unresolved", "neko", { name: "neko", type: "artist", files: 3, siteName: "Danbooru" });
    expect(groupCells(name)).toEqual(["neko", "Artist", "", "Danbooru", { text: "3", mono: true }]);
    expect(groupCells({ ...name, siteName: "" })[3]).toBe("Not known");
    const character = { ...name, name: "cartethyia", type: "character", series: ["wuthering waves"] };
    expect(groupCells(character).slice(1, 3)).toEqual(["Character", "wuthering waves"]); // the series a tagger proposes
  });

  it("names an ignored name on a file without a score", () => {
    expect(entryKind("ignored")).toBe("Ignored");
    expect(entryScore(ignored)).toBe("");
    expect(entryScore({ ...ignored, kind: "unsure", score: 0.5 })).toBe("50%");
  });
});

describe("the evidence of an item", () => {
  it("says a tag found in the name came from it, under File name", () => {
    const piece = { producer: "filename", format: "", from: "name_tag", text: "hatsune_miku", score: 0.5 };
    expect(evidenceLabel(piece)).toBe("File name");
    expect(evidenceValue(piece)).toBe("hatsune_miku, a tag in the name · 50%");
    expect(evidenceValue({ ...piece, producer: "sidecar", from: "tag", score: 0.8 })).toBe("hatsune_miku · 80%");
  });
  it("names a model by its catalogue name with its own score, the examples, or the description (phase 4)", () => {
    names.value = new Map([["pixai-v0.9", "PixAI tagger v0.9"]]);
    const tagger = {
      producer: "tagger",
      format: "",
      from: "",
      text: "raiden_shogun",
      score: 0.8,
      model: "pixai-v0.9",
      raw: 0.92,
    };
    expect(evidenceLabel(tagger)).toBe("PixAI tagger v0.9 read raiden_shogun"); // one score per source: none in the label
    const rule = {
      producer: "classifier",
      format: "",
      from: "",
      text: "",
      score: 0.81,
      rule: "linear",
      positives: 12,
      negatives: 3,
    };
    expect(evidenceLabel(rule)).toBe("Your examples: 12 confirmed, 3 rejected");
    expect(evidenceLabel({ ...rule, rule: "phrase" })).toBe("Description");
  });
});

describe("a conflict on a file", () => {
  it("names its candidates in the group's order, not by how sure each is", () => {
    const tag = (id: number, name: string): Tag => ({
      id,
      name,
      type: "artist",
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
    vocabulary.value = [tag(5, "alpha"), tag(6, "beta")];
    const conflict: ReviewEntry = {
      ...ignored,
      kind: "conflict",
      key: ",5,6,",
      type: "artist",
      name: "",
      score: 0.8,
      candidates: [
        { tag: 6, score: 0.8, evidence: [] },
        { tag: 5, score: 0.7, evidence: [] },
      ],
    };
    expect(entryName(conflict)).toBe("Artist: alpha or beta");
  });
});

describe("why a suggestion is on a file", () => {
  it("names each model's line as what it is: the tagger, the description, your examples", () => {
    names.value = new Map([
      ["pixai-v0.9", "PixAI tagger v0.9"],
      ["siglip2-v1", "SigLIP 2"],
    ]);
    const base = { format: "", from: "", text: "" };
    const entry: ReviewEntry = {
      kind: "unsure",
      key: "",
      item: 1,
      type: "medium",
      name: "",
      score: 0.49,
      disagreed: [],
      candidates: [
        {
          tag: 7,
          score: 0.49,
          evidence: [
            { ...base, producer: "tagger", text: "pixel_art", score: 0.4, model: "pixai-v0.9", raw: 0.5 },
            { ...base, producer: "classifier", score: 0.49, model: "siglip2-v1", rule: "phrase", raw: 0.89 },
            {
              ...base,
              producer: "classifier",
              score: 0.3,
              model: "siglip2-v1",
              rule: "centroid",
              positives: 4,
              negatives: 1,
            },
          ],
        },
      ],
    };
    expect(whyRows(entry).slice(0, 5)).toEqual([
      { label: "Tagger", value: "PixAI tagger v0.9 read pixel_art · 40%" },
      { label: "Model's own reading", value: "50%, before its trust" },
      { label: "Description", value: "SigLIP 2 · 49%" },
      { label: "Model's own reading", value: "89%, before calibration" },
      { label: "Your examples", value: "Your examples: 4 confirmed, 1 rejected · 30%" },
    ]);
  });
});
