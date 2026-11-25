// The start-up window (design board "Start-up"): what the app shows in
// place of itself when its data folder cannot be reached. Settling it starts
// the app again; the Go side does that.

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

/** Reads the problem. */
export async function load(): Promise<void> {
  try {
    problem.value = await api.startupProblem();
  } catch (err) {
    failed.value = api.toApiError(err);
  }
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
