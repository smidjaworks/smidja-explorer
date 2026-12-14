import type { RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";

/** A ref for an element and whether it is narrower than `width` px, measured before the first paint and whenever it resizes; false until it is measured. */
export function useNarrow<T extends HTMLElement>(width: number): [RefObject<T | null>, boolean] {
  const ref = useRef<T>(null);
  const [narrow, setNarrow] = useState(false);
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return undefined;
    const measure = (): void => {
      if (el.clientWidth > 0) setNarrow(el.clientWidth < width);
    };
    measure();
    if (typeof ResizeObserver === "undefined") return undefined;
    const watch = new ResizeObserver(measure);
    watch.observe(el);
    return () => watch.disconnect();
  }, [width]);
  return [ref, narrow];
}

/** A ref for an element and its width in px, measured before the first paint and whenever it resizes; 0 until it is measured. */
export function useWidth<T extends HTMLElement>(): [RefObject<T | null>, number] {
  const ref = useRef<T>(null);
  const [width, setWidth] = useState(0);
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return undefined;
    const measure = (): void => {
      if (el.clientWidth > 0) setWidth(el.clientWidth);
    };
    measure();
    if (typeof ResizeObserver === "undefined") return undefined;
    const watch = new ResizeObserver(measure);
    watch.observe(el);
    return () => watch.disconnect();
  }, []);
  return [ref, width];
}

/** Whether the window is at least `width` CSS px wide: the media query a stylesheet's breakpoint writes, followed as it changes; false where there is no window to ask. */
export function useWindowFrom(width: number): boolean {
  const query = `(min-width: ${width}px)`;
  const ask = (): boolean => typeof window.matchMedia === "function" && window.matchMedia(query).matches;
  const [from, setFrom] = useState(ask);
  useLayoutEffect(() => {
    if (typeof window.matchMedia !== "function") return undefined;
    const media = window.matchMedia(query);
    const follow = (): void => setFrom(media.matches);
    follow();
    media.addEventListener("change", follow);
    return () => media.removeEventListener("change", follow);
  }, [query]);
  return from;
}
