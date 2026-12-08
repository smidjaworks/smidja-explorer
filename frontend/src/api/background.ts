// The UI's calls to Go: background work.
// Only the files of this folder talk to Go (ADR 0019).

import type {
  BackgroundLimits,
  BackgroundLimitsState,
  BackgroundState,
  DataFolderInfo,
  JobFailure,
  JobStatus,
  MoveTarget,
} from "../../bindings/reflib/internal/api/models";
import * as AppService from "../../bindings/reflib/internal/app/appservice";
import * as JobService from "../../bindings/reflib/internal/app/jobservice";
import * as SettingsService from "../../bindings/reflib/internal/app/settingsservice";

/** The reasons of a pause or a stop (api.ReasonUserPause, ReasonGame, ...). */
export const REASON_USER_PAUSE = "user_pause";
export const REASON_GAME = "game";
export const REASON_BATTERY = "battery";
export const REASON_DISK_FULL = "disk_full";
export const REASON_WRITE_FAILED = "write_failed";
export const REASON_LIBRARY_DAMAGED = "library_damaged";
/** The reasons the models are held besides those (BackgroundState.heavyReason; api.ReasonGPUBusy, ...). */
export const REASON_GPU_BUSY = "gpu_busy";
export const REASON_SCHEDULE = "schedule";
export const REASON_MANUAL = "manual";
export const REASON_GPU_MEMORY = "gpu_memory";
/** The worker's state after it exited three times within a minute. */
export const WORKER_FAILED = "failed";
/** The model runtime's state while the worker runs without it, as it kept stopping with it (WorkerState.runtime; board 184). */
export const RUNTIME_FAILED = "failed";

/** How far each kind of background work is. */
export const jobStatus = (): Promise<JobStatus[]> => JobService.Status().then((s) => s ?? []);
/** Whether background work runs, and why not. */
export const background = (): Promise<BackgroundState> => JobService.Background();
/** Holds all background work. What is on screen is made all the same (ADR 0026). */
export const pauseBackground = (): Promise<void> => JobService.Pause("");
export const resumeBackground = (): Promise<void> => JobService.Resume("");
/** Pauses one kind of work (board 61); a kind with no pause of its own is refused with kind_not_pausable. */
export const pauseKind = (kind: string): Promise<void> => JobService.Pause(kind);
/** Lets one kind go on; while all work is paused the other kinds stay paused. */
export const resumeKind = (kind: string): Promise<void> => JobService.Resume(kind);
/** Ends the kind's pause ("" all) and a timed pause, nothing more; with overrideHolds all work also runs on battery and past a full-screen program until the run-now limit (ADR 0021). */
export const resumeNow = (kind: string, overrideHolds: boolean): Promise<void> =>
  JobService.ResumeNow(kind, overrideHolds);
/** The refusal of a limit out of its bounds (api.ReasonLimitOutOfRange). */
export const REASON_LIMIT_OUT_OF_RANGE = "limit_out_of_range";

/** The governor's numbers (Settings › Background work › Limits, board 61), and the limits as stored with their defaults and bounds. */
export type { BackgroundLimits, BackgroundLimitsState as LimitsState };
/** The limits as stored, with their defaults and bounds. */
export const backgroundLimits = (): Promise<BackgroundLimitsState> => SettingsService.BackgroundLimits();
/** Stores the limits; one out of its bounds refuses all with limit_out_of_range, its values naming the limit, min and max. */
export const setBackgroundLimits = (l: BackgroundLimits): Promise<void> => SettingsService.SetBackgroundLimits(l);
/** Goes back to the defaults and returns them. */
export const resetBackgroundLimits = (): Promise<BackgroundLimits> => SettingsService.ResetBackgroundLimits();
/** Lets the background work go on after a write failed. */
export const tryWritesAgain = (): Promise<void> => JobService.TryAgain();
/** Starts the worker again after it gave up. */
export const restartWorker = (): Promise<void> => JobService.RestartWorker();
/** The thumbnails that could not be made, the latest first. */
export const failures = (limit: number): Promise<JobFailure[]> => JobService.Failures("", limit).then((f) => f ?? []);
/** Puts every thumbnail that could not be made back in the queue. */
export const retryFailed = (): Promise<void> => JobService.RetryFailed("");
/** Shows the log in the file manager, in its folder. */
export const showLog = (): Promise<void> => AppService.ShowLog();
/** Where the data folder is and how much its databases hold. */
export const dataFolder = (): Promise<DataFolderInfo> => AppService.DataFolder();
/** Opens the data folder in Explorer. */
export const openDataFolder = (): Promise<void> => AppService.OpenDataFolder();
/** Asks for a folder to move the data folder to, and checks it; nothing moves yet. An empty path is cancelled. */
export const chooseDataFolder = (title: string): Promise<MoveTarget> => AppService.ChooseDataFolder(title);
/** Records the move and restarts the app, which copies the databases first. The old folder is kept. */
export const moveDataFolder = (path: string): Promise<void> => AppService.MoveDataFolder(path);
/** Opens the old data folder a move kept. */
export const openKeptCopy = (): Promise<void> => AppService.OpenKeptCopy();
/** Stops naming the old data folder; the folder is not touched. */
export const hideKeptCopy = (): Promise<void> => AppService.HideKeptCopy();
