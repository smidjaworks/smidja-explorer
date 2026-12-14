// The chosen tag's files in the tag manager's third region (board 248):
// the files the tag is on, or those it is only suggested on, newest first,
// read by the one query every grid's files come through, so hidden and
// NSFW files follow the same settings. A list is the files' IDs; a row
// comes when its tile is drawn (`needRows`), the least recently drawn
// going past ROWS_KEPT. The region says which tag it shows (`follow`) and
// when it goes (`stop`); the events read it again while it is shown.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { live } from "./live";
import * as problem from "./problem";

/** Which files of the tag: those it is on, or those it is only suggested on. */
export type Which = "tagged" | "suggested";

/** Which files are shown. */
export const which = signal<Which>("tagged");
/** The files shown, by ID, newest first; null while they are read. */
export const ids = signal<readonly number[] | null>(null);
/** The file under the cursor, by its place. */
export const cursor = signal(0);
/** Goes up whenever rows arrive, so the tiles draw again. */
const rowsVersion = signal(0);

/** How many rows are held at most: many screens of tiles, far fewer than a large tag's files. */
const ROWS_KEPT = 2000;
const rowsHeld = new Map<number, api.FileRow>();
/** The tag shown; 0 while the region is not on screen. */
let shown = 0;
const reads = latest();

/** Reads the files of the tag shown, a newer read making an older one's answer stale; a failure is the screen's problem. */
async function read(): Promise<void> {
  const tag = shown;
  if (tag === 0) return;
  const take = (got: number[]): void => {
    if (tag !== shown) return;
    batch(() => {
      ids.value = got;
      cursor.value = Math.min(cursor.value, Math.max(0, got.length - 1));
    });
  };
  await reads.read(() => api.tagFiles(tag, which.value === "suggested"), take, problem.complain);
}

/** The region shows this tag's files: read when it is another tag than before. */
export function follow(tag: number): void {
  if (tag === shown) return;
  shown = tag;
  batch(() => {
    ids.value = null;
    cursor.value = 0;
  });
  void read();
}

/** Shows the files the tag is on, or those it is only suggested on. */
export function choose(w: Which): void {
  if (w === which.value) return;
  batch(() => {
    which.value = w;
    ids.value = null;
    cursor.value = 0;
  });
  void read();
}

/** The region went: nothing is read until it shows a tag again, and the rows go. */
export function stop(): void {
  shown = 0;
  rowsHeld.clear();
  ids.value = null;
}

/** The row of a file, once it is here; reading it follows the rows' arrival. */
export function rowOf(id: number): api.FileRow | undefined {
  void rowsVersion.value;
  return rowsHeld.get(id);
}

/** Every row held, for the viewer opened from the region. */
export function heldRows(): api.FileRow[] {
  void rowsVersion.value;
  return [...rowsHeld.values()];
}

/** Past ROWS_KEPT, the rows least recently drawn go. */
function keepRecent(): void {
  for (const id of rowsHeld.keys()) {
    if (rowsHeld.size <= ROWS_KEPT) break;
    rowsHeld.delete(id);
  }
}

/** Reads rows and holds them; a failure leaves the tiles loading until they are drawn again. */
async function fetchRows(want: readonly number[]): Promise<void> {
  if (want.length === 0) return;
  try {
    const got = await api.rows([...want]);
    got.forEach((r) => rowsHeld.set(r.id, r));
    keepRecent();
    rowsVersion.value++;
  } catch {
    // read again when they are drawn again
  }
}

/** The rows of the files about to be drawn, those not held yet read. */
export function needRows(list: readonly number[]): void {
  for (const id of list) {
    const r = rowsHeld.get(id);
    if (r === undefined) continue;
    rowsHeld.delete(id); // the most recently drawn last
    rowsHeld.set(id, r);
  }
  void fetchRows(list.filter((id) => !rowsHeld.has(id)));
}

/** Thumbnails were stored: the rows held of those files are read again for their pictures. */
function thumbsReady(files: number[], all: boolean): void {
  if (shown === 0) return;
  void fetchRows(all ? [...rowsHeld.keys()] : files.filter((id) => rowsHeld.has(id)));
}

/** Files are hidden this moment: they leave the list before it is read again. */
function hide(gone: (row: Pick<api.FileRow, "id" | "nsfw">) => boolean): void {
  const now = ids.value;
  if (now === null) return;
  const out = new Set([...rowsHeld.values()].filter(gone).map((r) => r.id));
  if (out.size > 0) ids.value = now.filter((id) => !out.has(id));
}

/** Reads the files shown again, keeping the rows held. */
const again = (): void => void read();

// Kept up to date with Go (live.ts).
live("tagfiles", {
  onTags: again,
  onNsfw: again,
  onMarked: again,
  onHiding: hide,
  onThumbs: thumbsReady,
  readAgain: again,
});
