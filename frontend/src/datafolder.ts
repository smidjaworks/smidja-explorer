// The data folder in the settings (design board 7): where it is, moving it,
// and the old folder a move kept, which stays named until the owner hides
// the note. The app never deletes that folder.

import { signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import { live } from "./live";
import { say } from "./notice";

/** The data folder; null until it is read. */
export const info = signal<api.DataFolderInfo | null>(null);
/** A folder chosen to move to, waiting for the owner to agree; null when none. */
export const target = signal<api.MoveTarget | null>(null);
const refusal = failure();
/** Why the folder chosen was refused; null when nothing was. */
export const refused = refusal.error;
/** Closes the note on a refused folder. */
export const dismiss = refusal.dismiss;

/** Reads the data folder. */
export async function load(): Promise<void> {
  await api.failInto(refused, async () => (info.value = await api.dataFolder()));
}

/** Reads the data folder at the start, and tells how a move just went. */
export async function announce(): Promise<void> {
  await load();
  if (info.value?.moved) say({ kind: "dataMoved" });
  else if (info.value?.moveFailed) say({ kind: "dataNotMoved" });
}

/** Asks for a folder to move to; a good one waits for the owner to agree. */
export async function choose(title: string): Promise<void> {
  await refusal.run(async () => {
    const got = await api.chooseDataFolder(title);
    if (got.path) target.value = got;
  });
}

/** The owner agreed: the move is recorded and the app restarts. */
export async function move(): Promise<void> {
  const to = target.value;
  if (!to) return;
  target.value = null;
  await refusal.run(() => api.moveDataFolder(to.path));
}

/** The owner did not agree. */
export function cancel(): void {
  target.value = null;
}

/** Stops naming the old folder; the folder itself stays. */
export async function hideKept(): Promise<void> {
  if (await api.failInto(refused, api.hideKeptCopy)) await load();
}

export const openKept = (): Promise<void> => api.openKeptCopy();
export const open = (): Promise<void> => api.openDataFolder();

// Kept up to date with Go (live.ts).
live("datafolder", { early: () => void announce() }); // how a move of the data folder went
