// Where a menu opens for a press that carries no pointer: at the middle of
// the element that has the focus, which a pressed button has.

import type { Point } from "../ui";

/** The middle of the focused element on screen; the window's top left when nothing has the focus. */
export function focusPoint(): Point {
  const el = document.activeElement;
  if (!(el instanceof HTMLElement) || el === document.body) return { x: 0, y: 0 };
  const r = el.getBoundingClientRect();
  return { x: r.left + r.width / 2, y: r.top + r.height / 2 };
}
