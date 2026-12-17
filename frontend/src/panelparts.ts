// The parts of the viewer's panel as Settings › Viewer sets them (board
// 102): their order, which are hidden, and their folds, the one value the
// viewer and the settings share. A hidden part that a key needs (T, with
// Tags hidden) is shown for that file only, open.

import { signal } from "@preact/signals";
import type * as api from "./api";
import { arranged, hiddenOf, movedAmongShown, shownAgain } from "./arranged";
import * as meta from "./metadata";

/** The panel's parts in board 88's order, the default, with board 149's Location after Metadata, board 117's Sequence and board 258's Files in this group after Source and board 147's Faces after Tags. */
export const PARTS = [
  "file",
  "view",
  "metadata",
  "location",
  "description",
  "source",
  "sequence",
  "group",
  "tags",
  "faces",
  "collections",
  "colours",
  "note",
] as const;
export type Part = (typeof PARTS)[number];

/** The parts in the owner's order. */
export const order = (): Part[] => arranged(meta.panel.value.order ?? [], PARTS);

/** The parts hidden, in the order of the default. */
export const hidden = (): Part[] => hiddenOf(meta.panel.value.hidden ?? [], PARTS);

/** The part a key showed for the file shown, though it is hidden; null for none. */
export const revealed = signal<Part | null>(null);

/** Whether the viewer draws a part: not hidden, or shown for this file by a key. */
export const drawn = (part: Part): boolean => !hidden().includes(part) || revealed.value === part;

/** The parts the viewer draws, in order. */
export const drawnParts = (): Part[] => order().filter(drawn);

/** Whether a part is open at first: its fold, the one the viewer keeps. */
export const isOpen = (part: Part): boolean => meta.isOpen(part);

/** Sets whether a part is open at first. */
export const setOpen = (part: Part, open: boolean): void => meta.setOpen(part, open);

/** Moves a part to a position among those shown (Settings › Viewer's list). */
export function move(part: Part, to: number): void {
  meta.change({ order: movedAmongShown(order(), hidden(), part, to) });
}

/** Hides a part: it is not drawn. */
export function hide(part: Part): void {
  if (!hidden().includes(part)) meta.change({ order: order(), hidden: [...hidden(), part] });
}

/** Shows a hidden part again, at the end of the list. */
export function show(part: Part): void {
  meta.change(shownAgain(order(), hidden(), part));
}

/** A key needs a part (T, Tags): a hidden one shows for the file shown; the setting stays. Says whether it is drawn only now. */
export function reveal(part: Part): boolean {
  if (!hidden().includes(part) || revealed.value === part) return false;
  revealed.value = part;
  return true;
}

/** Back to the defaults (rule 7): the order, the folds and the hidden parts, and the navigator shown; no step of undo. */
export function reset(): void {
  const first = meta.defaultPanel();
  const patch: Partial<api.Panel> = { navigator: true, order: [], hidden: [], extensions: [] };
  for (const p of PARTS) patch[p] = first[p];
  meta.change(patch);
}
