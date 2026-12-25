// A grid that draws only the rows on screen, so a list of 150,000 items costs
// the same as one of 50. It is made of sections, each a run of equal cells
// under an optional heading: folders above files, or one section for a plain
// list (a cell wider than the box gives one column, which is a list of rows).
// The columns share the width, or, for cells of a fixed width, are centred.
// The scroll height is set by an empty spacer; a list taller than the
// browser can lay out scrolls over a shorter one, each px of it moving the
// rows further (scaleOf), so its end is always reached. It is layout and movement
// only: what a cell looks like, and what is selected, is the caller's.

import type { ComponentChildren, CSSProperties, JSX, RefObject, TargetedEvent } from "preact";
import { useEffect, useId, useLayoutEffect, useRef, useState } from "preact/hooks";
import {
  columnsOf,
  isMoveKey,
  layoutGrid,
  moveIndex,
  placeOf,
  rowsInView,
  scaleOf,
  scrollToShow,
  type GridLayout,
  type GridScale,
  type RowWindow,
  type SectionBox,
  type SectionMeasure,
} from "./gridLayout";
import { onDevicePixels, screenRatio } from "./screenRatio";
import { takeFocus } from "./focus";
import { watchSize } from "./watchSize";

export interface GridSection<T> {
  /** Names the section among the others. It stays the same while the section does. */
  key: string;
  items: readonly T[];
  /** The narrowest a cell may be, in px, with the gap beside it. Columns share the width equally, unless `fixed`. */
  cellWidth: number;
  /** Every cell is `cellWidth` wide, with the gap: as many columns as fit, centred, the space left over around them. */
  fixed?: boolean;
  /** The space between columns in px, part of `cellWidth`; default the `space-2` token. A grid with names gives `grid-gap` (board 154). */
  gap?: number;
  /** Height of a row in px, with the space under it. */
  rowHeight: number;
  /** Drawn above the rows. A section without items has no heading. */
  heading?: ComponentChildren;
  /** Height of the heading in px, with the space around it. */
  headingHeight?: number;
  /** The heading stays at the top of the grid while the section's rows are scrolled. */
  sticky?: boolean;
}

/** The items of one section that are drawn: from `start` up to, not including, `end`, as positions in its `items`. */
export interface DrawnRange {
  section: string;
  start: number;
  end: number;
}

export interface VirtualGridProps<T> {
  /** One under the other. An item's index counts through all of them. */
  sections: readonly GridSection<T>[];
  itemKey: (item: T) => string | number;
  /** `index` is the item's place counting through every section. */
  renderItem: (item: T, index: number) => ComponentChildren;
  /** Says which list this is. A new value is a new list: the scroll goes to `initialTop`. */
  listKey?: string | number;
  /** Where a new list starts, in px from its top. Default 0. */
  initialTop?: number;
  /** Told the scroll position whenever it changes. */
  onScroll?: (top: number) => void;
  /** Told which items are drawn, per section that has any on screen. */
  onRange?: (drawn: readonly DrawnRange[]) => void;
  /** The item the keyboard is on, kept on screen when it becomes another item; -1 for none. A list read again that only moves it to another place does not scroll. */
  cursor?: number;
  /**
   * With it the grid takes the keyboard: the arrow keys, Home, End, Page Up
   * and Page Down ask for the cursor to go to `index`, and a press of the
   * pointer puts the keyboard focus on the grid. The event tells whether
   * Shift was held.
   */
  onMove?: (index: number, event: KeyboardEvent) => void;
  /** Rows drawn above and below the screen. Default 2. */
  overscan?: number;
  /** "rowgroup" inside a table, whose rows the items are; "listbox" when the items are chosen, each an option that says whether it is (`option`). Default "list". */
  role?: "list" | "rowgroup" | "listbox";
  /** In a listbox: whether the item at a place is chosen, and the id of what describes its state, such as cut. */
  option?: (index: number) => GridOption;
  /** Names the list. */
  "aria-label"?: string;
  /**
   * While the grid has the focus, the item under the cursor is ringed: the ring shows where the keys are.
   * It lies on the box the item's own selected border is on, a tile's picture, a card or a folder's tile
   * (ring), else inside the cell (ring-inset). Leave it out while that item is the only one selected: an
   * item never has two borders (board 250). The grid's own box is never ringed, not during a Shift+click
   * nor Shift and the arrow keys.
   */
  ring?: boolean;
}

