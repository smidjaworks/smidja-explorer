// The UI's calls to Go: the start-up window.
// Only the files of this folder talk to Go (ADR 0019).

import { BackgroundState as BackgroundStateEvent, JobsProgress as JobsProgressEvent } from "../../bindings/events";
import type {
  BackgroundState,
  JobStatus,
  LibraryCheck,
  MoveProgress,
  StartupChoice,
  StartupProblem,
  UpdateProgress,
} from "../../bindings/reflib/internal/api/models";
import * as StartupService from "../../bindings/reflib/internal/app/feature/datafolder/startupservice";
import { on } from "./internal";

/** What stopped the start. */
export const startupProblem = (): Promise<StartupProblem> => StartupService.Problem();
/** Starts the app when the data folder is there now; false when it is still away. */
export const startupTryAgain = (): Promise<boolean> => StartupService.TryAgain();
/** Asks for another data folder; one with a library is used at once. */
export const startupChoose = (title: string): Promise<StartupChoice> => StartupService.Choose(title);
/** Starts a new, empty library in a folder the owner agreed to. */
export const startupStartNew = (path: string): Promise<void> => StartupService.StartNew(path);
export const startupQuit = (): Promise<void> => StartupService.Quit();
/** Starts moving the data folder, once; the app starts again when it is done. */
export const startupBeginMove = (): Promise<void> => StartupService.BeginMove();
/** How far moving the data folder is. */
export const startupMoveProgress = (): Promise<MoveProgress> => StartupService.MoveProgress();
/** Starts bringing the databases up to date, once; the app starts again when it is done. */
export const startupBeginUpdate = (): Promise<void> => StartupService.BeginUpdate();
/** How far bringing the databases up to date is, and why it failed. */
export const startupUpdateProgress = (): Promise<UpdateProgress> => StartupService.UpdateProgress();
/** Starts the check of library.db, once, then the update when one is due; the app starts again when both pass. */
export const startupBeginCheck = (): Promise<void> => StartupService.BeginCheck();
/** How far the check of library.db is, and what can be done when it failed. */
export const startupCheckProgress = (): Promise<LibraryCheck> => StartupService.CheckProgress();
/** Puts the copy from before the last update in the damaged file's place and starts the app. */
export const startupUseCopy = (): Promise<void> => StartupService.UseCopy();
/** Sets the damaged file aside and starts the app with a new library. */
export const startupStartFresh = (): Promise<void> => StartupService.StartFresh();
/** Starts the app with the damaged file, its background work paused. */
export const startupOpenAnyway = (): Promise<void> => StartupService.OpenAnyway();
/** Opens the folder of the log, from the start-up window. */
export const startupShowLog = (): Promise<void> => StartupService.ShowLog();

/** Why library.db is checked in the start-up window (LibraryCheck.reason). */
export type CheckReason = "updated" | "unclean" | "damaged" | "restore";
/** Where the check in the start-up window is (LibraryCheck.state). */
export type CheckState = "checking" | "updating" | "passed" | "damaged" | "copy_failed";
/** The copy chosen for a restore passed its check and could not be put in place (LibraryCheck.problemCode). */
export const RESTORE_NOT_PLACED = "not_placed";
/** A failed update could not put the copy saved before it back (UpdateProgress.reason). */
export const UPDATE_COPY_NOT_BACK = "copy_not_back";
/** A failed update had no copy saved before it (UpdateProgress.reason). */
export const UPDATE_NO_COPY = "no_copy";

/** Calls back on every jobs.progress event with its revision. Returns the function that stops it. */
export const onJobsProgress = (fn: (rev: number, jobs: JobStatus[]) => void): (() => void) =>
  on(JobsProgressEvent, (d) => fn(d.rev, d.jobs ?? []));

/** Calls back on every background.state event. Returns the function that stops it. */
export const onBackground = (fn: (state: BackgroundState) => void): (() => void) => on(BackgroundStateEvent, fn);
