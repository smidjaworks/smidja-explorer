// The UI's calls to Go: the start of the app, About and diagnostics, the worker's state.
// Only the files of this folder talk to Go (ADR 0019).

import { WorkerState as WorkerStateEvent } from "../../bindings/events";
import type {
  BootInfo,
  Diagnostics,
  LibraryHealth,
  Licences,
  Metrics,
  WorkerState,
} from "../../bindings/reflib/internal/api/models";
import * as AppService from "../../bindings/reflib/internal/app/appservice";
import { on } from "./internal";

export const boot = (): Promise<BootInfo> => AppService.Boot();
/** What the page "About and diagnostics" shows (board UiAbout). */
export const diagnostics = (): Promise<Diagnostics> => AppService.Diagnostics();
/** What the app measured on this computer since it started (board 218). */
export const metrics = (): Promise<Metrics> => AppService.Metrics();
/** The last check of library.db, a full check running, and what the start did to a damaged file. */
export const libraryHealth = (): Promise<LibraryHealth> => AppService.LibraryHealth();
/** Starts the full check of library.db ("Check the library"). */
export const checkLibrary = (): Promise<void> => AppService.CheckLibrary();
/** What the app is built from that others made, with the licences' texts. */
export const licences = (): Promise<Licences> => AppService.Licences();

/** Calls back on every worker.state event. Returns the function that stops it. */
export const onWorkerState = (fn: (state: WorkerState) => void): (() => void) => on(WorkerStateEvent, fn);
