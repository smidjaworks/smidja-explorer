// "Resume now" (board 61, ADR 0021): on a paused card it ends the pause, on
// a held card it runs the work now, both until the run-now limit. While the
// battery or a full-screen program holds the work, it asks first; on yes
// all background work, not only the kind pressed, runs past them until the
// run-now limit. Without a hold to override it acts at once, with a toast.

import { signal } from "@preact/signals";
import * as jobs from "./jobs";
import { runNowMinutes } from "./limits";
import { say } from "./notice";

/** What "Resume now" asks about: the kind pressed ("" all), its name, and the hold it would override. */
export interface Ask {
  kind: string;
  name: string;
  hold: jobs.HoldReason;
}

/** The question open now; null while none is. */
export const asking = signal<Ask | null>(null);

/** The hold the owner last overrode, for the words while the override holds; null before any. */
export const overrode = signal<jobs.HoldReason | null>(null);

/** When a "Resume now" sent now ends: the run-now limit from now. */
export const endsAt = (now = Date.now()): number => now + runNowMinutes() * 60_000;

/** Whether a press resumes a pause, or runs held work now: what its toast says. */
export type Resumes = "paused" | "held";

/**
 * "Resume now" on a kind ("" all work): asks first while the battery or a
 * full-screen program holds the work; else resumes at once and says so.
 */
export async function resumeNow(kind: string, name: string, resumes: Resumes): Promise<void> {
  const hold = jobs.overridable();
  if (hold) {
    asking.value = { kind, name, hold };
    return;
  }
  await jobs.resumeNow(kind, false);
  if (resumes === "paused") say({ kind: "resumed", name });
  else say({ kind: "runningNow", untilMs: endsAt() });
}

/** Yes: all background work runs past the hold until the run-now limit. */
export async function confirm(): Promise<void> {
  const ask = asking.value;
  asking.value = null;
  if (!ask) return;
  overrode.value = ask.hold;
  await jobs.resumeNow(ask.kind, true);
}

/** No: nothing changes. */
export function cancel(): void {
  asking.value = null;
}
