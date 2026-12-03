// The UI's calls to Go for "Suggest tags" and the description model's
// check of tags (ADR 0036; boards 27, 91 and 93). Only the files of this
// folder talk to Go (ADR 0019).

import { SuggestProgress as SuggestProgressEvent } from "../../bindings/events";
import type {
  SuggestLibrary,
  SuggestPlan,
  SuggestProgress as SuggestProgressDTO,
  SuggestRun,
} from "../../bindings/reflib/internal/api/models";
import * as SuggestService from "../../bindings/reflib/internal/app/suggestservice";
import { on } from "./internal";

export type { SuggestLibrary, SuggestPlan, SuggestRun };

/** Over this many files "Suggest tags" asks first, when the description model has checks to make (board 91, Q1). */
export const SUGGEST_ASK_OVER = 20;

/** Go says the whole-library check cannot run with this: no tag has a description (or no_embedder, no_description_model). */
export const REASON_NO_DESCRIBED_TAG = "no_described_tag";

/** The states of the checks' line, in the Queue's words. */
export type CheckLineState = "working" | "waiting" | "held" | "paused" | "idle";
const CHECK_STATES: readonly CheckLineState[] = ["working", "waiting", "held", "paused", "idle"];

/** How far the description model's checks are: Done of Total since they last ran out, Failed for good, the line's state and why, and about how many seconds are left. */
export interface CheckProgress extends Omit<SuggestProgressDTO, "state" | "rev"> {
  state: CheckLineState;
}

const progressOf = (p: SuggestProgressDTO): CheckProgress => ({
  state: CHECK_STATES.find((s) => s === p.state) ?? "idle",
  reason: p.reason,
  done: p.done,
  total: p.total,
  failed: p.failed,
  seconds: p.seconds,
});

/** What "Suggest tags" would do for the files: the count, the checks and the time. */
export const planSuggest = (files: readonly number[]): Promise<SuggestPlan> => SuggestService.Plan([...files]);
/** Scores the files by the tags' rules at once and puts their checks first. */
export const runSuggest = (files: readonly number[]): Promise<SuggestRun> => SuggestService.Run([...files]);
/** What the check of a tag on its best matches would do; refused without a description (tag_not_described) or a description model. */
export const planForTag = (tag: number): Promise<SuggestPlan> => SuggestService.PlanForTag(tag);
/** Puts the check of the tag on its best matches first. */
export const runForTag = (tag: number): Promise<SuggestRun> => SuggestService.RunForTag(tag);
/** How far the checks are now. */
export const checkStatus = (): Promise<CheckProgress> => SuggestService.Status().then(progressOf);
/** The whole-library switch and what the library's checks would take. */
export const libraryPlan = (): Promise<SuggestLibrary> => SuggestService.PlanLibrary();
/** Switches the whole-library check on or off. */
export const setLibraryChecks = (on: boolean): Promise<void> => SuggestService.SetLibrary(on);

/** Calls back with how far the checks are, with the event's sequence. Returns the function that stops it. */
export const onCheckProgress = (fn: (rev: number, p: CheckProgress) => void): (() => void) =>
  on(SuggestProgressEvent, (p) => fn(p.rev, progressOf(p)));
