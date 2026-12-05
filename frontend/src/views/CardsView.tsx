// The Cards view (board 115): the folder's files as Duplicates draws its
// copies, each on its own Card with its facts in words, as many to a row as
// fit at the tile size. Folders keep their tiles above, date groups group the
// cards as they group the tiles; picking, the keys and the menus are the
// grid's (Entries).

import type { JSX } from "preact";
import { renameNext } from "../actions";
import type { DirNode, FileRow } from "../api";
import { row } from "../rows";
import { order } from "../sorting";
import * as show from "../tagdisplay";
import * as tagging from "../tagging";
import { size } from "../tilesize";
import { GridTile, type GridSection } from "../ui";
import { CardWords, cardCellWidth, cardRowHeight, FileCard } from "./FileCard";
import { caption, extraLines, FileTile, GridCell, gridSections, TileTags } from "./GridView";
import { NameField } from "./NameField";
import type { CellProps, Files, Item } from "./sections";

const CAPTION = 20; // where a search matched, or the sources that found the file (board 86)
const STRIP = 12; // the palette's strip while a colour is searched (board 78), with the space above it
const CHIPS = 24 + 4 + 24; // two lines of tag chips (board 59)

/** The lines a card has under its date while the grid's tiles have them under their names. */
function extras(): number[] {
  const { line, strip, chips } = extraLines();
  return [...(line ? [CAPTION] : []), ...(strip ? [STRIP] : []), ...(chips ? [CHIPS] : [])];
}

/** The row of a card at the tile size, with the lines under its words. */
const cardRow = (): number => cardRowHeight(size.value, extras());

/** Folders as tiles, then the files as cards, under their heading or their date groups' headers. */
export function cardsSections(dirs: readonly DirNode[], files: Files): GridSection<Item>[] {
  return gridSections(dirs, files, { cellWidth: cardCellWidth(size.value), fixed: true, rowHeight: cardRow() });
}

/** One entry of the Cards view: a folder's tile, as in the grid, or a file's card. */
export function CardCell(props: CellProps): JSX.Element {
  const { item } = props;
  if (typeof item !== "number") return <GridCell {...props} />;
  return <FileCardCell {...props} id={item} />;
}

export interface FileCardCellProps extends CellProps {
  id: number;
}

/** A file's card: the picture as the grid draws it, its words, then where a search matched and its tags, as the tiles show them. */
function FileCardCell({
  id,
  selected,
  editing,
  cut = false,
  gone = false,
  cursor = false,
}: FileCardCellProps): JSX.Element {
  const r = row(id);
  if (!r) return <GridTile state="loading" height={size.value} />;
  const below = caption(r, false).label;
  return (
    <FileCard name={r.name} picked={selected} rowHeight={cardRow()}>
      <FileTile id={id} selected={false} editing={false} cut={cut} gone={gone} cursor={cursor} bare />
      <CardWords row={r} order={order.value} {...(editing ? { name: <NameField onTab={renameNext} /> } : {})} />
      {below ? <div class="file-card__caption">{below}</div> : null}
      <CardTags row={r} />
    </FileCard>
  );
}

export interface CardTagsProps {
  row: FileRow;
}

/** The file's tags under its words, as Settings › Tags says for the tiles; nothing while the tiles show none. */
function CardTags({ row: r }: CardTagsProps): JSX.Element | null {
  const d = show.display();
  if (!show.tilesHaveChips(d)) return null;
  return <TileTags tags={show.tileTags(r, tagging.tagById, d)} />;
}
