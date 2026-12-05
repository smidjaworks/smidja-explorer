// "Suggest tags" and the description model's check of tags (ADR 0036,
// boards 27, 91 and 92): the files asked for are scored by the tags' rules
// at once; with a description model in use, the pictures with a described
// tag to check go to it. Over SuggestAskOver files with checks to make it
// asks first, with the count and the time; else it runs and the toast says
// what happens. While the checks run, suggest.progress drives the pill;
// when they run out, one toast says how many were looked at. Nothing is
// ever added: the results are suggestions in Review.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
// tabs before describing: tabs reaches describing through the viewer, which must find it whole.
import { openQueue, openReview } from "./tabs";
import { CAPTIONER } from "./describing";
import * as jobs from "./jobs";
import { activeIn } from "./modelrows";
import * as models from "./models";
import { say } from "./notice";
import * as queue from "./queue";
import * as review from "./review";
import * as resume from "./resumenow";
import * as problem from "./problem";
import * as scoring from "./tagscoring";
import { live } from "./live";

/** Whether "Suggest tags" is offered: only with an image similarity model (board 27). */
export const offered = (): boolean => scoring.shown();

/** The description model in use, by ID; "" for none. */
export const describer = (): string => activeIn(models.list(), CAPTIONER)?.id ?? "";

/** The question before a run of many files with checks to make (board 91, 1). */
export interface Asking {
  files: readonly number[];
  plan: api.SuggestPlan;
}

/** The question asked now; null for none. */
export const asking = signal<Asking | null>(null);

/** How far the checks are, as Go last said; null until read. */
export const progress = signal<api.CheckProgress | null>(null);

/** Whether checks run now: the pill shows them. */
export const checking = (p: api.CheckProgress | null = progress.value): boolean =>
  p !== null && p.state !== "idle" && p.total > 0;

/** "Suggest tags" on the files: asks first over SuggestAskOver files with checks to make, else runs at once. */
export async function suggestTags(files: readonly number[]): Promise<void> {
  if (files.length === 0) return;
  let plan: api.SuggestPlan | undefined;
  if (!(await problem.attempt(async () => (plan = await api.planSuggest(files)))) || !plan) return;
  if (plan.ask && plan.checks > 0) {
    asking.value = { files: [...files], plan };
    return;
  }
  await run(files, plan);
}

/** Yes to the question: the run starts. */
export async function confirm(): Promise<void> {
  const ask = asking.value;
  asking.value = null;
  if (ask) await run(ask.files, ask.plan);
}

/** No to the question: nothing runs. */
export function cancel(): void {
  asking.value = null;
}

/** The kinds of the toast after a run: step 1 alone, every picture looked at already, or checks to come. */
export type RunEnd = "noModel" | "allChecked" | "checking";

/** Scores the files and puts their checks first; the toast says what follows. */
async function run(files: readonly number[], plan: api.SuggestPlan): Promise<void> {
  let got: api.SuggestRun | undefined;
  if (!(await problem.attempt(async () => (got = await api.runSuggest(files)))) || !got) return;
  const end: RunEnd = !plan.model ? "noModel" : plan.checks === 0 ? "allChecked" : "checking";
  say({ kind: "suggested", end, count: got.scored, checks: plan.checks });
}

/** "Show them": Review on Suggested, by the description model's checks when it made them, on a tag's group when one is named (boards 91, 92). */
export function showSuggested(checked: boolean, tag = 0): void {
  const model = describer();
  review.tagList.filter("from", checked && model !== "" ? `matcher:${model}` : "");
  review.openOn("suggested", tag === 0 ? "" : review.tagKey(tag));
  openReview();
}

/** "Show failures": the Queue's failures at Tag checks (board 93). */
export function showFailures(): void {
  openQueue();
  void queue.showFailures(`match:${describer()}`);
}

/** The models' one pause: the checks pause with them (board 91, Q3). */
export const pauseModels = (): Promise<void> => jobs.pauseKind("describe");
/** Resumes the models. */
export const resumeModels = (): Promise<void> => jobs.resumeKind("describe");
/** Run now on held checks: asks first on battery or before a full-screen program. */
export const runNow = (): Promise<void> => resume.runNow();

/** The whole-library switch and what the library's checks would take, as last read; null until read (board 93). */
export const library = signal<api.SuggestLibrary | null>(null);

/** Reads the switch and the library's plan. */
export async function readLibrary(): Promise<void> {
  await problem.attempt(async () => {
    library.value = await api.libraryPlan();
  });
}

/** Turns the whole-library check on or off, then reads the plan again. */
export async function setLibrary(on: boolean): Promise<void> {
  const was = library.value;
  if (was) library.value = { ...was, on };
  if (await problem.attempt(() => api.setLibraryChecks(on))) await readLibrary();
  else library.value = was;
}

let rev = 0;
let stops: (() => void)[] = [];

/** Takes the checks' progress; when they run out after a run, the toast says how it went. */
export function take(at: number, next: api.CheckProgress): void {
  if (at < rev) return;
  rev = at;
  const was = progress.value;
  progress.value = next;
  if (checking(was) && next.state === "idle") say({ kind: "checked", count: next.done, failed: next.failed });
}

/** Reads how far the checks are now, unless an event said it since. */
export async function refresh(): Promise<void> {
  const at = rev;
  try {
    const now = await api.checkStatus();
    if (rev === at) progress.value = now;
  } catch {
    // the pill keeps what it had
  }
}

/** Follows suggest.progress, and reads it whole. Returns the function that stops it. */
export function listen(): () => void {
  stops.forEach((stop) => stop());
  stops = [api.onCheckProgress(take)];
  void refresh();
  return () => stops.forEach((stop) => stop());
}

/** Back to nothing read: for tests. */
export function reset(): void {
  stops.forEach((stop) => stop());
  stops = [];
  rev = 0;
  batch(() => {
    progress.value = null;
    asking.value = null;
    library.value = null;
  });
}

// Kept up to date with Go (live.ts).
live("suggesting", { listen });
