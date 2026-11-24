// Who has the keyboard. A screen laid over the browser (the viewer, the
// settings) takes it while it is open; a question in a dialog takes it from
// everything under it.

import type { RefObject } from "preact";
import { useEffect } from "preact/hooks";
import { asking } from "../deleting";
import { ending } from "../renaming";
import * as tagging from "../tagging";
import * as transfers from "../transfers";
import { useTakeFocus } from "../ui/focus";

/** A transfer's dialog is open: its progress, or the question about a taken name. */
const transferOpen = (): boolean =>
  transfers.asking.value !== undefined ||
  (transfers.current.value !== undefined && transfers.shown.value === transfers.current.value.id);

/** A dialog is open: the question before deleting or about a new ending, the tag editor, a tag's description, or a transfer's. */
export const questionOpen = (): boolean =>
  asking.value !== null ||
  ending.value !== null ||
  tagging.editing.value !== null ||
  tagging.describing.value !== null ||
  transferOpen();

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
