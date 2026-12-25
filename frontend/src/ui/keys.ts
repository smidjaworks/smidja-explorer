import { takeFocus } from "./focus";
// Keys shared by the components: the arrow keys, Home and End moving the
// focus among the stops of a list (tabs, a menu, the icon picker), the one
// step held at the ends (Table, the icon picker, the grid of files), the keys an
// input method keeps, and the keys of something that floats staying in it, Escape closing it.
// The elements on the page are the list, so nothing is kept in state.

export type Axis = "horizontal" | "vertical";

/** The stop a key leads to among `count` from `at`; undefined for a key that does not move. */
export type Step = (key: string, at: number, count: number) => number | undefined;

/** `at` moved `by`, held within the `count` places: never before the first or past the last. */
export const clampStep = (at: number, by: number, count: number): number => Math.max(0, Math.min(count - 1, at + by));

function direction(key: string, axis: Axis): number {
  const back = axis === "horizontal" ? "ArrowLeft" : "ArrowUp";
  const forward = axis === "horizontal" ? "ArrowRight" : "ArrowDown";
  if (key === forward) return 1;
  return key === back ? -1 : 0;
}

/** The step of a strip or a list: the arrows of the axis by one, wrapping at both ends; Home and End. */
export function wrapping(axis: Axis): Step {
  return (key, at, count) => {
    if (key === "Home") return 0;
    if (key === "End") return count - 1;
    const by = direction(key, axis);
    return by === 0 ? undefined : (at + by + count) % count;
  };
}

/** Whether the key asks for a menu on what holds the focus (a table's row, a tab): the menu key, or Shift+F10. */
export const asksMenu = (e: KeyboardEvent): boolean => e.key === "ContextMenu" || (e.shiftKey && e.key === "F10");

/**
 * Whether an input method (Japanese, Chinese) is composing, so the key is
 * its own: Enter takes the conversion, Escape drops it, and neither is the
 * field's or, going no further, the screen's. Every field that acts on Enter
 * asks this first.
 */
export function keepComposing(event: KeyboardEvent): boolean {
  if (event.isComposing) event.stopPropagation();
  return event.isComposing;
}

/** Call from onKeyDown of the container. It acts only when the key was pressed on one of the stops. */
export function moveFocus(event: KeyboardEvent, selector: string, step: Step): void {
  const { currentTarget, target } = event;
  if (!(currentTarget instanceof HTMLElement) || !(target instanceof HTMLElement)) return;
  const stops = Array.from(currentTarget.querySelectorAll<HTMLElement>(selector));
  const at = stops.indexOf(target);
  if (at < 0) return;
  const to = step(event.key, at, stops.length);
  if (to === undefined) return;
  event.preventDefault();
  takeFocus(stops[to]);
}

/**
 * The keys of something that floats (Menu, Popover, IconPicker): Escape
 * calls `close` and goes no further; every other key goes no further either,
 * so the window's keys (Delete, letters, Ctrl+A) do not act under it. Without
 * `close`, Escape goes on to whoever closes it. True when the key closed it.
 */
export function keepKeys(event: KeyboardEvent, close: (() => void) | undefined): boolean {
  if (event.key !== "Escape") {
    event.stopPropagation();
    return false;
  }
  if (!close) return false;
  event.stopPropagation();
  event.preventDefault();
  close();
  return true;
}

/** Enter and Space on a control inside a row or a tile press it and go no further, so what holds it does not open. */
export function keepPress(event: KeyboardEvent): void {
  if (event.key === "Enter" || event.key === " ") event.stopPropagation();
}
