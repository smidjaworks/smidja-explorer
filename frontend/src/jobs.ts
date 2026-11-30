// The background work as the status line shows it: how far the thumbnail
// backlog is, and the one pause button of phase 1a (ADR 0026). What is on
// screen is made whatever this says.

import { signal } from "@preact/signals";
import * as api from "./api";

/** The thumbnail backlog; null until it is known. */
export const thumbnails = signal<api.JobStatus | null>(null);

/** Whether background work runs, and why not; null until it is known. */
export const background = signal<api.BackgroundState | null>(null);

let progressRev = 0;

const thumbnailsOf = (jobs: readonly api.JobStatus[]): api.JobStatus | null =>
  jobs.find((j) => j.kind === "thumbnail") ?? null;

/** Why the app holds the work by itself: a full-screen program in front, or the battery (ADR 0021). */
export type HoldReason = "game" | "battery";

/**
 * What stops the work until the owner acts, by how serious it is (boards 28
 * and 44): library.db is damaged, the data drive is full, a write failed,
 * the worker gave up.
 */
export type Stop = "library_damaged" | "disk_full" | "write_failed" | "worker";

/** The most serious stop, or null when none; workerState is the worker's state. */
export function stop(workerState: string | undefined): Stop | null {
  const reason = background.value?.reason;
  if (reason === api.REASON_LIBRARY_DAMAGED) return "library_damaged";
  if (reason === api.REASON_DISK_FULL) return "disk_full";
  if (reason === api.REASON_WRITE_FAILED) return "write_failed";
  if (workerState === api.WORKER_FAILED) return "worker";
  return null;
}

/**
 * What the pill says: a stop, the owner's pause, the app's own hold, how far
 * the backlog is, how many files failed once it is done, or nothing. A stop
 * shows always; a hold only while there is work it holds.
 */
export type Pill =
  | { kind: "stopped"; stop: Stop }
  | { kind: "paused" }
  | { kind: "held"; reason: HoldReason }
  | { kind: "progress"; done: number; total: number }
  | { kind: "failed"; count: number }
  | null;

export function pill(workerState?: string): Pill {
  const stopped = stop(workerState);
  if (stopped) return { kind: "stopped", stop: stopped };
  const reason = background.value?.reason;
  if (reason === api.REASON_USER_PAUSE) return { kind: "paused" };
  const t = thumbnails.value;
  const left = t ? t.pending + t.running : 0;
  if (!t) return null;
  if (left === 0) return t.failed > 0 ? { kind: "failed", count: t.failed } : null;
  const held = holdReason(reason);
  if (held) return { kind: "held", reason: held };
  return { kind: "progress", done: t.done, total: t.done + left };
}

function holdReason(reason: string | undefined): HoldReason | null {
  if (reason === api.REASON_GAME) return "game";
  if (reason === api.REASON_BATTERY) return "battery";
  return null;
}

/** Listens to the progress and the pause, and asks for both once. */
export function start(): void {
  api.onJobsProgress((rev, jobs) => {
    if (rev <= progressRev) return;
    progressRev = rev;
    thumbnails.value = thumbnailsOf(jobs);
  });
  api.onBackground((state) => {
    if (!background.value || state.rev >= background.value.rev) background.value = state;
  });
  api
    .jobStatus()
    .then((jobs) => {
      if (progressRev === 0) thumbnails.value = thumbnailsOf(jobs);
    })
    .catch(() => undefined); // the next jobs.progress says it
  api
    .background()
    .then((state) => {
      if (!background.value) background.value = state;
    })
    .catch(() => undefined);
}

/** Holds the backlog. The event that follows changes the pill. */
export async function pause(): Promise<void> {
  await api.pauseBackground().catch(() => undefined);
}

export async function resume(): Promise<void> {
  await api.resumeBackground().catch(() => undefined);
}

/** Writes once more after a write failed; the event that follows says whether it worked. */
export async function tryAgain(): Promise<void> {
  await api.tryWritesAgain().catch(() => undefined);
}

/** Starts the worker again; its worker.state events follow. */
export async function restartWorker(): Promise<void> {
  await api.restartWorker().catch(() => undefined);
}
