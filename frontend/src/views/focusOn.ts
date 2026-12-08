// The find field of a tool tab, focused when the tab asks (Ctrl+K).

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
