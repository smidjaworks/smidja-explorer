// The background work as the status line shows it: how far the thumbnail
// backlog is, and the one pause button of phase 1a (ADR 0026). What is on
// screen is made whatever this says.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as boot from "./boot";
import { holdOf, stopOf, type Hold, type Stop } from "./holds";
import { load as loadLimits, runNowMinutes } from "./limits";
import * as modelwork from "./modelwork";
import * as problem from "./problem";
import { live } from "./live";

/** The thumbnail backlog; null until it is known. */
export const thumbnails = signal<api.JobStatus | null>(null);

/** Whether background work runs, and why not; null until it is known. */
export const background = signal<api.BackgroundState | null>(null);

let progressRev = 0;

const thumbnailsOf = (jobs: readonly api.JobStatus[]): api.JobStatus | null =>
  jobs.find((j) => j.kind === "thumbnail") ?? null;

/** Why the app holds the work by itself: a full-screen program in front, or the battery (ADR 0021). */
export type HoldReason = "game" | "battery";

export type { Stop };

/** The most serious stop, or null when none; workerState is the worker's state. */
export function stop(workerState: string | undefined): Stop | null {
  return stopOf(background.value?.reason) ?? (workerState === api.WORKER_FAILED ? "worker" : null);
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
  | { kind: "kindsPaused"; count: number; only: string }
  | { kind: "modelsWait"; count: number }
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
  const models = paused.includes("describe") ? waitPill() : modelPill(bg);
  return models ?? kindsPill() ?? (t.failed > 0 ? { kind: "failed", count: t.failed } : null);
}

/** The models while they run only when the owner says, with pictures waiting: not a pause (board 174, Q3). */
function waitPill(): Pill {
  const count = modelwork.leftInAll();
  return count > 0 ? { kind: "modelsWait", count } : null;
}

/** The kinds paused one by one, while nothing else has a word for the pill (board 61, rule 10); the one kind named when it is alone (board 174, Q2). */
function kindsPill(): Pill {
  const kinds = ownPausedKinds();
  return kinds.length > 0
    ? { kind: "kindsPaused", count: kinds.length, only: kinds.length === 1 ? (kinds[0] ?? "") : "" }
    : null;
}

/** The kinds the owner paused one by one (board 61). */
export const pausedKinds = (): readonly string[] => background.value?.pausedKinds ?? [];

/** The kinds the owner paused one by one, without the models' setting "Run models only when I say", which is no pause (board 174). */
export const ownPausedKinds = (): readonly string[] => pausedKinds().filter((k) => k !== "describe");

/** Whether all work runs past the battery and a full-screen program now, as the owner chose after "Resume now" or "Run now" asked (ADR 0021). */
export const overriding = (): boolean => background.value?.overrideHolds === true;

/** The hold "Resume now" or "Run now" would override, which it asks about first: the battery or a full-screen program; null for none (board 61, rule 6). */
export function overridable(): HoldReason | null {
  const bg = background.value;
  return holdReason(bg?.reason) ?? holdReason(bg?.heavyReason);
}

/** Why the models are held, as the pill says it (board 6): a hold of the machine's, not your pause. */
export type HeavyHold = Exclude<Hold, "user_pause">;

/** The hold of a heavy reason, with the program's name for a listed one; null while the models may run, while you paused them, or for the short check of the card. */
export function heavyHold(reason: string | undefined): { hold: HeavyHold; program: string } | null {
  const held = holdOf(reason);
  if (!held || held.hold === "user_pause") return null;
  return { hold: held.hold, program: held.program };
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

/** The models' pause is a mode kept in the settings (board 135): the settings held follow what Go says it is. */
function followMode(mode: string | undefined): void {
  if (mode && boot.info.value && boot.info.value.settings.backgroundMode !== mode) boot.show({ backgroundMode: mode });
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
    followMode(state.mode);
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

/** Runs an owner's action on the background work: the event that follows says it worked; a refusal, which no event follows, shows as the window's problem. */
async function act(call: () => Promise<unknown>): Promise<void> {
  await problem.attempt(call);
}

/** Holds the backlog. The event that follows changes the pill. */
export async function pause(): Promise<void> {
  await act(() => api.pauseBackground());
}

export async function resume(): Promise<void> {
  await act(() => api.resumeBackground());
}

/** Writes once more after a write failed; the event that follows says whether it worked. */
export async function tryAgain(): Promise<void> {
  await act(() => api.tryWritesAgain());
}

/** Starts the worker again; its worker.state events follow. */
export async function restartWorker(): Promise<void> {
  await act(() => api.restartWorker());
}

// ---- the overrides of phase 4 (ADR 0047 §12, boards 6 and 7) ----

/** "Run now": the models run up to the run-now limit whatever the card, the list and the hours say. */
export async function runNow(): Promise<void> {
  await act(() => api.runNow(runNowMinutes()));
}

/** "Run now" with all work also past the battery and a full-screen program until the run-now limit; the UI asks first. */
export async function runNowPastHolds(): Promise<void> {
  await act(() => api.runNowPastHolds());
}

// ---- the owner's pause of one kind (board 61, ADR 0021) ----

/** Pauses one kind; the event that follows marks its card. */
export async function pauseKind(kind: string): Promise<void> {
  await act(() => api.pauseKind(kind));
}

/** Lets one kind go on; while all work is paused the other kinds stay paused. */
export async function resumeKind(kind: string): Promise<void> {
  await act(() => api.resumeKind(kind));
}

/** "Resume now" on a kind ("" all): ends its pause and a timed pause, nothing more; with overrideHolds, which the UI asks about first, all work also runs past the battery and a full-screen program until the run-now limit. */
export async function resumeNow(kind: string, overrideHolds: boolean): Promise<void> {
  await act(() => api.resumeNow(kind, overrideHolds));
}

/** Ends "Run now". */
export async function stopRunNow(): Promise<void> {
  await act(() => api.endRunNow());
}

/** "Pause for an hour": all background work waits an hour. */
export async function pauseForAnHour(): Promise<void> {
  await act(() => api.pauseFor());
}

/** Ends "Pause for an hour" early. */
export async function endPause(): Promise<void> {
  await act(() => api.endPause());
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

// Kept up to date with Go (live.ts).
live("jobs", { listen: start });
