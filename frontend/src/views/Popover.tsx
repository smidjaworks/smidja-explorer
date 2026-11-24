// What floats at the pointer over everything, such as a right click's menu.
// A press anywhere else closes it.

import type { ComponentChildren, JSX } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { placeInside, type Point } from "../popup";

export interface PlacedProps {
  /** Where it was asked for: the pointer. */
  at: Point;
  children: ComponentChildren;
}

export interface PopoverProps extends PlacedProps {
  /** A press outside it; the parent takes it away. */
  onClose: () => void;
}

/** Puts its children at a point, moved as far as needed to be on screen whole. */
function Placed({ at, children }: PlacedProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const [corner, setCorner] = useState<Point>(at);
  useLayoutEffect(() => {
    const size = box.current!.getBoundingClientRect();
    setCorner(placeInside(at, size, { width: window.innerWidth, height: window.innerHeight }));
  }, [at]);
  return (
    <div class="overlay__box" ref={box} style={{ left: `${corner.x}px`, top: `${corner.y}px` }}>
      {children}
    </div>
  );
}

/** Its children over everything at a point; a press, or a right click, outside them calls onClose. */
export function Popover({ at, onClose, children }: PopoverProps): JSX.Element {
  const outside = (event: MouseEvent): void => {
    if (event.target !== event.currentTarget) return;
    event.preventDefault();
    onClose();
  };
  return (
    <div class="overlay" onMouseDown={outside} onContextMenu={outside}>
      <Placed at={at}>{children}</Placed>
    </div>
  );
}
