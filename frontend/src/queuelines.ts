// The Queue's lines (boards 6, 61 and 94): every kind of background work,
// one card each, in five groups in the order the work flows, every group
// and every card drawn at every moment; each card's state, the owner's
// pause of a kind among them; the passes that ended in this run, the
// passes of one line a moment apart joined into one. Read whole when the
// app starts, then followed through jobs.progress and jobs.activity.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as jobs from "./jobs";
import { ROLES } from "./modelwork";
import { attempt } from "./problem";
import { live } from "./live";

/** The lines as Go last sent them; empty until read. */
export const lines = signal<readonly api.JobStatus[]>([]);
/** The passes that ended in this run, newest first. */
export const passes = signal<readonly api.Activity[]>([]);
/** Whether the passes were read whole once: until then Recent activity holds its rows' places (board 110). */
export const passesRead = signal(false);

/** The groups of lines, in the order the work flows. */
export type GroupId = "files" | "models" | "found" | "upkeep" | "elsewhere";
export const GROUPS: readonly GroupId[] = ["files", "models", "found", "upkeep", "elsewhere"];

const KINDS: Readonly<Record<GroupId, readonly api.LineKind[]>> = {
  files: ["scan", "thumbnail", "palette", "layout", "sources", "hash"],
  models: ["describe", "match", "resolve"],
  found: ["classify", "caption_match", "merge", "census", "lookalike", "description_groups", "sequences"],
  upkeep: ["search", "cleanup", "copy", "check", "prune"],
  elsewhere: [
    "export",
    "import",
    "metadata",
    "download",
    "update",
    "transfer",
    "compare",
    "extension",
    "extension_find",
    "extension_preview",
    "pull",
  ],
};

/** A group with its lines. */
export interface Group {
  id: GroupId;
  lines: readonly api.JobStatus[];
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
      passes.value = joined(passes.value, a);
    }),
  ];
  void load();
  return () => stops.forEach((stop) => stop());
}

/** Whether two rows are one pass's: Go sends a row again with the same start as more passes join it (board 94, F3). */
const samePass = (a: api.Activity, b: api.Activity): boolean =>
  a.kind === b.kind && a.model === b.model && a.startMs === b.startMs;

/** The passes with a row that ended first, in place of the one it joined. */
export const joined = (all: readonly api.Activity[], a: api.Activity): api.Activity[] =>
  [a, ...all.filter((p) => !samePass(p, a))].slice(0, api.ACTIVITY_KEPT);

/** Reads the lines and the passes whole: when the Queue opens (rule 16), and after an event was missed. */
export async function load(): Promise<void> {
  const [now, ended] = await Promise.all([api.jobStatus(), api.activity()]).catch(() => [null, null]);
  if (now && rev === 0) lines.value = now;
  if (ended) {
    passes.value = ended;
    passesRead.value = true;
  }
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
  if (notInUse(l)) return "idle";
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

/** The groups to show, every one at every moment (board 94, rules 1 to 3): Started elsewhere with its heading even while nothing in it runs. */
export function groups(): Group[] {
  return GROUPS.map((id) => ({ id, lines: linesOf(id) })).filter((g) => g.id === "elsewhere" || g.lines.length > 0);
}

/** Whether a line stands for a role no model holds: "Not in use" (board 94, rule 4). */
export const notInUse = (l: api.JobStatus): boolean => l.reason === api.JOB_NOT_IN_USE;

/** When any line of a group last finished, 0 for never. */
export const lastOf = (group: readonly api.JobStatus[]): number => Math.max(0, ...group.map((l) => l.lastMs));

/** The key Failures takes for a line: its kind, or "describe:<model>", "match:<model>" or "resolve:<model>" for a model's. */
export const failKey = (l: api.JobStatus): string => (modelLine(l) ? `${l.kind}:${l.model}` : l.kind);

/** The key of a card: its failures' key, a role's for a role not in use. */
export const cardKey = (l: api.JobStatus): string => (notInUse(l) ? `role:${l.role}` : failKey(l));

/** Whether a line works for what the owner asked: "Describe now", "Suggest tags", "Find images for this tag". */
const asked = (l: api.JobStatus): boolean => l.now.code === "picked" || l.now.code === "tag";

/** Whether a line is of one of the groups. */
const inGroup =
  (id: GroupId) =>
  (l: api.JobStatus): boolean =>
    KINDS[id].includes(kindOf(l));

/** The order the heading names working lines in (board 94, rule 6): what was asked for, the models, new files, what the models found, work started elsewhere; Upkeep never. */
const busyOrder: readonly ((l: api.JobStatus) => boolean)[] = [
  asked,
  modelLine,
  inGroup("files"),
  inGroup("found"),
  inGroup("elsewhere"),
];

/** The line at work the heading names while the pill has nothing to say; null for none. */
export function busyLine(): api.JobStatus | null {
  const working = lines.value.filter((l) => l.state === "working");
  for (const holds of busyOrder) {
    const line = working.find(holds);
    if (line) return line;
  }
  return null;
}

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
  passesRead.value = false;
}

/** Start again on the card of a model server that ended by itself twice (board 110): it may start, and the lines follow by their events. A refusal shows as the window's problem. */
export const startServerAgain = (): Promise<boolean> => attempt(() => api.startServerAgain());

// Kept up to date with Go (live.ts).
live("queuelines", { listen: start, after: ["jobs"] });
