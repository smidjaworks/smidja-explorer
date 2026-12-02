// Where a list floats under a field, one way for every field that has one
// (the tag field, the search field, the viewer's zoom): on Floating
// passThrough at the field's foot, under its left edge, and under the
// error or hint that floats under it (Field below="float") while it shows
// one, so the two never meet.

import { useLayoutEffect, useState } from "preact/hooks";
import type { RefObject } from "preact";
import type { Point } from "../ui";

/** The gap between the field, or its floating message, and the list. */
const GAP = 4;

/** The foot of a field's box: under its left edge, below its floating message when it shows one. */
export function footOf(el: HTMLElement | null): Point {
  if (!el) return { x: 0, y: 0 };
  const box = el.getBoundingClientRect();
  const said = el.querySelector(".ap-field__error, .ap-field__hint")?.getBoundingClientRect();
  return { x: box.left, y: Math.max(box.bottom, said?.bottom ?? 0) + GAP };
}

/** The foot of the field in box, measured after each drawing, so a message that has just appeared moves the list at once. */
export function useFoot(box: RefObject<HTMLElement | null>): Point {
  const [foot, setFoot] = useState<Point>({ x: 0, y: 0 });
  useLayoutEffect(() => {
    const next = footOf(box.current);
    if (next.x !== foot.x || next.y !== foot.y) setFoot(next);
  });
  return foot;
}