/** An item of a listbox as a screen reader has it: chosen or not, and what describes its state. */
export interface GridOption {
  selected: boolean;
  /** The item's name, such as a file's or a folder's, so a screen reader and UI Automation name it by that alone. */
  label?: string | undefined;
  describedBy?: string | undefined;
}

/** What a cell says of its item: its role, and in a listbox whether it is chosen, its place among all and its description. */
interface CellAria {
  role: "listitem" | "option" | "none";
  "aria-label"?: string | undefined;
  "aria-selected"?: boolean;
  "aria-posinset"?: number;
  "aria-setsize"?: number;
  "aria-describedby"?: string | undefined;
}

/** How the cells of a grid of a role say what they are: a listbox's options also their state and place, counted over all the sections. */
function cellAria(
  role: NonNullable<VirtualGridProps<unknown>["role"]>,
  option: ((index: number) => GridOption) | undefined,
  total: number,
): (at: number) => CellAria {
  if (role === "rowgroup") return () => ({ role: "none" });
  if (role === "list") return () => ({ role: "listitem" });
  return (at) => {
    const o = option?.(at) ?? { selected: false };
    return {
      role: "option",
      "aria-label": o.label,
      "aria-selected": o.selected,
      "aria-posinset": at + 1,
      "aria-setsize": total,
      "aria-describedby": o.describedBy,
    };
  };
}

export interface BoxSize {
  width: number;
  height: number;
}

export interface SectionRowsProps<T> {
  section: GridSection<T>;
  box: SectionBox;
  /** The rows to draw. */
  rows: RowWindow;
  /** The box that scrolls is shorter than the layout, whose places are moved by `shift` px to where it is scrolled. */
  scaled: boolean;
  shift: number;
  itemKey: (item: T) => string | number;
  renderItem: (item: T, index: number) => ComponentChildren;
  /** What each cell says of its item, by its place over all the sections. */
  aria: (at: number) => CellAria;
  /** The place of the item under the cursor, counted over all the sections; -1 for none. */
  cursor: number;
  /** The grid's own id, the start of each drawn cell's. */
  gridId: string;
}

/** The size of an element's content box, kept current as it changes. */
function useBoxSize(box: RefObject<HTMLElement | null>): BoxSize {
  const [size, setSize] = useState<BoxSize>({ width: 0, height: 0 });
  useLayoutEffect(() => {
    const el = box.current!;
    const measure = (): void => setSize({ width: el.clientWidth, height: el.clientHeight });
    return watchSize(el, measure);
  }, [box]);
  return size;
}

/** The measures of the sections, which their places are worked out from. */
function measuresOf<T>(sections: readonly GridSection<T>[]): SectionMeasure[] {
  return sections.map((s) => ({
    count: s.items.length,
    cellWidth: s.cellWidth,
    rowHeight: s.rowHeight,
    headingHeight: s.heading === undefined ? 0 : (s.headingHeight ?? 0),
    sticky: s.sticky ?? false,
  }));
}

/** Where a key press takes the cursor, alone or with Shift or Ctrl (board 113, D3); undefined for a key that does not move it. */
function destination(event: KeyboardEvent, layout: GridLayout, cursor: number, height: number): number | undefined {
  if (event.altKey || event.metaKey || !isMoveKey(event.key)) return undefined;
  return moveIndex(layout, cursor, event.key, height);
}

/** The items each section draws for a scroll position. */
function drawnRanges<T>(
  sections: readonly GridSection<T>[],
  layout: GridLayout,
  top: number,
  height: number,
  overscan: number,
): DrawnRange[] {
  return sections.flatMap((section, i) => {
    const box = layout.sections[i];
    if (box === undefined || box.count === 0) return [];
    const rows = rowsInView(box, top, height, overscan);
    const start = rows.first * box.cols;
    const end = Math.min(box.count, rows.last * box.cols);
    return start < end ? [{ section: section.key, start, end }] : [];
  });
}

