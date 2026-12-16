// Which picture a tile shows for a file, and where it comes from.
//
// An image the worker can draw gets its thumbnail, made by the app on the
// first request. An image only the webview can draw gets the file itself.
// Anything else, and a picture that failed to load, gets none: the tile then
// shows the system's icon of the file's type with the type under it, or the
// type alone when the icon cannot be had.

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

/**
 * The address of a file's animated preview, for a tile that plays (ADR 0068): made on the first request and
 * kept under the thumbnail's version.
 */
export const animUrl = (id: number, version: string): string => `/anim/${id}?v=${encodeURIComponent(version)}`;

/** The address of a large picture the app makes of an image the webview cannot draw. */
export const previewUrl = (id: number, version: string): string => `/preview/${id}?v=${encodeURIComponent(version)}`;

/**
 * A GIF or a WebP whose row was read before the file was: whether it is animated is known only once its
 * thumbnail was made (ADR 0068), so its row is read again then.
 */
export const mayYetAnimate = (r: Pick<FileRow, "name" | "width" | "kind">): boolean =>
  r.kind === "image" && r.width === 0 && /\.(gif|webp)$/i.test(r.name);

/** A video whose row was read before the file was: its length is known only once its thumbnail was made (ADR 0082). */
export const mayYetHaveLength = (r: Pick<FileRow, "width" | "kind">): boolean => r.kind === "video" && r.width === 0;

const failed = signal<ReadonlySet<string>>(new Set());

/** Every address that failed to load, so a tile that reads it is drawn again when one is added. */
export const failedPictures: ReadonlySignal<ReadonlySet<string>> = failed;

/** Records that a picture did not load. Its tile falls back to the file's type. */
export function pictureFailed(url: string): void {
  if (failed.value.has(url)) return;
  failed.value = new Set(failed.value).add(url);
}

/** Forgets one failure: the picture is asked for again (the viewer's Try again, board 181). */
export function forgetPicture(url: string): void {
  if (!failed.value.has(url)) return;
  const kept = new Set(failed.value);
  kept.delete(url);
  failed.value = kept;
}

/** The address of the viewer's full picture of a file when it failed; undefined while it has none or it did not fail (board 181). */
export function failedFullUrl(r: Pictured, failures: ReadonlySet<string> = failed.value): string | undefined {
  const url = fullUrl(r, new Set());
  return url !== undefined && failures.has(url) ? url : undefined;
}

/** The file a thumbnail, preview or animation address is of; undefined for any other address. */
function madeOf(url: string): number | undefined {
  const m = /^\/(?:thumb|preview|anim)\/(\d+)/.exec(url);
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
  if (r.kind === "video" ? !r.thumbV : r.kind !== "image") return undefined; // a video's own bytes are no picture
  const url = r.thumbV ? thumbUrl(r.id, r.thumbV, large) : r.previewed ? undefined : fileUrl(r.id);
  return url !== undefined && failures.has(url) ? undefined : url;
}

/** What a tile is given to show a file's picture: its address and the call that records its failure. */
export interface TilePicture {
  src?: string;
  onPictureError?: () => void;
}

/**
 * A tile's picture of a file, to spread on a GridTile: nothing when there is no row yet, no picture or the
 * picture failed, else its address and the call that records its failure, so it is not asked for again.
 * large asks for the large thumbnail.
 */
export function pictureProps(r: Pictured | undefined, large = false): TilePicture {
  const src = r ? pictureUrl(r, failed.value, large) : undefined;
  return src === undefined ? {} : { src, onPictureError: () => pictureFailed(src) };
}

/** The address of a file at full size for the viewer, or undefined when it has no picture or the picture failed. */
export function fullUrl(r: Pictured, failures: ReadonlySet<string> = failed.value): string | undefined {
  if (r.kind !== "image") return undefined;
  const url = !r.previewed ? fileUrl(r.id) : r.thumbV ? previewUrl(r.id, r.thumbV) : undefined;
  return url !== undefined && failures.has(url) ? undefined : url;
}

/** The types whose every file carries its own icon: their icon is asked for by the file, not by the type. */
const OWN_ICON = new Set(["exe", "lnk", "ico"]);
/** The sizes the system's icons come in. A request is rounded up to one, so the webview keeps one answer per size. */
const ICON_SIZES = [16, 32, 48, 256] as const;
/** What a type may be in the address: a short extension. */
const ICON_TYPE = /^[a-z0-9_+-]{1,16}$/;

/** The size of icon to ask for to fill this many device pixels. */
export function iconSize(px: number): number {
  return ICON_SIZES.find((s) => s >= px) ?? 256;
}

/**
 * The address of the system's icon for a file, px device pixels wide, or undefined for a name without a type
 * or an icon that failed (ADR 0020).
 */
export function iconUrl(
  r: Pick<FileRow, "id" | "name">,
  px: number,
  failures: ReadonlySet<string> = failed.value,
): string | undefined {
  const dot = r.name.lastIndexOf(".");
  const type = dot < 0 ? "" : r.name.slice(dot + 1).toLowerCase();
  if (!ICON_TYPE.test(type)) return undefined;
  const url = `/icon/${type}?s=${iconSize(px)}${OWN_ICON.has(type) ? `&id=${r.id}` : ""}`;
  return failures.has(url) ? undefined : url;
}
