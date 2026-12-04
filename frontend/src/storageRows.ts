// The rows of Settings › Storage (board 70): each item Go measured in
// words, with its note and the action that exists for it today, or that
// action marked proposed (rule 5). Every list is largest first (rule 4)
// and sorts by a press on a header (board 68): `sortRows` orders it by a
// column's cells.

import type { Storage, StorageFolder, StorageItem, StorageTable } from "./api";
import { formatList, formatSize, t, textFor } from "./i18n";
import * as models from "./models";
import * as storage from "./storage";
import { NONE, OTHER, VIDEO, type FormatSum, type WinRow } from "./storage";

/** One cell: words, words in the count type, a size, a number, a state in the ok colour, or an action. */
export type Cell =
  | string
  | { kind: "mono"; text: string }
  | { kind: "bytes"; bytes: number }
  | { kind: "count"; count: number }
  | { kind: "ok"; text: string }
  | { kind: "action"; label: string; run?: () => void };

/** One row, by a key that stays while the page is measured again. */
export interface Row {
  key: string;
  cells: readonly Cell[];
  /** A row that sums the rest: last whatever the order. */
  last?: boolean;
}

/** What a cell sorts by: its number, else its words; an action sorts as nothing. */
function sortValue(cell: Cell | undefined): string | number {
  if (cell === undefined || typeof cell === "string") return cell ?? "";
  switch (cell.kind) {
    case "bytes":
      return cell.bytes;
    case "count":
      return cell.count;
    case "action":
      return "";
    default:
      return cell.text;
  }
}

/** Two cells' order, ascending: numbers by value, words as the reader's language sorts them. */
function compareCells(a: Cell | undefined, b: Cell | undefined): number {
  const x = sortValue(a);
  const y = sortValue(b);
  if (typeof x === "number" && typeof y === "number") return x - y;
  return String(x).localeCompare(String(y), undefined, { numeric: true, sensitivity: "base" });
}

/** The rows in the order of column `at`, either way; ties by key, a row that sums the rest last. */
export function sortRows(rows: readonly Row[], at: number, dir: "ascending" | "descending"): Row[] {
  const way = dir === "ascending" ? 1 : -1;
  return [...rows].sort(
    (a, b) =>
      Number(a.last ?? false) - Number(b.last ?? false) ||
      way * compareCells(a.cells[at], b.cells[at]) ||
      a.key.localeCompare(b.key),
  );
}

const mono = (text: string): Cell => ({ kind: "mono", text });
const bytes = (n: number): Cell => ({ kind: "bytes", bytes: n });
const count = (n: number): Cell => ({ kind: "count", count: n });
/** An action that exists today, or, without run, one that is proposed. */
const action = (label: string, run?: () => void): Cell =>
  run ? { kind: "action", label, run } : { kind: "action", label };

/** A model by its name in the catalogue, or its ID when the catalogue does not have it. */
const modelName = (id: string): string => models.byId(id)?.name ?? id;

/** What an item of the data folder is. */
function dataWhat(it: StorageItem): string {
  if (it.kind === "vectors") return t("storage.item.vectors", { model: modelName(it.name) });
  return textFor(`storage.item.${it.kind}`) ?? it.kind;
}

/** The note beside an item of the data folder. */
function dataNote(it: StorageItem): string {
  switch (it.kind) {
    case "backups":
      return it.files === 0 ? t("storage.note.backupsNone") : t("storage.note.backups", { count: it.files });
    case "vectors":
      return it.held ? t("storage.note.vectorsHeld") : t("storage.note.vectorsUnheld");
    case "set_aside":
      return it.files === 0 ? t("storage.note.setAsideNone") : t("storage.note.set_aside");
    case "scheduled":
      return it.files === 0 ? t("storage.note.scheduledNone") : t("storage.note.scheduled", { count: it.files });
    default:
      return textFor(`storage.note.${it.kind}`) ?? "";
  }
}

/** The action of an item of the data folder: the one that exists, a proposed one, or none. */
function dataAction(it: StorageItem): Cell {
  switch (it.kind) {
    case "backups":
      return it.spare > 0 ? action(t("storage.action.keepNewest")) : "";
    case "thumbs_normal":
      return action(t("storage.action.cleanUp"), storage.cleanUp);
    case "thumbs_large":
      return it.bytes > 0 ? action(t("storage.action.removeLarge")) : "";
    case "vectors":
      return it.held ? "" : action(t("storage.action.cleanUp"), storage.cleanUp);
    case "file_log":
      return action(t("storage.action.showFileLog"), storage.showFileLog);
    case "app_log":
      return action(t("action.openLogFolder"), storage.openLogFolder);
    case "scheduled":
      return action(t("storage.action.openCopies"), storage.toCopies);
    case "before_restore":
      return action(t("storage.action.remove"), storage.removeBeforeRestore);
    default:
      return "";
  }
}

/** Largest first, then by key. */
const bySize = (a: { key: string; size: number }, b: { key: string; size: number }): number =>
  b.size - a.size || a.key.localeCompare(b.key);

/** Rows with their sizes, largest first, the sizes dropped. */
function sorted(rows: readonly { key: string; size: number; cells: readonly Cell[] }[]): Row[] {
  return [...rows].sort(bySize).map(({ key, cells }) => ({ key, cells }));
}

