// The Queue's lines (boards 6 and 61): every kind of background work, one
// card each, in five groups in the order the work flows; Upkeep folded
// while all of it is up to date; each card's state, the owner's pause of a
// kind among them; the passes that ended in this run. Read whole when the
// app starts, then followed through jobs.progress and jobs.activity.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as jobs from "./jobs";
import { ROLES } from "./modelwork";

/** The lines as Go last sent them; empty until read. */
export const lines = signal<readonly api.JobStatus[]>([]);
/** The passes that ended in this run, newest first. */
export const passes = signal<readonly api.Activity[]>([]);

/** The groups of lines, in the order the work flows. */
export type GroupId = "files" | "models" | "found" | "upkeep" | "elsewhere";
export const GROUPS: readonly GroupId[] = ["files", "models", "found", "upkeep", "elsewhere"];

const KINDS: Readonly<Record<GroupId, readonly api.LineKind[]>> = {
  files: ["scan", "thumbnail", "palette", "sources", "hash"],
  models: ["describe", "match", "resolve"],
  found: ["classify", "merge", "census", "lookalike"],
  upkeep: ["search", "cleanup", "check", "prune"],
  elsewhere: ["export", "import", "download", "transfer", "compare"],
};

/** A group with its lines; folded while it shows as one line (Upkeep, rule 2). */
export interface Group {
  id: GroupId;
  lines: readonly api.JobStatus[];
  folded: boolean;
}

let rev = 0;
let stops: (() => void)[] = [];

/** Follows jobs.progress and jobs.activity, and reads both whole. Returns the function that stops it. */
export function start(): () => void {
  stops.forEach((stop) => stop());
  stops = [
    api.onJobsProgress((at, jobs) => {
      if (at < rev) return;
      rev = at;
      lines.value = jobs;
    }),
    api.onJobsActivity((a) => {
      passes.value = [a, ...passes.value].slice(0, api.ACTIVITY_KEPT);
    }),
  ];
  void load();
  return () => stops.forEach((stop) => stop());
}

/** Reads the lines and the passes whole: when the Queue opens (rule 16), and after an event was missed. */
export async function load(): Promise<void> {
  const [now, ended] = await Promise.all([api.jobStatus(), api.activity()]).catch(() => [null, null]);
  if (now && rev === 0) lines.value = now;
  if (ended) passes.value = ended;
}

/** The kinds of the models' lines: each model's, then the description model's tag checks and new names (board 93). */
const MODEL_KINDS: readonly api.LineKind[] = ["describe", "match", "resolve"];

/** Whether a line is model work: held, paused and stopped with the models. */
export const modelLine = (l: api.JobStatus): boolean => MODEL_KINDS.some((k) => k === l.kind);

/** The order of a model's line: its role's place, then its name. */
const roleAt = (l: api.JobStatus): number => {
  const at = ROLES.findIndex((r) => r === l.role);
  return at < 0 ? ROLES.length : at;
};

/** Whether a line started elsewhere runs: only then is it shown (rule 10). */
const running = (l: api.JobStatus): boolean => l.state !== "idle";

/** The lines of a group, in the order of its kinds. */
function linesOf(id: GroupId): api.JobStatus[] {
  const kinds = KINDS[id];
  const mine = lines.value.filter((l) => kinds.some((k) => k === l.kind));
  if (id === "models")
    return [...mine].sort(
      (a, b) =>
        kinds.indexOf(kindOf(a)) - kinds.indexOf(kindOf(b)) || roleAt(a) - roleAt(b) || a.model.localeCompare(b.model),
    );
  if (id === "elsewhere") return mine.filter(running);
  return [...mine].sort((a, b) => kinds.indexOf(kindOf(a)) - kinds.indexOf(kindOf(b)));
}

/** A line's kind; one this screen does not know reads as the last of its order. */
export function kindOf(l: api.JobStatus): api.LineKind {
  return api.LINE_KINDS.find((k) => k === l.kind) ?? "transfer";
}

/** Upkeep folds while all of it is up to date: none of its cards works, waits, is paused or has failed (board 61, rule 1). */
export const folds = (group: readonly api.JobStatus[]): boolean =>
  group.length > 0 && group.every((l) => cardState(l) === "idle" && l.failed === 0);

