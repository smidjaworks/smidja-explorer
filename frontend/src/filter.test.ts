import { describe, expect, it } from "vitest";
import { byName, isActive, kindsOf, none, toggleTag, forAnotherFolder } from "./filter";

const dirs = [{ name: "Art" }, { name: "Poses" }, { name: "art old" }];

describe("the filter of a folder", () => {
  it("is not active with no text and every kind", () => {
    expect(isActive(none)).toBe(false);
    expect(isActive({ text: "   ", kind: "all", tags: [] })).toBe(false);
    expect(isActive({ text: "a", kind: "all", tags: [] })).toBe(true);
    expect(isActive({ text: "", kind: "video", tags: [] })).toBe(true);
    expect(isActive({ text: "", kind: "all", tags: [3] })).toBe(true);
  });

  it("adds a tag and takes it out again, and leaves only the kind for another folder", () => {
    const one = toggleTag(none, 3);
    expect(toggleTag(one, 5).tags).toEqual([3, 5]);
    expect(toggleTag(toggleTag(one, 5), 3).tags).toEqual([5]);
    expect(forAnotherFolder({ text: "pose", kind: "image", tags: [3] })).toEqual({ text: "", kind: "image", tags: [] });
  });

  it("asks for no kinds when every kind is wanted", () => {
    expect(kindsOf("all")).toEqual([]);
    expect(kindsOf("image")).toEqual(["image"]);
    expect(kindsOf("other")).toEqual(["document", "text", "other"]);
  });

  it("keeps the folders whose name holds the text, whatever its case", () => {
    expect(byName(dirs, " ART ").map((d) => d.name)).toEqual(["Art", "art old"]);
    expect(byName(dirs, "x")).toEqual([]);
  });

  it("hands back the same list when there is no text", () => {
    expect(byName(dirs, "  ")).toBe(dirs);
  });
});
