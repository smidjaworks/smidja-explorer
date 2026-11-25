// The pointer on the viewer's stage (board 35): Ctrl and the wheel zoom
// around the pointer, the wheel pans (Shift and the wheel sideways), a drag
// pans while the picture is larger than the stage, a double-click goes
// between Fit and 100% at the point clicked. The arithmetic is in zoom.ts.

import { useRef } from "preact/hooks";
import * as v from "../viewer";
import * as vz from "../viewzoom";
import type { Point } from "../zoom";

export interface StagePointer {
  /** The picture is larger than the stage: a drag pans it. */
  pans: boolean;
  handlers: {
    onWheel: (event: WheelEvent) => void;
    onPointerDown: (event: PointerEvent) => void;
    onPointerMove: (event: PointerEvent) => void;
    onPointerUp: (event: PointerEvent) => void;
    onPointerCancel: (event: PointerEvent) => void;
    onDblClick: (event: MouseEvent) => void;
  };
}

/** Where the pointer is from the centre of the element the event is on. */
function fromCentre(event: MouseEvent): Point {
  const el = event.currentTarget;
  if (!(el instanceof Element)) return { x: 0, y: 0 };
  const box = el.getBoundingClientRect();
  return { x: event.clientX - box.left - box.width / 2, y: event.clientY - box.top - box.height / 2 };
}

/** The wheel: with Ctrl it zooms around the pointer; without, it pans, Shift sideways. */
function onWheel(event: WheelEvent): void {
  const picture = v.picture();
  if (!picture) return;
  event.preventDefault();
  if (event.ctrlKey) return vz.wheel(picture, event.deltaY, fromCentre(event));
  const sideways = event.shiftKey && event.deltaX === 0;
  vz.panBy(picture, sideways ? { x: -event.deltaY, y: 0 } : { x: -event.deltaX, y: -event.deltaY });
}

function onDblClick(event: MouseEvent): void {
  const picture = v.picture();
  if (picture) vz.toggleFull(picture, fromCentre(event));
}

/** The handlers of the stage, and whether a drag pans now. */
export function usePointer(): StagePointer {
  const last = useRef<Point | null>(null);
  const picture = v.picture();
  const pans = picture !== null && vz.larger(picture);
  const end = (event: PointerEvent): void => {
    last.current = null;
    if (event.currentTarget instanceof Element) event.currentTarget.releasePointerCapture(event.pointerId);
  };
  const onPointerDown = (event: PointerEvent): void => {
    if (!pans || event.button !== 0 || !(event.currentTarget instanceof Element)) return;
    event.currentTarget.setPointerCapture(event.pointerId);
    last.current = { x: event.clientX, y: event.clientY };
  };
  const onPointerMove = (event: PointerEvent): void => {
    const from = last.current;
    const now = v.picture();
    if (!from || !now) return;
    last.current = { x: event.clientX, y: event.clientY };
    vz.panBy(now, { x: event.clientX - from.x, y: event.clientY - from.y });
  };
  return {
    pans,
    handlers: { onWheel, onPointerDown, onPointerMove, onPointerUp: end, onPointerCancel: end, onDblClick },
  };
}
