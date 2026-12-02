// Who has the keyboard. A screen laid over the browser (the viewer, the
// settings) takes it while it is open; a question in a dialog takes it from
// everything under it.

import type { RefObject } from "preact";
import { useEffect } from "preact/hooks";
import { open as helpOpen } from "../keyhelp";
import { isTyping } from "../keymap";
import { stepByKey } from "../tilesize";
import { openModals } from "../ui/Dialog";
import { useTakeFocus } from "../ui/focus";
import { useWindowKey } from "../ui/windowKey";
import { looking } from "../viewer";

/**
 * A question is asked: a dialog other than the keyboard help is on the
 * page. Every dialog counts itself while it is open (`useModal`), so none
 * can be left out.
 */
export const questionAsked = (): boolean => openModals.value > (helpOpen.value ? 1 : 0);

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
 * A key a tool tab with a grid of pictures leaves alone: something nearer
 * used it, a question is open, or it goes into a text. Ctrl+ and Ctrl- step
 * the size of the tiles here, and are then used too.
 */
export const notForTab = (event: KeyboardEvent): boolean =>
  event.defaultPrevented || questionOpen() || isTyping(event.target) || stepByKey(event);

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
