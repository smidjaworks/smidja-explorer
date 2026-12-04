// Settings › Storage (board 70): what Go measured, read when the page opens
// and again when the slow part of a measurement is there, and the sums the
// page shows from it: the pictures by format, the facts at the top and what
// can be won back. Go measures; nothing here reads the disk.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { Model, Storage, StorageDrive, StorageFolder, StorageItem } from "./api";
import { failure } from "./apiError";
import { cleanUpNow } from "./cleanup";
import { openDuplicates, openModels, openSettingsAt } from "./tabs";

/** The measurement; null until it is read. */
export const info = signal<Storage | null>(null);
const reading = failure();
const refusal = failure();
/** Why it could not be read; null when it was. */
export const failed = reading.error;

/** Reads the measurement kept, measured now when there is none. */
export async function load(): Promise<void> {
  await reading.read(info, api.storage);
}

/** "Measure again": the quick part at once, the rest when Go says it is there. */
export async function measureAgain(): Promise<void> {
  await reading.read(info, api.measureStorage);
}

/** Why the last action of the page failed; null when none did. */
export const refused = refusal.error;

/** Runs an action that exists today, its failure shown on the page. */
function act(run: () => Promise<unknown>): () => void {
  return () => void refusal.run(run);
}

/** The actions the page offers, each the one that exists today (board 70, "The actions on this page"). */
export const openData = act(api.openDataFolder);
export const openKept = act(api.openKeptCopy);
export const openModelsFolder = act(api.revealModelsFolder);
export const showFileLog = act(api.revealFileLog);
export const openLogFolder = act(api.showLog);
export const cleanUp = act(cleanUpNow);
export const toModels = act(async () => openModels());
export const toDuplicates = act(async () => openDuplicates());
export const toCopies = act(async () => openSettingsAt("data"));
/** Removes the library as it was before a restore, then shows the page measured again. */
export const removeBeforeRestore = act(async () => {
  info.value = await api.removeBeforeRestore();
});

/** Reads the page and reads it again after each slow part. Returns the function that stops it. */
export function listen(): () => void {
  const off = api.onStorageMeasured(() => void load());
  void load();
  return off;
}

/** The share of a drive under which its bar warns (rule 6). */
export const LOW_SHARE = 0.1;

/** Whether a drive has less than a tenth free. */
export const isLow = (d: StorageDrive): boolean => d.total > 0 && d.free / d.total < LOW_SHARE;

/** The drive the data folder is on; undefined when it could not be read. */
export const dataDrive = (s: Storage): StorageDrive | undefined => s.drives.find((d) => d.holds.includes("data"));

const sum = (items: readonly { bytes: number }[]): number => items.reduce((n, it) => n + it.bytes, 0);

/** The bytes of a list of items. */
export const bytesOf = (items: readonly StorageItem[]): number => sum(items);

/** The library folders' files and bytes together. */
export function pictures(folders: readonly StorageFolder[]): { files: number; bytes: number } {
  return { files: folders.reduce((n, f) => n + f.files, 0), bytes: sum(folders) };
}

/** A format: an upper-case name such as JPEG, or VIDEO, OTHER and NONE (no extension) for the groups. */
export interface FormatSum {
  key: string;
  files: number;
  bytes: number;
  /** The extensions in it, upper case, largest first. */
  exts: readonly string[];
}

export const VIDEO = "video";
export const OTHER = "other";
export const NONE = "";

const VIDEOS = new Set(["mp4", "webm", "mov", "mkv", "avi", "m4v", "wmv", "mpg", "mpeg"]);
const SAME: Readonly<Record<string, string>> = {
  jpg: "JPEG",
  jpeg: "JPEG",
  jpe: "JPEG",
  jfif: "JPEG",
  tif: "TIFF",
  tiff: "TIFF",
  heif: "HEIC",
};

/** The format an extension belongs to. */
export function formatOf(ext: string): string {
  if (ext === "") return NONE;
  if (VIDEOS.has(ext)) return VIDEO;
  return SAME[ext] ?? ext.toUpperCase();
}

