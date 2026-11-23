// The files of the open folder as tiles. The list is IDs only; the row of a
// file is asked for when its tile comes on screen.

import type { JSX } from "preact";
import { fileUrl, type FileRow } from "../api";
import { t, textFor } from "../i18n";
import { ids, need, reveal, row, rowsVersion } from "../state";
import { GridTile, VirtualGrid } from "../ui";

const PICTURE = 168; // the `tile` token: height of the picture
const CELL = PICTURE + 8; // the narrowest a tile may be, with the gap beside it
const ROW = PICTURE + 6 + 20 + 12; // picture, the tile's own gap, one line of name, the space under it

export interface FileTileProps {
  id: number;
}

/** The files of the open folder, in a grid that draws only what is on screen. */
export function FileGrid(): JSX.Element {
  const list = ids.value;
  rowsVersion.value; // draw again when rows arrive
  return (
    <VirtualGrid
      aria-label={t("files.label")}
      items={list}
      itemKey={(id) => id}
      cellWidth={CELL}
      rowHeight={ROW}
      renderItem={(id) => <FileTile id={id} />}
      onRange={(start, end) => need(list.slice(start, end))}
    />
  );
}

/** The extension in capitals, or the kind for a name without one. */
function typeOf(r: FileRow): string {
  if (r.name.includes(".")) return r.name.slice(r.name.lastIndexOf(".") + 1).toUpperCase();
  return textFor(`file.kind.${r.kind}`) ?? r.kind.toUpperCase();
}

/** Double-click shows the file in Explorer. Only images the webview can draw get a picture. */
function FileTile({ id }: FileTileProps): JSX.Element {
  const r = row(id);
  if (!r) return <GridTile state="loading" height={PICTURE} />;
  const show = (): void => reveal(id);
  if (r.kind === "image" && !r.previewed) {
    return <GridTile src={fileUrl(id)} height={PICTURE} name={r.name} title={r.name} onDblClick={show} />;
  }
  return <GridTile kind={typeOf(r)} height={PICTURE} name={r.name} title={r.name} onDblClick={show} />;
}
