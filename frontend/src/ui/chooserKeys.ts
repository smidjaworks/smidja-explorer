// The Chooser's keys and its window of rows, pure: the step of a key among
// the rows, the next name that starts with what was typed, and which rows
// are drawn for a scroll position.

import { clampStep } from "./keys";

/** The row a key leads to among `count` from `at` (-1 for none picked), paging by `page`; -1 for a key that does not move, or no rows. */
export function chooserStep(key: string, at: number, count: number, page: number): number {
  if (count <= 0) return -1;
  switch (key) {
    case "ArrowDown":
      return clampStep(at, 1, count);
    case "ArrowUp":
      return clampStep(at, -1, count);
    case "PageDown":
      return clampStep(at, page, count);
    case "PageUp":
      return clampStep(at, -page, count);
    case "Home":
      return 0;
    case "End":
      return count - 1;
    default:
      return -1;
  }
}

/** What was typed on the rows so far, and when its last letter came. */
export interface Typed {
  text: string;
  at: number;
}

/** How long, in ms, a letter still adds to the ones typed before it. */
export const TYPED_FOR_MS = 700;

/** Whether a key is a letter typed on the rows: one character, not Space, with no Ctrl, Alt or the system's key. */
export const isTypedKey = (e: KeyboardEvent): boolean =>
  e.key.length === 1 && e.key !== " " && !e.ctrlKey && !e.altKey && !e.metaKey;

/**
 * The next row whose name starts with what is typed, from the row after `at`
 * for a first letter and from `at` itself while more are added, around the
 * end; -1 for none. `typed` is kept between keys.
 */
export function nextNamed(
  items: readonly { name: string }[],
  at: number,
  typed: Typed,
  letter: string,
  now: number,
): number {
  const text = now - typed.at < TYPED_FOR_MS ? typed.text + letter.toLowerCase() : letter.toLowerCase();
  typed.text = text;
  typed.at = now;
  const from = text.length === 1 ? at + 1 : Math.max(at, 0);
  for (let k = 0; k < items.length; k++) {
    const i = (from + k) % items.length;
    if (items[i]?.name.toLowerCase().startsWith(text)) return i;
  }
  return -1;
}

/** The rows drawn, from `start` up to, not including, `end`, with the step from one row to the next and the gap between them, in px. */
export interface RowWindow {
  start: number;
  end: number;
  step: number;
  gap: number;
}

/** Rows drawn above and below those in view. */
export const OVERSCAN = 6;

/**
 * Which of `count` rows are drawn for a list scrolled to `top` and `height`
 * tall: those in view and OVERSCAN around them. Every row while the list has
 * not been measured (no step or no height yet). The window never starts past
 * the last screenful, so a list that became shorter still draws its end.
 */
export function rowWindow(count: number, step: number, gap: number, top: number, height: number): RowWindow {
  if (step <= 0 || height <= 0) return { start: 0, end: count, step: 0, gap: 0 };
  const inView = Math.ceil(height / step);
  const last = Math.max(count - inView - OVERSCAN, 0);
  const start = Math.min(Math.max(Math.floor(top / step) - OVERSCAN, 0), last);
  const end = Math.min(Math.max(Math.ceil((top + height) / step) + OVERSCAN, start + inView), count);
  return { start, end, step, gap };
}
