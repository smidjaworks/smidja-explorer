// The start-up window (design boards "Start-up" and 44): what the app shows
// in place of itself when its data folder cannot be reached, while it
// moves, while its databases are updated, and while library.db is checked
// or when it is damaged. Settling it starts the app again; the Go side does
// that.

import { signal } from "@preact/signals";
import * as api from "./api";

/** Whether this page is the start-up window rather than the app. */
export const isStartup = (search: string): boolean => new URLSearchParams(search).has("startup");

/** What stopped the start; null until it is read. */
export const problem = signal<api.StartupProblem | null>(null);
/** A chosen folder with no library, waiting for the owner to agree to a new one; null when none. */
export const asking = signal<string | null>(null);
/** Try again found the folder still away. */
export const stillAway = signal(false);
/** Why the last step failed; null when nothing went wrong. */
export const failed = signal<api.ApiError | null>(null);
/** How far moving the data folder is; null before it starts. */
export const moving = signal<api.MoveProgress | null>(null);

/** How far bringing the databases up to date is; null before it starts. */
export const updating = signal<api.UpdateProgress | null>(null);

/** How far the check of library.db is, and what can be done when it failed; null before it starts. */
export const checking = signal<api.LibraryCheck | null>(null);

/** How often the window asks how far a move or an update is. */
export const MOVE_POLL_MS = 250;

/**
 * Asks `read` now and every MOVE_POLL_MS, and hands each answer to `take`;
 * a failed ask is skipped. It stops asking after an answer `last` says is
 * the last. Returns the function that stops it.
 */
function poll<T>(read: () => Promise<T>, take: (answer: T) => void, last?: (answer: T) => boolean): () => void {
  let timer: ReturnType<typeof setInterval> | undefined;
  const ask = (): void => {
    read().then(
      (answer) => {
        take(answer);
        if (last?.(answer)) clearInterval(timer);
      },
      () => undefined,
    );
  };
  ask();
  timer = setInterval(ask, MOVE_POLL_MS);
  return () => clearInterval(timer);
}

/** Reads the problem. */
export async function load(): Promise<void> {
  await api.failInto(failed, async () => (problem.value = await api.startupProblem()));
}

/**
 * Starts moving the data folder and follows it until the app starts again
 * and this window closes. Returns the function that stops following.
 */
export function follow(): () => void {
  void api.startupBeginMove();
  return poll(api.startupMoveProgress, (p) => (moving.value = p));
}

/**
 * Starts bringing the databases up to date and follows it until the app
 * starts again, or until it failed. Returns the function that stops following.
 */
export function followUpdate(): () => void {
  void api.startupBeginUpdate();
  return poll(
    api.startupUpdateProgress,
    (p) => (updating.value = p),
    (p) => p.failed,
  );
}

/**
 * Starts the check of library.db and follows it until it passes and the app
 * starts again, until the update after it takes over, or until it failed.
 * Returns the function that stops following.
 */
export function followCheck(): () => void {
  void api.startupBeginCheck();
  return poll(
    api.startupCheckProgress,
    (p) => (checking.value = p),
    (p) => p.state === "damaged" || p.state === "updating",
  );
}

/** What the window offers for a damaged library.db, in the board's order (board 44). */
export interface DamagedChoices {
  /** The primary button: the copy from before the last update when there is one, else a new library. */
  first: "copy" | "fresh";
  /** A new library is filled from the last export, when there is one. */
  fromExport: boolean;
  /** "Open it anyway" is offered: not when an update is due. */
  canOpen: boolean;
}

/** The choices a failed check leaves. */
export function choicesFor(check: api.LibraryCheck): DamagedChoices {
  return {
    first: check.copyPath ? "copy" : "fresh",
    fromExport: check.exportPath !== "",
    canOpen: check.canOpen,
  };
}

/** How far a move or an update is, from 0 to 100; 0 until it is known. */
export function percentOf(now: { done: number; total: number } | null): number {
  return now && now.total > 0 ? (now.done / now.total) * 100 : 0;
}

/** The name of a file from its full path. */
export function fileName(path: string): string {
  return path.split(/[\\/]/).pop() ?? path;
}

/** How far the check is, from 0 to 100; full once it passed. */
export function checkPercent(check: api.LibraryCheck | null): number {
  if (!check) return 0;
  if (check.state !== "checking") return 100;
  return check.total > 0 ? Math.min(100, (check.done / check.total) * 100) : 0;
}

/** Puts the copy from before the last update in place; the app starts again. */
export async function useCopy(): Promise<void> {
  failed.value = null;
  await api.failInto(failed, api.startupUseCopy);
}

/** Sets the damaged file aside and starts a new library; the app starts again. */
export async function startFresh(): Promise<void> {
  failed.value = null;
  await api.failInto(failed, api.startupStartFresh);
}

/** Opens the damaged file as it is; the app starts again with its work paused. */
export async function openAnyway(): Promise<void> {
  failed.value = null;
  await api.failInto(failed, api.startupOpenAnyway);
}

/** Opens the folder of the log. */
export async function showLog(): Promise<void> {
  await api.failInto(failed, api.startupShowLog);
}

/** Looks for the data folder again; the app starts when it is there. */
export async function tryAgain(): Promise<void> {
  await api.failInto(failed, async () => (stillAway.value = !(await api.startupTryAgain())));
}

/** Asks for another data folder. One without a library is asked about first. */
export async function choose(title: string): Promise<void> {
  failed.value = null;
  await api.failInto(failed, async () => {
    const got = await api.startupChoose(title);
    if (got.path && !got.hasLibrary) asking.value = got.path;
  });
}

/** The owner agreed: a new, empty library in the folder asked about. */
export async function startNew(): Promise<void> {
  const path = asking.value;
  if (!path) return;
  await api.failInto(failed, () => api.startupStartNew(path));
}

/** Back from the question to the first dialog. */
export function back(): void {
  asking.value = null;
}

export const quit = (): Promise<void> => api.startupQuit();
