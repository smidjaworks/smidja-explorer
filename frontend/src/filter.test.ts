import { describe, expect, it } from "vitest";
import { byName, isActive, kindOf, kindsOf, none, showsOf, toggleTag, forAnotherFolder } from "./filter";

const dirs = [{ name: "Art" }, { name: "Poses" }, { name: "art old" }];

describe("the filter of a folder", () => {
  it("is not active with no text and every kind", () => {
    expect(isActive(none)).toBe(false);
    expect(isActive({ text: "   ", kind: "all", tags: [] })).toBe(false);
    expect(isActive({ text: "a", kind: "all", tags: [] })).toBe(true);
    expect(isActive({ text: "", kind: "video", tags: [] })).toBe(true);
    expect(isActive({ text: "", kind: "all", tags: [3] })).toBe(true);
  });

  it("adds a tag and takes it out again", () => {
    const one = toggleTag(none, 3);
    expect(toggleTag(one, 5).tags).toEqual([3, 5]);
    expect(toggleTag(toggleTag(one, 5), 3).tags).toEqual([5]);
  });

  it("gives another folder the kind it stored, and no text or tags", () => {
    expect(forAnotherFolder("media")).toEqual({ text: "", kind: "media", tags: [] });
    expect(forAnotherFolder("")).toEqual(none);
    expect(forAnotherFolder(undefined)).toEqual(none);
  });

  it("reads and writes the kind a folder stores, every kind for one it does not know", () => {
    expect(kindOf("video")).toBe("video");
    expect(kindOf("all")).toBe("all");
    expect(kindOf("nonsense")).toBe("all");
    expect(showsOf("all")).toBe("");
    expect(showsOf("media")).toBe("media");
  });

  it("asks for no kinds when every kind is wanted", () => {
    expect(kindsOf("all")).toEqual([]);
    expect(kindsOf("image")).toEqual(["image"]);
    expect(kindsOf("media")).toEqual(["image", "video"]);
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
