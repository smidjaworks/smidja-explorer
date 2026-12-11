// The headings of the sidebar fold (boards 34, 36, 40, 65 and 153): Pinned, Collections, Saved views, To sort out,
// In the pictures, Library folders, Medium, sites, batches, This PC and the tags. Each fold is kept in the settings.

import * as api from "./api";
import * as problem from "./problem";
import * as boot from "./boot";

/** A heading of the sidebar that folds. */
export type Heading =
  | "pins"
  | "collections"
  | "views"
  | "work"
  | "pictures"
  | "extensions"
  | "library"
  | "medium"
  | "pc"
  | "tags"
  | "sites"
  | "batches";

/** The folded headings with one turned: folded if it was open, open if it was folded. */
export function toggled(folded: readonly string[], heading: Heading): string[] {
  return folded.includes(heading) ? folded.filter((h) => h !== heading) : [...folded, heading];
}

/** The headings folded now; none until the settings have been read. */
const foldedNow = (): readonly string[] => boot.info.value?.settings?.folded ?? [];

/** Whether a heading is folded. */
export const isFolded = (heading: Heading): boolean => foldedNow().includes(heading);

/** Folds or opens a heading at once, and keeps it; a failure to keep it shows as the window's problem. */
export const toggle = (heading: Heading): Promise<void> => keep(toggled(foldedNow(), heading));

/** Folds or opens a heading as asked (Settings › Sidebar, board 103): the same value as its heading's fold. */
export function setFolded(heading: Heading, folded: boolean): Promise<void> {
  return isFolded(heading) === folded ? Promise.resolve() : toggle(heading);
}

/** Shows the folded headings at once and keeps them. */
async function keep(next: string[]): Promise<void> {
  const held = boot.info.value;
  if (!held) return;
  boot.info.value = { ...held, settings: { ...held.settings, folded: next } };
  await problem.attempt(async () => {
    await api.saveFolded(next);
  });
}
