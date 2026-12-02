// A grid of files that are not a folder's: the files find similar found
// (board 25), and those of a look-alike group (board 11). Each tile has its
// picture and, where given, a badge: the likeness; a look-alike group's
// tiles also have captions (board 64): the name, the likeness and the reason,
// with the whole sentence as the tooltip. A click selects, with
// Ctrl adds, with Shift stretches; the arrow keys move the cursor; a double
// click or Enter (the screen's key) opens; a right click opens the menu of the files selected,
// at the pointer; the menu key or Shift+F10, that of the file under the cursor, at its tile.
// The selection is the screen's own, in its state module.

import type { JSX } from "preact";
import type { FileRow, SimilarFolder } from "../api";
import { pictureProps } from "../picture";
import type { Point } from "../ui";
import * as sel from "../selection";
import { cellWidth, size, wantsLargeAt } from "../tilesize";
import { GridTile, middleOf, pointOf, VirtualGrid } from "../ui";
import { tileAction } from "./TileFind";

/** The row a tile sits in at a picture height (the one size, board 66), with the gap under it. */
const rowOf = (tile: number): number => tile + 8;
/** With captions: two lines taller (the name, then the likeness and reason), each with the tile's gap. */
const captionedRowOf = (tile: number): number => tile + 6 + 20 + 6 + 20 + 12;
/** With palettes: the name, then the 8px strip with the space above it (board 80). */
const stripRowOf = (tile: number): number => tile + 6 + 20 + 4 + 8 + 12;

/** What is under a tile, with the whole sentence as its tooltip: words, or a palette's strip. */
export interface TileCaption {
  label: string | JSX.Element;
  title: string;
}

/** What the captions are: two lines of words (board 64), or a palette's strip (board 80). */
export type CaptionKind = "lines" | "strip";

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
  /** What the captions are, for the height of a row; default two lines of words. */
  captionKind?: CaptionKind;
  selection: sel.Selection;
  /** The scope's folder of a tile's Find similar (board 71); none for the folder each file is in. */
  folder?: SimilarFolder | undefined;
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

/**
 * The files, in a grid that draws only the rows on screen. The menu key or
 * Shift+F10, pressed on the grid itself, opens the menu of the file under the
 * cursor at the middle of its tile, as the file grid does; with no file under
 * the cursor, nothing opens.
 */
export function FoundTiles({
  rows,
  badges,
  captions,
  captionKind = "lines",
  selection,
  folder,
  listKey,
  "aria-label": ariaLabel,
  onClick,
  onMove,
  onOpen,
  onMenu,
}: FoundTilesProps): JSX.Element {
  const tile = size.value;
  const onGridMenu = (e: MouseEvent): void => {
    const at = selection.cursor;
    const row = rows[at];
    if (e.defaultPrevented || e.button === 2 || !row) return;
    e.preventDefault();
    onMenu(at, middleOf(e.currentTarget, `[data-file="${row.id}"]`) ?? pointOf(e));
  };
  return (
    <div class="found__files grid-fill grid-fill--ring" onContextMenu={onGridMenu}>
      <VirtualGrid
        sections={[
          {
            key: "files",
            items: rows,
            cellWidth: cellWidth(tile),
            fixed: true,
            rowHeight: captions ? (captionKind === "strip" ? stripRowOf : captionedRowOf)(tile) : rowOf(tile),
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
            folder={folder}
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
  /** The scope's folder of its Find similar. */
  folder: SimilarFolder | undefined;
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
  folder,
  selected,
  cursor,
  onClick,
  onOpen,
  onMenu,
}: FoundTileProps): JSX.Element {
  const picture = pictureProps(row, wantsLargeAt(height));
  const onContextMenu = (e: MouseEvent): void => {
    e.preventDefault();
    onMenu(pointOf(e));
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
        {...tileAction(row, folder)}
        {...picture}
      />
    </div>
  );
}
