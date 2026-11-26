// The ticks of the review screen (board 4, ADR 0045 §7): which files of a
// group Confirm and Reject act on, and which new names are picked
// together. Pure: sets in, sets out. A suggestion's files start ticked, an
// unsure item's not; a file that stays in its group keeps its tick when the
// group is read again, and one new to it takes its kind's start.

import type { ReviewKind } from "./api";

/** What is ticked: files by ID, or new names by key. */
export type Ticks<T> = ReadonlySet<T>;

/** Whether the files of a group of this kind start ticked: a suggestion's do, nothing else's. */
export const startsTicked = (kind: ReviewKind): boolean => kind === "suggested";

/** The ticks of a group shown for the first time. */
export const initial = (kind: ReviewKind, files: readonly number[]): Ticks<number> =>
  new Set(startsTicked(kind) ? files : []);

/** The ticks after the group was read again: a file seen before keeps its tick, a new one takes the kind's start. */
export function carried(
  kind: ReviewKind,
  ticks: Ticks<number>,
  before: readonly number[],
  files: readonly number[],
): Ticks<number> {
  const seen = new Set(before);
  return new Set(files.filter((f) => (seen.has(f) ? ticks.has(f) : startsTicked(kind))));
}

/** Ticks one item, or unticks it. */
export function toggle<T>(ticks: Ticks<T>, item: T): Ticks<T> {
  const next = new Set(ticks);
  if (!next.delete(item)) next.add(item);
  return next;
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
