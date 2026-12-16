// The selection of a list, as positions in it. It is held as a few ranges,
// never as one entry per item, so selecting all of 150,000 items or
// stretching a range over them costs the same as selecting one. Everything
// here is pure: a function takes a selection and returns the next one.
//
// The positions belong to one list in one order. Whoever replaces the list
// starts again from `none`.

/** Positions `from` to `to`, both included. */
export interface Range {
  readonly from: number;
  readonly to: number;
}

export interface Selection {
  /** In order, apart from each other and never touching. */
  readonly ranges: readonly Range[];
  /** Where a stretched selection starts; -1 before anything was picked. */
  readonly anchor: number;
  /** The item the keyboard is on; -1 before anything was picked. */
  readonly cursor: number;
}

export const none: Selection = { ranges: [], anchor: -1, cursor: -1 };

/** The first range that ends at or after `index`, as a position in `ranges`. */
function firstReaching(ranges: readonly Range[], index: number): number {
  let low = 0;
  let high = ranges.length;
  while (low < high) {
    const mid = (low + high) >> 1;
    const range = ranges[mid];
    if (range !== undefined && range.to < index) low = mid + 1;
    else high = mid;
  }
  return low;
}

export function has(selection: Selection, index: number): boolean {
  const range = selection.ranges[firstReaching(selection.ranges, index)];
  return range !== undefined && range.from <= index;
}

/** How many items are selected. */
export function size(selection: Selection): number {
  return selection.ranges.reduce((sum, range) => sum + range.to - range.from + 1, 0);
}

/** Whether the item under the cursor is the only one selected: its own mark says where the keys are, and the grid draws no ring on it (board 250). */
export function cursorAlone({ ranges, cursor }: Selection): boolean {
  const [range] = ranges;
  return ranges.length === 1 && range?.from === cursor && range.to === cursor;
}

/** The ranges with one more range in them, joined to those it touches. */
function withRange(ranges: readonly Range[], add: Range): Range[] {
  const before = ranges.filter((r) => r.to < add.from - 1);
  const after = ranges.filter((r) => r.from > add.to + 1);
  const joined = ranges.slice(before.length, ranges.length - after.length);
  const from = Math.min(add.from, joined[0]?.from ?? add.from);
  const to = Math.max(add.to, joined.at(-1)?.to ?? add.to);
  return [...before, { from, to }, ...after];
}

/** The ranges without one position: the range that held it is cut in two. */
function withoutIndex(ranges: readonly Range[], index: number): Range[] {
  return ranges.flatMap((r) => {
    if (index < r.from || index > r.to) return [r];
    const left = index > r.from ? [{ from: r.from, to: index - 1 }] : [];
    const right = index < r.to ? [{ from: index + 1, to: r.to }] : [];
    return [...left, ...right];
  });
}

/** A click: this item alone. */
export function only(index: number): Selection {
  return { ranges: [{ from: index, to: index }], anchor: index, cursor: index };
}

/** A click on a group's header: positions `from` to `to`, both included, and nothing else. The cursor goes to the first. */
export function span(from: number, to: number): Selection {
  return to < from ? none : { ranges: [{ from, to }], anchor: from, cursor: from };
}

/** Ctrl and a click on a group's header: positions `from` to `to` join what is selected. The cursor goes to the first. */
export function addSpan(selection: Selection, from: number, to: number): Selection {
  if (to < from) return selection;
  return { ranges: withRange(selection.ranges, { from, to }), anchor: from, cursor: from };
}

/** Ctrl+click, or Space: this item joins or leaves; the rest stays. */
export function toggle(selection: Selection, index: number): Selection {
  const ranges = has(selection, index)
    ? withoutIndex(selection.ranges, index)
    : withRange(selection.ranges, { from: index, to: index });
  return { ranges, anchor: index, cursor: index };
}

/** Shift+click, or Shift with a movement key: everything from the anchor to this item, and nothing else. */
export function extendTo(selection: Selection, index: number): Selection {
  const anchor = selection.anchor < 0 ? index : selection.anchor;
  const range = { from: Math.min(anchor, index), to: Math.max(anchor, index) };
  return { ranges: [range], anchor, cursor: index };
}

/** A movement key: the cursor goes there, and the next stretch starts there. What is selected stays. */
export function moveTo(selection: Selection, index: number): Selection {
  return { ranges: selection.ranges, anchor: index, cursor: index };
}

/** Ctrl+A: every item of a list of `count`. The cursor stays where it is. */
export function all(selection: Selection, count: number): Selection {
  if (count <= 0) return none;
  return { ranges: [{ from: 0, to: count - 1 }], anchor: selection.anchor, cursor: selection.cursor };
}

/** Escape: nothing selected. The cursor stays, so the keyboard goes on from there. */
export function clear(selection: Selection): Selection {
  return { ranges: [], anchor: selection.anchor, cursor: selection.cursor };
}

/**
 * The same items in a list that changed on disk: `keyAt` names the item at
 * an old position, `at` gives the new position of a name. Items that left
 * are no longer selected; the cursor and the anchor follow their items, or
 * are lost. Unlike the rest of this module it visits every selected
 * position, so it is for a list replaced by a change, not for a keystroke.
 */
export function carried(
  selection: Selection,
  keyAt: (index: number) => string | undefined,
  at: ReadonlyMap<string, number>,
): Selection {
  const moved = (index: number): number => {
    const key = index < 0 ? undefined : keyAt(index);
    return key === undefined ? -1 : (at.get(key) ?? -1);
  };
  const picked: number[] = [];
  for (const r of selection.ranges) {
    for (let i = r.from; i <= r.to; i++) {
      const to = moved(i);
      if (to >= 0) picked.push(to);
    }
  }
  picked.sort((a, b) => a - b);
  const ranges: Range[] = [];
  for (const i of picked) {
    const last = ranges[ranges.length - 1];
    if (last && i <= last.to + 1) ranges[ranges.length - 1] = { from: last.from, to: Math.max(last.to, i) };
    else ranges.push({ from: i, to: i });
  }
  return { ranges, anchor: moved(selection.anchor), cursor: moved(selection.cursor) };
}
