// Copy files from subfolders (design board 55): the files of every
// subfolder, at every level, copied into the folder; the subfolders stay as
// they are. Go looks first and says what would happen; the owner confirms,
// choosing ahead what a taken name gets; the copy is a transfer (board 23).

import { signal } from "@preact/signals";
import * as api from "./api";
import * as problem from "./problem";
import { live } from "./live";

/** The folder the files are copied into. */
export interface Folder {
  id: number;
  name: string;
}

/** Where it is: Go looking, the plan to confirm, or nothing to copy. */
export type CopyUpNow =
  | { phase: "looking"; folder: Folder; done: number; total: number; shown: boolean }
  | { phase: "confirm"; plan: api.CopyUpPlan }
  | { phase: "nothing"; plan: api.CopyUpPlan };

export const now = signal<CopyUpNow | null>(null);
/** The answer chosen ahead for a taken name. */
export const taken = signal<api.TakenChoice>("ask");

/** A quick look shows nothing; one that takes longer shows its dialog. */
export const SHOW_AFTER_MS = 1000;

/** The subfolders each copy came from, by transfer, for its toast. */
const subfolders = new Map<number, number>();

/** How many subfolders the copy of a transfer came from; undefined when it is not one. */
export function subfoldersOf(transfer: number): number | undefined {
  const n = subfolders.get(transfer);
  subfolders.delete(transfer);
  return n;
}

/** Starts the look through the folder's subfolders, unless one runs. */
export async function begin(folder: Folder): Promise<void> {
  if (now.value?.phase === "looking") return;
  now.value = { phase: "looking", folder, done: 0, total: 0, shown: false };
  const timer = setTimeout(() => showLook(folder.id), SHOW_AFTER_MS);
  try {
    const plan = await api.copyUpPlan(folder.id);
    taken.value = "ask";
    now.value = { phase: plan.copy === 0 ? "nothing" : "confirm", plan };
  } catch (err) {
    now.value = null;
    if (!stopped(err)) problem.complain(err);
  } finally {
    clearTimeout(timer);
  }
}

const stopped = (err: unknown): boolean => api.toApiError(err).reason === "look_stopped";

/** Shows the dialog of a look still running for the folder. */
function showLook(folder: number): void {
  const look = now.value;
  if (look?.phase === "looking" && look.folder.id === folder) now.value = { ...look, shown: true };
}

/** Takes how far the look is. */
export function progress(p: api.LookProgress): void {
  const look = now.value;
  if (look?.phase === "looking") now.value = { ...look, done: p.done, total: p.total };
}

/** Stops the look; nothing was copied. */
export function stop(): void {
  void api.stopCopyUpPlan().catch(problem.complain);
}

/** Closes the look's dialog; the plan shows when it is made. */
export function hide(): void {
  const look = now.value;
  if (look?.phase === "looking") now.value = { ...look, shown: false };
}

/** Closes the confirm or the nothing dialog: nothing is copied. */
export function close(): void {
  now.value = null;
}

/** Copies the plan confirmed; the transfer shows it from here. */
export async function confirm(): Promise<void> {
  const shown = now.value;
  if (shown?.phase !== "confirm") return;
  now.value = null;
  await problem.attempt(async () => {
    const id = await api.copyUp(shown.plan.id, taken.value);
    subfolders.set(id, shown.plan.subfolders);
  });
}

/** Listens to the look's progress. */
export function listen(): () => void {
  return api.onCopyUpLook(progress);
}

// Kept up to date with Go (live.ts).
live("copyup", { listen });
