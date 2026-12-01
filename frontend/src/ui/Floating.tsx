import type { ComponentChildren, JSX } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { placeInside, type Point } from "./place";

export interface FloatingProps {
  /** Where it was asked for: the pointer, or under the control that opened it. */
  at: Point;
  /** Which edge lines up with at: its start (default) or its end, such as a menu under a button at the right. */
  align?: "start" | "end";
  /** A press, or a right click, outside it; the parent takes it away. */
  onClose: () => void;
  children: ComponentChildren;
}

export interface PlacedProps {
  at: Point;
  align: "start" | "end";
  children: ComponentChildren;
}

/** Puts its children at a point, moved as far as needed to be on screen whole. */
function Placed({ at, align, children }: PlacedProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const [corner, setCorner] = useState<Point>(at);
  useLayoutEffect(() => {
    const size = box.current!.getBoundingClientRect();
    const start = align === "end" ? { x: at.x - size.width, y: at.y } : at;
    setCorner(placeInside(start, size, { width: window.innerWidth, height: window.innerHeight }));
  }, [at, align]);
  return (
    <div class="overlay__box" ref={box} style={{ left: `${corner.x}px`, top: `${corner.y}px` }}>
      {children}
    </div>
  );
}

/** A key pressed in what floats is its own: it goes no further, so the window's keys do not act under it. */
const holdKey = (event: KeyboardEvent): void => event.stopPropagation();

/**
 * What floats over everything at a point, such as a right click's Menu or a
 * Popover: moved to be on screen whole; a press, or a right click, outside it
 * calls onClose; keys pressed in it stay in it. Layout only.
 */
export function Floating({ at, align = "start", onClose, children }: FloatingProps): JSX.Element {
  const outside = (event: MouseEvent): void => {
    if (event.target !== event.currentTarget) return;
    event.preventDefault();
    onClose();
  };
  return (
    <div class="overlay" onMouseDown={outside} onContextMenu={outside} onKeyDown={holdKey}>
      <Placed at={at} align={align}>
        {children}
      </Placed>
    </div>
  );
}
