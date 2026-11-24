// Who has the keyboard. A screen laid over the browser (the viewer, the
// settings) takes it while it is open; a question in a dialog takes it from
// everything under it.

import type { RefObject } from "preact";
import { useEffect } from "preact/hooks";
import { asking } from "../deleting";
import { ending } from "../renaming";
import * as tagging from "../tagging";
import { useTakeFocus } from "../ui/focus";

/** A dialog is open: the question before deleting or about a new ending, the tag editor, or a tag's description. */
export const questionOpen = (): boolean =>
  asking.value !== null || ending.value !== null || tagging.editing.value !== null || tagging.describing.value !== null;

/**
 * Focuses the element the returned ref is put on and listens to the
 * window's keys with `onKey` while it is mounted; the focus goes back after.
 * `opened` runs once, after the focus moves.
 */
export function useTakesKeys(
  onKey: (event: KeyboardEvent) => void,
  opened?: () => void,
): RefObject<HTMLDivElement | null> {
  const root = useTakeFocus<HTMLDivElement>();
  useEffect(() => {
    window.addEventListener("keydown", onKey);
    opened?.();
    return () => window.removeEventListener("keydown", onKey);
  }, []);
  return root;
}
