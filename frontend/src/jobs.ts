// The background work as the status line shows it: how far the thumbnail
// backlog is, and the one pause button of phase 1a (ADR 0026). What is on
// screen is made whatever this says.

import { signal } from "@preact/signals";
import * as api from "./api";
import { load as loadLimits, runNowMinutes } from "./limits";
import * as modelwork from "./modelwork";

/** The thumbnail backlog; null until it is known. */
export const thumbnails = signal<api.JobStatus | null>(null);

/** Whether background work runs, and why not; null until it is known. */
export const background = signal<api.BackgroundState | null>(null);

let progressRev = 0;

const thumbnailsOf = (jobs: readonly api.JobStatus[]): api.JobStatus | null =>
  jobs.find((j) => j.kind === "thumbnail") ?? null;

/** Why the app holds the work by itself: a full-screen program in front, or the battery (ADR 0021). */
export type HoldReason = "game" | "battery";

/**
 * What stops the work until the owner acts, by how serious it is (boards 28
 * and 44): library.db is damaged, the data drive is full, a write failed,
 * the worker gave up.
 */
export type Stop = "library_damaged" | "disk_full" | "write_failed" | "worker";

/** The most serious stop, or null when none; workerState is the worker's state. */
export function stop(workerState: string | undefined): Stop | null {
  const reason = background.value?.reason;
  if (reason === api.REASON_LIBRARY_DAMAGED) return "library_damaged";
  if (reason === api.REASON_DISK_FULL) return "disk_full";
  if (reason === api.REASON_WRITE_FAILED) return "write_failed";
  if (workerState === api.WORKER_FAILED) return "worker";
  return null;
}

/**
 * What the pill says: a stop, the owner's pause, the app's own hold, how far
 * the backlog is, how many files failed once it is done, or nothing. A stop
 * shows always; a hold only while there is work it holds.
 */
export type Pill =
  | { kind: "stopped"; stop: Stop }
  | { kind: "paused" }
  | { kind: "pausedUntil"; untilMs: number }
  | { kind: "held"; reason: HoldReason }
  | { kind: "progress"; done: number; total: number }
  | { kind: "runNow"; untilMs: number }
  | { kind: "override"; untilMs: number }
  | { kind: "heavyHeld"; hold: HeavyHold; program: string }
  | { kind: "models"; role: modelwork.Role; done: number; total: number }
  | { kind: "failed"; count: number }
  | { kind: "kindsPaused"; count: number }
  | null;

/**
 * The pill says one thing, the first that holds (boards 6 and 61): a stop,
 * the owner's pause, "Pause for an hour", the override past the battery and
 * a full-screen program, the thumbnails, then the models' work: "Run now",
 * why they are held, or how far they are; failures; else the kinds the
 * owner paused one by one.
 */
export function pill(workerState?: string): Pill {
  const stopped = stop(workerState);
  if (stopped) return { kind: "stopped", stop: stopped };
  const bg = background.value;
  if (bg?.override === api.OVERRIDE_PAUSE) return { kind: "pausedUntil", untilMs: bg.untilMs };
  if (bg?.reason === api.REASON_USER_PAUSE) return { kind: "paused" };
  if (overriding()) return { kind: "override", untilMs: bg?.untilMs ?? 0 };
  return workPill(bg);
}

/** The work's part of the pill: the thumbnails, then the models, each unless you paused it; then the kinds you paused, then failures. */
function workPill(bg: api.BackgroundState | null): Pill {
  const t = thumbnails.value;
  if (!t) return null;
  const left = t.pending + t.running;
  const paused = pausedKinds();
  if (left > 0 && !paused.includes("thumbnail")) {
    const held = holdReason(bg?.reason);
    return held ? { kind: "held", reason: held } : { kind: "progress", done: t.done, total: t.done + left };
  }
  const models = paused.includes("describe") ? null : modelPill(bg);
  return models ?? kindsPill() ?? (t.failed > 0 ? { kind: "failed", count: t.failed } : null);
}

/** The kinds paused one by one, while nothing else has a word for the pill (board 61, rule 10). */
function kindsPill(): Pill {
  const count = pausedKinds().length;
  return count > 0 ? { kind: "kindsPaused", count } : null;
}

/** The kinds the owner paused one by one (board 61). */
export const pausedKinds = (): readonly string[] => background.value?.pausedKinds ?? [];

/** Whether all work runs past the battery and a full-screen program now, as the owner chose after "Resume now" or "Run now" asked (ADR 0021). */
export const overriding = (): boolean => background.value?.overrideHolds === true;

/** The hold "Resume now" or "Run now" would override, which it asks about first: the battery or a full-screen program; null for none (board 61, rule 6). */
export function overridable(): HoldReason | null {
  const bg = background.value;
  return holdReason(bg?.reason) ?? holdReason(bg?.heavyReason);
}

/** Why the models are held, as the pill says it (board 6). */
export type HeavyHold = HoldReason | "gpu_busy" | "program" | "schedule" | "manual" | "gpu_memory";

const heavyHolds: readonly HeavyHold[] = ["game", "battery", "gpu_busy", "schedule", "manual", "gpu_memory"];

