// What the review screen writes of a group and an item, from the codes and
// numbers Go sends (board 4).

import { describe, expect, it } from "vitest";
import type { ReviewEntry, Tag } from "../api";
import { vocabulary } from "../tagging";
import { reviewFiles, reviewGroup } from "../test/fakeReview";
import { groupCells } from "./ReviewGroups";
import { entryKind, entryName, entryScore, evidenceLabel, evidenceValue, foundOn, groupBody } from "./reviewText";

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
  it("counts the files of each producer, the most first", () => {
    const files = [
      ...reviewFiles([1, 2], 0.8, ["embedded_metadata", "sidecar"]),
      ...reviewFiles([3], 0.8, ["filename"]),
      ...reviewFiles([4], 0.8, ["sidecar", "source_post"]),
    ];
    expect(foundOn(files)).toBe("sidecar on 3, metadata in the file on 2, file name on 1, the post on 1");
  });

  it("follows the range of a group with where it was found", () => {
    const g = reviewGroup("suggested", ",30,", { tags: [30] });
    const files = [...reviewFiles([1], 0.94, ["sidecar"]), ...reviewFiles([2], 0.8, ["sidecar"])];
    expect(groupBody(g, files)).toBe("Suggested for 2 files, 80% to 94%. Found from: sidecar on 2.");
    expect(groupBody(g, reviewFiles([1], 0.8, []))).toBe("Suggested for 1 file, 80%.");
  });

  it("gives a group its percentage, and a new name its kind and site", () => {
    const tag = reviewGroup("suggested", ",30,", { tags: [30], name: "x", files: 1234, score: 0.874 });
    expect(groupCells(tag).slice(1)).toEqual([
      { text: "87%", mono: true },
      { text: "1,234", mono: true },
    ]);
    const name = reviewGroup("unresolved", "neko", { name: "neko", type: "artist", files: 3, siteName: "Danbooru" });
    expect(groupCells(name)).toEqual(["neko", "Artist", "Danbooru", { text: "3", mono: true }]);
    expect(groupCells({ ...name, siteName: "" })[2]).toBe("Not known");
  });

  it("names an ignored name on a file without a score", () => {
    expect(entryKind("ignored")).toBe("Ignored");
    expect(entryScore(ignored)).toBe("");
    expect(entryScore({ ...ignored, kind: "unsure", score: 0.5 })).toBe("50%");
  });
});

describe("the evidence of an item", () => {
  it("says a tag of a Danbooru name came from it, under File name", () => {
    const piece = { producer: "filename", format: "", from: "name_tag", text: "hatsune_miku", score: 0.5 };
    expect(evidenceLabel(piece)).toBe("File name");
    expect(evidenceValue(piece)).toBe("hatsune_miku, from the Danbooru name · 50%");
    expect(evidenceValue({ ...piece, producer: "sidecar", from: "tag", score: 0.8 })).toBe("hatsune_miku · 80%");
  });
});

describe("a conflict on a file", () => {
  it("names its candidates in the group's order, not by how sure each is", () => {
    const tag = (id: number, name: string): Tag => ({
      id,
      name,
      type: "artist",
      parent: 0,
      count: 0,
      suggested: 0,
      aliases: [],
      description: "",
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
