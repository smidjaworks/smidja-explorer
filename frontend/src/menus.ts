// An open menu at the pointer: what it is on and where, or null while it is
// closed. One for each menu a screen opens (a tag's, a pin's, a batch's...).

import { signal, type Signal } from "@preact/signals";
import type { Point } from "./ui";

/** A menu that opens at a point on something (`T`), and closes. */
export interface MenuState<T extends object> {
  /** The open menu: what it is on, and where; null while it is closed. */
  readonly menu: Signal<(T & { at: Point }) | null>;
  /** Opens the menu on `on` at `at`, in place of the one open. */
  open: (on: T, at: Point) => void;
  close: () => void;
}

/** A new menu, closed. */
export function menuState<T extends object>(): MenuState<T> {
  const menu = signal<(T & { at: Point }) | null>(null);
  return {
    menu,
    open: (on, at) => {
      menu.value = { ...on, at };
    },
    close: () => {
      menu.value = null;
    },
  };
}
