// The sums of Settings › Storage (board 70): the formats of the pictures,
// the drives low on room and what can be won back.

import { describe, expect, it } from "vitest";
import type { Model, StorageFolder } from "./api";
import { formatOf, formats, isLow, largestFormats, pictures, wins, winTotals, OTHER, VIDEO } from "./storage";
import { sortRows, type Row } from "./storageRows";
import { measuredStorage, quickStorage } from "./test/fakeStorage";

const folder = (path: string, exts: [string, number][]): StorageFolder => ({
  path,
  files: exts.length,
  bytes: exts.reduce((n, [, b]) => n + b, 0),
  exts: exts.map(([ext, bytes]) => ({ ext, files: 1, bytes })),
});

describe("storage", () => {
  it("puts an extension in its format, the videos together", () => {
    expect(formatOf("jpg")).toBe("JPEG");
    expect(formatOf("jpeg")).toBe("JPEG");
    expect(formatOf("tif")).toBe("TIFF");
    expect(formatOf("webm")).toBe(VIDEO);
    expect(formatOf("kra")).toBe("KRA");
    expect(formatOf("")).toBe("");
  });

  it("sums the formats of every folder, largest first, the rest in one row that names them", () => {
    const all = formats(
      [
        folder("a", [
          ["jpg", 50],
          ["jpeg", 10],
          ["png", 40],
          ["mp4", 5],
        ]),
        folder("b", [
          ["webp", 30],
          ["psd", 20],
          ["gif", 2],
          ["kra", 1],
          ["mov", 4],
        ]),
      ],
      3,
    );
    expect(all.map((f) => [f.key, f.bytes])).toEqual([
      ["JPEG", 60],
      ["PNG", 40],
      ["WEBP", 30],
      [OTHER, 32],
    ]);
    expect(all[3]?.exts).toEqual(["PSD", "MP4", "MOV", "GIF", "KRA"]);
    expect(all[0]?.files).toBe(2);
  });

  it("keeps every format when only one more would be folded", () => {
    expect(
      formats(
        [
          folder("a", [
            ["jpg", 3],
            ["png", 2],
          ]),
        ],
        1,
      ).map((f) => f.key),
    ).toEqual(["JPEG", "PNG"]);
  });

  it("names a folder's largest formats and adds the pictures up", () => {
    const f = folder("a", [
      ["png", 1],
      ["jpg", 5],
      ["jpeg", 5],
      ["gif", 2],
    ]);
    expect(largestFormats(f, 2).map((x) => x.key)).toEqual(["JPEG", "GIF"]);
    expect(pictures([f, folder("b", [["png", 7]])])).toEqual({ files: 5, bytes: 20 });
  });

  it("warns for a drive under a tenth free", () => {
    expect(isLow({ root: "C:\\", free: 9, total: 100, holds: [] })).toBe(true);
    expect(isLow({ root: "C:\\", free: 10, total: 100, holds: [] })).toBe(false);
    expect(isLow({ root: "C:\\", free: 0, total: 0, holds: [] })).toBe(false);
  });

  it("lists what can be won back, largest first, and what of it has an action today", () => {
    const s = measuredStorage(quickStorage());
    s.data.push({
      kind: "vectors",
      name: "old",
      where: "vectors.db",
      bytes: 220,
      files: 0,
      held: false,
      pending: false,
      spare: 0,
    });
    s.models.push({
      kind: "model",
      name: "idle",
      where: "models\\idle",
      bytes: 380,
      files: 2,
      held: false,
      pending: false,
      spare: 0,
    });
    const catalogue: Model[] = [];
    const rows = wins(s, catalogue);
    expect(rows.map((r) => [r.key, r.exists])).toEqual([
      ["large", false],
      ["backups", false],
      ["duplicates", true],
      ["vectors", true],
    ]);
    expect(rows.find((r) => r.key === "duplicates")?.count).toBe(38);
    expect(winTotals(rows)).toEqual({
      bytes: 2_940_000_000 + 2_780_000_000 + 2_060_000_000 + 220,
      today: 2_060_000_220,
    });
  });

  it("sorts rows by a column's numbers or words, either way, the row that sums the rest last", () => {
    const rows: Row[] = [
      { key: "b", cells: ["beta", { kind: "bytes", bytes: 10 }] },
      { key: "", cells: ["3 other tables", { kind: "bytes", bytes: 900 }], last: true },
      {
        key: "a",
        cells: [
          { kind: "mono", text: "Alpha" },
          { kind: "bytes", bytes: 30 },
        ],
      },
      { key: "c", cells: ["gamma", { kind: "bytes", bytes: 20 }] },
    ];
    const keys = (r: readonly Row[]): string[] => r.map((x) => x.key);
    expect(keys(sortRows(rows, 1, "descending"))).toEqual(["a", "c", "b", ""]);
    expect(keys(sortRows(rows, 1, "ascending"))).toEqual(["b", "c", "a", ""]);
    expect(keys(sortRows(rows, 0, "ascending"))).toEqual(["a", "b", "c", ""]);
    expect(keys(sortRows(rows, 0, "descending"))).toEqual(["c", "b", "a", ""]);
  });
});
