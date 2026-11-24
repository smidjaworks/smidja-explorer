// The only module that talks to Go (ADR 0019). Screens import from here,
// never from the generated bindings or from @wailsio/runtime.

import { Events } from "@wailsio/runtime";
import * as AppService from "../bindings/reflib/internal/app/appservice";
import * as NavService from "../bindings/reflib/internal/app/navservice";
import * as LibraryService from "../bindings/reflib/internal/app/libraryservice";
import { WorkerState as WorkerStateEvent } from "../bindings/events";
import type {
  BootInfo,
  DirNode,
  FileDetail,
  FileRow,
  Filter,
  Location,
  Roots,
  WorkerState,
} from "../bindings/reflib/internal/api/models";

export type { BootInfo, DirNode, FileDetail, FileRow, Location, Roots, WorkerState };

export { toApiError, type ApiError, type ErrorValues } from "./apiError";

export const boot = (): Promise<BootInfo> => AppService.Boot();
export const diagnostics = (): Promise<string> => AppService.Diagnostics();

/** Calls back on every worker.state event. Returns the function that stops it. */
export function onWorkerState(fn: (state: WorkerState) => void): () => void {
  return Events.On(WorkerStateEvent, (event) => fn(event.data));
}

// ---- navigation ----

export const roots = (): Promise<Roots> => NavService.Roots();
export const openPath = (path: string): Promise<Location> => NavService.Open(path);
export const openDir = (dir: number): Promise<Location> => NavService.OpenDir(dir);
/** The subfolders of a folder, read from the disk: what the tree shows below it. */
export const children = (dir: number): Promise<DirNode[]> => NavService.Children(dir).then((d) => d ?? []);
/** Shows a folder in Explorer. */
export const revealDir = (dir: number): Promise<void> => NavService.Reveal(dir);

// ---- files ----

export type SortKey = "created" | "modified" | "name" | "size";

const noFilter: Filter = {
  missing: false,
  text: "",
  semantic: false,
  dirs: [],
  recursive: false,
  allTags: [],
  anyTags: [],
  noTags: [],
  tagStates: [],
  needsReview: false,
  kinds: [],
  site: "",
  batch: 0,
  similarTo: 0,
  sort: "created",
  ascending: false,
};

/** The IDs of a folder's files, in order. Rows are fetched for what is on screen. */
export async function filesIn(dir: number, sort: SortKey, ascending: boolean): Promise<number[]> {
  const res = await LibraryService.Query({ ...noFilter, dirs: [dir], sort, ascending });
  return res.ids ?? [];
}

export const rows = (ids: number[]): Promise<FileRow[]> => LibraryService.Rows(ids).then((r) => r ?? []);
/** Shows a file in Explorer. */
export const reveal = (id: number): Promise<void> => LibraryService.Reveal(id);
/** Opens a file with the program Windows has for its type. */
export const openExternal = (id: number): Promise<void> => LibraryService.OpenExternal(id);
/** Puts the paths of files and folders on the clipboard, one per line. */
export const copyPaths = (files: number[], dirs: number[]): Promise<void> => LibraryService.CopyPaths(files, dirs);
/** Everything about one file: the viewer reads its note here. */
export const detail = (id: number): Promise<FileDetail> => LibraryService.Detail(id);
/** Stores the note of a file. An empty text removes it. */
export const setNote = (id: number, note: string): Promise<void> => LibraryService.SetNote(id, note);
