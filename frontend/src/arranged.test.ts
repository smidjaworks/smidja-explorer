import { describe, expect, it } from "vitest";
import { arranged, canMove, hiddenOf, movedAmongShown, movedBy, movedTo, shownAgain } from "./arranged";

const PARTS = ["a", "b", "c", "d"] as const;

describe("arranged", () => {
  it("is the default when nothing is stored", () => {
    expect(arranged([], PARTS)).toEqual(["a", "b", "c", "d"]);
  });

  it("keeps the stored order, drops unknown names and names given twice", () => {
    expect(arranged(["d", "x", "c", "b", "a", "d"], PARTS)).toEqual(["d", "c", "b", "a"]);
  });

  it("puts a part missing from the stored order at its default place", () => {
    expect(arranged(["d", "a"], PARTS)).toEqual(["d", "a", "b", "c"]);
    expect(arranged(["c", "b"], PARTS)).toEqual(["a", "c", "b", "d"]);
  });

  it("reads the hidden names that are parts", () => {
    expect(hiddenOf(["x", "c", "a"], PARTS)).toEqual(["a", "c"]);
  });
});

describe("moving", () => {
  it("moves a part to a position", () => {
    expect(movedTo(["a", "b", "c"], "a", 2)).toEqual(["b", "c", "a"]);
    expect(movedTo(["a", "b", "c"], "c", 0)).toEqual(["c", "a", "b"]);
  });

  it("moves to a position among the parts shown, the hidden keeping their places", () => {
    const order = ["a", "h", "b", "c"];
    expect(movedAmongShown(order, ["h"], "a", 2)).toEqual(["h", "b", "c", "a"]);
    expect(movedAmongShown(order, ["h"], "c", 0)).toEqual(["c", "a", "h", "b"]);
    expect(movedAmongShown(order, ["h"], "a", 1)).toEqual(["h", "b", "a", "c"]);
  });

  it("moves one place among the parts shown, past a hidden one", () => {
    expect(movedBy(["a", "x", "b"], ["x"], "a", 1)).toEqual(["x", "b", "a"]);
    expect(movedBy(["a", "x", "b"], ["x"], "b", -1)).toEqual(["b", "a", "x"]);
    expect(movedBy(["a", "b"], [], "a", -1)).toEqual(["a", "b"]);
  });

  it("says when a part can move", () => {
    expect(canMove(["a", "b"], [], "a", -1)).toBe(false);
    expect(canMove(["a", "b"], [], "a", 1)).toBe(true);
    expect(canMove(["a", "b"], ["b"], "a", 1)).toBe(false);
  });

  it("shows a hidden part again at the end", () => {
    expect(shownAgain(["a", "b", "c"], ["a"], "a")).toEqual({ order: ["b", "c", "a"], hidden: [] });
  });
});
