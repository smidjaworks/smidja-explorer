// Parts several menus share: undo's three entries at the top (board 42),
// the submenu "Add to a collection ›" (board 41), and the submenu "Photo
// tagger ›" of library folders (board 48).

import type * as api from "../api";
import * as coll from "../collections";
import { run, type CommandId } from "../commands";
import * as photo from "../photorules";
import { formatNumber, t } from "../i18n";
import type { MenuEntry } from "../ui";
import * as undo from "../undo";
import "../tabcommands";
import { nameOf } from "./Collections";
import { commandItem } from "./commandLines";
import { redoEntry, undoEntry } from "./stepText";
import { lastPart } from "../folderpath";

/** What undo's entries run. */
export type UndoCommand = "undo" | "redo" | "history";

/** The command of every tab each entry is (commands.ts). */
const UNDO: Readonly<Record<UndoCommand, CommandId<"tabs">>> = {
  undo: "edit.undo",
  redo: "edit.redo",
  history: "tab.history",
};

/** "Undo: …" (Ctrl Z), "Redo: …" (Ctrl Y) and "Show history"; greyed as "Nothing to undo" while there is none, so the menu does not jump. */
function undoLines(): MenuEntry<UndoCommand>[] {
  const h = undo.history.value;
  return [
    { ...commandItem("tabs", UNDO.undo, { label: undoEntry(h) }), value: "undo" },
    { ...commandItem("tabs", UNDO.redo, { label: redoEntry(h) }), value: "redo" },
    { ...commandItem("tabs", UNDO.history, { label: t("undo.menu.history"), hint: false }), value: "history" },
  ];
}

/** Undo's lines first in a menu, a line under them: the tag menu. */
export const undoItems = (): MenuEntry<UndoCommand>[] => [...undoLines(), "-"];

/** Undo's lines last in a menu, a line over them: the empty area's menu (board 169). */
export const undoLast = (): MenuEntry<UndoCommand>[] => ["-", ...undoLines()];

/** Whether a menu's choice is one of undo's. */
export const isUndoCommand = (value: string): value is UndoCommand => Object.hasOwn(UNDO, value);

/** Runs one of undo's entries. */
export function runUndo(command: UndoCommand): void {
  run("tabs", UNDO[command]);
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
  if (first) void photo.set({ dirs: dirs.map((d) => d.id), name: lastPart(first.path) }, modeOf(pick));
}
