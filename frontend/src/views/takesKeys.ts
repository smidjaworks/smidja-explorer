// Who has the keyboard. A screen laid over the browser (the viewer, the
// settings) takes it while it is open; a question in a dialog takes it from
// everything under it.

import type { RefObject } from "preact";
import { useEffect } from "preact/hooks";
import { open as helpOpen } from "../keyhelp";
import { asking as closingAsks } from "../closing";
import { asking } from "../deleting";
import { asking as removingCopies } from "../duplicates";
import { ending } from "../renaming";
import { asking as reviewAsks } from "../reviewAnswers";
import * as tagging from "../tagging";
import * as tagman from "../tagmanager";
import * as transfers from "../transfers";
import { useTakeFocus } from "../ui/focus";
import { useWindowKey } from "../ui/windowKey";

/** A transfer's dialog is open: its progress, or the question about a taken name. */
const transferOpen = (): boolean =>
  transfers.asking.value !== undefined ||
  (transfers.current.value !== undefined && transfers.shown.value === transfers.current.value.id);

/** A question is asked: before deleting or about a new ending, before moving the copies of a duplicate, before a review answer of many files, the tag editor, a tag's description, the tag manager's, a transfer's dialog, or closing's and quitting's. */
export const questionAsked = (): boolean =>
  asking.value !== null ||
  removingCopies.value ||
  reviewAsks.value !== null ||
  closingAsks.value !== null ||
  ending.value !== null ||
  tagging.editing.value !== null ||
  tagging.describing.value !== null ||
  tagman.asking() ||
  transferOpen();

/** A dialog is open and has the keys: a question, or the keyboard help. */
export const questionOpen = (): boolean => questionAsked() || helpOpen.value;

/** A field with text in it: Escape there is the field's, not the screen's. */
const holdsText = (target: EventTarget | null): boolean =>
  (target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) && target.value !== "";

/**
 * The keys of a tool shown over the browser (the settings, the tag
 * manager): Escape goes back with `close`, unless something nearer used it,
 * it was pressed in a field with text in it, or a question is open.
 */
export const escapeCloses =
  (close: () => void) =>
  (event: KeyboardEvent): void => {
    if (event.defaultPrevented || event.key !== "Escape" || questionOpen() || holdsText(event.target)) return;
    event.preventDefault();
    close();
  };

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
  useWindowKey(onKey);
  useEffect(() => {
    opened?.();
  }, []);
  return root;
}