const itemKey = (it: StorageItem): string => `${it.kind}/${it.name}`;

/** The data folder's items, and the old data folder a move kept. */
export function dataRows(s: Storage): Row[] {
  const rows = s.data.map((it) => ({
    key: itemKey(it),
    size: it.bytes,
    cells: [dataWhat(it), mono(it.where), bytes(it.bytes), dataNote(it), dataAction(it)],
  }));
  if (s.keptCopy) {
    rows.push({
      key: "kept",
      size: s.keptBytes,
      cells: [
        t("storage.item.kept"),
        mono(s.keptCopy),
        bytes(s.keptBytes),
        t("storage.note.kept"),
        action(t("storage.action.openKept"), storage.openKept),
      ],
    });
  }
  return sorted(rows);
}

/** What an item of the models folder is, and its note. */
function modelWords(it: StorageItem): [what: string, note: string] {
  switch (it.kind) {
    case "pack":
      return [t("storage.item.pack"), t("storage.note.pack")];
    case "part":
      return [t("storage.item.part", { model: modelName(it.name) }), t("storage.note.part")];
    default: {
      const m = models.byId(it.name);
      const held = (m?.active ?? []).length > 0 || (m?.pending ?? []).length > 0;
      return [modelName(it.name), held ? t("storage.note.modelInRole") : t("storage.note.modelNoRole")];
    }
  }
}

/** The models folder's packs, models and unfinished downloads, each opening Models. */
export function modelRows(s: Storage): Row[] {
  return sorted(
    s.models.map((it) => {
      const [what, note] = modelWords(it);
      const cells = [
        what,
        mono(it.where),
        bytes(it.bytes),
        note,
        action(t("storage.action.openModels"), storage.toModels),
      ];
      return { key: itemKey(it), size: it.bytes, cells };
    }),
  );
}

/** library.db by table: the largest `shown`, the rest in one row. */
export function tableRows(tables: readonly StorageTable[], shown = 10): Row[] {
  const top = tables.slice(0, shown).map((tb) => ({ key: tb.name, cells: [mono(tb.name), bytes(tb.bytes)] }));
  const rest = tables.slice(shown);
  if (rest.length === 0) return top;
  const restBytes = rest.reduce((n, tb) => n + tb.bytes, 0);
  return [...top, { key: "", cells: [t("storage.tables.rest", { count: rest.length }), bytes(restBytes)], last: true }];
}

/** A format's name: its own, or the words of a group. */
export function formatName(f: FormatSum): string {
  switch (f.key) {
    case VIDEO:
      return t("storage.format.video");
    case OTHER:
      return t("storage.format.other");
    case NONE:
      return t("storage.format.none");
    default:
      return f.key;
  }
}

/** The library folders with their largest formats. */
export function folderRows(folders: readonly StorageFolder[]): Row[] {
  return sorted(
    folders.map((f) => {
      const largest = storage
        .largestFormats(f)
        .map((x) => t("storage.formatSize", { format: formatName(x), size: formatSize(x.bytes) }));
      return { key: f.path, size: f.bytes, cells: [mono(f.path), count(f.files), bytes(f.bytes), formatList(largest)] };
    }),
  );
}

/** The formats of every library folder; a group names what is in it. */
export function formatRows(folders: readonly StorageFolder[]): Row[] {
  return storage.formats(folders).map((f) => ({
    key: f.key,
    last: f.key === OTHER,
    cells: [
      formatName(f),
      count(f.files),
      bytes(f.bytes),
      f.key === VIDEO || f.key === OTHER ? formatList(f.exts) : "",
    ],
  }));
}

/** The words of each row of "What can be won back": what, how, and its action. */
function winWords(w: WinRow): [what: string, how: Cell, act: Cell] {
  const ok = (text: string): Cell => ({ kind: "ok", text });
  switch (w.key) {
    case "duplicates":
      return [
        t("storage.win.duplicates"),
        ok(t("storage.win.duplicatesHow", { count: w.count })),
        action(t("storage.action.openDuplicates"), storage.toDuplicates),
      ];
    case "vectors":
      return [
        t("storage.win.vectors"),
        ok(t("storage.win.vectorsHow")),
        action(t("storage.action.cleanUp"), storage.cleanUp),
      ];
    case "models":
      return [
        t("storage.win.models", { count: w.count }),
        ok(t("storage.win.modelsHow")),
        action(t("storage.action.openModels"), storage.toModels),
      ];
    case "backups":
      return [t("storage.win.backups"), t("storage.win.backupsHow"), action(t("storage.action.keepNewest"))];
    case "copies":
      return [
        t("storage.win.copies", { count: w.count }),
        ok(t("storage.win.copiesHow")),
        action(t("storage.action.openCopies"), storage.toCopies),
      ];
    case "restore":
      return [
        t("storage.win.restore"),
        ok(t("storage.win.restoreHow")),
        action(t("storage.action.remove"), storage.removeBeforeRestore),
      ];
    case "large":
      return [t("storage.win.large"), t("storage.win.largeHow"), action(t("storage.action.removeLarge"))];
  }
}

/** What can be won back, largest first, as storage.wins sorts it. */
export function winRows(wins: readonly WinRow[]): Row[] {
  return wins.map((w) => {
    const [what, how, act] = winWords(w);
    return { key: w.key, cells: [what, bytes(w.bytes), how, act] };
  });
}
