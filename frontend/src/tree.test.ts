import { describe, expect, it } from "vitest";
import { ancestorsOf, pathFrom, visibleRows, type TreeItem, type TreeRow } from "./tree";

const node = (id: number): TreeItem => ({ id });
const nodes = (...ids: number[]): TreeItem[] => ids.map(node);

/** Each row as "depth:id", with a plus when it is open. */
function drawn(rows: readonly TreeRow<TreeItem>[]): string[] {
  return rows.map((r) => `${r.depth}:${r.node.id}${r.expanded ? "+" : ""}`);
}

describe("visibleRows", () => {
  const children = new Map([
    [1, nodes(10, 11)],
    [10, nodes(100)],
    [2, nodes(20)],
  ]);

  it("shows only the roots when nothing is open", () => {
    expect(drawn(visibleRows(nodes(1, 2), new Set(), children))).toEqual(["0:1", "0:2"]);
  });

  it("puts the children of an open node right below it, one level in", () => {
    expect(drawn(visibleRows(nodes(1, 2), new Set([1]), children))).toEqual(["0:1+", "1:10", "1:11", "0:2"]);
  });

  it("goes as deep as the open nodes go", () => {
    const rows = visibleRows(nodes(1, 2), new Set([1, 10, 2]), children);
    expect(drawn(rows)).toEqual(["0:1+", "1:10+", "2:100", "1:11", "0:2+", "1:20"]);
  });

  it("does not show what is below a closed node, even when a node further down is open", () => {
    expect(drawn(visibleRows(nodes(1), new Set([10]), children))).toEqual(["0:1"]);
  });

  it("shows an open node without rows below it while its children are not loaded", () => {
    expect(drawn(visibleRows(nodes(3), new Set([3]), children))).toEqual(["0:3+"]);
  });

  it("gives the same node in two places two keys", () => {
    const twice = new Map([[1, nodes(5)]]);
    const rows = visibleRows(nodes(1, 5), new Set([1]), twice);
    expect(rows.map((r) => r.key)).toEqual(["/1", "/1/5", "/5"]);
  });

  it("has no rows without roots", () => {
    expect(visibleRows([], new Set([1]), children)).toEqual([]);
  });
});

describe("pathFrom", () => {
  it("starts at the root nearest above the folder", () => {
    // 1 is the drive and 3 a standard folder below it; both are roots.
    expect(pathFrom(new Set([1, 3]), [1, 2, 3, 4, 5])).toEqual([3, 4, 5]);
  });

  it("starts at the drive when no other root is above the folder", () => {
    expect(pathFrom(new Set([1, 9]), [1, 2, 3])).toEqual([1, 2, 3]);
  });

  it("is the folder alone when the folder is a root", () => {
    expect(pathFrom(new Set([1, 3]), [1, 2, 3])).toEqual([3]);
  });

  it("is empty when no root is above the folder", () => {
    expect(pathFrom(new Set([7]), [1, 2, 3])).toEqual([]);
    expect(pathFrom(new Set([7]), [])).toEqual([]);
  });
});

describe("ancestorsOf", () => {
  it("is the way to the folder without the folder", () => {
    expect(ancestorsOf(new Set([1, 3]), [1, 2, 3, 4, 5])).toEqual([3, 4]);
  });

  it("is empty for a root and for a folder outside the tree", () => {
    expect(ancestorsOf(new Set([3]), [1, 2, 3])).toEqual([]);
    expect(ancestorsOf(new Set([7]), [1, 2, 3])).toEqual([]);
  });
});
