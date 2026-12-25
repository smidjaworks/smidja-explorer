// The start-up window (design boards "Start-up" and 44): what the app shows
// in place of itself when its data folder cannot be reached, while it
// moves, while its databases are updated, and while library.db is checked
// or when it is damaged. Settling it starts the app again; the Go side does
// that.

import { signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import { poll } from "./poll";

/** Whether this page is the start-up window rather than the app. */
export const isStartup = (search: string): boolean => new URLSearchParams(search).has("startup");

/** Whether this window, the app's or the start-up one, is out of sight for a check (REFLIB_BACKGROUND): the shell adds `background` to its address. */
export const isOutOfSight = (search: string): boolean => new URLSearchParams(search).has("background");

/** What stopped the start; null until it is read. */
export const problem = signal<api.StartupProblem | null>(null);
/** A chosen folder with no library, waiting for the owner to agree to a new one; null when none. */
export const asking = signal<string | null>(null);
/** Try again found the folder still away. */
export const stillAway = signal(false);
const steps = failure();
/** Why the last step failed; null when nothing went wrong. */
export const failed = steps.error;
/** How far moving the data folder is; null before it starts. */
export const moving = signal<api.MoveProgress | null>(null);

/** How far bringing the databases up to date is; null before it starts. */
export const updating = signal<api.UpdateProgress | null>(null);

/** How far the check of library.db is, and what can be done when it failed; null before it starts. */
export const checking = signal<api.LibraryCheck | null>(null);

/** How often the window asks how far a move or an update is. */
export const MOVE_POLL_MS = 250;

/**
 * A choice that starts the app again is carried out: the copy or a new
 * library put in place takes a while. It stays so once it worked, until the
 * app has started again and this window closes, so no second choice is made.
 */
export const choosing = signal(false);

/** Carries out a choice that starts the app again, unless one is under way. */
async function settle(call: () => Promise<void>): Promise<void> {
  if (choosing.value) return;
  choosing.value = true;
  if (!(await steps.run(call))) choosing.value = false;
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
  return poll(api.startupMoveProgress, (p) => (moving.value = p), { every: MOVE_POLL_MS });
}

/**
 * Starts bringing the databases up to date and follows it until the app
 * starts again, or until it failed. Returns the function that stops following.
 */
export function followUpdate(): () => void {
  void api.startupBeginUpdate();
  return poll(api.startupUpdateProgress, (p) => (updating.value = p), { every: MOVE_POLL_MS, last: (p) => p.failed });
}

/**
 * Starts the check of library.db and follows it until it passes and the app
 * starts again, until the update after it takes over, or until it failed.
 * Returns the function that stops following.
 */
export function followCheck(): () => void {
  void api.startupBeginCheck();
  return poll(api.startupCheckProgress, (p) => (checking.value = p), {
    every: MOVE_POLL_MS,
    last: (p) => p.state === "damaged" || p.state === "updating" || p.state === "copy_failed",
  });
}

/** What the window offers for a damaged library.db, in the board's order (board 44). */
export interface DamagedChoices {
  /** The primary button: the newest copy that passes its check when there is one, else a new library. */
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

/** How far the check is, from 0 to 100; full once it passed. */
export function checkPercent(check: api.LibraryCheck | null): number {
  if (!check) return 0;
  if (check.state !== "checking") return 100;
  return check.total > 0 ? Math.min(100, (check.done / check.total) * 100) : 0;
}

/** Each new round of the check: a restore from another copy follows the check again (board 122). */
export const round = signal(0);
/** The copies offered after the chosen one failed its check, newest first; null until asked for. */
export const copiesOffered = signal<readonly api.LibraryCopy[] | null>(null);
/** The copy chosen among them: its path. */
export const copyChosen = signal("");

/** The copies that failed their check at this start: never offered again. */
const failedCopies = new Set<string>();

/** Lists the other copies a restore can go back to, the newest chosen: not the one that just failed, nor one that failed before. */
export async function chooseAnother(): Promise<void> {
  const failedNow = checking.value?.restorePath ?? "";
  if (failedNow !== "") failedCopies.add(failedNow);
  await steps.run(async () => {
    const others = otherCopies(await api.startupRestoreCopies(), failedCopies);
    copyChosen.value = others[0]?.path ?? "";
    copiesOffered.value = others;
  });
}

/** The copies but those that failed their check. */
export const otherCopies = (all: readonly api.LibraryCopy[], failed: ReadonlySet<string>): readonly api.LibraryCopy[] =>
  all.filter((c) => !failed.has(c.path));

/** Checks the chosen copy and puts it in place; the window follows the check again. */
export async function restoreFrom(): Promise<void> {
  const path = copyChosen.value;
  if (path === "") return;
  await steps.run(async () => {
    await api.startupRestoreFrom(path);
    copiesOffered.value = null;
    round.value += 1;
  });
}

/** Drops the restore and opens the library as it was; the app starts again. */
export async function keepLibrary(): Promise<void> {
  await steps.run(api.startupKeepLibrary);
}

/** Puts the newest copy that passes its check in place; the app starts again. */
export async function useCopy(): Promise<void> {
  await settle(api.startupUseCopy);
}

/** Sets the damaged file aside and starts a new library; the app starts again. */
export async function startFresh(): Promise<void> {
  await settle(api.startupStartFresh);
}

/** Opens the damaged file as it is; the app starts again with its work paused. */
export async function openAnyway(): Promise<void> {
  await settle(api.startupOpenAnyway);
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
  await steps.run(async () => {
    const got = await api.startupChoose(title);
    if (got.path && !got.hasLibrary) asking.value = got.path;
  });
}

/** The owner agreed: a new, empty library in the folder asked about. */
export async function startNew(): Promise<void> {
  const path = asking.value;
  if (!path) return;
  await settle(() => api.startupStartNew(path));
}

/** Back from the question to the first dialog; why a new library failed goes with it. */
export function back(): void {
  steps.dismiss();
  asking.value = null;
}

export const quit = (): Promise<void> => api.startupQuit();
