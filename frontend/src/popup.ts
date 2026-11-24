// Where something that floats (a menu) goes so that all of it is on screen. Pure.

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
