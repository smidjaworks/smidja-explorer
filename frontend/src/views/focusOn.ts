// The find field of a tool tab, focused when the tab asks (Ctrl+K), and
// the tab's list, focused when it is drawn and nothing else has the keys.

import type { RefObject } from "preact";
import { useEffect, useRef } from "preact/hooks";
import { takeFocus } from "../ui/focus";

/** Focuses the input inside the element the returned ref is on whenever `focus` goes up (Batches, Descriptions). */
export function useFocusOn(focus: number): RefObject<HTMLDivElement | null> {
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (focus > 0) takeFocus(box.current?.querySelector("input"));
  }, [focus]);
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