/** Whether the item at a place counted over all the sections is drawn now: only a drawn cell has an id. */
function drawnNow(layout: GridLayout, at: number, top: number, height: number, overscan: number): boolean {
  if (at < 0) return false;
  return layout.sections.some((box) => {
    if (box.count === 0 || at < box.start || at >= box.start + box.count) return false;
    const rows = rowsInView(box, top, height, overscan);
    const local = at - box.start;
    return local >= rows.first * box.cols && local < Math.min(box.count, rows.last * box.cols);
  });
}

/** The id of a drawn cell: the grid names the one under the cursor by it (aria-activedescendant). */
const cellId = (grid: string, at: number): string => `${grid}-cell-${at}`;

/** One section: its heading, then the rows of it that are on screen. */
function SectionRows<T>({
  section,
  box,
  rows,
  scaled,
  shift,
  itemKey,
  renderItem,
  aria,
  cursor,
  gridId,
}: SectionRowsProps<T>): JSX.Element {
  const start = rows.first * box.cols;
  const place = placeOf(box, rows, shift, scaled);
  const top = scaled ? onDevicePixels(place.top, screenRatio.value) : place.top;
  const placed: CSSProperties = {
    // On the device's pixel grid: the rows are a layer of their own, drawn soft between pixels at 125% or 150%.
    transform: `translateY(${onDevicePixels(place.rows, screenRatio.value)}px)`,
    gridTemplateColumns: columnsOf(box.cols, section.cellWidth, section.fixed ?? false, section.gap),
    gridAutoRows: `${box.rowHeight}px`,
    ...(section.gap === undefined ? {} : { columnGap: `${section.gap}px` }),
    ...(section.fixed ? { justifyContent: "center" } : {}),
  };
  // A sticky heading sticks within its section, which is then as tall as all its rows.
  const where: CSSProperties = box.sticky ? { top: `${top}px`, height: `${place.height}px` } : { top: `${top}px` };
  return (
    <div class="ap-vgrid__section" style={where}>
      {section.heading !== undefined ? (
        <div
          class={box.sticky ? "ap-vgrid__heading ap-vgrid__heading--sticky" : "ap-vgrid__heading"}
          style={{ height: `${box.bodyTop - box.top}px` }}
        >
          {section.heading}
        </div>
      ) : null}
      <div class="ap-vgrid__rows" style={placed}>
        {section.items.slice(start, Math.min(box.count, rows.last * box.cols)).map((item, i) => {
          const at = box.start + start + i;
          return (
            <div key={itemKey(item)} id={cellId(gridId, at)} class={cellClass(at === cursor)} {...aria(at)}>
              {renderItem(item, at)}
            </div>
          );
        })}
      </div>
    </div>
  );
}

/** The key of the item at a place counted over all the sections; the place itself when there is none. */
function keyAt<T>(
  sections: readonly GridSection<T>[],
  index: number,
  itemKey: (item: T) => string | number,
): string | number {
  let at = index;
  for (const section of sections) {
    const item = section.items[at];
    if (at >= 0 && item !== undefined) return itemKey(item);
    at -= section.items.length;
  }
  return `#${index}`;
}

/** What of the grid's props its scroll position follows, with the defaults filled in. */
interface ScrollOptions {
  initialTop: number;
  listKey: string | number | undefined;
  cursor: number;
  /** The key of the item under the cursor: the cursor is scrolled to when it changes. */
  cursorKey: string | number;
  onScroll: ((top: number) => void) | undefined;
}

interface GridScroll {
  /** The layout's scroll position drawn from. */
  top: number;
  /** How far the box's own scroll position is from it: 0, or less than 0 in a box shorter than the layout. */
  shift: number;
  onScrolled: (event: TargetedEvent<HTMLDivElement>) => void;
}

/** Where the grid is scrolled to: the box's own scroll position, and the layout's, which is another in a box shorter than the layout. */
interface Scrolled {
  at: number;
  top: number;
}

