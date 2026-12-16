// What kind of file a row is, as text: for the tile of a file without a
// picture and for the kind column of the details view.

import { isAnimated } from "../animations";
import type { FileRow } from "../api";
import { formatLength, t, textFor } from "../i18n";
import { nameById } from "../extensionlist";
import { hasNoPreview, undrawnOf } from "../standin";
import { isVideo, unframed } from "../videos";

/** The extension of a name in capitals, or "" for a name without one. */
export function extension(name: string): string {
  const dot = name.lastIndexOf(".");
  return dot < 0 ? "" : name.slice(dot + 1).toUpperCase();
}

/** On a tile: the extension, or the kind for a name without one. */
export function tileType(r: FileRow): string {
  return extension(r.name) || (textFor(`file.kind.${r.kind}`) ?? r.kind.toUpperCase());
}

/** In the details view: "PNG image", "Camera raw (CR3)" for a file shown from its embedded preview (board 81), or "Image" for a name without an extension. */
export function kindText(r: FileRow): string {
  const type = extension(r.name);
  if (type === "") return textFor(`kind.plain.${r.kind}`) ?? r.kind;
  if (r.drawnBy !== "") return type; // the app knows no name for an extension's format
  const standIn = r.standIn === "" ? undefined : textFor(`standin.kind.${r.standIn}`, { type });
  return standIn ?? textFor(`kind.${r.kind}`, { type }) ?? type;
}

/** A tile drawn from the file's embedded preview (board 81): its format on the badge, as GIF's, and the tooltip says so; nothing for any other file. */
export const standInTile = (r: FileRow): { badge?: string; title?: string } =>
  r.standIn === "" ? {} : { badge: extension(r.name), title: standInTitle(r) };

/** Where the tile's picture came from: the file's own preview, or the extension that made it (board 249). */
const standInTitle = (r: FileRow): string =>
  r.drawnBy === ""
    ? t("standin.tile", { name: r.name })
    : t("standin.tile.extension", { name: r.name, extension: nameById(r.drawnBy) });

/** A video's length on its tile, where GIF and WEBP stand, with it in the tooltip (board 253); nothing while not known. */
export const videoTile = (r: FileRow): { badge?: string; title?: string } => {
  if (r.videoMs <= 0) return {};
  const length = formatLength(r.videoMs);
  return { badge: length, title: t("video.tile", { name: r.name, length }) };
};

/** The badge of an animated file's tile, whether or not it may play: its type, GIF or WEBP (ADR 0068, board 150). */
export const animatedTile = (r: FileRow): { badge?: string } => (isAnimated(r) ? { badge: extension(r.name) } : {});

/** The tooltip of a tile drawn without a picture: the name, and for a file without an embedded preview that it has none (board 81, rule 6), or why its extension has no picture of it (board 249), or why a video has none (board 253). */
export function plainTitle(r: FileRow): string {
  if (isVideo(r)) return t(`video.${unframed(r)}.tile`, { name: r.name });
  const undrawn = undrawnOf(r);
  if (undrawn) return t(`standin.undrawn.${undrawn}.tile`, { name: r.name });
  return hasNoPreview(r) ? t("standin.none.tile", { name: r.name }) : r.name;
}
