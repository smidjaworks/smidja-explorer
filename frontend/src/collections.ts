// Favourites and collections (ADR 0046 §2, boards 40 and 41). Go keeps
// them and says when they change (collections.changed); this module holds
// the list and the files in favourites, for the hearts, and runs the
// calls: S and the heart, "Add to a collection", a new collection, a drag
// onto the sidebar, removing, reordering, renaming, moving and deleting.
// Every change is one step of undo, whose toast offers Undo.

import { signal } from "@preact/signals";
import * as api from "./api";
import { errorText } from "./i18n";
import { latest } from "./latest";
import { say } from "./notice";
import { menuState } from "./menus";
import * as s from "./state";
import * as problem from "./problem";
import * as filtering from "./filtering";
import { live } from "./live";

/** Favourites, then the owner's collections in their order. */
export const list = signal<readonly api.Collection[]>([]);
/** The files in favourites, which draw a filled heart. */
export const favourites = signal<ReadonlySet<number>>(new Set());
/** The collections last added to, the newest first: the submenu lists the last two first. */
export const recent = signal<readonly number[]>([]);
/** The collection whose name is a field in the sidebar; 0 for none. */
export const renaming = signal(0);
/** The collection row a drag of files is over: it is drawn as the current one; 0 for none. */
export const dropOn = signal(0);
/** Where the drop line is while files of a collection in "Your order" are dragged: before the file at that position; null for none. */
export const reorderLine = signal<number | null>(null);

/** The question "New collection": the files it adds and the name typed; null while it is not asked. */
export interface Making {
  files: readonly number[];
  name: string;
  /** Why the name was refused, as the field says it; "" while none. */
  refused: string;
}
export const making = signal<Making | null>(null);

/** The open menu of a collection in the sidebar: where, and which. */
export const { menu, open: openMenu, close: closeMenu } = menuState<{ id: number }>();

/** How many collections the submenu lists first, as the last used. */
export const RECENT = 2;

// ---- pure ----

/** Whether a collection is the one the app makes. */
export const isFavourites = (c: api.Collection): boolean => c.builtin === api.FAVOURITES;

/** The favourites among the collections. */
export const favouritesOf = (all: readonly api.Collection[]): api.Collection | undefined => all.find(isFavourites);

/** The collections in the order the submenu lists them: the last used first, then every other in its order. */
export function pickOrder(all: readonly api.Collection[], used: readonly number[]): api.Collection[] {
  const first = used
    .slice(0, RECENT)
    .map((id) => all.find((c) => c.id === id))
    .filter((c): c is api.Collection => c !== undefined);
  return [...first, ...all.filter((c) => !first.includes(c))];
}

/** The collections used, with this one first. */
export const used = (before: readonly number[], id: number): number[] => [id, ...before.filter((x) => x !== id)];

/** Whether every file is in favourites: S takes them out. */
export const allFavourite = (files: readonly number[], held: ReadonlySet<number>): boolean =>
  files.length > 0 && files.every((f) => held.has(f));

/** The favourites with the files put in, or taken out. */
export function withFavourites(now: ReadonlySet<number>, files: readonly number[], goIn: boolean): Set<number> {
  const next = new Set(now);
  for (const f of files) {
    if (goIn) next.add(f);
    else next.delete(f);
  }
  return next;
}

/** The position files dragged in "Your order" take when dropped on the line before position `line`: those before it count out. */
export function reorderTo(order: readonly number[], moved: readonly number[], line: number): number {
  const out = new Set(moved);
  return order.slice(0, line).filter((id) => !out.has(id)).length;
}

// ---- reading ----

/** The collections the file in the viewer is in, by position: its part "Collections" (board 41). */
export const membership = signal<{ file: number; ids: readonly number[] } | null>(null);

const reads = latest();
const memberReads = latest();

/** Reads the collections a file is in; only the newest answer is taken. */
export function readMembership(file: number): Promise<void> {
  return memberReads.read(
    () => api.collectionsOf(file),
    (ids) => (membership.value = { file, ids }),
    () => undefined,
  );
}

/** Reads the collections and the files in favourites; only the newest answer is taken. */
export function load(): Promise<void> {
  return reads.read(
    async () => {
      const all = await api.collections();
      const fav = favouritesOf(all);
      return { all, fav: fav ? await api.collectionFiles(fav.id) : [] };
    },
    ({ all, fav }) => {
      list.value = all;
      favourites.value = new Set(fav);
    },
    problem.complain,
  );
}

let listening = false;

