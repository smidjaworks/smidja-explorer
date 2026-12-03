// The ticks of the review screen (board 4, ADR 0045 §7): which files of a
// group Confirm and Reject act on, and which new names are picked
// together. Pure: sets in, sets out. A suggestion's files start ticked, an
// unsure item's not; a file that stays in its group keeps its tick when the
// group is read again, and one new to it starts unticked: the owner has not
// seen it. After "Show them" the owner asked for what arrived: a file new to
// the group starts as in a fresh list of its kind.
//
// A run (board 109): Shift and a click gives every item from the anchor to
// the one clicked, in the list's order, the state the anchor has; the items
// outside it keep theirs, since ticks are an answer being made and some
// start on. Images for a tag picks the same way.

import type { ReviewKind } from "./api";

/** What is ticked: files by ID, or new names by key. */
export type Ticks<T> = ReadonlySet<T>;

/** Whether the files of a group of this kind start ticked: a suggestion's do, nothing else's. */
export const startsTicked = (kind: ReviewKind): boolean => kind === "suggested";

/** The ticks of a group shown for the first time. */
export const initial = (kind: ReviewKind, files: readonly number[]): Ticks<number> =>
  new Set(startsTicked(kind) ? files : []);

/** The ticks after the group was read again: a file seen before keeps its tick, a new one is not ticked. */
export function carried(ticks: Ticks<number>, files: readonly number[]): Ticks<number> {
  return new Set(files.filter((f) => ticks.has(f)));
}

/** The ticks after "Show them" read the group again: a file seen before keeps its tick, a new one starts as in a fresh list of the kind. */
export function withArrived(
  kind: ReviewKind,
  ticks: Ticks<number>,
  seen: readonly number[],
  files: readonly number[],
): Ticks<number> {
  const before = new Set(seen);
  const fresh = startsTicked(kind);
  return new Set(files.filter((f) => (before.has(f) ? ticks.has(f) : fresh)));
}

/** Every one of the items ticked, or none. */
export const every = <T>(items: readonly T[], on: boolean): Ticks<T> => new Set(on ? items : []);

/** What the box "All N" shows: ticked when every item is, not when none is, mixed between. */
export function allState<T>(ticks: Ticks<T>, items: readonly T[]): boolean | "mixed" {
  const n = items.filter((i) => ticks.has(i)).length;
  if (n === 0) return false;
  return n === items.length ? true : "mixed";
}

/** The items ticked, in their order. */
export const tickedOf = <T>(ticks: Ticks<T>, items: readonly T[]): T[] => items.filter((i) => ticks.has(i));

/** The items from place `from` to place `to`, both in and in either order, ticked (`on`) or not; the rest keep theirs. */
export function given<T>(ticks: Ticks<T>, items: readonly T[], from: number, to: number, on: boolean): Ticks<T> {
  const next = new Set(ticks);
  const last = Math.min(Math.max(from, to), items.length - 1);
  for (let i = Math.max(0, Math.min(from, to)); i <= last; i++) {
    const item = items[i];
    if (item === undefined) continue;
    if (on) next.add(item);
    else next.delete(item);
  }
  return next;
}

/** A run: the items from the anchor's place to `to` take the anchor's state, ticked or not; the rest keep theirs. Nothing changes without an anchor in the list. */
export function run<T>(ticks: Ticks<T>, items: readonly T[], anchor: number, to: number): Ticks<T> {
  const item = items[anchor];
  if (item === undefined || to < 0 || to >= items.length) return ticks;
  return given(ticks, items, anchor, to, ticks.has(item));
}
