// The files in hand now and the files processed (board 95): each process
// that reads files, the thumbnails and each model, with what it has in hand
// this second; and the last files each finished in this run, for Processed
// files, chosen by the work, narrowed to what failed and sorted by when
// they ended or how long they took. Followed through work.now only while
// the Queue is shown.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as lines from "./queuelines";
import * as s from "./state";
import * as tabs from "./tabs";
import * as v from "./viewer";
import type { TableSort } from "./ui";

/** The lanes as Go last sent them; empty until read. */
export const lanes = signal<readonly api.Lane[]>([]);
/** Whether the lanes were read: until then Now draws a card per lane the lines already name (board 110). */
export const lanesRead = signal(false);

/** A lane with nothing in hand, for a line the lanes are not read for yet. */
const restingLane = (key: string, l: api.JobStatus | null): api.Lane => ({
  key,
  role: l?.role ?? "",
  model: l?.model ?? "",
  where: "worker",
  doing: "",
  batch: 0,
  asked: { code: "", path: "", count: 0, model: "" },
  files: [],
  last: { file: 0, name: "", dir: 0, dirPath: "", sentMs: 0, endMs: 0 },
  lost: [],
  perSecond: 0,
});

/** The lanes to draw: as Go sent them, or before the first answer one per process the lines name, each its card's fixed height, so nothing under them moves when they come. */
export function lanesShown(): readonly api.Lane[] {
  if (lanesRead.value) return lanes.value;
  const models = lines.lines.value.filter((l) => l.kind === "describe" && !lines.notInUse(l));
  return [restingLane(api.LANE_THUMBNAIL, null), ...models.map((l) => restingLane(l.model, l))];
}

/** The rows of Processed files as last read; null until read. */
export const page = signal<api.WorkPage | null>(null);
/** The time now, once a second while the Queue is shown: the seconds a file has been in hand. */
export const clock = signal(Date.now());

/** A choice of the Work picker (board 95, rule 8). */
export type WorkChoice =
  | "all"
  | "captioner:image"
  | "match"
  | "resolve"
  | "embedder:text"
  | "tagger:image"
  | "tagger:image:photo"
  | "embedder:image"
  | "thumbnail";
/** The model work the picker offers after All model work, in board 95's order; the thumbnails apart, last. */
export const MODEL_CHOICES: readonly WorkChoice[] = [
  "captioner:image",
  "match",
  "resolve",
  "embedder:text",
  "tagger:image",
  "tagger:image:photo",
  "embedder:image",
];

/** The work chosen: All model work at first (D5). */
export const choice = signal<WorkChoice>("all");
/** Only the files that failed. */
export const failedOnly = signal(false);
/** The order: when they ended, the latest first, at first. */
export const sort = signal<TableSort<api.WorkSort>>({ key: "ended", dir: "descending" });

/** The query of a choice. */
export function queryOf(c: WorkChoice, only: boolean, by: TableSort<api.WorkSort>): api.WorkQuery {
  const order = { failedOnly: only, sort: by.key === "took" ? "took" : "ended", ascending: by.dir === "ascending" };
  if (c === "all") return { kind: api.WORK_ALL_MODELS, role: "", ...order };
  if (c === "thumbnail") return { kind: api.LANE_THUMBNAIL, role: "", ...order };
  if (c === "match" || c === "resolve") return { kind: c, role: "", ...order };
  return { kind: "describe", role: c, ...order };
}

/** Every row the lanes keep: each lane's api.WORK_KEPT, for the table's one page. */
const ALL_ROWS = 10 * api.WORK_KEPT;

let asked = 0;

/** Reads Processed files again as chosen; a newer read wins. */
export async function reload(): Promise<void> {
  const mine = ++asked;
  const got = await api.workDone(queryOf(choice.value, failedOnly.value, sort.value), 0, ALL_ROWS).catch(() => null);
  if (got && mine === asked) page.value = got;
}

/** Chooses the work shown. */
export function choose(c: WorkChoice): void {
  choice.value = c;
  void reload();
}

/** Narrows the rows to what failed, or not. */
export function onlyFailed(on: boolean): void {
  failedOnly.value = on;
  void reload();
}

/** Sorts by a column. */
export function sortBy(key: api.WorkSort, dir: "ascending" | "descending"): void {
  sort.value = { key, dir };
  void reload();
}

/** Takes the lanes Go sent. */
function took(now: readonly api.Lane[]): void {
  lanes.value = now;
  lanesRead.value = true;
}

/** Follows the lanes while the Queue is shown: work.now, the rows again when files ended, the clock each second. Returns the function that stops it. */
export function watch(): () => void {
  const off = api.onWorkNow((now) => {
    took(now.lanes);
    if (now.ended > 0) void reload();
  });
  const ticks = setInterval(() => (clock.value = Date.now()), 1000);
  void api.watchWork(true).catch(() => undefined);
  void api
    .workNow()
    .then((now) => took(now.lanes))
    .catch(() => undefined);
  void reload();
  return () => {
    off();
    clearInterval(ticks);
    void api.watchWork(false).catch(() => undefined);
  };
}

/** The last part of a folder's path, for the tab's name until the folder is open. */
function lastPart(path: string): string {
  const parts = path.split(/[\\/]/).filter((p) => p !== "");
  return parts[parts.length - 1] ?? path;
}

/** Opens a file in the viewer, in a new tab on its folder (board 95, rule 6); look only when the folder does not show it. */
export async function openFile(f: api.LaneFile | api.WorkDone): Promise<void> {
  if (f.dirPath === "") return;
  await tabs.openFolder(f.dirPath, lastPart(f.dirPath));
  v.openInItsFolder(f.file);
}

/** Puts a row's work back first in its model's line. */
export async function tryAgain(row: api.WorkDone): Promise<void> {
  await s.attempt(() => api.tryWorkAgain(row.file, row.kind, row.model));
}

/** Back to nothing read: for tests. */
export function reset(): void {
  lanes.value = [];
  lanesRead.value = false;
  page.value = null;
  choice.value = "all";
  failedOnly.value = false;
  sort.value = { key: "ended", dir: "descending" };
  asked = 0;
}