/**
 * The grid's scroll position: a new list starts at `initialTop`, the
 * cursor is kept on screen, and a scroll is drawn and reported.
 */
function useGridScroll(
  box: RefObject<HTMLDivElement | null>,
  { initialTop, listKey, cursor, cursorKey, onScroll }: ScrollOptions,
  layout: GridLayout,
  height: number,
  scale: GridScale,
): GridScroll {
  const [now, setNow] = useState<Scrolled>({ at: initialTop, top: initialTop });
  const last = useRef<Scrolled>(now); // as `now`, at once
  const goTo = (at: number, top: number): void => {
    if (at === last.current.at && top === last.current.top) return;
    last.current = { at, top };
    setNow(last.current);
  };
  // The layout's place for a scroll position of the box: the exact one it was last sent to, while it is still there.
  const topAt = (at: number): number => (at === last.current.at ? last.current.top : at * scale.by);
  const scrollTo = (to: number): void => {
    const want = to / scale.by;
    if (box.current) box.current.scrollTop = want;
    // The browser holds the position within the list, and tells nobody when that leaves it where it was.
    const at = box.current?.scrollTop ?? want;
    goTo(at, scale.by !== 1 && Math.abs(at - want) < 1 ? to : at * scale.by);
  };
  // Another scale, as the box is measured or its columns change: the box goes to where the same place is now.
  const scaledBy = useRef(scale.by);
  useLayoutEffect(() => {
    if (scaledBy.current !== scale.by) scrollTo(last.current.top);
    scaledBy.current = scale.by;
  }, [scale.by]);
  // A new list starts where it is told to: at its top, or where it was left.
  useLayoutEffect(() => scrollTo(initialTop), [listKey]);
  // The cursor stays on screen when it goes to another item, not when a list read again only moves it.
  // Having a size is a dependency: the first layout has none.
  useLayoutEffect(() => {
    const from = topAt(box.current?.scrollTop ?? 0);
    if (cursor >= 0 && height > 0) scrollTo(scrollToShow(layout, cursor, from, height));
  }, [cursorKey, height > 0]);
  const onScrolled = (event: TargetedEvent<HTMLDivElement>): void => {
    const at = event.currentTarget.scrollTop;
    const top = topAt(at);
    goTo(at, top);
    onScroll?.(top);
  };
  return { top: now.top, shift: now.at - now.top, onScrolled };
}

interface GridKeys {
  onKeyDown: (event: KeyboardEvent) => void;
  onMouseDown: (event: MouseEvent) => void;
}

/** The class of one cell: the cursor's is marked, for the ring while the grid has the focus. */
const cellClass = (cursor: boolean): string => (cursor ? "ap-vgrid__cell is-cursor" : "ap-vgrid__cell");

/** The arrow keys move the cursor; a press on an item keeps the focus on the grid. Nothing without onMove. */
function gridKeys(
  box: RefObject<HTMLDivElement | null>,
  layout: GridLayout,
  cursor: number,
  height: number,
  onMove: VirtualGridProps<unknown>["onMove"],
): GridKeys {
  return {
    onKeyDown: (event) => {
      const to = onMove ? destination(event, layout, cursor, height) : undefined;
      if (to === undefined) return;
      event.preventDefault();
      onMove?.(to, event);
    },
    // A press on an item would give the item the focus; a press on the grid itself needs no help.
    onMouseDown: (event) => {
      if (!onMove || event.target === event.currentTarget) return;
      event.preventDefault();
      takeFocus(box.current, { preventScroll: true });
    },
  };
}

/** Tells `onRange` the rows drawn whenever they change, or the lists under them do. */
function useTellDrawn<T>(
  drawn: readonly DrawnRange[],
  sections: readonly GridSection<T>[],
  listKey: VirtualGridProps<T>["listKey"],
  onRange: VirtualGridProps<T>["onRange"],
): void {
  const signature = drawn.map((d) => `${d.section}:${d.start}-${d.end}`).join(" ");
  // The lists are dependencies: a new one with the same range still has to be reported.
  useEffect(() => onRange?.(drawn), [signature, listKey, ...sections.map((s) => s.items)]);
}

