// A grid of files that are not a folder's: the files find similar found
// (board 25), and those of a look-alike group (board 11). Each tile has its
// picture and, where given, a badge: the likeness; a look-alike group's
// tiles also have captions (board 64): the name, the likeness and the reason,
// with the whole sentence as the tooltip. A click selects, with
// Ctrl adds, with Shift stretches; the arrow keys move the cursor; a double
// click or Enter (the screen's key) opens; a right click opens the menu of the files selected,
// at the pointer; the menu key or Shift+F10, that of the file under the cursor, at its tile.
// The selection is the screen's own, in its state module. Above the grid,
// View draws the files as tiles or as cards (board 115, D7), one choice for
// every result screen.

import type { JSX } from "preact";
import type { FileRow, SimilarFolder } from "../api";
import { foundView, foundViews, setFoundView } from "../foundview";
import { gridGap, nameLine, underName } from "../gridspacing";
import { t } from "../i18n";
import { pictureProps } from "../picture";
import type { Point } from "../ui";
import * as sel from "../selection";
import { cellWidth, size, tileWidth, wantsLargeAt } from "../tilesize";
import { GridTile, middleOf, pointOf, SegmentedControl, VirtualGrid, type GridSection } from "../ui";
import { CardWords, cardCellWidth, cardRowHeight, FileCard } from "./FileCard";
import { nsfwBadge } from "./nsfwLines";
import { segments } from "./segments";
import { tileAction } from "./TileFind";

/** The row a tile sits in at a picture height (the one size, board 66), with the gap under it. */
const rowOf = (tile: number): number => tile + 8;
/** With captions: two lines taller (the name, then the likeness and reason), each with the tile's gap, then the space under the last line: the grid spacing tokens (board 154). */
const captionedRowOf = (tile: number): number => tile + nameLine() * 2 + underName();
/** With palettes: the name, then the 8px strip with the space above it (board 80), then the space under it. */
const stripRowOf = (tile: number): number => tile + nameLine() + 4 + 8 + underName();
/** A card's caption: the likeness and reason on one line, or the palette's strip with the space above it. */
const cardCaption = (kind: CaptionKind): number => (kind === "strip" ? 4 + 8 : 20);
/** The results are drawn as cards. */
const asCards = (): boolean => foundView.value === "cards";
/** No date field sorts these files: a card says when each was added. */
const ADDED = [] as const;

/** How a row of the results is measured: a tile and its caption, or a card and its caption. */
function measureOf(
  tile: number,
  captioned: boolean,
  kind: CaptionKind,
): Pick<GridSection<FileRow>, "cellWidth" | "gap" | "rowHeight"> {
  if (asCards())
    return { cellWidth: cardCellWidth(tile), rowHeight: cardRowHeight(tile, captioned ? [cardCaption(kind)] : []) };
  if (!captioned) return { cellWidth: cellWidth(tile), rowHeight: rowOf(tile) };
  // Tiles with names: grid-gap between them (board 154).
  const gap = gridGap();
  return { cellWidth: tileWidth(tile) + gap, gap, rowHeight: (kind === "strip" ? stripRowOf : captionedRowOf)(tile) };
}

/** Grid or Cards, for every result screen. */
function FoundViewChoice(): JSX.Element {
  return (
    <div class="found__bar">
      <SegmentedControl
        aria-label={t("toolbar.view.label")}
        options={segments(foundViews, "view")}
        value={foundView.value}
        onChange={setFoundView}
      />
    </div>
  );
}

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
  const measure = measureOf(tile, captions !== undefined, captionKind);
  return (
    <div class="found__files grid-fill" onContextMenu={onGridMenu}>
      <FoundViewChoice />
      <VirtualGrid
        key={foundView.value}
        sections={[{ key: "files", items: rows, fixed: true, ...measure }]}
        listKey={listKey}
        itemKey={(r) => r.id}
        cursor={selection.cursor}
        onMove={(i, e) => onMove(i, e.shiftKey)}
        role="listbox"
        option={(i) => ({ selected: sel.has(selection, i) })}
        aria-label={ariaLabel}
        ring={!sel.cursorAlone(selection)}
        renderItem={(r, i) => (
          <FoundTile
            row={r}
            height={tile}
            badge={badges?.[i] ?? ""}
            caption={captions?.[i]}
            folder={folder}
            rowHeight={measure.rowHeight}
            selected={sel.has(selection, i)}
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
  /** The height of its row, for a card's height. */
  rowHeight: number;
  selected: boolean;
  onClick: (held: Held) => void;
  onOpen: () => void;
  onMenu: (at: Point) => void;
}

/** One file: its picture, its badge, selected or not, as a tile or a card; the grid rings the one under the cursor. A double click opens it. */
function FoundTile(props: FoundTileProps): JSX.Element {
  const { row, onClick, onMenu } = props;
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
      {asCards() ? <FoundCard {...props} /> : <FoundPicture {...props} picked={props.selected} named />}
    </div>
  );
}

export interface FoundPictureProps extends FoundTileProps {
  /** Drawn picked: the ring on the picture; a card rings itself. */
  picked: boolean;
  /** The name and caption under the picture; a card draws its own. */
  named: boolean;
}

/** A file's picture as the grid draws it, with its badge and Find similar. */
function FoundPicture({ row, height, badge, caption, folder, picked, named, onOpen }: FoundPictureProps): JSX.Element {
  const picture = pictureProps(row, wantsLargeAt(height));
  return (
    <GridTile
      state={picked ? "selected" : "default"}
      height={height}
      title={caption?.title ?? row.name}
      alt={row.name}
      {...(caption && named ? { name: row.name, label: caption.label } : {})}
      onDblClick={onOpen}
      {...nsfwBadge(row, badge)}
      {...tileAction(row, folder)}
      {...picture}
    />
  );
}

/** A file as a card (board 115): its picture, its name, facts and the day it was added, then its caption; picked, ringed whole. */
function FoundCard(props: FoundTileProps): JSX.Element {
  const { row, caption, selected, rowHeight } = props;
  return (
    <FileCard name={row.name} picked={selected} rowHeight={rowHeight}>
      <FoundPicture {...props} picked={false} named={false} />
      <CardWords row={row} order={ADDED} />
      {caption ? (
        <div class="file-card__caption" title={caption.title}>
          {caption.label}
        </div>
      ) : null}
    </FileCard>
  );
}
