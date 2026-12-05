// "Check with the description model" in Find images for this tag (ADR
// 0036, board 91, 6 to 8): the tag's best matches not answered, up to
// SuggestTagFiles, each looked at by the description model with the tag's
// description. The strip says what the check would take, or why it cannot
// run; the click starts it, without a dialog (Q4); while it runs the bar
// follows suggest.progress; after, a Banner leads to the suggestions. The
// tab stays the search's result: nothing here reorders the tiles.

import { signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import * as problem from "./problem";
import * as suggesting from "./suggesting";

/** Why a tag's check cannot run: no description model, or a tag found by examples alone. */
export type Refusal = "noModel" | "notDescribed";

/** What the strip knows of the tag: its plan, why it cannot run, or nothing read yet. */
export type Plan = { tag: number; plan: api.SuggestPlan } | { tag: number; refusal: Refusal } | null;

/** The tag's plan as read; null until read, or when it could not be. */
export const plan = signal<Plan>(null);

/** The tag whose check was started in this tab, and how many it put first; null before. */
export const started = signal<{ tag: number; queued: number } | null>(null);

const reads = latest();

/** The refusal a reason code stands for; null for a failure the strip does not explain. */
function refusalOf(err: unknown): Refusal | null {
  const reason = api.toApiError(err).reason;
  if (reason === api.REASON_NO_DESCRIPTION_MODEL) return "noModel";
  return reason === "tag_not_described" ? "notDescribed" : null;
}

/** Reads what the tag's check would take; a tag shown anew forgets the check started for another. */
export function read(tag: number): Promise<void> {
  if (started.value?.tag !== tag) started.value = null;
  plan.value = null;
  return reads.read(
    () => api.planForTag(tag),
    (p) => {
      plan.value = { tag, plan: p };
    },
    (err) => {
      const refusal = refusalOf(err);
      plan.value = refusal ? { tag, refusal } : null;
    },
  );
}

/** Starts the tag's check; the bar follows at once. */
export async function check(tag: number): Promise<void> {
  let run: api.SuggestRun | undefined;
  if (!(await problem.attempt(async () => (run = await api.runForTag(tag)))) || !run) return;
  started.value = { tag, queued: run.queued };
  await suggesting.refresh();
}

/** What the strip shows for the tag: the bar while its check runs, the Banner after, else the offer or why not. */
export type Shown = "running" | "done" | "offer" | "refused" | "none";

/** The strip's state for the tag shown. */
export function shownFor(tag: number): Shown {
  const run = started.value;
  if (run?.tag === tag) return suggesting.checking() ? "running" : "done";
  const p = plan.value;
  if (!p || p.tag !== tag) return "none";
  return "refusal" in p ? "refused" : "offer";
}

/** Back to nothing read: for tests. */
export function reset(): void {
  plan.value = null;
  started.value = null;
}
