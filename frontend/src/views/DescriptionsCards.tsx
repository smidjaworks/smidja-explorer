// The Descriptions tab as Cards (board 239): Browse's cards at the one size
// of every grid, each the picture, its name, three lines of the description
// and one quiet line: the folder, who wrote it when that says something, how
// alike it is, and when. Every card is as tall as the others. Picking is
// Browse's: Ctrl and a click, Shift with a click or the arrow keys, Ctrl A;
// Ctrl with the arrow keys moves the keys alone.

import type { JSX } from "preact";
import { useEffect, useMemo, useRef, useState } from "preact/hooks";
import type { DescriptionRow } from "../api";
import { scrolled, topOf } from "../descriptionslook";
import { handle, run } from "../commands";
import * as rd from "../descriptionsreading";
import * as dv from "../descriptionsview";
import { formatShortDateTime, t } from "../i18n";
import { commandFor } from "../keymap";
import { pictureProps } from "../picture";
import { size, wantsLargeAt } from "../tilesize";
import { GridTile, VirtualGrid, type GridSection } from "../ui";
import { folderOf, hasNone, likeness, NoText, RowText, writerOf } from "./DescriptionRowParts";
import { cardCellWidth, cardRowHeight, FileCard } from "./FileCard";
import { useListFocus } from "./focusOn";

const TEXT = 60; // three lines of the text

/** The places from one to another, both in. */
const span = (a: number, b: number): number[] =>
  Array.from({ length: Math.abs(a - b) + 1 }, (_, i) => Math.min(a, b) + i);

/** The quiet line of a card: the folder, your words or an earlier model, how alike, when. */
function footOf(row: DescriptionRow): string {
  const writer = row.edited || !row.current ? writerOf(row) : "";
  const made = row.madeMs > 0 ? formatShortDateTime(row.madeMs) : "";
  return [folderOf(row.dirPath), writer, likeness(row), made].filter((part) => part !== "").join(" · ");
}

/** What a click and a key hold. */
type Held = Pick<MouseEvent, "ctrlKey" | "shiftKey">;

/** Where the keys are: on the chosen card, or where Ctrl or Shift took them from it; and what moves them. */
interface Keys {
  at: number;
  /** A click on a card. */
  click: (place: number, held: Held) => void;
  /** An arrow key, Home, End or a page to a card. */
  move: (place: number, held: Held) => void;
  /** The other keys of the grid: Ctrl A, Space, Enter; true when it was one. */
  press: (event: KeyboardEvent) => boolean;
}

/** The keys and the clicks of the cards, as the lines' Table has them. */
function useKeys(): Keys {
  const chosen = dv.cursor.value;
  const [head, setHead] = useState<number | null>(null);
  useEffect(() => setHead(null), [chosen]);
  const at = head ?? chosen;
  const choose = (place: number): void => {
    setHead(null);
    dv.choose(place);
  };
  const stretch = (place: number): void => {
    setHead(place);
    dv.pickPlaces(span(chosen, place));
  };
  const flip = (place: number): void => {
    setHead(place);
    dv.flip(place);
  };
  const click = (place: number, held: Held): void => (held.shiftKey ? stretch : held.ctrlKey ? flip : choose)(place);
  return {
    at,
    click,
    move: (place, held) => (held.shiftKey ? stretch : held.ctrlKey ? setHead : choose)(place),
    press: (event) => {
      if (commandFor("descriptionCards", event) === "selectAll") run("descriptionCards", "selectAll");
      else if (event.key === " ") click(at, event);
      else if (event.key === "Enter" && !event.ctrlKey) void rd.openAt(at);
      else return false;
      return true;
    },
  };
}

handle("descriptionCards", { selectAll: () => void dv.pickEvery() });

/** A press on a button of a card is the button's. */
const onButton = (event: Event): boolean => event.target instanceof Element && event.target.closest("button") !== null;

/** The cards' measures at a picture height, as Browse's Cards have them. */
const sectionOf = (places: readonly number[], picture: number): GridSection<number> => ({
  key: "cards",
  items: places,
  fixed: true,
  cellWidth: cardCellWidth(picture),
  rowHeight: cardRowHeight(picture, [TEXT]),
});

/** Whether the card at a place is ringed: picked, or chosen while none is. */
function isPicked(place: number): boolean {
  const file = dv.rows.value.get(place)?.file;
  if (dv.picked.value.size === 0) return place === dv.cursor.value;
  return file !== undefined && dv.picked.value.has(file);
}

/** Whether the card under the cursor is the only one ringed as picked, so the grid draws no ring of its own on it (board 250). */
function cursorAlone(): boolean {
  const { size } = dv.picked.value;
  return size === 0 || (size === 1 && isPicked(dv.cursor.value));
}

export interface DescriptionsCardsProps {
  total: number;
}

/** The cards, the rows on screen drawn, scrolled to where they were left. */
export function DescriptionsCards({ total }: DescriptionsCardsProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const focus = useListFocus(box, '[role="listbox"]');
  const keys = useKeys();
  const places = useMemo(() => Array.from({ length: total }, (_, i) => i), [total]);
  const rows = dv.rows.value;
  useEffect(focus, []);
  const onKeyDown = (event: KeyboardEvent): void => {
    if (onButton(event) || !keys.press(event)) return;
    event.preventDefault();
    event.stopPropagation();
  };
  return (
    <div class="descriptions__cards grid-fill" ref={box} onKeyDown={onKeyDown}>
      <VirtualGrid
        sections={[sectionOf(places, size.value)]}
        itemKey={(place) => place}
        initialTop={topOf("cards")}
        onScroll={(top) => scrolled("cards", top)}
        onRange={(drawn) => drawn.forEach((d) => dv.want(d.start, d.end))}
        cursor={keys.at}
        onMove={keys.move}
        role="listbox"
        option={(place) => ({ selected: isPicked(place), label: rows.get(place)?.name })}
        aria-label={t("descriptions.list")}
        ring={!cursorAlone()}
        renderItem={(place) => <DescriptionCard place={place} onPress={(held) => keys.click(place, held)} />}
      />
    </div>
  );
}

export interface DescriptionCardProps {
  place: number;
  /** A click on the card, not on a button in it. */
  onPress: (held: Held) => void;
}

/** One picture's card, or a tile that loads until its row is read; a double click reads it. */
function DescriptionCard({ place, onPress }: DescriptionCardProps): JSX.Element {
  const height = size.value;
  const row = dv.rows.value.get(place);
  if (!row) return <GridTile state="loading" height={height} />;
  const file = dv.pictures.value.get(row.file);
  return (
    <div
      class="descriptions__card"
      data-file={row.file}
      onClick={(e) => (onButton(e) ? undefined : onPress(e))}
      onDblClick={(e) => (onButton(e) ? undefined : void rd.openAt(place))}
    >
      <FileCard name={row.name} picked={isPicked(place)} rowHeight={cardRowHeight(height, [TEXT])}>
        <GridTile
          height={height}
          state={file ? "default" : "loading"}
          title={row.name}
          alt={row.name}
          {...pictureProps(file, wantsLargeAt(height))}
        />
        <span class="file-card__name" title={row.name}>
          {row.name}
        </span>
        {hasNone(row) ? <NoText row={row} /> : <RowText row={row} />}
        <span class="descriptions__foot" title={row.dirPath}>
          {footOf(row)}
        </span>
      </FileCard>
    </div>
  );
}
