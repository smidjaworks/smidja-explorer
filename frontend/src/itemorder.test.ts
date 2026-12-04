// The order of the rows of a list (board 123): the sort in force, rows by
// name, by count or in the owner's order, and the keys of rows not there
// now kept in their places.

import { describe, expect, it } from "vitest";
import { arrangeRows, keptAround, sortOf, type RowOf } from "./itemorder";

interface Row {
  id: string;
  name: string;
  files: number;
}

const ROW: RowOf<Row> = { key: (r) => r.id, name: (r) => r.name, count: (r) => r.files };

const rows: readonly Row[] = [
  { id: "x", name: "Twitter/X", files: 12 },
  { id: "pixiv", name: "pixiv", files: 80 },
  { id: "dan", name: "Danbooru", files: 30 },
  { id: "art2", name: "Art 10", files: 30 },
  { id: "art1", name: "Art 9", files: 30 },
];

const ids = (list: readonly Row[]): string[] => list.map((r) => r.id);

describe("the order of a list's rows", () => {
  it("takes the stored sort the list offers; Your order only with keys; else the default", () => {
    const offered = ["count", "name", "own"] as const;
    expect(sortOf(undefined, offered)).toBe("count");
    expect(sortOf({ sort: "name", keys: [] }, offered)).toBe("name");
    expect(sortOf({ sort: "own", keys: [] }, offered)).toBe("count");
    expect(sortOf({ sort: "own", keys: ["x"] }, offered)).toBe("own");
    expect(sortOf({ sort: "size", keys: [] }, offered)).toBe("count");
    expect(sortOf({ sort: "", keys: [] }, ["own"])).toBe("own");
  });

  it("sorts by name as the owner reads it, and by count with the most first, then by name", () => {
    expect(ids(arrangeRows(rows, "name", [], ROW))).toEqual(["art1", "art2", "dan", "pixiv", "x"]);
    expect(ids(arrangeRows(rows, "count", [], ROW))).toEqual(["pixiv", "art1", "art2", "dan", "x"]);
  });

  it("puts the owner's keys first in their order, a row not among them at its place in the list", () => {
    expect(ids(arrangeRows(rows, "own", ["dan", "x"], ROW))).toEqual(["dan", "x", "pixiv", "art2", "art1"]);
    expect(ids(arrangeRows(rows, "own", ["pixiv", "gone", "x"], ROW))).toEqual(["pixiv", "x", "dan", "art2", "art1"]);
  });

  it("keeps a key not there now after the key it followed", () => {
    expect(keptAround(["b", "a"], ["a", "d:", "b"])).toEqual(["b", "a", "d:"]);
    expect(keptAround(["b", "a"], ["d:", "a", "b"])).toEqual(["d:", "b", "a"]);
    expect(keptAround(["a"], [])).toEqual(["a"]);
  });
});
