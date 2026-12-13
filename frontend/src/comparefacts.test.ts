import { describe, expect, it } from "vitest";
import type { FileRow } from "./api";
import { factRows, type Compared } from "./comparefacts";
import { formatList, formatNumber, t } from "./i18n";

const formatPixels = (width: number, height: number): string =>
  t("comparePicked.fact.pixelsValue", { width: formatNumber(width), height: formatNumber(height) });
import { fileRow } from "./test/fakeApi";

/** A file as the table reads it: its row changed as given, its detail with a path, an MD5 and tags. */
function file(id: number, row: Partial<FileRow>, md5: string, tags: [string, string][] = []): Compared {
  const detail = {
    path: `D:\\Refs\\Armor\\${id}.png`,
    md5,
    tags: tags.map(([name, type], i) => ({ tag: i + 1, name, type, state: "confirmed", score: 1, producers: [] })),
  };
  return { row: { ...fileRow(id), ...row }, detail };
}

describe("the facts of the files compared", () => {
  const a = file(1, { width: 2400, height: 1800, size: 100, name: "a.jpg" }, "m1", [["mori_k", "artist"]]);
  const b = file(2, { width: 1200, height: 900, size: 100, name: "b.jpg" }, "m1", [["mori_k", "artist"]]);

  it("puts the facts that differ first, and says which are the same picture by number", () => {
    const rows = factRows([a, b], false);
    const ids = rows.map((r) => r.id);
    expect(ids.indexOf("pixels")).toBeLessThan(ids.indexOf("size"));
    expect(rows.find((r) => r.id === "pixels")?.differs).toBe(true);
    expect(rows.find((r) => r.id === "size")?.differs).toBe(false);
    expect(rows.find((r) => r.id === "artist")?.values.map((v) => v.text)).toEqual(["mori_k", "mori_k"]);
    expect(rows.find((r) => r.id === "same")?.values.map((v) => v.text)).toEqual([
      formatList(["1", "2"]),
      formatList(["1", "2"]),
    ]);
  });

  it("gives the medium a fact of its own, out of the tags", () => {
    const art = file(3, {}, "m3", [
      ["sketch", "medium"],
      ["knight", "general"],
    ]);
    const photo = file(4, {}, "m4", [["photo", "medium"]]);
    const rows = factRows([art, photo], false);
    expect(rows.find((r) => r.id === "medium")?.values.map((v) => v.text)).toEqual(["sketch", "photo"]);
    expect(rows.find((r) => r.id === "tags")?.values.map((v) => v.text)).toEqual(["knight", "None"]);
  });

  it("says None where the pixels are not known yet", () => {
    const none = file(3, { width: 0, height: 0 }, "");
    const rows = factRows([a, none], false);
    expect(rows.find((r) => r.id === "pixels")?.values.map((v) => v.text)).toEqual([formatPixels(2400, 1800), "None"]);
  });

  it("leaves out the facts the same in all when asked", () => {
    const ids = factRows([a, b], true).map((r) => r.id);
    expect(ids).toContain("pixels");
    expect(ids).not.toContain("size");
    expect(ids).not.toContain("type");
  });
});