/** The formats of the extensions, largest first. */
function grouped(exts: readonly api.StorageFormat[]): FormatSum[] {
  const by = new Map<string, { files: number; bytes: number; exts: Map<string, number> }>();
  for (const e of exts) {
    const key = formatOf(e.ext);
    const at = by.get(key) ?? { files: 0, bytes: 0, exts: new Map<string, number>() };
    at.files += e.files;
    at.bytes += e.bytes;
    at.exts.set(e.ext.toUpperCase(), (at.exts.get(e.ext.toUpperCase()) ?? 0) + e.bytes);
    by.set(key, at);
  }
  return [...by].map(([key, f]) => ({ key, files: f.files, bytes: f.bytes, exts: largestKeys(f.exts) })).sort(bySize);
}

const largestKeys = (m: Map<string, number>): string[] =>
  [...m].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0])).map(([k]) => k);

const bySize = (a: FormatSum, b: FormatSum): number => b.bytes - a.bytes || a.key.localeCompare(b.key);

/**
 * The formats of every library folder, largest first: the first `shown`
 * on their own, the rest in one OTHER row that names them.
 */
export function formats(folders: readonly StorageFolder[], shown = 5): FormatSum[] {
  const all = grouped(folders.flatMap((f) => f.exts));
  if (all.length <= shown + 1) return all;
  const rest = all.slice(shown);
  const other: FormatSum = {
    key: OTHER,
    files: rest.reduce((n, f) => n + f.files, 0),
    bytes: sum(rest),
    exts: rest.flatMap((f) => (f.key === NONE || f.key === VIDEO ? f.exts : [f.key])),
  };
  return [...all.slice(0, shown), other];
}

/** The largest formats of one folder. */
export const largestFormats = (folder: StorageFolder, n = 3): FormatSum[] => grouped(folder.exts).slice(0, n);

/** Whether a model of the catalogue holds no role, active or pending. */
const inNoRole = (m: Model | undefined): boolean =>
  m !== undefined && m.kind === "model" && (m.active ?? []).length === 0 && (m.pending ?? []).length === 0;

/** A row of "What can be won back": what, how much, and whether its action exists today. */
export interface WinRow {
  key: "duplicates" | "vectors" | "models" | "backups" | "copies" | "restore" | "large";
  bytes: number;
  /** The action exists today; false: it is proposed (rule 5). */
  exists: boolean;
  /** The duplicates' groups, or the models' and copies' number. */
  count: number;
}

const item = (s: Storage, kind: string): StorageItem | undefined => s.data.find((it) => it.kind === kind);

/** What can be won back, as measured, largest first; a row with nothing to win is left out. */
export function wins(s: Storage, catalogue: readonly Model[]): WinRow[] {
  const unheld = s.data.filter((it) => it.kind === "vectors" && !it.held);
  const idle = s.models.filter((it) => it.kind === "model" && inNoRole(catalogue.find((m) => m.id === it.name)));
  const backups = item(s, "backups");
  const rows: WinRow[] = [
    { key: "duplicates", bytes: s.duplicates.bytes, exists: true, count: s.duplicates.groups },
    { key: "vectors", bytes: sum(unheld), exists: true, count: unheld.length },
    { key: "models", bytes: sum(idle), exists: true, count: idle.length },
    { key: "backups", bytes: backups?.spare ?? 0, exists: false, count: Math.max(0, (backups?.files ?? 0) - 1) },
    copiesWin(item(s, "scheduled")),
    { key: "restore", bytes: item(s, "before_restore")?.bytes ?? 0, exists: true, count: 0 },
    { key: "large", bytes: item(s, "thumbs_large")?.bytes ?? 0, exists: false, count: 0 },
  ];
  return rows.filter((r) => r.bytes > 0).sort((a, b) => b.bytes - a.bytes);
}

/** The fewest scheduled copies Settings keeps below the default (board 122): keeping that many wins the rest, about. */
export const KEEP_FEWER = 3;

/** What keeping KEEP_FEWER scheduled copies would win, in Settings › Data and thumbnails. */
function copiesWin(it: StorageItem | undefined): WinRow {
  const files = it?.files ?? 0;
  const spare = files > KEEP_FEWER ? Math.round(((it?.bytes ?? 0) * (files - KEEP_FEWER)) / files) : 0;
  return { key: "copies", bytes: spare, exists: true, count: KEEP_FEWER };
}

/** The bytes of the rows, and of those whose action exists today. */
export function winTotals(rows: readonly WinRow[]): { bytes: number; today: number } {
  return { bytes: sum(rows), today: sum(rows.filter((r) => r.exists)) };
}
