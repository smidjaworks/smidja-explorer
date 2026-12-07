// Ctrl K over a list with a find (board 50): the tab's command asks for the
// field, and the list's find takes the focus. One tab is in front at a
// time, so one find is drawn to take it.

import { signal } from "@preact/signals";

/** Goes up each time the find of the list in front is asked for. */
export const findWanted = signal(0);

/** Asks the find of the list in front for the focus. */
export function wantFind(): void {
  findWanted.value++;
}
