// The facts table of Compare (design board 220): for each file compared its
// pixels, size, type, folder, tags, artist, medium, which of them are the same
// picture, and its dates. A fact's values are compared as Go sent them
// (numbers, codes, names), before they are worded; the facts that differ
// come first, the ones the same in every file after.

import { folderPath, pathKey } from "./folderpath";
import type { FileDetail, FileRow } from "./api";
import { compareText, formatDate, formatList, formatNumber, formatSize, t } from "./i18n";

/** What the table reads of a file's detail. */
export type ComparedDetail = Pick<FileDetail, "path" | "md5" | "tags">;

/** One file as the table reads it: its row, and its detail once read. */
export interface Compared {
  row: FileRow;
  detail: ComparedDetail | undefined;
}

/** The facts, in the board's order. */
export const FACTS = [
  "pixels",
  "size",
  "type",
  "folder",
  "tags",
  "artist",
  "medium",
  "same",
  "created",
  "modified",
] as const;
export type FactId = (typeof FACTS)[number];

/** One file's value of a fact: what is compared, and what is written. */
export interface FactValue {
  key: string;
  text: string;
}

/** A fact of every file, and whether its values differ. */
export interface FactRow {
  id: FactId;
  values: readonly FactValue[];
  differs: boolean;
}

const value = (key: string | number, text: string): FactValue => ({ key: String(key), text });

/** The file's type, from its name's extension, in capitals; its kind when it has none. */
function typeOf(row: FileRow): FactValue {
  const at = row.name.lastIndexOf(".");
  const ext = at > 0 ? row.name.slice(at + 1).toUpperCase() : "";
  return value(ext || row.kind, ext || row.kind);
}

/** The folder a file is in, from its detail's path. */
function folderOf(detail: ComparedDetail | undefined): FactValue {
  const path = detail?.path ?? "";
  const folder = folderPath(path);
  return value(pathKey(folder), folder);
}

/** The kinds of tag with a fact of their own; the Tags fact holds the others. */
const OWN_FACT: ReadonlySet<string> = new Set(["artist", "medium"]);

/** Which tags a fact holds: those of one kind with a fact of its own, or the others. */
type TagFact = "artist" | "medium" | "other";

/** Whether a tag of this kind is one the fact holds. */
const holds = (fact: TagFact, kind: string): boolean => (fact === "other" ? !OWN_FACT.has(kind) : kind === fact);

/** The names of the confirmed tags of a file that a fact holds, in the language's order. */
function tagNames(detail: ComparedDetail | undefined, fact: TagFact): FactValue {
  const names = (detail?.tags ?? [])
    .filter((tag) => tag.state === "confirmed" && holds(fact, tag.type))
    .map((tag) => tag.name)
    .sort(compareText);
  return value(names.join("\n"), names.length === 0 ? t("comparePicked.fact.none") : formatList(names));
}

/** Which of the files are the same picture as this one, by their numbers: the same content (MD5). */
function sameOf(files: readonly Compared[], i: number): FactValue {
  const md5 = files[i]?.detail?.md5 ?? "";
  const numbers = md5 === "" ? [] : files.flatMap((f, n) => (f.detail?.md5 === md5 ? [formatNumber(n + 1)] : []));
  if (numbers.length < 2) return value("", t("comparePicked.fact.sameNone"));
  return value(md5, t("comparePicked.fact.sameAs", { numbers: formatList(numbers) }));
}

/** Its width and height in pixels, or None while they are not known (a file outside the library folders). */
function pixelsOf(row: FileRow): FactValue {
  if (row.width <= 0 || row.height <= 0) return value("", t("comparePicked.fact.none"));
  return value(
    `${row.width}x${row.height}`,
    t("comparePicked.fact.pixelsValue", { width: formatNumber(row.width), height: formatNumber(row.height) }),
  );
}

/** One file's value of a fact. */
function factOf(id: FactId, files: readonly Compared[], i: number): FactValue {
  const f = files[i];
  if (!f) return value("", "");
  const { row, detail } = f;
  switch (id) {
    case "pixels":
      return pixelsOf(row);
    case "size":
      return value(row.size, formatSize(row.size));
    case "type":
      return typeOf(row);
    case "folder":
      return folderOf(detail);
    case "tags":
      return tagNames(detail, "other");
    case "artist":
      return tagNames(detail, "artist");
    case "medium":
      return tagNames(detail, "medium");
    case "same":
      return sameOf(files, i);
    case "created":
      return value(formatDate(row.createdMs), formatDate(row.createdMs));
    case "modified":
      return value(formatDate(row.modifiedMs), formatDate(row.modifiedMs));
  }
}

/** Every fact of the files, those that differ first, each group in the board's order; only those that differ when asked. */
export function factRows(files: readonly Compared[], onlyDiffer: boolean): FactRow[] {
  const all = FACTS.map((id): FactRow => {
    const values = files.map((_, i) => factOf(id, files, i));
    return { id, values, differs: new Set(values.map((v) => v.key)).size > 1 };
  });
  const differ = all.filter((r) => r.differs);
  return onlyDiffer ? differ : [...differ, ...all.filter((r) => !r.differs)];
}
