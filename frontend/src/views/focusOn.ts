// The find field of a tool tab, focused when the tab asks (Ctrl+K), and
// the tab's list, focused when it is drawn and nothing else has the keys.

import type { ReadonlySignal } from "@preact/signals";
import type { RefObject } from "preact";
import { useEffect, useRef } from "preact/hooks";
import { takeFocus } from "../ui/focus";

/** The last request of each count that a field took. */
const taken = new WeakMap<ReadonlySignal<number>, number>();

/** Whether the count went up since a field last took the focus for it: a request is taken once, not by every field drawn after it. */
function take(asked: ReadonlySignal<number>): boolean {
  const now = asked.value;
  if (now === (taken.get(asked) ?? 0)) return false;
  taken.set(asked, now);
  return true;
}

/**
 * Focuses the input inside the element the returned ref is on when `asked`
 * goes up (Batches, Descriptions), or as it is drawn when it went up just
 * before, as when Reading gives way to the list (Ctrl+F).
 */
export function useFocusOn(asked: ReadonlySignal<number>): RefObject<HTMLDivElement | null> {
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (take(asked)) takeFocus(box.current?.querySelector("input"));
  }, [asked.value]);
  return box;
}

/**
 * Focuses what `selector` finds inside the box, once, when what it returns
 * is first called with the element there: the list of a tab that was just
 * drawn, or drawn again as another view. Only while the focus is nowhere or
 * on the tab itself: a field or a button keeps it.
 */
export function useListFocus(box: RefObject<HTMLElement | null>, selector: string): () => void {
  const done = useRef(false);
  return () => {
    const el = done.current ? null : box.current?.querySelector<HTMLElement>(selector);
    if (!el) return;
    done.current = true;
    const now = document.activeElement;
    if (now === null || now === document.body || now.classList.contains("tagman"))
      takeFocus(el, { preventScroll: true });
  };
}
