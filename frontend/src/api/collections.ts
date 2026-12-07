// The UI's calls to Go: saved views, favourites and collections (ADR 0046 §1, §2, boards 40 and 41).
// Only the files of this folder talk to Go (ADR 0019).

import {
  CollectionsChanged as CollectionsChangedEvent,
  ViewsChanged as ViewsChangedEvent,
} from "../../bindings/events";
import type {
  AddResult,
  Collection,
  SavedQuery as SavedQueryDTO,
  View as ViewDTO,
} from "../../bindings/reflib/internal/api/models";
import * as CollectionService from "../../bindings/reflib/internal/app/feature/browse/collectionservice";
import * as ViewService from "../../bindings/reflib/internal/app/feature/browse/viewservice";
import { on } from "./internal";

// Every change is one step of undo; Go sends views.changed or
// collections.changed, and undo.changed, after it.

/** A collection as the sidebar draws it: Favourites has no name, and `builtin` "favourites". */
export type { Collection };
/** How many files an add put in, and how many were in already. */
export type { AddResult };
/** The code of the collection the app makes. */
export const FAVOURITES = "favourites";

/** Favourites, then the owner's collections in their order. */
export const collections = (): Promise<Collection[]> => CollectionService.Collections().then((c) => c ?? []);
/** Makes a collection at the end with these files in it. */
export const createCollection = (name: string, files: readonly number[]): Promise<Collection> =>
  CollectionService.Create(name, [...files]);
export const renameCollection = (id: number, name: string): Promise<void> => CollectionService.Rename(id, name);
export const moveCollection = (id: number, to: number): Promise<void> => CollectionService.Move(id, to);
/** Removes a collection, never its files. */
export const deleteCollection = (id: number): Promise<void> => CollectionService.Delete(id);
/** Puts files at the end of a collection; one in it already keeps its place. */
export const addToCollection = (id: number, files: readonly number[]): Promise<AddResult> =>
  CollectionService.Add(id, [...files]);
/** Takes files out of a collection, never off the disk; says how many went. */
export const removeFromCollection = (id: number, files: readonly number[]): Promise<number> =>
  CollectionService.Remove(id, [...files]);
/** Puts files, in the order given, at a position of the collection ("Your order"). */
export const reorderCollection = (id: number, files: readonly number[], to: number): Promise<void> =>
  CollectionService.Reorder(id, [...files], to);
/** A collection's files in the owner's order, missing ones in their place. */
export const collectionFiles = (id: number): Promise<number[]> => CollectionService.Files(id).then((f) => f ?? []);
/** The collections a file is in, by position. */
export const collectionsOf = (file: number): Promise<number[]> => CollectionService.Of(file).then((c) => c ?? []);
/** S: adds the files to favourites, or takes them out when all are in; says whether they are in now. */
export const toggleFavourites = (files: readonly number[]): Promise<boolean> =>
  CollectionService.ToggleFavourites([...files]);
/** Calls back when the collections or what is in them changed. Returns the function that stops it. */
export const onCollectionsChanged = (fn: () => void): (() => void) => on(CollectionsChangedEvent, () => fn());

/** What a saved view keeps: the search line, the scope, the kinds, the order, the view mode and tile size. */
export interface SavedQuery extends Omit<SavedQueryDTO, "kinds" | "order"> {
  kinds: string[];
  /** The keys, "match" among them. */
  order: { key: string; ascending: boolean }[];
}
/** A saved view; `away` says its folder is gone. */
export interface SavedView extends Omit<ViewDTO, "query"> {
  query: SavedQuery;
}
/** A view as it is saved: its folder by the library's row, 0 for the whole library. */
export interface ViewInput {
  name: string;
  query: SavedQuery;
  dir: number;
}
const viewOf = (v: ViewDTO): SavedView => ({
  ...v,
  query: { ...v.query, kinds: v.query.kinds ?? [], order: v.query.order ?? [] },
});
/** The saved views in the owner's order. */
export const savedViews = (): Promise<SavedView[]> => ViewService.Views().then((v) => (v ?? []).map(viewOf));
export const saveView = (v: ViewInput): Promise<SavedView> => ViewService.Save(v).then(viewOf);
/** Writes a view again: "Save changes", or Rename. */
export const updateView = (id: number, v: ViewInput): Promise<void> => ViewService.Update(id, v);
export const moveView = (id: number, to: number): Promise<void> => ViewService.Move(id, to);
export const deleteView = (id: number): Promise<void> => ViewService.Delete(id);
/** Calls back when the saved views changed. Returns the function that stops it. */
export const onViewsChanged = (fn: () => void): (() => void) => on(ViewsChangedEvent, () => fn());
