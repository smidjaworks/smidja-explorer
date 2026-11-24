import { describe, expect, it } from "vitest";
import { entryAt, pick } from "./entries";

const dirs = ["poses", "lighting"];
const files = [11, 12, 13, 14];

describe("entryAt", () => {
  it("counts the folders first, then the files", () => {
    expect(entryAt(dirs, files, 0)).toEqual({ kind: "dir", dir: "poses" });
    expect(entryAt(dirs, files, 1)).toEqual({ kind: "dir", dir: "lighting" });
    expect(entryAt(dirs, files, 2)).toEqual({ kind: "file", id: 11 });
    expect(entryAt(dirs, files, 5)).toEqual({ kind: "file", id: 14 });
  });

  it("starts at the files in a folder without subfolders", () => {
    expect(entryAt([], files, 0)).toEqual({ kind: "file", id: 11 });
  });

  it("has nothing outside the list", () => {
    expect(entryAt(dirs, files, 6)).toBeUndefined();
    expect(entryAt(dirs, files, -1)).toBeUndefined();
    expect(entryAt([], [], 0)).toBeUndefined();
  });
});

describe("pick", () => {
  const dirIds = [101, 102];

  it("tells folders from files", () => {
    expect(pick(dirIds, files, [{ from: 1, to: 3 }])).toEqual({ dirs: [102], files: [11, 12] });
  });

  it("takes only folders or only files when the spans cover only those", () => {
    expect(pick(dirIds, files, [{ from: 0, to: 1 }])).toEqual({ dirs: [101, 102], files: [] });
    expect(pick(dirIds, files, [{ from: 4, to: 5 }])).toEqual({ dirs: [], files: [13, 14] });
  });

  it("joins several spans in order", () => {
    const spans = [
      { from: 0, to: 0 },
      { from: 2, to: 2 },
      { from: 5, to: 5 },
    ];
    expect(pick(dirIds, files, spans)).toEqual({ dirs: [101], files: [11, 14] });
  });

  it("picks nothing without spans", () => {
    expect(pick(dirIds, files, [])).toEqual({ dirs: [], files: [] });
  });

  it("stops at the end of the list", () => {
    expect(pick(dirIds, files, [{ from: 4, to: 99 }])).toEqual({ dirs: [], files: [13, 14] });
  });

  it("takes all of 150,000 files in one span", () => {
    const many = Array.from({ length: 150_000 }, (_, i) => i + 1);
    const picked = pick(dirIds, many, [{ from: 0, to: 150_001 }]);
    expect(picked.dirs).toEqual([101, 102]);
    expect(picked.files).toHaveLength(150_000);
    expect(picked.files.at(-1)).toBe(150_000);
  });
});
