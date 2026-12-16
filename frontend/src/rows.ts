// The rows of the list on screen. A list is its files' IDs (state.ts); a
// row comes when it scrolls into view (`need`) and is held here, the least
// recently wanted going once more than ROWS_KEPT are held. state.ts says
// when the list is another one (`forget`, `listReplaced`) or the same one
// read again (`keepOnly`); the events say which rows changed.

import { signal } from "@preact/signals";
import * as api from "./api";
import { forgetFailedPictures, mayYetAnimate, mayYetHaveLength, picturesReady } from "./picture";
import { complain } from "./problem";
import { live } from "./live";

/** Goes up whenever the list is replaced, even by an equal one: the rows held for the old one are gone. */
export const generation = signal(0);
/** Goes up whenever rows arrive, so the list draws again. */
export const rowsVersion = signal(0);

/** How many rows are held at most: many screens of a big folder, far fewer than its files. */
export const ROWS_KEPT = 5000;

/** The rows fetched, least recently wanted first; past ROWS_KEPT the oldest go, and come again when wanted. */
const rowCache = new Map<number, api.FileRow>();
// The rows held before a change on disk: shown until each is fetched again, so nothing blinks.
let staleRows = new Map<number, api.FileRow>();
const asked = new Set<number>();

/**
 * The row of a file, once it is here. Reading it subscribes to the arrival
 * of rows: a component that reads a signal is drawn again only for its own
 * signals and props, so one waiting for its row must listen for it itself.
 */
export function row(id: number): api.FileRow | undefined {
  void rowsVersion.value;
  return rowCache.get(id) ?? staleRows.get(id);
}

/** Lets go of the rows held and of what was asked; `keep` are rows shown until they are fetched again. */
function drop(keep: Map<number, api.FileRow>): void {
  staleRows = keep;
  rowCache.clear();
  asked.clear();
}

/** Another list is shown: the rows held for the old one go, and the pictures that failed are forgotten. */
export function forget(): void {
  drop(new Map());
  forgetFailedPictures();
}

/**
 * The list shown was read again: the rows of the files still in it are shown until each is fetched again,
 * the others go. At most ROWS_KEPT are kept: every row fetched, then the stale ones most recently wanted.
 * They stay least recently wanted first, so the next read again keeps the newest of them too.
 */
export function keepOnly(still: ReadonlySet<number>): void {
  const fresh = [...rowCache].filter(([id]) => still.has(id));
  const older: [number, api.FileRow][] = [];
  const stale = [...staleRows];
  for (let i = stale.length - 1; i >= 0 && fresh.length + older.length < ROWS_KEPT; i--) {
    const entry = stale[i];
    if (entry && still.has(entry[0]) && !rowCache.has(entry[0])) older.push(entry);
  }
  drop(new Map([...older.reverse(), ...fresh]));
}

/** The list was replaced: an answer asked for the old one is not wanted any more. Called with the list's signals, in their batch. */
export function listReplaced(): void {
  generation.value++;
}

/** A file's row changed: renamed (the row Go returned) or turned. It keeps its place until the folder is sorted again. */
export function rowChanged(r: api.FileRow): void {
  rowCache.set(r.id, r);
  staleRows.delete(r.id);
  rowsVersion.value++;
}

/** Reads the rows of these files again, held or asked for: something on them changed, such as their tags. */
export function reread(changed: readonly number[]): void {
  const held = changed.filter((id) => rowCache.has(id) || asked.has(id));
  if (held.length === 0) return;
  const mine = generation.value;
  api
    .rows(held)
    .then((got) => {
      if (mine !== generation.value) return;
      for (const r of got) rowCache.set(r.id, r);
      rowsVersion.value++;
    })
    .catch(complain);
}

/** Reads every row held or asked for again: too much changed on them to name. */
export function rereadAll(): void {
  reread([...rowCache.keys(), ...asked]);
}

/**
 * Thumbnails of these files were stored (thumbs.ready), all of them when too many to name. A tile that
 * fell back to the file's type loads its picture again; a file marked as failed for good reads its row
 * again, as after Retry all, and so does a GIF or WebP listed before it was read, which may now be
 * animated (board 150), and a video, which may now have its length. Nothing else is drawn again.
 */
export function thumbsReady(files: readonly number[], all: boolean): void {
  if (all) {
    forgetFailedPictures();
    reread([...rowCache.values()].filter(staleOnceMade).map((r) => r.id));
    return;
  }
  picturesReady(files);
  reread(files.filter((id) => staleOnceMade(row(id))));
}

/** A row whose extension has answered about it, or made its thumbnail, since it was read (board 249). */
const drawnSince = (r: api.FileRow): boolean => r.undrawn !== "" || (r.drawnBy !== "" && r.standIn === "");

/** A row that a made thumbnail leaves behind: it says the thumbnail failed or is not drawn yet, or it may yet be animated or have a length. */
const staleOnceMade = (r: api.FileRow | undefined): boolean =>
  r !== undefined && (r.thumbFailed !== "" || drawnSince(r) || mayYetAnimate(r) || mayYetHaveLength(r));

/** The rows wanted now become the newest held; past ROWS_KEPT, the least recently wanted go. */
function keepRecent(wanted: readonly number[]): void {
  for (const id of wanted) {
    const r = rowCache.get(id);
    if (r === undefined) continue;
    rowCache.delete(id);
    rowCache.set(id, r);
  }
  for (const id of rowCache.keys()) {
    if (rowCache.size <= ROWS_KEPT) break;
    rowCache.delete(id);
    asked.delete(id);
  }
}

/** Fetches the rows of these IDs that are not held yet. */
export function need(wanted: readonly number[]): void {
  keepRecent(wanted);
  const missing = wanted.filter((id) => !rowCache.has(id) && !asked.has(id));
  if (missing.length === 0) return;
  for (const id of missing) asked.add(id);
  // The guard is the list, not the navigation: a navigation that failed
  // left the list, and the rows asked for it, in place.
  const mine = generation.value;
  api
    .rows(missing)
    .then((got) => {
      if (mine !== generation.value) return;
      for (const r of got) {
        rowCache.set(r.id, r);
        staleRows.delete(r.id); // fetched again: no longer a stand-in
      }
      keepRecent([]);
      rowsVersion.value++;
    })
    .catch((err: unknown) => {
      if (mine !== generation.value) return;
      for (const id of missing) asked.delete(id);
      complain(err);
    });
}

// Kept up to date with Go (live.ts).
live("rows", { readAgain: () => thumbsReady([], true), onThumbs: thumbsReady });
