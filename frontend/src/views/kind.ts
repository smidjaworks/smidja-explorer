// What kind of file a row is, as text: for the tile of a file without a
// picture and for the kind column of the details view.

import { isAnimated } from "../animations";
import type { FileRow } from "../api";
import { t, textFor } from "../i18n";
import { hasNoPreview } from "../standin";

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
  const standIn = r.standIn === "" ? undefined : textFor(`standin.kind.${r.standIn}`, { type });
  return standIn ?? textFor(`kind.${r.kind}`, { type }) ?? type;
}

/** A tile drawn from the file's embedded preview (board 81): its format on the badge, as GIF's, and the tooltip says so; nothing for any other file. */
export const standInTile = (r: FileRow): { badge?: string; title?: string } =>
  r.standIn === "" ? {} : { badge: extension(r.name), title: t("standin.tile", { name: r.name }) };

/** The badge of an animated file's tile, whether or not it may play: its type, GIF or WEBP (ADR 0068, board 150). */
export const animatedTile = (r: FileRow): { badge?: string } => (isAnimated(r) ? { badge: extension(r.name) } : {});

/** The tooltip of a tile drawn without a picture: the name, and for a file without an embedded preview that it has none (board 81, rule 6). */
export const plainTitle = (r: FileRow): string => (hasNoPreview(r) ? t("standin.none.tile", { name: r.name }) : r.name);