/** The grid's id and the id of the cell under the cursor while it is drawn. */
function useActiveCell(
  layout: GridLayout,
  cursor: number,
  top: number,
  height: number,
  overscan: number,
): { gridId: string; active: string | undefined } {
  const gridId = useId();
  return { gridId, active: drawnNow(layout, cursor, top, height, overscan) ? cellId(gridId, cursor) : undefined };
}

/** What the grid says of itself: its role and name, whether many items are chosen, and the item under the cursor. */
function gridAria(
  role: NonNullable<VirtualGridProps<unknown>["role"]>,
  label: string | undefined,
  active: string | undefined,
) {
  return {
    role,
    "aria-label": label,
    "aria-multiselectable": role === "listbox" ? true : undefined,
    "aria-activedescendant": active,
  };
}

/** How many items the sections hold together. */
const countOf = <T,>(sections: readonly GridSection<T>[]): number => sections.reduce((n, s) => n + s.items.length, 0);

export interface SectionsProps<T> extends Pick<
  SectionRowsProps<T>,
  "itemKey" | "renderItem" | "aria" | "cursor" | "gridId"
> {
  sections: readonly GridSection<T>[];
  layout: GridLayout;
  scale: GridScale;
  scroll: Pick<GridScroll, "top" | "shift">;
  /** The height of the box on screen. */
  height: number;
  overscan: number;
}

/** What the grid scrolls over: the spacer with its sections, each drawn as far as it is on screen. */
function Sections<T>({
  sections,
  layout,
  scale,
  scroll: { top, shift },
  height,
  overscan,
  ...cells
}: SectionsProps<T>): JSX.Element {
  const scaled = scale.by !== 1;
  return (
    <div
      class={scaled ? "ap-vgrid__spacer ap-vgrid__spacer--scaled" : "ap-vgrid__spacer"}
      style={{ height: `${scale.height}px` }}
    >
      {sections.map((section, i) => {
        const box = layout.sections[i];
        if (box === undefined || box.count === 0) return null;
        const rows = rowsInView(box, top, height, overscan);
        if (scaled && rows.first >= rows.last) return null; // too far from the screen to be placed at all
        return (
          <SectionRows
            key={section.key}
            section={section}
            box={box}
            rows={rows}
            scaled={scaled}
            shift={shift}
            {...cells}
          />
        );
      })}
    </div>
  );
}

/** A grid of sections that draws only the rows on screen. */
export function VirtualGrid<T>({
  sections,
  itemKey,
  renderItem,
  listKey,
  initialTop = 0,
  onScroll,
  onRange,
  cursor = -1,
  onMove,
  overscan = 2,
  role = "list",
  option,
  "aria-label": ariaLabel,
  ring = false,
}: VirtualGridProps<T>): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const size = useBoxSize(box);
  const layout = layoutGrid(measuresOf(sections), size.width);
  const scale = scaleOf(layout.height, size.height, screenRatio.value);
  const cursorKey = keyAt(sections, cursor, itemKey);
  const scroll = useGridScroll(box, { initialTop, listKey, cursor, cursorKey, onScroll }, layout, size.height, scale);
  useTellDrawn(drawnRanges(sections, layout, scroll.top, size.height, overscan), sections, listKey, onRange);
  const keys = gridKeys(box, layout, cursor, size.height, onMove);
  const { gridId, active } = useActiveCell(layout, cursor, scroll.top, size.height, overscan);
  return (
    <div
      class={ring ? "ap-vgrid ap-vgrid--ring" : "ap-vgrid"}
      ref={box}
      {...gridAria(role, ariaLabel, active)}
      tabIndex={onMove ? 0 : undefined}
      onScroll={scroll.onScrolled}
      {...keys}
    >
      <Sections
        sections={sections}
        layout={layout}
        scale={scale}
        scroll={scroll}
        height={size.height}
        overscan={overscan}
        itemKey={itemKey}
        renderItem={renderItem}
        aria={cellAria(role, option, countOf(sections))}
        cursor={cursor}
        gridId={gridId}
      />
    </div>
  );
}
