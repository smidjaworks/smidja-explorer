// The data folder in the settings (design board 7): where it is, moving it,
// and the old folder a move kept, which stays named until the owner hides
// the note. The app never deletes that folder.

import { signal } from "@preact/signals";
import * as api from "./api";
import { say } from "./notice";

/** The data folder; null until it is read. */
export const info = signal<api.DataFolderInfo | null>(null);
/** A folder chosen to move to, waiting for the owner to agree; null when none. */
export const target = signal<api.MoveTarget | null>(null);
/** Why the folder chosen was refused; null when nothing was. */
export const refused = signal<api.ApiError | null>(null);

/** Reads the data folder. */
export async function load(): Promise<void> {
  try {
    info.value = await api.dataFolder();
  } catch (err) {
    refused.value = api.toApiError(err);
  }
}

/** Reads the data folder at the start, and tells how a move just went. */
export async function announce(): Promise<void> {
  await load();
  if (info.value?.moved) say({ kind: "dataMoved" });
  else if (info.value?.moveFailed) say({ kind: "dataNotMoved" });
}

/** Asks for a folder to move to; a good one waits for the owner to agree. */
export async function choose(title: string): Promise<void> {
  refused.value = null;
  try {
    const got = await api.chooseDataFolder(title);
    if (got.path) target.value = got;
  } catch (err) {
    refused.value = api.toApiError(err);
  }
}

/** The owner agreed: the move is recorded and the app restarts. */
export async function move(): Promise<void> {
  const to = target.value;
  if (!to) return;
  target.value = null;
  try {
    await api.moveDataFolder(to.path);
  } catch (err) {
    refused.value = api.toApiError(err);
  }
}

/** The owner did not agree. */
export function cancel(): void {
  target.value = null;
}

/** Closes the note on a refused folder. */
export function dismiss(): void {
  refused.value = null;
}

/** Stops naming the old folder; the folder itself stays. */
export async function hideKept(): Promise<void> {
  try {
    await api.hideKeptCopy();
    await load();
  } catch (err) {
    refused.value = api.toApiError(err);
  }
}

export const openKept = (): Promise<void> => api.openKeptCopy();
export const open = (): Promise<void> => api.openDataFolder();
