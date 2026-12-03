// Parts several menus share: undo's three entries at the top (board 42),
// the submenu "Add to a collection ›" (board 41), and the submenu "Photo
// tagger ›" of library folders (board 48).

import * as api from "../api";
import * as coll from "../collections";
import * as photo from "../photorules";
import { formatNumber, t } from "../i18n";
import type { MenuEntry } from "../ui";
import * as undo from "../undo";
import { openHistory } from "../tabs";
import { nameOf } from "./Collections";
import { redoEntry, undoEntry } from "./stepText";

/** What undo's entries run. */
export type UndoCommand = "undo" | "redo" | "history";

/** "Undo: …" (Ctrl Z), "Redo: …" (Ctrl Y) and "Show history"; greyed as "Nothing to undo" while there is none, so the menu does not jump. */
export function undoItems(): MenuEntry<UndoCommand>[] {
  const h = undo.history.value;
  return [
    { value: "undo", label: undoEntry(h), hint: t("key.undo"), disabled: !undo.next(h, true) },
    { value: "redo", label: redoEntry(h), hint: t("key.redo"), disabled: !undo.next(h, false) },
    { value: "history", label: t("undo.menu.history") },
    "-",
  ];
}

/** Whether a menu's choice is one of undo's. */
export const isUndoCommand = (value: string): value is UndoCommand =>
  value === "undo" || value === "redo" || value === "history";

/** Runs one of undo's entries. */
export function runUndo(command: UndoCommand): void {
  if (command === "undo") void undo.undo();
  else if (command === "redo") void undo.redo();
  else openHistory();
}

/** A collection picked in the submenu, by its ID, or a new one. */
export type CollectionPick = `collection.${number}` | "collection.new";

/** The ID a pick names; undefined for "New collection…" or another value. */
export function pickedId(value: string): number | undefined {
  const m = /^collection\.(\d+)$/.exec(value);
  return m ? Number(m[1]) : undefined;
}

/** One collection as an entry, with its count as hint. */
const pickItem = (c: api.Collection): MenuEntry<CollectionPick> => ({
  value: `collection.${c.id}`,
  label: nameOf(c),
  hint: formatNumber(c.files),
});

/** The submenu's entries: the last two used first, then every other collection with its count, then "New collection…". */
export function collectionPicks(): MenuEntry<CollectionPick>[] {
  const all = coll.pickOrder(coll.list.value, coll.recent.value);
  const first = Math.min(coll.recent.value.filter((id) => coll.byId(id)).length, coll.RECENT);
  const line: MenuEntry<CollectionPick>[] = ["-"];
  const head = all.slice(0, first).map(pickItem);
  const rest = all.slice(first).map(pickItem);
  return [
    ...head,
    ...(head.length > 0 ? line : []),
    ...rest,
    ...(rest.length > 0 ? line : []),
    { value: "collection.new", label: t("action.newCollection") },
  ];
}

/** "Add to a collection ›" with its submenu, greyed while nothing is chosen. */
export function collectionSubmenu(disabled: boolean): MenuEntry<CollectionPick> {
  return { label: t("action.addToCollection"), items: collectionPicks(), disabled };
}

// ---- the photo tagger's rule (board 48) ----

/** A rule picked in "Photo tagger ›": as found, always or never. */
export type PhotoPick = "photo.found" | "photo.always" | "photo.never";

const photoPicks: readonly PhotoPick[] = ["photo.found", "photo.always", "photo.never"];

/** Whether a menu's choice is one of "Photo tagger ›". */
export const isPhotoPick = (value: string): value is PhotoPick => photoPicks.some((p) => p === value);

/** The mode a pick sets. */
const modeOf = (pick: PhotoPick): api.RoleMode =>
  pick === "photo.always" ? "always" : pick === "photo.never" ? "never" : "";

/** "Photo tagger ›" on library folders: As found, Always, Never, the rule in force ticked (the role, not the model, is named). */
export function photoSubmenu<V extends string>(paths: readonly string[]): MenuEntry<V | PhotoPick> {
  const now = photo.modeOf(paths);
  return {
    label: t("photo.menu"),
    items: photoPicks.map((p) => ({ value: p, label: t(`photo.menu.${p}`), checked: modeOf(p) === now })),
  };
}

/** Sets the rule picked on the folders. */
export function runPhotoPick(pick: PhotoPick, dirs: readonly api.DirNode[]): void {
  const first = dirs[0];
  if (first) void photo.set({ dirs: dirs.map((d) => d.id), name: photo.folderName(first.path) }, modeOf(pick));
}
