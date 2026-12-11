// The sidebar's sections in the owner's order, and those hidden (board
// 103): set in Settings › Sidebar and from a heading's menu in the
// sidebar. In the pictures (board 153) is by default right after To sort
// out; a stored order without it takes it there. Extensions (board 223)
// comes after In the pictures; a stored order without it takes it at its
// default place (arranged.ts). Each is kept with a call of its own, as the folds are.

import * as api from "./api";
import * as rows from "./itemorder";
import { arranged, canMove, hiddenOf, movedAmongShown, movedBy, shownAgain } from "./arranged";
import type * as folds from "./folds";
import * as problem from "./problem";
import * as boot from "./boot";

/** The sections in the default order. */
export const SECTIONS = [
  "pins",
  "collections",
  "views",
  "work",
  "pictures",
  "extensions",
  "library",
  "medium",
  "sites",
  "batches",
  "pc",
  "tags",
] as const satisfies readonly folds.Heading[];
export type Section = (typeof SECTIONS)[number];

/** A stored order from before In the pictures, with it put right after To sort out (board 153). */
export function withPictures(stored: readonly string[]): string[] {
  const work = stored.indexOf("work");
  if (stored.includes("pictures") || work < 0) return [...stored];
  return [...stored.slice(0, work + 1), "pictures", ...stored.slice(work + 1)];
}

/** The sections in the owner's order. */
export const order = (): Section[] => arranged(withPictures(boot.info.value?.settings?.sidebarOrder ?? []), SECTIONS);

/** The sections hidden, in the default's order. */
export const hidden = (): Section[] => hiddenOf(boot.info.value?.settings?.sidebarHidden ?? [], SECTIONS);

/** The sections the sidebar draws, in order. */
export const shown = (): Section[] => order().filter((k) => !hidden().includes(k));

/** Puts the order and the hidden sections into the settings shown at once, then keeps each that changed. */
async function keep(next: { order?: readonly Section[]; hidden?: readonly Section[] }): Promise<void> {
  const held = boot.info.value;
  if (!held) return;
  const patch: Partial<api.Settings> = {};
  if (next.order) patch.sidebarOrder = [...next.order];
  if (next.hidden) patch.sidebarHidden = [...next.hidden];
  boot.info.value = { ...held, settings: { ...held.settings, ...patch } };
  await problem.attempt(async () => {
    if (next.order) await api.saveSidebarOrder(next.order);
    if (next.hidden) await api.saveSidebarHidden(next.hidden);
  });
}

/** Moves a section to a position among those shown (Settings › Sidebar's list). */
export const moveTo = (key: Section, to: number): Promise<void> =>
  keep({ order: movedAmongShown(order(), hidden(), key, to) });

/** The sections not among `drawn`: hidden, or with nothing to draw now. */
const notIn = (drawn: readonly Section[]): Section[] => order().filter((k) => !drawn.includes(k));

/** Moves a section one place up or down among those drawn (the heading's menu); the others keep their places. */
export const moveBy = (key: Section, by: -1 | 1, drawn: readonly Section[] = shown()): Promise<void> =>
  keep({ order: movedBy(order(), notIn(drawn), key, by) });

/** Whether a section can move one place up or down among those drawn. */
export const canMoveBy = (key: Section, by: -1 | 1, drawn: readonly Section[] = shown()): boolean =>
  canMove(order(), notIn(drawn), key, by);

/** Hides a section: it is not drawn. */
export function hide(key: Section): Promise<void> {
  return hidden().includes(key) ? Promise.resolve() : keep({ hidden: [...hidden(), key] });
}

/** Shows a hidden section again, at the end of the order. */
export const show = (key: Section): Promise<void> => keep(shownAgain(order(), hidden(), key));

/** Back to the defaults (rule 6): today's order, every section shown, every fold open, the rows inside them in their default order (board 123); no step of undo. */
export async function reset(): Promise<void> {
  await keep({ order: [], hidden: [] });
  await rows.resetSidebar();
  const held = boot.info.value;
  if (!held || (held.settings.folded ?? []).length === 0) return;
  boot.info.value = { ...held, settings: { ...held.settings, folded: [] } };
  await problem.attempt(() => api.saveFolded([]));
}
