import type { ComponentChildren, JSX } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { placeInside, type Point } from "./place";
import { usePressOutside } from "./pressOutside";

export interface FloatingProps {
  /** Where it was asked for: the pointer, or under the control that opened it. */
  at: Point;
  /** Which edge lines up with at: its start (default) or its end, such as a menu under a button at the right. */
  align?: "start" | "end";
  /** It opens above at, its foot on it: over a control at the window's foot, such as the status bar's. */
  above?: boolean;
  /** A press, or a right click, outside it; the parent takes it away. */
  onClose: () => void;
  /** No layer over the window: a press outside also reaches what it was on, and one on what holds it (the field a list floats under) does not close it. */
  passThrough?: boolean;
  /** As wide as this, in px, what it holds filling it: the field a list floats under (board 37). Leave out to be as wide as what it holds. */
  width?: number;
  children: ComponentChildren;
}

export interface PlacedProps {
  at: Point;
  align: "start" | "end";
  above: boolean;
  width: number | undefined;
  children: ComponentChildren;
}

/** Puts its children at a point, moved as far as needed to be on screen whole; again whenever they grow or shrink, such as a list found as one types. */
function Placed({ at, align, above, width, children }: PlacedProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const [corner, setCorner] = useState<Point>(at);
  useLayoutEffect(() => {
    const el = box.current!;
    const place = (): void => {
      const size = el.getBoundingClientRect();
      const start = { x: align === "end" ? at.x - size.width : at.x, y: above ? at.y - size.height : at.y };
      setCorner(placeInside(start, size, { width: window.innerWidth, height: window.innerHeight }));
    };
    place();
    if (typeof ResizeObserver === "undefined") return undefined;
    const watch = new ResizeObserver(place);
    watch.observe(el);
    return () => watch.disconnect();
  }, [at.x, at.y, align, above, width]);
  const wide = width === undefined ? {} : { width: `${width}px` };
  return (
    <div
      class={width === undefined ? "overlay__box" : "overlay__box overlay__box--fill"}
      ref={box}
      style={{ left: `${corner.x}px`, top: `${corner.y}px`, ...wide }}
    >
      {children}
    </div>
  );
}

/** A key pressed in what floats is its own: it goes no further, so the window's keys do not act under it. */
const holdKey = (event: KeyboardEvent): void => event.stopPropagation();

/**
 * What floats over everything at a point, such as a right click's Menu or a
 * Popover: moved to be on screen whole; a press, or a right click, outside it
 * calls onClose; keys pressed in it stay in it. With passThrough there is no
 * layer over the window: the press outside also reaches what it was on, and a
 * press on what holds it (the field a list floats under) leaves it open.
 * Layout only.
 */
export function Floating({
  at,
  align = "start",
  above = false,
  onClose,
  passThrough = false,
  width,
  children,
}: FloatingProps): JSX.Element {
  const layer = useRef<HTMLDivElement>(null);
  usePressOutside(() => layer.current?.parentElement, passThrough, onClose);
  const outside = (event: MouseEvent): void => {
    if (passThrough || event.target !== event.currentTarget) return;
    event.preventDefault();
    onClose();
  };
  return (
    <div
      class={passThrough ? "overlay overlay--through" : "overlay"}
      ref={layer}
      onMouseDown={outside}
      onContextMenu={outside}
      onKeyDown={holdKey}
    >
      <Placed at={at} align={align} above={above} width={width}>
        {children}
      </Placed>
    </div>
  );
}
