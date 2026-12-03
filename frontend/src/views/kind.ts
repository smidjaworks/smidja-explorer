// What kind of file a row is, as text: for the tile of a file without a
// picture and for the kind column of the details view.

import type { FileRow } from "../api";
import { t, textFor } from "../i18n";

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
