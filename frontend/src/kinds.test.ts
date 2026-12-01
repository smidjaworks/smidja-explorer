import { describe, expect, it } from "vitest";
import { byKind, isKind, kindOf, KINDS, sameFamily } from "./kinds";

describe("the kinds", () => {
  it("are the eight in the kind order", () => {
    expect(KINDS).toEqual(["character", "series", "person", "artist", "medium", "subject", "general", "meta"]);
    expect(isKind("person")).toBe(true);
    expect(isKind("copyright")).toBe(false);
    expect(kindOf("copyright")).toBe("general");
  });

  it("keep a stated identity kind to itself, and the descriptive kinds together", () => {
    expect(sameFamily("artist", "artist")).toBe(true);
    expect(sameFamily("artist", "character")).toBe(false);
    expect(sameFamily("person", "artist")).toBe(false);
    expect(sameFamily("general", "subject")).toBe(true);
    expect(sameFamily("meta", "medium")).toBe(true);
    expect(sameFamily("general", "series")).toBe(false);
  });

  it("group a list in the kind order, by name within a kind, leaving out the kinds with nothing", () => {
    const tags = [
      { name: "snow", type: "general" },
      { name: "xyz", type: "artist" },
      { name: "Shenhe", type: "character" },
      { name: "abc", type: "artist" },
      { name: "Ganyu", type: "character" },
      { name: "odd", type: "unknown" },
    ];
    const groups = byKind(
      tags,
      (t) => t.type,
      (t) => t.name,
    );
    expect(groups.map((g) => [g.kind, g.items.map((t) => t.name)])).toEqual([
      ["character", ["Ganyu", "Shenhe"]],
      ["artist", ["abc", "xyz"]],
      ["general", ["odd", "snow"]],
    ]);
  });
});
