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
 * What the pill says: the owner's pause, the app's own hold, how far the
 * backlog is, or nothing when there is no backlog. A hold is shown only while
 * there is work it holds.
 */
export type Pill =
  { kind: "paused" } | { kind: "held"; reason: HoldReason } | { kind: "progress"; done: number; total: number } | null;

export function pill(): Pill {
  const reason = background.value?.reason;
  if (reason === api.REASON_USER_PAUSE) return { kind: "paused" };
  const t = thumbnails.value;
  const left = t ? t.pending + t.running : 0;
  if (!t || left === 0) return null;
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
