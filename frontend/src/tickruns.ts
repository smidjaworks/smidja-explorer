// The ticks of a list with a cursor (ADR 0060 §1), one rule for Review's
// files, Images for a tag and People's faces: Shift and a click, or Shift
// with the keys, give the items of the run the state of the anchor, the item
// ticked or unticked last, else of the item under the cursor. The anchor is
// kept as the item itself, so it stays right when the list changes; a run
// does not move it. Where the cursor goes is the screen's; the sets are
// reviewTicks.ts's.

import type { Signal } from "@preact/signals";
import { given, run, type Ticks } from "./reviewTicks";
import { toggled } from "./sets";

/** The items a run may cross, in their order, and the place of the cursor among them; -1 when it is not there. */
export interface RunIn<K> {
  items: readonly K[];
  cursor: number;
}

/** The ticks of one list, with where a run starts. */
export interface TickRuns<K> {
  /** The item ticked or unticked last; null before one. */
  anchor(): K | null;
  /** Ticks an item, or unticks it; the next run starts there. */
  toggle(item: K): void;
  /** Shift and a click: the items from where the run starts to the place `to`; says whether it had a start. */
  run(among: RunIn<K>, to: number): boolean;
  /** Shift and a movement key: the items passed from the cursor to the place `to`. */
  pass(among: RunIn<K>, to: number): void;
  /** Another list is shown: no item was ticked last. */
  forget(): void;
}

/** The runs over the ticks kept in a signal. */
export function tickRuns<K extends string | number>(ticks: Signal<Ticks<K>>): TickRuns<K> {
  let anchor: K | null = null;
  const start = ({ items, cursor }: RunIn<K>): number => {
    const at = anchor === null ? -1 : items.indexOf(anchor);
    return at >= 0 ? at : cursor;
  };
  return {
    anchor: () => anchor,
    toggle(item) {
      ticks.value = toggled(ticks.value, item);
      anchor = item;
    },
    run(among, to) {
      const from = start(among);
      if (among.items[from] === undefined) return false;
      ticks.value = run(ticks.value, among.items, from, to);
      return true;
    },
    pass(among, to) {
      const from = among.items[start(among)];
      if (from === undefined || among.cursor < 0) return;
      ticks.value = given(ticks.value, among.items, among.cursor, to, ticks.value.has(from));
    },
    forget() {
      anchor = null;
    },
  };
}
