// A grid that draws only the rows on screen, so a list of 150,000 items costs
// the same as one of 50. Rows have one height; the scroll height is set by an
// empty spacer. It is layout only: what a cell looks like is the caller's.

import type { ComponentChildren, CSSProperties, JSX, RefObject } from "preact";
import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";

export interface VirtualGridProps<T> {
  /** The whole list. A new array is a new list: the scroll goes back to the top. */
  items: readonly T[];
  itemKey: (item: T) => string | number;
  /** The narrowest a cell may be, in px, with the gap beside it. Columns share the width equally. */
  cellWidth: number;
  /** Height of a row in px, with the space under it. */
  rowHeight: number;
  renderItem: (item: T) => ComponentChildren;
  /** Told which items are drawn, as positions in `items`: from `start` up to, not including, `end`. */
  onRange?: (start: number, end: number) => void;
  /** Rows drawn above and below the screen. Default 2. */
  overscan?: number;
  /** Names the list. */
  "aria-label"?: string;
}

export interface BoxSize {
  width: number;
  height: number;
}

/** What a window is worked out from: how many items there are, and the measures the props give. */
export interface GridMeasure {
  count: number;
  cellWidth: number;
  rowHeight: number;
  overscan: number;
}

/** What is drawn: the columns, the rows in all, and the first and last row (the last not included). */
export interface GridWindow {
  cols: number;
  rowCount: number;
  first: number;
  last: number;
}

/** The size of an element's content box, kept current as it changes. */
function useBoxSize(box: RefObject<HTMLElement | null>): BoxSize {
  const [size, setSize] = useState<BoxSize>({ width: 0, height: 0 });
  useLayoutEffect(() => {
    const el = box.current!;
    const measure = (): void => setSize({ width: el.clientWidth, height: el.clientHeight });
    measure();
    const watch = new ResizeObserver(measure);
    watch.observe(el);
    return () => watch.disconnect();
  }, [box]);
  return size;
}

/** Which rows are on screen, with the overscan, for a scroll position. */
export function gridWindow(
  { count, cellWidth, rowHeight, overscan }: GridMeasure,
  size: BoxSize,
  top: number,
): GridWindow {
  const cols = Math.max(1, Math.floor(size.width / cellWidth));
  const rowCount = Math.ceil(count / cols);
  const last = Math.min(rowCount, Math.ceil((top + size.height) / rowHeight) + overscan);
  // Never past the end: the box can widen while it is scrolled to the bottom.
  const first = Math.min(last, Math.max(0, Math.floor(top / rowHeight) - overscan));
  return { cols, rowCount, first, last };
}

/** A grid that draws only the rows on screen. */
export function VirtualGrid<T>({
  items,
  itemKey,
  cellWidth,
  rowHeight,
  renderItem,
  onRange,
  overscan = 2,
  "aria-label": ariaLabel,
}: VirtualGridProps<T>): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const size = useBoxSize(box);
  const [top, setTop] = useState<number>(0);

  // A new list starts at its top.
  useEffect(() => {
    box.current!.scrollTop = 0;
    setTop(0);
  }, [items]);

  const w = gridWindow({ count: items.length, cellWidth, rowHeight, overscan }, size, top);
  const start = w.first * w.cols;
  const end = Math.min(items.length, w.last * w.cols);
  // The list is a dependency: a new one with the same range still has to be reported.
  useEffect(() => onRange?.(start, end), [start, end, items]);

  const rows: CSSProperties = {
    transform: `translateY(${w.first * rowHeight}px)`,
    gridTemplateColumns: `repeat(${w.cols}, minmax(0, 1fr))`,
    gridAutoRows: `${rowHeight}px`,
  };
  return (
    <div
      class="ap-vgrid"
      ref={box}
      role="list"
      aria-label={ariaLabel}
      onScroll={(e) => setTop(e.currentTarget.scrollTop)}
    >
      <div style={{ height: `${w.rowCount * rowHeight}px` }}>
        <div class="ap-vgrid__rows" style={rows}>
          {items.slice(start, end).map((item) => (
            <div key={itemKey(item)} role="listitem">
              {renderItem(item)}
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
