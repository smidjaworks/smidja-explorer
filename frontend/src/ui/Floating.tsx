import type { ComponentChildren, JSX, RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { placeInside, type Point } from "./place";

export interface FloatingProps {
  /** Where it was asked for: the pointer, or under the control that opened it. */
  at: Point;
  /** Which edge lines up with at: its start (default) or its end, such as a menu under a button at the right. */
  align?: "start" | "end";
  /** A press, or a right click, outside it; the parent takes it away. */
  onClose: () => void;
  /** No layer over the window: a press outside also reaches what it was on, and one on what holds it (the field a list floats under) does not close it. */
  passThrough?: boolean;
  children: ComponentChildren;
}

export interface PlacedProps {
  at: Point;
  align: "start" | "end";
  children: ComponentChildren;
}

/** Puts its children at a point, moved as far as needed to be on screen whole; again whenever they grow or shrink, such as a list found as one types. */
function Placed({ at, align, children }: PlacedProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const [corner, setCorner] = useState<Point>(at);
  useLayoutEffect(() => {
    const el = box.current!;
    const place = (): void => {
      const size = el.getBoundingClientRect();
      const start = align === "end" ? { x: at.x - size.width, y: at.y } : at;
      setCorner(placeInside(start, size, { width: window.innerWidth, height: window.innerHeight }));
    };
    place();
    if (typeof ResizeObserver === "undefined") return undefined;
    const watch = new ResizeObserver(place);
    watch.observe(el);
    return () => watch.disconnect();
  }, [at, align]);
  return (
    <div class="overlay__box" ref={box} style={{ left: `${corner.x}px`, top: `${corner.y}px` }}>
      {children}
    </div>
  );
}

/** A key pressed in what floats is its own: it goes no further, so the window's keys do not act under it. */
const holdKey = (event: KeyboardEvent): void => event.stopPropagation();

/** With `on`, calls onClose on a press or a right click outside the element and what holds it, and lets the press go on. */
function usePressOutside(el: RefObject<HTMLElement | null>, on: boolean, onClose: () => void): void {
  const close = useRef(onClose);
  close.current = onClose;
  useLayoutEffect(() => {
    if (!on) return undefined;
    const press = (event: MouseEvent): void => {
      if (event.target instanceof Node && el.current?.parentElement?.contains(event.target)) return;
      close.current();
    };
    window.addEventListener("mousedown", press, true);
    window.addEventListener("contextmenu", press, true);
    return () => {
      window.removeEventListener("mousedown", press, true);
      window.removeEventListener("contextmenu", press, true);
    };
  }, [on]);
}

/**
 * What floats over everything at a point, such as a right click's Menu or a
 * Popover: moved to be on screen whole; a press, or a right click, outside it
 * calls onClose; keys pressed in it stay in it. With passThrough there is no
 * layer over the window: the press outside also reaches what it was on, and a
 * press on what holds it (the field a list floats under) leaves it open.
 * Layout only.
 */
export function Floating({ at, align = "start", onClose, passThrough = false, children }: FloatingProps): JSX.Element {
  const layer = useRef<HTMLDivElement>(null);
  usePressOutside(layer, passThrough, onClose);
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
      <Placed at={at} align={align}>
        {children}
      </Placed>
    </div>
  );
}
