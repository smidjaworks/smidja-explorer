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
  FileRow,
  Filter,
  Location,
  Roots,
  WorkerState,
} from "../bindings/reflib/internal/api/models";

export type { BootInfo, DirNode, FileRow, Location, Roots, WorkerState };

/** The values an error's sentence needs: a path, a name, a count. */
export type ErrorValues = Readonly<Record<string, string | number>>;

/**
 * What a rejected call carries: the Go side's APIError. `code` is what a
 * screen branches on; `reason` says exactly what went wrong and, with
 * `values`, gives the sentence from the catalogue; `message` is the English
 * sentence, shown when the catalogue does not know the reason.
 */
export interface ApiError {
  code: string;
  reason?: string;
  message: string;
  values?: ErrorValues;
}

function isErrorValues(value: unknown): value is ErrorValues {
  if (typeof value !== "object" || value === null) return false;
  return Object.values(value).every((v) => typeof v === "string" || typeof v === "number");
}

function isApiError(value: unknown): value is ApiError {
  if (typeof value !== "object" || value === null || !("code" in value) || !("message" in value)) return false;
  if ("values" in value && !isErrorValues(value.values)) return false;
  if ("reason" in value && typeof value.reason !== "string") return false;
  return typeof value.code === "string" && typeof value.message === "string";
}

/** Turns whatever a rejected call threw into an ApiError. */
export function toApiError(err: unknown): ApiError {
  const cause: unknown = typeof err === "object" && err !== null && "cause" in err ? err.cause : undefined;
  if (isApiError(cause)) return cause;
  return { code: "internal", message: err instanceof Error ? err.message : String(err) };
}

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
export const reveal = (id: number): Promise<void> => LibraryService.Reveal(id);

/** The address of a file's own bytes. Only for formats the webview can draw. */
export const fileUrl = (id: number): string => `/file/${id}`;
