// "Resume now" and "Run now" from a card, the pill or the Queue's heading
// (board 61, ADR 0021). "Resume now" on a paused card ends that kind's
// pause, and a timed pause, nothing more: the models keep their own holds.
// "Run now" on a held card runs the models now whatever the card, the list,
// the hours and the mode say, until the run-now limit. While the battery or
// a full-screen program holds the work, either asks first; on yes all
// background work runs past them until the run-now limit. Without a hold
// to override it acts at once, with a toast. "Describe now" asks the same
// question first (board 83, Q4); on yes the models run past the hold until
// the pictures picked are described.

import { signal } from "@preact/signals";
import * as jobs from "./jobs";
import { runNowMinutes } from "./limits";
import { say } from "./notice";

/** Which a question is about: ending a kind's pause, running held work now, or describing picked pictures now (board 83, Q4). */
export type Action = "resume" | "run" | "describe";

/** What a question asks about: the action, the kind pressed ("" all), its name, the hold it would override, and the pictures picked to describe (none for the others). */
export interface Ask {
  action: Action;
  kind: string;
  name: string;
  hold: jobs.HoldReason;
  files: readonly number[];
}

/** What Yes does for "Describe now": set by the descriptions' module, which sends the pictures again past the hold. */
let describePast: (files: readonly number[]) => Promise<void> = async () => {};

/** Sets what Yes on "Describe now" does. */
export function onDescribePast(fn: (files: readonly number[]) => Promise<void>): void {
  describePast = fn;
}

/** The question open now; null while none is. */
export const asking = signal<Ask | null>(null);

/** When a run past the holds sent now ends: the run-now limit from now. */
export const endsAt = (now = Date.now()): number => now + runNowMinutes() * 60_000;

/** "Resume now" on a paused kind ("" all work): asks first while the battery or a full-screen program holds the work; else resumes at once and says so. */
export async function resumeNow(kind: string, name: string): Promise<void> {
  const hold = jobs.overridable();
  if (hold) {
    asking.value = { action: "resume", kind, name, hold, files: [] };
    return;
  }
  await jobs.resumeNow(kind, false);
  say({ kind: "resumed", name });
}

/** "Run now" on held work: asks first while the battery or a full-screen program holds it; else runs the models now and says until when. */
export async function runNow(): Promise<void> {
  const hold = jobs.overridable();
  if (hold) {
    asking.value = { action: "run", kind: "", name: "", hold, files: [] };
    return;
  }
  await jobs.runNow();
  say({ kind: "runningNow", untilMs: endsAt() });
}

/** Yes: all background work runs past the hold until the run-now limit, with the kind resumed or the models run now. */
export async function confirm(): Promise<void> {
  const ask = asking.value;
  asking.value = null;
  if (!ask) return;
  if (ask.action === "resume") await jobs.resumeNow(ask.kind, true);
  else if (ask.action === "describe") await describePast(ask.files);
  else await jobs.runNowPastHolds();
}

/** No: nothing changes. */
export function cancel(): void {
  asking.value = null;
}
