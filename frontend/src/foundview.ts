// How the results of find similar, the palette and the look-alikes are
// drawn (board 115, D7): as the grid's tiles or as cards. One choice for the
// three, kept for the session, as they share the grid and its size (board 66).

import { signal } from "@preact/signals";

/** The ways the results are drawn: tiles, or cards with the facts in words. */
export type FoundView = "grid" | "cards";

export const foundViews: readonly FoundView[] = ["grid", "cards"];

/** How the results are drawn now; the grid until the owner picks Cards. */
export const foundView = signal<FoundView>("grid");

/** Draws the results this way from now on, in every result screen. */
export function setFoundView(view: FoundView): void {
  foundView.value = view;
}
