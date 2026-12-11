// F6 and Shift+F6 in the browser (the rest of B4): the focus goes round
// the folder tree, the files and the toolbar, as in Explorer. Each part is
// found by the class its view gives it; in each the focus lands where Tab
// would: the tree's one tab stop (the open folder's tree first), the list
// of files, the address field (or, over a collection, the toolbar's first
// control that can be used).

import { takeFocus } from "./ui/focus";

/** The parts F6 goes round, in its order. */
export type Pane = "tree" | "files" | "toolbar";
export const PANES: readonly Pane[] = ["tree", "files", "toolbar"];

/** The element each part is drawn in. */
const BOX: Readonly<Record<Pane, string>> = { tree: ".sidebar", files: ".main", toolbar: ".toolbar" };

/** The part the focus is in now; null when it is in none of them. */
export function paneOf(el: Element | null): Pane | null {
  return PANES.find((p) => (el?.closest(BOX[p]) ?? null) !== null) ?? null;
}

/** The tree's tab stop: in the tree that holds the open folder, else the first tree. */
function treeStop(root: ParentNode): HTMLElement | null {
  const stops = [...root.querySelectorAll<HTMLElement>('.sidebar [role="tree"] [role="treeitem"][tabindex="0"]')];
  return stops.find((el) => el.closest('[role="tree"]')?.querySelector('[aria-current="page"]')) ?? stops[0] ?? null;
}

/** The toolbar's place: the address field, else its first control that is on. */
function toolbarStop(root: ParentNode): HTMLElement | null {
  return (
    root.querySelector<HTMLElement>(".toolbar__address input") ??
    root.querySelector<HTMLElement>(".toolbar button:not(:disabled), .toolbar input")
  );
}

/** Where the focus lands in a part. */
export function stopIn(pane: Pane, root: ParentNode = document): HTMLElement | null {
  if (pane === "tree") return treeStop(root);
  if (pane === "files") return root.querySelector<HTMLElement>('.main .files [tabindex="0"]');
  return toolbarStop(root);
}

/** The part after (or before) the one the focus is in, passing over a part with nowhere to land. */
export function nextPane(from: Pane | null, step: 1 | -1, root: ParentNode = document): Pane | null {
  const at = from === null ? (step === 1 ? -1 : 0) : PANES.indexOf(from);
  for (let i = 1; i <= PANES.length; i++) {
    const pane = PANES[(at + step * i + PANES.length * 2) % PANES.length];
    if (pane && stopIn(pane, root)) return pane;
  }
  return null;
}

/** F6 (step 1) or Shift+F6 (step -1): the focus to the next part, which it returns; null when it went nowhere. */
export function cycle(step: 1 | -1): Pane | null {
  const to = nextPane(paneOf(document.activeElement), step);
  return to && takeFocus(stopIn(to)) ? to : null;
}