/** Reads the collections, and again whenever they change; a collection on screen is listed again. */
export function listen(): void {
  void load();
  if (listening) return;
  listening = true;
  api.onCollectionsChanged(() => {
    void load();
    const member = membership.value;
    if (member) void readMembership(member.file);
    if (filtering.filter.value.collection !== 0) void s.relistShown();
  });
}

/** The collection of this ID, if it is still there. */
export const byId = (id: number): api.Collection | undefined => list.value.find((c) => c.id === id);

/** The collection the open tab lists, if any. */
export const shown = (): api.Collection | undefined => byId(filtering.filter.value.collection);

// ---- changes ----

/** Runs a call that changes the collections; a refusal shows as the window's problem. Says whether it went through. */
async function change<T>(call: () => Promise<T>): Promise<T | undefined> {
  try {
    return await call();
  } catch (err) {
    problem.complain(err);
    return undefined;
  } finally {
    void load();
  }
}

/** S and the heart: the files go into favourites, or out when all are in already; the hearts follow at once. */
export async function toggleFavourite(files: readonly number[]): Promise<void> {
  if (files.length === 0) return;
  const before = favourites.value;
  const goIn = !allFavourite(files, before);
  favourites.value = withFavourites(before, files, goIn);
  const now = await change(() => api.toggleFavourites(files));
  if (now === undefined) {
    favourites.value = before;
    return;
  }
  // Taking out is a plain step: undo's toast says it.
  if (now) say({ kind: "added", name: "", favourites: true, added: files.length, already: 0 });
}

/** "Add to a collection", or a drop on its row: the files go to its end; those in it already stay where they are. */
export async function addTo(id: number, files: readonly number[]): Promise<void> {
  const into = byId(id);
  if (!into || files.length === 0) return;
  recent.value = used(recent.value, id);
  const done = await change(() => api.addToCollection(id, files));
  if (!done) return;
  if (isFavourites(into)) favourites.value = withFavourites(favourites.value, files, true);
  say({ kind: "added", name: into.name, favourites: isFavourites(into), ...done });
}

/** "New collection…": asks its name, for these files. */
export function askNew(files: readonly number[]): void {
  making.value = { files, name: "", refused: "" };
}

/** The name typed in the question. */
export function typeName(name: string): void {
  if (making.value) making.value = { ...making.value, name, refused: "" };
}

/** Makes the collection asked for, with its files; a name another has is said under the field. */
export async function make(): Promise<void> {
  const asked = making.value;
  if (!asked) return;
  try {
    const made = await api.createCollection(asked.name, asked.files);
    making.value = null;
    recent.value = used(recent.value, made.id);
  } catch (err) {
    making.value = { ...asked, refused: errorText(api.toApiError(err)) };
  } finally {
    void load();
  }
}

/** Remove from this collection (Delete in its tab, the chip's cross in the viewer): never the file. */
export async function removeFrom(id: number, files: readonly number[]): Promise<void> {
  if (files.length === 0) return;
  const from = byId(id);
  if (from && isFavourites(from)) favourites.value = withFavourites(favourites.value, files, false);
  await change(() => api.removeFromCollection(id, files));
}

/** Puts files of a collection at a position of its order: a drag in "Your order", Move to the start or the end. */
export async function reorder(id: number, files: readonly number[], to: number): Promise<void> {
  if (files.length === 0) return;
  await change(() => api.reorderCollection(id, files, to));
}

/** Gives the collection being renamed another name; an empty name keeps the old. Nothing once its field was closed. */
export async function rename(id: number, name: string): Promise<void> {
  if (renaming.value !== id) return;
  renaming.value = 0;
  const was = byId(id);
  if (!was || name.trim() === "" || name.trim() === was.name) return;
  await change(() => api.renameCollection(id, name.trim()));
}

/** Moves a collection one place up or down; Favourites stays first. */
export async function moveBy(id: number, by: -1 | 1): Promise<void> {
  const at = list.value.findIndex((c) => c.id === id);
  if (at < 1 || at + by < 1 || at + by >= list.value.length) return;
  await change(() => api.moveCollection(id, at + by));
}

/** Moves a collection to position `to` among the owner's own, by a drag or the keys (board 123); Favourites stays first. */
export async function moveTo(id: number, to: number): Promise<void> {
  const at = list.value.findIndex((c) => c.id === id);
  const own = list.value.filter((c) => !isFavourites(c)).length;
  const first = list.value.length - own;
  if (at < first || to < 0 || to >= own || at === to + first) return;
  await change(() => api.moveCollection(id, to + first));
}

/** Deletes a collection, never its files; it does not ask: the toast has Undo. */
export async function remove(id: number): Promise<void> {
  await change(() => api.deleteCollection(id));
}

// Kept up to date with Go (live.ts).
live("collections", { listen, readAgain: () => void load() });
