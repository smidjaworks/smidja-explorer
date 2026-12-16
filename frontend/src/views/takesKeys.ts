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
import { covering } from "../viewer";

/**
 * A question is asked: a dialog other than the keyboard help is on the
 * page. Every dialog counts itself while it is open (`useModal`), so none
 * can be left out.
 */
export const questionAsked = (): boolean => openModals.value > (helpOpen.value ? 1 : 0);

/** A dialog is open and has the keys: a question, or the keyboard help. */
export const questionOpen = (): boolean => questionAsked() || helpOpen.value;

/** Enter or Space on a button: it presses the button, whatever the screen's keys do elsewhere. */
export const pressesButton = (event: KeyboardEvent): boolean =>
  (event.key === "Enter" || event.key === " ") && event.target instanceof HTMLButtonElement;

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
 * Escape on a tab that picks several items (ADR 0060): the first unpicks,
 * `unpick` saying whether anything was picked; the next goes back.
 */
export const unpickOrClose = (unpick: () => boolean, close: () => void) => (): void => {
  if (!unpick()) close();
};

/** How a tool tab takes its keys (toolKeys). */
export interface ToolKeys {
  /** Escape: goes back, or first undoes what the tab holds (a selection). */
  close: () => void;
  /** The tab's own keys, once Escape and the guards have let the key through. */
  act?: (event: KeyboardEvent) => void;
  /** The tab shows a grid of pictures: Ctrl+ and Ctrl- step the size of its tiles. */
  tiles?: boolean;
  /** A key the tab takes even from a field: Ctrl+K into its find. */
  inField?: (event: KeyboardEvent) => boolean;
}

/**
 * The keys of a tool tab, in one order for every tab: Escape first (see
 * escapeCloses), then the guards (something nearer used the key, a question
 * is open, the key goes into a text), then Ctrl+ and Ctrl- on a grid of
 * tiles, then the tab's own keys.
 */
export function toolKeys({ close, act, tiles = false, inField }: ToolKeys): (event: KeyboardEvent) => void {
  const escape = escapeCloses(close);
  return (event) => {
    escape(event);
    if (event.defaultPrevented || questionOpen()) return;
    if (isTyping(event.target) && !inField?.(event)) return;
    if (tiles && stepByKey(event)) return;
    act?.(event);
  };
}

/**
 * Focuses the element the returned ref is put on and listens to the
 * window's keys with `onKey` while it is mounted; the focus goes back after.
 * `opened` runs once, after the focus moves. While the look-only viewer
 * lies over a screen (board 57) the keys are the viewer's: only the one
 * that says `over` hears them; the same while a sequence's film does.
 */
export function useTakesKeys(
  onKey: (event: KeyboardEvent) => void,
  opened?: () => void,
  over = false,
): RefObject<HTMLDivElement | null> {
  const root = useTakeFocus<HTMLDivElement>();
  useWindowKey((event) => {
    if (over || !covering()) onKey(event);
  });
  useEffect(() => {
    opened?.();
  }, []);
  return root;
}