// ---- a card's state (board 61, rules 2 to 4) ----

/** The state of a card: one of JobCard's six. */
export type CardState = "working" | "waiting" | "held" | "paused" | "failed" | "idle";

/** Whether the owner paused the line's kind: one by one, all work, or for an hour. */
export function pausedByYou(l: api.JobStatus): boolean {
  const bg = jobs.background.value;
  if (!bg || !l.pausable) return false;
  return (
    jobs.pausedKinds().includes(l.kind) || bg.reason === api.REASON_USER_PAUSE || bg.override === api.OVERRIDE_PAUSE
  );
}

/** The stop that stops a line: a failed write or a full drive holds every line with its reason; the worker that gave up, the models. */
export function stopOf(l: api.JobStatus, workerState: string | undefined): jobs.Stop | null {
  const stop = jobs.stop(workerState);
  if (stop === null) return null;
  if (stop === "worker") return modelLine(l) ? stop : null;
  return l.reason === stop ? stop : null;
}

/** The model server's codes that stop a model's card until the owner acts (board 85): it ended by itself twice, or llama-server is not there. */
const SERVER_STOPS: readonly string[] = [api.REASON_ENDED_TWICE, api.REASON_NO_PROGRAM];

/** Whether a model's card is stopped by its server. */
export const serverStopped = (l: api.JobStatus): boolean => modelLine(l) && SERVER_STOPS.includes(l.reason);

/** A card's one state: stopped, paused by you, held by the machine, or the line's own. */
export function cardState(l: api.JobStatus, workerState?: string): CardState {
  if (stopOf(l, workerState) || serverStopped(l)) return "failed";
  if (l.state === "paused" || pausedByYou(l)) return "paused";
  return api.LINE_STATES.find((s) => s === l.state) ?? "idle";
}

/** The kinds the owner paused one by one, as lines: their names come from them. */
export const pausedLines = (): api.JobStatus[] => {
  const kinds = jobs.pausedKinds();
  return lines.value.filter((l, at, all) => kinds.includes(l.kind) && all.findIndex((o) => o.kind === l.kind) === at);
};

/** Whether the models' one pause is on: their heading offers Resume in place of Pause (board 61, Q1). */
export const modelsPaused = (): boolean => jobs.pausedKinds().includes("describe");

/** The groups to show: every group with lines; Started elsewhere only while something in it runs. */
export function groups(): Group[] {
  return GROUPS.map((id) => {
    const of = linesOf(id);
    return { id, lines: of, folded: id === "upkeep" && folds(of) };
  }).filter((g) => g.lines.length > 0);
}

/** When any line of a group last finished, 0 for never. */
export const lastOf = (group: readonly api.JobStatus[]): number => Math.max(0, ...group.map((l) => l.lastMs));

/** The key Failures takes for a line: its kind, or "describe:<model>", "match:<model>" or "resolve:<model>" for a model's. */
export const failKey = (l: api.JobStatus): string => (modelLine(l) ? `${l.kind}:${l.model}` : l.kind);

/** The first line at work while the pill has nothing to say (work started elsewhere); null for none. */
export const busyLine = (): api.JobStatus | null => lines.value.find((l) => l.state === "working") ?? null;

/** The first held line when no line works: the heading says it waits, not that it runs (rule 4); null for none. */
export const heldLine = (): api.JobStatus | null =>
  busyLine() ? null : (lines.value.find((l) => l.state === "held") ?? null);

/** The failed files of every line. */
export const failedAll = (): number => lines.value.reduce((n, l) => n + l.failed, 0);

/** A choice of the failures' list: all, or one line's. */
export interface FailChoice {
  key: string;
  line: api.JobStatus | null;
  count: number;
}

/** The choices of the failures' list: All, then each line with failures. */
export function failChoices(): FailChoice[] {
  const each = lines.value.filter((l) => l.failed > 0).map((l) => ({ key: failKey(l), line: l, count: l.failed }));
  return [{ key: api.ALL_KINDS, line: null, count: failedAll() }, ...each];
}

/** Back to nothing read: for tests. */
export function reset(): void {
  stops.forEach((stop) => stop());
  stops = [];
  rev = 0;
  lines.value = [];
  passes.value = [];
}
