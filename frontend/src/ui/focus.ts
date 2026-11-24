import type { RefObject } from "preact";
import { useEffect, useRef } from "preact/hooks";

/** Whether the focus has nowhere to be but the page, or is still inside `el`. */
function lostWith(el: HTMLElement): boolean {
  const now = document.activeElement;
  return now === null || now === document.body || el.contains(now);
}

/**
 * Moves the focus into the element the returned ref is put on when it
 * appears (to what `target` picks inside it, or else the element itself),
 * and gives it back to what had it before when the element goes, unless
 * something else has taken it since. With `take` false it does nothing.
 */
export function useTakeFocus<T extends HTMLElement>(
  take = true,
  target?: (el: T) => HTMLElement | null,
): RefObject<T | null> {
  const ref = useRef<T>(null);
  useEffect(() => {
    const el = ref.current;
    if (!take || !el) return;
    const before = document.activeElement;
    (target?.(el) ?? el).focus();
    return () => {
      if (lostWith(el) && before instanceof HTMLElement && before.isConnected) before.focus();
    };
  }, []);
  return ref;
}