/** The hold of a heavy reason, with the program's name for a listed one; null while the models may run, or for the short check of the card. */
export function heavyHold(reason: string | undefined): { hold: HeavyHold; program: string } | null {
  if (!reason) return null;
  if (reason.startsWith(api.REASON_PROGRAM))
    return { hold: "program", program: reason.slice(api.REASON_PROGRAM.length) };
  const hold = heavyHolds.find((h) => h === reason);
  return hold ? { hold, program: "" } : null;
}

/** The models' part of the pill, while one of them has work: "Run now", a hold, or how far it is. */
function modelPill(bg: api.BackgroundState | null): Pill {
  const line = modelwork.working();
  if (!line) return null;
  const held = heavyHold(bg?.heavyReason);
  if (bg?.override === api.OVERRIDE_RUN_NOW && !held) return { kind: "runNow", untilMs: bg.untilMs };
  if (held) return { kind: "heavyHeld", ...held };
  return { kind: "models", role: line.role, done: line.done, total: line.total };
}

function holdReason(reason: string | undefined): HoldReason | null {
  if (reason === api.REASON_GAME) return "game";
  if (reason === api.REASON_BATTERY) return "battery";
  return null;
}

/** Listens to the progress and the pause, and asks for both once. */
export function start(): void {
  tick();
  void loadLimits(); // the run-now limit, for Run now and Resume now
  api.onJobsProgress((rev, jobs) => {
    if (rev <= progressRev) return;
    progressRev = rev;
    thumbnails.value = thumbnailsOf(jobs);
  });
  api.onBackground((state) => {
    if (background.value && state.rev < background.value.rev) return;
    clock.value = Date.now(); // a new override counts from now, not from the last tick
    background.value = state;
  });
  api
    .jobStatus()
    .then((jobs) => {
      if (progressRev === 0) thumbnails.value = thumbnailsOf(jobs);
    })
    .catch(() => undefined); // the next jobs.progress says it
  api
    .background()
    .then((state) => {
      if (!background.value) background.value = state;
    })
    .catch(() => undefined);
}

/** Holds the backlog. The event that follows changes the pill. */
export async function pause(): Promise<void> {
  await api.pauseBackground().catch(() => undefined);
}

export async function resume(): Promise<void> {
  await api.resumeBackground().catch(() => undefined);
}

/** Writes once more after a write failed; the event that follows says whether it worked. */
export async function tryAgain(): Promise<void> {
  await api.tryWritesAgain().catch(() => undefined);
}

/** Starts the worker again; its worker.state events follow. */
export async function restartWorker(): Promise<void> {
  await api.restartWorker().catch(() => undefined);
}

// ---- the overrides of phase 4 (ADR 0047 §12, boards 6 and 7) ----

/** "Run now": the models run up to the run-now limit whatever the card, the list and the hours say. */
export async function runNow(): Promise<void> {
  await api.runNow(runNowMinutes()).catch(() => undefined);
}

/** "Run now" with all work also past the battery and a full-screen program until the run-now limit; the UI asks first. */
export async function runNowPastHolds(): Promise<void> {
  await api.runNowPastHolds().catch(() => undefined);
}

// ---- the owner's pause of one kind (board 61, ADR 0021) ----

/** Pauses one kind; the event that follows marks its card. */
export async function pauseKind(kind: string): Promise<void> {
  await api.pauseKind(kind).catch(() => undefined);
}

/** Lets one kind go on; while all work is paused the other kinds stay paused. */
export async function resumeKind(kind: string): Promise<void> {
  await api.resumeKind(kind).catch(() => undefined);
}

/** "Resume now" on a kind ("" all): ends its pause and a timed pause, nothing more; with overrideHolds, which the UI asks about first, all work also runs past the battery and a full-screen program until the run-now limit. */
export async function resumeNow(kind: string, overrideHolds: boolean): Promise<void> {
  await api.resumeNow(kind, overrideHolds).catch(() => undefined);
}

/** Ends "Run now". */
export async function stopRunNow(): Promise<void> {
  await api.endRunNow().catch(() => undefined);
}

/** "Pause for an hour": all background work waits an hour. */
export async function pauseForAnHour(): Promise<void> {
  await api.pauseFor().catch(() => undefined);
}

/** Ends "Pause for an hour" early. */
export async function endPause(): Promise<void> {
  await api.endPause().catch(() => undefined);
}

/** The time the pill counts an override's minutes from; it moves every half minute. */
export const clock = signal(Date.now());
let ticking: ReturnType<typeof setInterval> | undefined;

/** Moves the clock every half minute, once. */
export function tick(): void {
  ticking ??= setInterval(() => (clock.value = Date.now()), 30_000);
}

/** Whether "Run now" is in force. */
export const runningNow = (): boolean => background.value?.override === api.OVERRIDE_RUN_NOW;

/** Minutes left of an override that ends at untilMs, rounded up; 0 once it is over. */
export const minutesLeft = (untilMs: number, now = clock.value): number =>
  Math.max(0, Math.ceil((untilMs - now) / 60_000));
