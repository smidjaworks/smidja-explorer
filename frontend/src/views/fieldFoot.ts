// Where a list floats under a field, one way for every field that has one
// (the tag field, the search field, the viewer's zoom): on Floating
// passThrough at the field's foot, under its left edge, and under the
// error or hint that floats under it (Field below="float") while it shows
// one, so the two never meet; as wide as the field where the board draws
// it so (the search field, board 37; the tag field, board 49).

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

/** Where a list floats under a field, and the field's width. */
export interface Foot {
  at: Point;
  width: number;
}

/** The foot of the field in box and its width, measured after each drawing, so a message that has just appeared moves the list at once. */
export function useFoot(box: RefObject<HTMLElement | null>): Foot {
  const [foot, setFoot] = useState<Foot>({ at: { x: 0, y: 0 }, width: 0 });
  useLayoutEffect(() => {
    const at = footOf(box.current);
    const width = box.current?.getBoundingClientRect().width ?? 0;
    if (at.x !== foot.at.x || at.y !== foot.at.y || width !== foot.width) setFoot({ at, width });
  });
  return foot;
}
