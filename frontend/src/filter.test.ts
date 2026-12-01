import { describe, expect, it } from "vitest";
import {
  acrossLibrary,
  byName,
  isActive,
  kindOf,
  kindsOf,
  none,
  showsOf,
  toggleBatch,
  toggleSite,
  toggleTag,
  forAnotherFolder,
  tagsSent,
  withTagSuggested,
} from "./filter";

const dirs = [{ name: "Art" }, { name: "Poses" }, { name: "art old" }];

describe("the filter of a folder", () => {
  it("is not active with no text and every kind", () => {
    expect(isActive(none)).toBe(false);
    expect(isActive({ ...none, text: "   " })).toBe(false);
    expect(isActive({ ...none, text: "a" })).toBe(true);
    expect(isActive({ ...none, kind: "video" })).toBe(true);
    expect(isActive({ ...none, tags: [3] })).toBe(true);
    expect(isActive({ ...none, site: "-" })).toBe(true);
    expect(isActive({ ...none, batch: 4 })).toBe(true);
  });

  it("takes a site or a batch, each in place of the one before, and off again", () => {
    const pixiv = toggleSite({ ...none, tags: [2] }, "pixiv");
    expect(toggleSite(pixiv, "twitter").site).toBe("twitter");
    expect(toggleSite(pixiv, "pixiv").site).toBe("");
    const batch = toggleBatch(pixiv, 7);
    expect(batch).toEqual({ ...none, tags: [2], batch: 7 });
    expect(toggleBatch(batch, 9).batch).toBe(9);
    expect(toggleBatch(batch, 7).batch).toBe(0);
    expect(toggleSite(batch, "-")).toEqual({ ...none, tags: [2], site: "-" });
  });

  it("lists across the library while a site or a batch is chosen", () => {
    expect(acrossLibrary(none)).toBe(false);
    expect(acrossLibrary({ ...none, tags: [1], text: "x" })).toBe(false);
    expect(acrossLibrary({ ...none, site: "-" })).toBe(true);
    expect(acrossLibrary({ ...none, batch: 2 })).toBe(true);
  });

  it("adds a tag and takes it out again", () => {
    const one = toggleTag(none, 3);
    expect(toggleTag(one, 5).tags).toEqual([3, 5]);
    expect(toggleTag(toggleTag(one, 5), 3).tags).toEqual([5]);
  });

  it("sends a tag clicked in the sidebar as suggested too, until its menu narrows it to confirmed only (board 53)", () => {
    const both = toggleTag(toggleTag(none, 3), 5, true);
    expect(tagsSent(both)).toEqual({ allTags: [3], suggestedTags: [5] });
    expect(tagsSent(withTagSuggested(both, 5, false))).toEqual({ allTags: [3, 5], suggestedTags: [] });
    expect(tagsSent(withTagSuggested(both, 3, true))).toEqual({ allTags: [], suggestedTags: [3, 5] });
    expect(withTagSuggested(both, 9, true)).toBe(both);
    const off = toggleTag(both, 5);
    expect(off.tags).toEqual([3]);
    expect(off.withSuggested).toEqual([]);
  });

  it("gives another folder the kind it stored, and no text or tags", () => {
    expect(forAnotherFolder("media")).toEqual({ ...none, kind: "media" });
    expect(forAnotherFolder("media").batch).toBe(0);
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
