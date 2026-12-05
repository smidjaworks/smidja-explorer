// How the open folder is drawn, and where its list stands. Each folder
// keeps the view it was given for the session; a folder never seen takes the
// view chosen last. The list reports how far down it is (`scrolled`), so the
// place can be found again; `startTop` is where a list that comes on screen
// starts. state.ts says which folder is on screen (`enter`, `follow`).

import { batch, signal } from "@preact/signals";

export type ViewMode = "grid" | "cards" | "list" | "details";

/** How the open folder is drawn. Each folder keeps its own for the session. */
export const view = signal<ViewMode>("grid");
/** Where the list on screen starts, in px from its top: 0, or where it was left when coming back. */
export const startTop = signal(0);

const views = new Map<number, ViewMode>(); // the view each folder was last given
let lastView: ViewMode = "grid"; // a folder never seen takes the view chosen last
let shown: number | null = null; // the folder on screen, which a view is chosen for
let scrollTop = 0; // of the list on screen, as the grid reports it

/** A folder comes on screen, or none: it is drawn the way it was last given. */
export function enter(dir: number | null): void {
  shown = dir;
  view.value = (dir === null ? undefined : views.get(dir)) ?? lastView;
}

/** The folder on screen was read again: a view chosen from now on is its. */
export function follow(dir: number): void {
  shown = dir;
}

/** The open folder is drawn this way from now on, and so is every folder not seen yet. */
export function setView(mode: ViewMode): void {
  if (shown !== null) views.set(shown, mode);
  lastView = mode;
  // The same list drawn another way has other heights: the old scroll position means nothing in it.
  batch(() => {
    startTop.value = 0;
    view.value = mode;
  });
}

/** The grid tells how far down it is, so the place can be found again when coming back. */
export function scrolled(top: number): void {
  scrollTop = top;
}

/** How far down the list on screen is. */
export const scrolledTo = (): number => scrollTop;

/** The list that comes on screen starts here, and is there until it reports otherwise. */
export function startAt(top: number): void {
  startTop.value = top;
  scrollTop = top;
}
