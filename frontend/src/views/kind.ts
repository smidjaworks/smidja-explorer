// What kind of file a row is, as text: for the tile of a file without a
// picture and for the kind column of the details view.

import type { FileRow } from "../api";
import { textFor } from "../i18n";

/** The extension of a name in capitals, or "" for a name without one. */
export function extension(name: string): string {
  const dot = name.lastIndexOf(".");
  return dot < 0 ? "" : name.slice(dot + 1).toUpperCase();
}

/** On a tile: the extension, or the kind for a name without one. */
export function tileType(r: FileRow): string {
  return extension(r.name) || (textFor(`file.kind.${r.kind}`) ?? r.kind.toUpperCase());
}

/** In the details view: "PNG image", or "Image" for a name without an extension. */
export function kindText(r: FileRow): string {
  const type = extension(r.name);
  if (type === "") return textFor(`kind.plain.${r.kind}`) ?? r.kind;
  return textFor(`kind.${r.kind}`, { type }) ?? type;
}
