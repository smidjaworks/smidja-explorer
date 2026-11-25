// The start-up window (design board "Start-up"): what the app shows in
// place of itself when its data folder cannot be reached, or while it moves.
// Settling it starts the app again; the Go side does that.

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

/** How often the window asks how far a move or an update is. */
export const MOVE_POLL_MS = 250;

/** Reads the problem. */
export async function load(): Promise<void> {
  try {
    problem.value = await api.startupProblem();
  } catch (err) {
    failed.value = api.toApiError(err);
  }
}

/**
 * Starts moving the data folder and follows it until the app starts again
 * and this window closes. Returns the function that stops following.
 */
export function follow(): () => void {
  void api.startupBeginMove();
  const read = (): void => {
    api.startupMoveProgress().then(
      (p) => (moving.value = p),
      () => undefined,
    );
  };
  read();
  const timer = setInterval(read, MOVE_POLL_MS);
  return () => clearInterval(timer);
}

/**
 * Starts bringing the databases up to date and follows it until the app
 * starts again, or until it failed. Returns the function that stops following.
 */
export function followUpdate(): () => void {
  void api.startupBeginUpdate();
  let timer: ReturnType<typeof setInterval> | undefined;
  const read = (): void => {
    api.startupUpdateProgress().then(
      (p) => {
        updating.value = p;
        if (p.failed) clearInterval(timer);
      },
      () => undefined,
    );
  };
  read();
  timer = setInterval(read, MOVE_POLL_MS);
  return () => clearInterval(timer);
}

/** Looks for the data folder again; the app starts when it is there. */
export async function tryAgain(): Promise<void> {
  stillAway.value = !(await api.startupTryAgain());
}

/** Asks for another data folder. One without a library is asked about first. */
export async function choose(title: string): Promise<void> {
  try {
    failed.value = null;
    const got = await api.startupChoose(title);
    if (got.path && !got.hasLibrary) asking.value = got.path;
  } catch (err) {
    failed.value = api.toApiError(err);
  }
}

/** The owner agreed: a new, empty library in the folder asked about. */
export async function startNew(): Promise<void> {
  const path = asking.value;
  if (!path) return;
  try {
    await api.startupStartNew(path);
  } catch (err) {
    failed.value = api.toApiError(err);
  }
}

/** Back from the question to the first dialog. */
export function back(): void {
  asking.value = null;
}

export const quit = (): Promise<void> => api.startupQuit();
