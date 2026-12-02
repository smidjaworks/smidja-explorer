// The comparison of the taggers (board 47): offered once enough files have
// answers (Q2), started only by the owner (rule 1), it has both taggers
// read a sample of those files and checks what each would have suggested
// against the answers, per kind. Go runs it, held like any GPU work, and
// keeps the last report; this holds what the screen shows: the count of
// answers, the run's progress, the report, and the question before a run.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import type { ComparisonGroup, ComparisonProgress, ComparisonRow, Model, TaggerComparison } from "./api";
import { TAGGER, installed } from "./modelrows";
import * as models from "./models";
import { t } from "./i18n";
import { say } from "./notice";
import * as s from "./state";
import * as tabs from "./tabs";

/** The files with answers a kind needs before it is compared (Q2). */
export const MIN_ANSWERED = 200;
/** The most files a comparison reads (Q1). */
export const SAMPLE = 2000;

/** The kinds of tag the report gives (ADR 0047 §3). */
export const KINDS = ["character", "series", "general"] as const;

/** The files with answers in the kind that has most; null while not known. */
export const answered = signal<number | null>(null);
/** Why the count could not be read; null when it was. */
export const failed = signal<api.ApiError | null>(null);
/** The last report; null while none is known. */
export const report = signal<TaggerComparison | null>(null);
/** How far a comparison is; null while not known. */
export const progress = signal<ComparisonProgress | null>(null);
/** The question before a run is open (rule 1). */
export const asking = signal(false);
/** Why the last start, stop or choice was refused; null when none was. */
export const refused = signal<api.ApiError | null>(null);

/** The count a comparison waits on: the kind with the most answered files, since each kind is reported alone. */
export function answeredOf(byType: Readonly<Record<string, number>>): number {
  return Math.max(0, ...KINDS.map((k) => byType[k] ?? 0));
}

/** Reads how many files have answers, the last report and how far a run is. */
export async function load(): Promise<void> {
  const read = async (): Promise<void> => {
    const [count, last, now] = await Promise.all([api.answeredFiles(), api.comparisonReport(), api.comparisonState()]);
    batch(() => {
      answered.value = answeredOf(count);
      report.value = last.atMs > 0 ? last : null;
      took(now);
    });
  };
  if (await api.failInto(failed, read)) failed.value = null;
}

/** Takes a state of the run, unless an older one; a run that ended brings its report. */
function took(now: ComparisonProgress): void {
  const before = progress.value;
  if (before && now.rev > 0 && now.rev < before.rev) return;
  progress.value = now;
  if (before && runs(before) && !runs(now)) void readReport();
}

async function readReport(): Promise<void> {
  try {
    const last = await api.comparisonReport();
    report.value = last.atMs > 0 ? last : null;
  } catch (err) {
    s.complain(err);
  }
}

/** Follows compare.progress while the screen is open; returns the function that stops it. */
export function listen(): () => void {
  return api.onComparisonProgress(took);
}

/** Whether a comparison runs, held or not. */
export const runs = (p: ComparisonProgress | null): boolean => p?.state === "running" || p?.state === "held";

/** What the screen shows. */
export type CompareState =
  | { kind: "none" }
  | { kind: "few"; answered: number }
  | { kind: "running"; progress: ComparisonProgress }
  | { kind: "report"; report: TaggerComparison };

/** A run, else the last report, else too few answers to make one, else none yet. */
export function stateOf(
  count: number | null,
  last: TaggerComparison | null = null,
  now: ComparisonProgress | null = null,
): CompareState {
  if (now && runs(now)) return { kind: "running", progress: now };
  if (last) return { kind: "report", report: last };
  return count !== null && count < MIN_ANSWERED ? { kind: "few", answered: count } : { kind: "none" };
}

/** The two taggers compared: the active one, and another installed (one of the same role first), or one offered. */
export function pairOf(list: readonly Model[]): { active: Model | undefined; other: Model | undefined } {
  const taggers = list.filter((m) => m.kind === "model" && m.roles.some((r) => r.startsWith("tagger:")));
  const active = taggers.find((m) => m.active.includes(TAGGER));
  const others = taggers.filter((m) => m !== active);
  const same = others.filter((m) => m.roles.includes(TAGGER));
  return { active, other: same.find(installed) ?? others.find(installed) ?? same[0] };
}

/** Whether the other tagger can be compared now: installed and ready. */
export const ready = (m: Model | undefined): m is Model => m !== undefined && m.state === "ready";

/** Whether a tagger can be made the default: its entry has the tagger's role. */
export const canBeDefault = (m: Model | undefined): boolean => m?.roles.includes(TAGGER) ?? false;

/** Asks before a run; closes the question. */
export function ask(open: boolean): void {
  asking.value = open;
  refused.value = null;
}

/** Runs a call; a refusal is kept to show. */
async function act(call: () => Promise<void>): Promise<boolean> {
  try {
    await call();
    refused.value = null;
    return true;
  } catch (err) {
    refused.value = api.toApiError(err);
    return false;
  }
}

/** Starts the comparison with the candidate, the owner having said yes. */
export async function start(candidate: string): Promise<void> {
  asking.value = false;
  if (await act(() => api.compareTaggers(candidate))) took(await api.comparisonState());
}

/** Stops the comparison running; nothing to undo. */
export function stop(): Promise<boolean> {
  return act(() => api.cancelComparison());
}

/** "Keep" changes nothing (rule 5). */
export function keep(name: string): void {
  say({ kind: "taggerChosen", name, made: false });
}

/** "Make the default": the switch of Models (rule 5). */
export async function makeDefault(m: Model): Promise<void> {
  if (await act(() => api.selectModel(TAGGER, m.id))) {
    say({ kind: "taggerChosen", name: m.name, made: true });
    await models.load();
  }
}

/** Opens a group of the report as a view of its files under the group's name (rule 6). */
export async function openGroup(g: ComparisonGroup, title: string): Promise<void> {
  try {
    tabs.openGroupView(await api.rows([...g.files]), { title, body: t("compare.group.body") });
  } catch (err) {
    s.complain(err);
  }
}

/** A share as a fraction, null when there is nothing to share. */
const share = (part: number, whole: number): number | null => (whole > 0 ? part / whole : null);

/** Right: of a tagger's suggestions the owner answered, those confirmed (precision). */
export const rightOf = (row: ComparisonRow, who: "active" | "candidate"): number | null =>
  share(row[who].right, row[who].right + row[who].wrong);

/** Found: of the confirmed tags, those it suggested (recall). */
export const foundOf = (row: ComparisonRow, who: "active" | "candidate"): number | null =>
  share(row[who].right, row.confirmed);

/** The files the run has read of all it reads, both taggers. */
export const doneOf = (p: ComparisonProgress): { done: number; total: number } => ({
  done: p.activeRead + p.candidateRead,
  total: 2 * p.files,
});
