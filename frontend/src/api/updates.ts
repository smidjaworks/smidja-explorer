// The UI's calls to Go: the app's own updates (ADR 0058, board 120).
// Only the files of this folder talk to Go (ADR 0019).

import { UpdatesChanged as UpdatesChangedEvent } from "../../bindings/events";
import type {
  UpdateDownload,
  UpdateOutcome,
  UpdateRelease,
  UpdateStatus as UpdateStatusDTO,
} from "../../bindings/reflib/internal/api/models";
import * as UpdatesService from "../../bindings/reflib/internal/app/feature/updates/updatesservice";
import { on } from "./internal";

export type { UpdateDownload, UpdateOutcome, UpdateRelease };

/** Look for updates: when the owner asks (the default), or once a day (api.UpdateWhenAsked, api.UpdateDaily). */
export type UpdateEvery = "ask" | "day";
export const UPDATE_EVERY: readonly UpdateEvery[] = ["ask", "day"];

/** The updates as Go reports them, with the lists never null. */
export interface UpdateStatus extends Omit<UpdateStatusDTO, "holds" | "found"> {
  holds: string[];
  found: UpdateRelease | null;
}

/** The status with its lists never null. */
const statusOf = (s: UpdateStatusDTO): UpdateStatus => ({ ...s, holds: s.holds ?? [], found: s.found ?? null });

/** The updates now. */
export const updateStatus = (): Promise<UpdateStatus> => UpdatesService.Status().then(statusOf);
/** Check for updates: asks GitHub now. */
export const checkForUpdates = (): Promise<UpdateStatus> => UpdatesService.Check().then(statusOf);
/** Look for updates. */
export const setUpdateEvery = (every: UpdateEvery): Promise<void> => UpdatesService.SetEvery(every);
/** Install in the found dialog: downloads and checks the release. */
export const downloadUpdate = (): Promise<void> => UpdatesService.Download();
export const pauseUpdate = (): Promise<void> => UpdatesService.Pause();
export const resumeUpdate = (): Promise<void> => UpdatesService.Resume();
/** Stops the download and throws its part away. */
export const stopUpdate = (): Promise<void> => UpdatesService.Stop();
/** Restart and install: the app quits and the installer runs. */
export const installUpdate = (): Promise<void> => UpdatesService.Install();
/** Installs the ready update when the app quits, or not. */
export const installUpdateAtQuit = (on: boolean): Promise<void> => UpdatesService.InstallAtQuit(on);
export const skipUpdate = (): Promise<void> => UpdatesService.Skip();
export const unskipUpdate = (): Promise<void> => UpdatesService.Unskip();
/** Opens the found release's page in the browser. */
export const openReleasePage = (): Promise<void> => UpdatesService.OpenReleasePage();
/** The outcome of the last install was shown. */
export const updateSeen = (): Promise<void> => UpdatesService.Seen();

/** Calls back with every change of the updates. Returns the function that stops it. */
export const onUpdatesChanged = (fn: (s: UpdateStatus) => void): (() => void) =>
  on(UpdatesChangedEvent, (d) => fn(statusOf(d)));
