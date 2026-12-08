// Points on screen: where something that floats (a menu) goes so that all
// of it is on screen, where a click was, the middle of a tile, the half of a
// box a pointer is in.

export interface Point {
  x: number;
  y: number;
}

export interface Size {
  width: number;
  height: number;
}

/** The least room left between a floating thing and the edge of the window, in px. */
export const MARGIN = 8;

function along(at: number, length: number, room: number): number {
  const most = room - length - MARGIN;
  return Math.max(MARGIN, Math.min(at, most));
}

/**
 * The top left corner for a box of `size` asked for at `at` (the pointer), in
 * a window of `room`: at the pointer where it fits, else moved up and left
 * until it does. A box larger than the window starts at the margin.
 */
export function placeInside(at: Point, size: Size, room: Size): Point {
  return { x: along(at.x, size.width, room.width), y: along(at.y, size.height, room.height) };
}

/** The gap between a control and what opens under it: the space-1 token. */
export const UNDER_GAP = 4;

/**
 * Where something that opens under a control goes (a popover, a menu): under its box, at its start or its end
 * edge, `UNDER_GAP` below (board 101); the top left of the window without one.
 */
export function under(el: Element | null | undefined, align: "start" | "end" = "start"): Point {
  const r = el?.getBoundingClientRect();
  if (!r) return { x: 0, y: 0 };
  return { x: align === "end" ? r.right : r.left, y: r.bottom + UNDER_GAP };
}

/** Where a mouse event happened, such as the right click that asks for a menu. */
export const pointOf = (e: Pick<MouseEvent, "clientX" | "clientY">): Point => ({ x: e.clientX, y: e.clientY });

/**
 * Where a menu asked for by `e` opens: at the pointer for a right click, under
 * the element it was asked on for the menu key or Shift+F10 (whose event has no
 * point), `UNDER_GAP` below it.
 */
export function menuPointOf(e: MouseEvent, on: EventTarget | null = e.target): Point {
  if (e.clientX !== 0 || e.clientY !== 0) return pointOf(e);
  return under(on instanceof Element ? on : null);
}

/** The box of an element on screen, as getBoundingClientRect gives it. */
export interface Box {
  left: number;
  top: number;
  width: number;
  height: number;
}

/** Which side of the middle of `box` `at` lies on along an axis: -1 before it (left for x, above for y), 1 past it, 0 on it. */
export function sideOfMiddle(box: Box, at: Point, axis: "x" | "y"): -1 | 0 | 1 {
  const middle = axis === "x" ? box.left + box.width / 2 : box.top + box.height / 2;
  if (at[axis] < middle) return -1;
  return at[axis] > middle ? 1 : 0;
}

/** The middle of an element on screen, where its menu opens from the keyboard (a table's row, a tab). */
export function centreOf(el: Element): Point {
  const r = el.getBoundingClientRect();
  return { x: r.left + r.width / 2, y: r.top + r.height / 2 };
}

/** The middle of the element inside `grid` that `selector` finds, while it is drawn; undefined when it is not. */
export function middleOf(grid: EventTarget | null, selector: string): Point | undefined {
  const el = grid instanceof Element ? grid.querySelector(selector) : null;
  return el ? centreOf(el) : undefined;
}
