import type { RefObject } from "preact";
import { useEffect, useRef } from "preact/hooks";

// Every focus the page moves by itself goes through `takeFocus`. A window
// out of sight for a check (REFLIB_BACKGROUND, docs/build.md) must never
// come forward: after a press, which UI Automation's Invoke is too, a focus
// moved by the page has the web view take the system's foreground, and the
// owner's typing then lands in the app, in the field just focused. So a
// window out of sight moves no focus at all, focused or not: once the web
// view has taken the foreground, the page counts as focused.

let outOfSight = false;

/** Says whether the window is out of sight for a check: from then on the page moves no focus. */
export function setOutOfSight(on: boolean): void {
  outOfSight = on;
}

/** Whether the page may move the focus: always, except in a window out of sight. */
export function mayTakeFocus(): boolean {
  return !outOfSight;
}

/** Moves the focus to `el` (without scrolling when asked), unless the page may not now; reports whether it did. */
export function takeFocus(el: HTMLElement | null | undefined, options?: FocusOptions): boolean {
  if (!el || !mayTakeFocus()) return false;
  el.focus(options);
  return true;
}

/** Focuses a text field and selects its text, unless the page may not move the focus now (`select` focuses too). */
export function takeFocusSelected(input: HTMLInputElement | null | undefined): void {
  if (takeFocus(input)) input?.select();
}

/** Opens a dialog as a modal; in a window out of sight, without the browser moving the focus into it. */
export function showModalQuietly(dialog: HTMLDialogElement): void {
  if (mayTakeFocus()) {
    dialog.showModal();
    return;
  }
  // An inert dialog takes no focus as it opens; it answers again at once.
  dialog.inert = true;
  dialog.showModal();
  dialog.inert = false;
}

/** Closes a modal; in a window out of sight, the focus inside it is let go first, so the browser gives none back. */
export function closeQuietly(dialog: HTMLDialogElement): void {
  const now = document.activeElement;
  if (!mayTakeFocus() && now instanceof HTMLElement && dialog.contains(now)) now.blur();
  dialog.close();
}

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
    takeFocus(target?.(el) ?? el);
    return () => {
      if (lostWith(el) && before instanceof HTMLElement && before.isConnected) takeFocus(before);
    };
  }, []);
  return ref;
}
