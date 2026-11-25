// The clean-up of the thumbnails as "Data and thumbnails" shows it (board
// 7): whether it runs and what its last run did. Go runs it on its schedule
// and says when a run starts and ends; the owner can start one at once.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as s from "./state";

/** The clean-up; null until it is known. */
export const cleanup = signal<api.ThumbCleanup | null>(null);

let rev = -1;

/** Takes a status that is not older than the one shown. */
function take(next: api.ThumbCleanup): void {
  if (next.rev < rev) return;
  rev = next.rev;
  cleanup.value = next;
}

/** Reads the status and follows it. Returns the function that stops following. */
export function watch(): () => void {
  rev = -1;
  const off = api.onThumbCleanup(take);
  api.thumbCleanup().then(take, (err: unknown) => {
    s.problem.value = api.toApiError(err);
  });
  return off;
}

/** Starts a run now. The button waits for the Go side to say it runs. */
export async function cleanUpNow(): Promise<void> {
  try {
    await api.cleanUpThumbs();
  } catch (err) {
    s.problem.value = api.toApiError(err);
  }
}

/** What the line beside the button says. */
export type CleanupLine =
  { kind: "running" } | { kind: "never" } | { kind: "last"; at: number; files: number; bytes: number };

export function line(status: api.ThumbCleanup | null): CleanupLine {
  if (status?.running) return { kind: "running" };
  if (!status || status.lastMs === 0) return { kind: "never" };
  return { kind: "last", at: status.lastMs, files: status.files, bytes: status.bytes };
}
