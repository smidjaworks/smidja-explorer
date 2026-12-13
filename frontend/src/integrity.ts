// The health of library.db while the app runs (design board 44): the last
// check, "Check the library" in Settings › About and diagnostics with its
// progress, and what the start did to a damaged file (library.db, thumbs.db,
// vectors.db), said once by a toast.
// A damaged file's banner and pill come from the background state (jobs.ts).

import { signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import { live } from "./live";
import { say } from "./notice";
import { poll } from "./poll";

/** What Go knows of library.db; null until it is read. */
export const health = signal<api.LibraryHealth | null>(null);
const reading = failure();
/** Why it could not be read or the check not started; null when nothing failed. */
export const failed = reading.error;

/** How often the page asks how far a full check is. */
export const CHECK_POLL_MS = 500;

let following: (() => void) | undefined;

/** Reads the health; while a full check runs, reads it again until it ends. */
export async function load(): Promise<void> {
  await reading.read(health, api.libraryHealth);
  if (health.value?.running) follow();
}

/** Asks again every CHECK_POLL_MS while a full check runs. */
function follow(): void {
  if (following !== undefined) return;
  const took = (h: api.LibraryHealth): void => {
    health.value = h;
    if (!h.running) stopFollowing();
  };
  following = poll(api.libraryHealth, took, { every: CHECK_POLL_MS, now: false });
}

/** Stops asking. */
export function stopFollowing(): void {
  following?.();
  following = undefined;
}

/** Starts the full check and follows it. */
export async function checkNow(): Promise<void> {
  await reading.run(api.checkLibrary, load);
}

/** Reads the health at the start, and says what the start did to a damaged file or a restore. */
export async function announce(): Promise<void> {
  await load();
  const h = health.value;
  if (h?.restoredMs) say({ kind: "restored", atMs: h.restoredMs });
  else if (h?.restoreDroppedMs) say({ kind: "restoreDropped", atMs: h.restoreDroppedMs });
  else if (h?.thumbsRemade) say({ kind: "thumbsRemade" });
  else if (h?.vectorsRemade) say({ kind: "vectorsRemade" });
}

/** What the last check said, for the status beside "Check the library". */
export type LastCheck = { kind: "never" } | { kind: "ok" | "damaged"; check: "quick" | "full"; atMs: number };

/** The last check that ended, or none. */
export function lastCheck(h: api.LibraryHealth): LastCheck {
  if (!h.checkedMs) return { kind: "never" };
  const check = h.checkKind === "full" ? "full" : "quick";
  return { kind: h.checkOk && !h.damaged ? "ok" : "damaged", check, atMs: h.checkedMs };
}

/** How far a full check is, from 0 to 1. */
export function share(h: api.LibraryHealth): number {
  return h.total > 0 ? Math.min(1, h.done / h.total) : 0;
}

// Kept up to date with Go (live.ts).
live("integrity", { early: () => void announce() });
