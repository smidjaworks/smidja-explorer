// Who has the keyboard. A screen laid over the browser (the viewer, the
// settings) takes it while it is open; a question in a dialog takes it from
// everything under it.

import type { RefObject } from "preact";
import { useEffect } from "preact/hooks";
import { open as helpOpen } from "../keyhelp";
import { asking as closingAsks } from "../closing";
import { making } from "../collections";
import { resultShown } from "../folderimport";
import { asking } from "../deleting";
import { asking as licenceAsks } from "../licenceask";
import { removing as removingModel, switching as switchingModel } from "../models";
import { move as modelsMove } from "../modelsfolder";
import { asking as removingCopies, binning as binningCopy } from "../duplicates";
import { asked as removingMissing } from "../missing";
import { ending } from "../renaming";
import { saving } from "../savedviews";
import * as tagging from "../tagging";
import * as transfers from "../transfers";
import { useTakeFocus } from "../ui/focus";
import { useWindowKey } from "../ui/windowKey";
import { looking } from "../viewer";

/** A transfer's dialog is open: its progress, or the question about a taken name. */
const transferOpen = (): boolean =>
  transfers.asking.value !== undefined ||
  (transfers.current.value !== undefined && transfers.shown.value === transfers.current.value.id);

/** A question is asked: before deleting or about a new ending, before moving the copies of a duplicate or removing missing files, the tag editor, a tag's description, an import's result, a transfer's dialog, or closing's and quitting's. */
export const questionAsked = (): boolean =>
  asking.value !== null ||
  removingCopies.value ||
  binningCopy.value !== 0 ||
  removingMissing.value ||
  closingAsks.value !== null ||
  ending.value !== null ||
  tagging.editing.value !== null ||
  tagging.describing.value !== null ||
  making.value !== null ||
  saving.value !== null ||
  (resultShown() && !looking()) ||
  transferOpen() ||
  modelQuestion();

/** A question of the model screens: the licences, a switch, a removal, or a move of the models folder. */
const modelQuestion = (): boolean =>
  licenceAsks.value !== null ||
  switchingModel.value !== null ||
  removingModel.value !== "" ||
  (modelsMove.value !== null && !modelsMove.value.moving);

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
 * `opened` runs once, after the focus moves. While the look-only viewer
 * lies over a screen (board 57) the keys are the viewer's: only the one
 * that says `over` hears them.
 */
export function useTakesKeys(
  onKey: (event: KeyboardEvent) => void,
  opened?: () => void,
  over = false,
): RefObject<HTMLDivElement | null> {
  const root = useTakeFocus<HTMLDivElement>();
  useWindowKey((event) => {
    if (over || !looking()) onKey(event);
  });
  useEffect(() => {
    opened?.();
  }, []);
  return root;
}
