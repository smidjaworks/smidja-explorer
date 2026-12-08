// The UI's calls to Go: navigation.
// Only the files of this folder talk to Go (ADR 0019).

import { ListingProgress as ListingEvent, WalkProgress as WalkEvent } from "../../bindings/events";
import type { DirNode, ListingStatus, Location, Roots, WalkStatus } from "../../bindings/reflib/internal/api/models";
import * as NavService from "../../bindings/reflib/internal/app/feature/browse/navservice";
import type { Stoppable } from "./core";
import { on } from "./internal";

export const roots = (): Promise<Roots> => NavService.Roots();
export const openPath = (path: string): Stoppable<Location> => NavService.Open(path);
export const openDir = (dir: number): Stoppable<Location> => NavService.OpenDir(dir);
/** The id of the folder at a full path, read as opening it would. */
export const dirAt = async (path: string): Promise<number> => (await NavService.Open(path)).dir.id;
/** A folder as the library holds it, without reading the disk: during a long first listing, what is written so far. */
export const stored = (dir: number): Promise<Location> => NavService.Stored(dir);
/** Calls back while a long listing of a folder is written, with how many files it has so far. Returns the function that stops it. */
export const onListing = (fn: (status: ListingStatus) => void): (() => void) => on(ListingEvent, fn);
/** Walks everything below a folder outside the library, for its expanded view; walk.progress says how far. */
export const walk = (dir: number): Promise<void> => NavService.Walk(dir);
/** Stops the walk of a folder; what it found stays stored. */
export const stopWalk = (dir: number): Promise<void> => NavService.StopWalk(dir);
/** Calls back while a folder is walked for its expanded view, and once when the walk is done. Returns the function that stops it. */
export const onWalk = (fn: (status: WalkStatus) => void): (() => void) => on(WalkEvent, fn);
/** The subfolders of a folder, read from the disk: what the tree shows below it. */
export const children = (dir: number): Promise<DirNode[]> => NavService.Children(dir).then((d) => d ?? []);
/** Shows a folder in Explorer. */
export const revealDir = (dir: number): Promise<void> => NavService.Reveal(dir);
