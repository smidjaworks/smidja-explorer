// A grid of files that are not a folder's: the files find similar found
// (board 25), and those of a look-alike group (board 11). Each tile has its
// picture and, where given, a badge: the likeness; a look-alike group's
// tiles also have captions (board 64): the name, the likeness and the reason,
// with the whole sentence as the tooltip. A click selects, with
// Ctrl adds, with Shift stretches; the arrow keys move the cursor; a double
// click or Enter (the screen's key) opens; a right click opens the menu of the files selected.
// The selection is the screen's own, in its state module.

import type { JSX } from "preact";
import type { FileRow } from "../api";
import { failedPictures, pictureFailed, pictureUrl } from "../picture";
import type { Point } from "../ui";
import * as sel from "../selection";
import { portraitWidth, size, wantsLargeAt } from "../tilesize";
import { GridTile, VirtualGrid } from "../ui";

/** The cell a tile sits in at a picture height (the one size, board 66), with the gap beside and under it. */
const cellOf = (tile: number): number => portraitWidth(tile) + 8;
const rowOf = (tile: number): number => tile + 8;
/** With captions: wider, for the words, and two lines taller (the name, then the likeness and reason), each with the tile's gap. */
const captionedCellOf = (tile: number): number => tile + 8;
const captionedRowOf = (tile: number): number => tile + 6 + 20 + 6 + 20 + 12;

/** The words under a tile, with the whole sentence as its tooltip. */
export interface TileCaption {
  label: string;
  title: string;
}

/** What a click reads of its event. */
export interface Held {
  ctrlKey: boolean;
  shiftKey: boolean;
}

export interface FoundTilesProps {
  rows: readonly FileRow[];
  /** Each tile's badge, by its place; none without it. */
  badges?: readonly string[];
  /** Each tile's name and caption, by its place: the tiles are captioned with it. */
  captions?: readonly TileCaption[];
  selection: sel.Selection;
  /** A new value is a new list: the scroll goes back to its top. */
  listKey: string | number;
  "aria-label": string;
  onClick: (index: number, held: Held) => void;
  /** The arrow keys moved the cursor; with Shift the selection stretches. */
  onMove: (index: number, extend: boolean) => void;
  onOpen: (row: FileRow) => void;
  /** A right click on a file, at the pointer. */
  onMenu: (index: number, at: Point) => void;
}

/** The files, in a grid that draws only the rows on screen. */
export function FoundTiles({
  rows,
  badges,
  captions,
  selection,
  listKey,
  "aria-label": ariaLabel,
  onClick,
  onMove,
  onOpen,
  onMenu,
}: FoundTilesProps): JSX.Element {
  const tile = size.value;
  return (
    <div class="found__files">
      <VirtualGrid
        sections={[
          {
            key: "files",
            items: rows,
            cellWidth: captions ? captionedCellOf(tile) : cellOf(tile),
            rowHeight: captions ? captionedRowOf(tile) : rowOf(tile),
          },
        ]}
        listKey={listKey}
        itemKey={(r) => r.id}
        cursor={selection.cursor}
        onMove={(i, e) => onMove(i, e.shiftKey)}
        aria-label={ariaLabel}
        renderItem={(r, i) => (
          <FoundTile
            row={r}
            height={tile}
            badge={badges?.[i] ?? ""}
            caption={captions?.[i]}
            selected={sel.has(selection, i)}
            cursor={selection.cursor === i}
            onClick={(held) => onClick(i, held)}
            onOpen={() => onOpen(r)}
            onMenu={(at) => onMenu(i, at)}
          />
        )}
      />
    </div>
  );
}

export interface FoundTileProps {
  row: FileRow;
  /** The height of its picture: the one size of the tiles. */
  height: number;
  badge: string;
  /** Captioned: the name, then this; undefined for none. */
  caption: TileCaption | undefined;
  selected: boolean;
  cursor: boolean;
  onClick: (held: Held) => void;
  onOpen: () => void;
  onMenu: (at: Point) => void;
}

/** One file: its picture, its badge, selected or under the cursor. A double click opens it. */
function FoundTile({
  row,
  height,
  badge,
  caption,
  selected,
  cursor,
  onClick,
  onOpen,
  onMenu,
}: FoundTileProps): JSX.Element {
  const src = pictureUrl(row, failedPictures.value, wantsLargeAt(height));
  const onContextMenu = (e: MouseEvent): void => {
    e.preventDefault();
    onMenu({ x: e.clientX, y: e.clientY });
  };
  return (
    <div
      class="found__tile"
      data-file={row.id}
      onClick={(e) => onClick({ ctrlKey: e.ctrlKey, shiftKey: e.shiftKey })}
      onContextMenu={onContextMenu}
    >
      <GridTile
        state={selected ? "selected" : cursor ? "focus" : "default"}
        height={height}
        title={caption?.title ?? row.name}
        alt={row.name}
        {...(caption ? { name: row.name, label: caption.label } : {})}
        onDblClick={onOpen}
        {...(badge === "" ? {} : { badge })}
        {...(src === undefined ? {} : { src, onPictureError: () => pictureFailed(src) })}
      />
    </div>
  );
}
