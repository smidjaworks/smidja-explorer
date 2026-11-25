// Which picture a tile shows for a file, and where it comes from.
//
// An image the worker can draw gets its thumbnail, made by the app on the
// first request. An image only the webview can draw gets the file itself.
// Anything else, and a picture that failed to load, gets none: the tile then
// shows the file's type.

import { signal, type ReadonlySignal } from "@preact/signals";
import type { FileRow } from "./api";

/** What of a file's row decides its picture. */
export type Pictured = Pick<FileRow, "id" | "kind" | "thumbV" | "previewed">;

/** The address of a file's own bytes. Only for formats the webview can draw. */
export const fileUrl = (id: number): string => `/file/${id}`;

/**
 * The address of a file's thumbnail, the large size when large is set (ADR 0026). The version names the
 * file's state and the thumbnail settings, so the webview may keep the answer.
 */
export const thumbUrl = (id: number, version: string, large = false): string =>
  `/thumb/${id}?v=${encodeURIComponent(version)}${large ? "&s=l" : ""}`;

/** The address of a large picture the app makes of an image the webview cannot draw. */
export const previewUrl = (id: number, version: string): string => `/preview/${id}?v=${encodeURIComponent(version)}`;

const failed = signal<ReadonlySet<string>>(new Set());

/** Every address that failed to load, so a tile that reads it is drawn again when one is added. */
export const failedPictures: ReadonlySignal<ReadonlySet<string>> = failed;

/** Records that a picture did not load. Its tile falls back to the file's type. */
export function pictureFailed(url: string): void {
  if (failed.value.has(url)) return;
  failed.value = new Set(failed.value).add(url);
}

/** The file a thumbnail or preview address is of; undefined for any other address. */
function madeOf(url: string): number | undefined {
  const m = /^\/(?:thumb|preview)\/(\d+)/.exec(url);
  return m?.[1] === undefined ? undefined : Number(m[1]);
}

/**
 * Thumbnails of these files were stored (thumbs.ready): the failures of their pictures are forgotten, so
 * only the tiles that fell back to the file's type load them again. Nothing is drawn again when none of
 * them had failed.
 */
export function picturesReady(files: readonly number[]): void {
  const ready = new Set(files);
  const kept = [...failed.value].filter((url) => {
    const id = madeOf(url);
    return id === undefined || !ready.has(id);
  });
  if (kept.length < failed.value.size) failed.value = new Set(kept);
}

/** Forgets the failures: a folder opened again is tried again. */
export function forgetFailedPictures(): void {
  if (failed.value.size > 0) failed.value = new Set();
}

/**
 * The address of the picture for a file, or undefined when it has none or the picture failed. large asks
 * for the large thumbnail: see wantsLarge in tilesize.ts.
 */
export function pictureUrl(
  r: Pictured,
  failures: ReadonlySet<string> = failed.value,
  large = false,
): string | undefined {
  if (r.kind !== "image") return undefined;
  const url = r.thumbV ? thumbUrl(r.id, r.thumbV, large) : r.previewed ? undefined : fileUrl(r.id);
  return url !== undefined && failures.has(url) ? undefined : url;
}

/** The address of a file at full size for the viewer, or undefined when it has no picture or the picture failed. */
export function fullUrl(r: Pictured, failures: ReadonlySet<string> = failed.value): string | undefined {
  if (r.kind !== "image") return undefined;
  const url = !r.previewed ? fileUrl(r.id) : r.thumbV ? previewUrl(r.id, r.thumbV) : undefined;
  return url !== undefined && failures.has(url) ? undefined : url;
}
