// A file as a card (board 115): the design system's Card holding the
// picture as the grid draws it, cropped to 4:3, then the name, one line of
// facts (pixels · type · bytes) and the date of the sort's field; under them
// what the grid has under a tile, where there is any. A picked card is
// ringed whole, as Duplicates' picked copies are. Shared by the folder's
// Cards view and the results of find similar, palette and look-alikes.

import type { ComponentChildren, JSX } from "preact";
import type { FileRow, SortBy } from "../api";
import { cardDate, cardFacts } from "../cards";
import { GAP, tileWidth } from "../tilesize";
import { Card } from "../ui";
import { cx } from "../ui/cx";

const PAD = 12; // the Card's padding, the space-3 token, on each side
const SPACE = 8; // between what the Card holds, the space-2 token
const TEXT = 20 + 16 + 20; // the name in body type, the facts in count type, the date in body type

/** What a card has under its date, for the height of its row: lines of the given heights. */
export type CardExtras = readonly number[];

/** The narrowest cell of a card at a picture height: the picture's width, the Card's padding, the gap beside it. */
export const cardCellWidth = (picture: number): number => tileWidth(picture) + PAD * 2 + GAP;

/** The row of a card at a picture height: the Card's padding, the picture, the words, each extra line, the gap under it. */
export function cardRowHeight(picture: number, extras: CardExtras = []): number {
  const more = extras.reduce((sum, line) => sum + SPACE + line, 0);
  return PAD + picture + SPACE + TEXT + more + PAD + GAP;
}

export interface CardWordsProps {
  row: FileRow;
  /** The order the files are in: the date shown is of its first date field, else when the file was added. */
  order: readonly SortBy[];
  /** Drawn in place of the name, such as the name field while the file is renamed. */
  name?: ComponentChildren;
}

/** The name, then the facts on one line, then the date of the sort's field. */
export function CardWords({ row, order, name }: CardWordsProps): JSX.Element {
  const date = cardDate(row, order);
  return (
    <div class="file-card__words">
      {name ?? (
        <span class="file-card__name" title={row.name}>
          {row.name}
        </span>
      )}
      <span class="file-card__facts">{cardFacts(row)}</span>
      <span class="file-card__date">{date}</span>
    </div>
  );
}

export interface FileCardProps {
  /** The file's name, which names the card. */
  name: string;
  /** Picked: the ring is drawn round the whole card. */
  picked: boolean;
  /** The height of its row (cardRowHeight): the card is as tall, less the gap under it, so the cards of a row line up. */
  rowHeight: number;
  /** The picture, then the words, then what is under them. */
  children: ComponentChildren;
}

/** A file's card: the design system's Card, ringed whole while picked; as tall as its row, the gap under it left. */
export function FileCard({ name, picked, rowHeight, children }: FileCardProps): JSX.Element {
  return (
    <div class={cx("file-card", picked && "is-picked")} style={{ height: `${rowHeight - GAP}px` }}>
      <Card aria-label={name}>{children}</Card>
    </div>
  );
}
