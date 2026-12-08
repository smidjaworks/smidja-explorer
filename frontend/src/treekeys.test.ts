import { describe, expect, it } from "vitest";
import { treeMove, typedTo, typesALetter, type KeyRow } from "./treekeys";

const row = (name: string, depth: number, expanded = false, folds = false): KeyRow => ({
  name,
  depth,
  expanded,
  folds,
});

// C: (open) > Users (open) > Ann, Art; Program Files (folded); D: (folded, with folders); E: (empty)
const rows: KeyRow[] = [
  row("C:", 0, true, true),
  row("Users", 1, true, true),
  row("Ann", 2),
  row("Art", 2),
  row("Program Files", 1, false, true),
  row("D:", 0, false, true),
  row("E:", 0),
];

describe("the arrows, Home and End", () => {
  it("go up and down, stopping at the ends", () => {
    expect(treeMove(rows, 0, "ArrowDown")).toEqual({ focus: 1 });
    expect(treeMove(rows, 6, "ArrowDown")).toEqual({ focus: 6 });
    expect(treeMove(rows, 0, "ArrowUp")).toEqual({ focus: 0 });
    expect(treeMove(rows, 3, "Home")).toEqual({ focus: 0 });
    expect(treeMove(rows, 3, "End")).toEqual({ focus: 6 });
  });

  it("Right unfolds a folded folder, then goes to its first folder; on a folder with none, nothing", () => {
    expect(treeMove(rows, 5, "ArrowRight")).toEqual({ unfold: 5 });
    expect(treeMove(rows, 1, "ArrowRight")).toEqual({ focus: 2 });
    expect(treeMove(rows, 2, "ArrowRight")).toBeUndefined();
  });

  it("Left folds an unfolded folder, then goes to the folder it is in; on a root, nothing", () => {
    expect(treeMove(rows, 1, "ArrowLeft")).toEqual({ fold: 1 });
    expect(treeMove(rows, 3, "ArrowLeft")).toEqual({ focus: 1 });
    expect(treeMove(rows, 4, "ArrowLeft")).toEqual({ focus: 0 });
    expect(treeMove(rows, 6, "ArrowLeft")).toBeUndefined();
  });

  it("takes no other key, and nothing in an empty tree", () => {
    expect(treeMove(rows, 0, "Enter")).toBeUndefined();
    expect(treeMove([], 0, "ArrowDown")).toBeUndefined();
  });
});

describe("typing a name", () => {
  it("goes to the next row that starts with a letter, round from the end", () => {
    expect(typedTo(rows, 0, "a")).toBe(2);
    expect(typedTo(rows, 2, "a")).toBe(3);
    expect(typedTo(rows, 3, "a")).toBe(2);
    expect(typedTo(rows, 0, "x")).toBe(-1);
  });

  it("stays on the row while more letters still fit it, in any case", () => {
    expect(typedTo(rows, 3, "AR")).toBe(3);
    expect(typedTo(rows, 2, "ar")).toBe(3);
    expect(typedTo(rows, 0, "pro")).toBe(4);
  });

  it("counts a letter, never a space or a key held with Ctrl or Alt", () => {
    expect(typesALetter({ key: "a", ctrlKey: false, altKey: false, metaKey: false })).toBe(true);
    expect(typesALetter({ key: " ", ctrlKey: false, altKey: false, metaKey: false })).toBe(false);
    expect(typesALetter({ key: "a", ctrlKey: true, altKey: false, metaKey: false })).toBe(false);
    expect(typesALetter({ key: "ArrowUp", ctrlKey: false, altKey: false, metaKey: false })).toBe(false);
  });
});
