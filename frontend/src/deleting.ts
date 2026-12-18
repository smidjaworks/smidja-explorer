// Deleting (ADR 0033): files go to the Windows recycle bin, only after the
// owner has switched deleting on in the settings, and only after a yes to
// the question this module holds. Only file IDs are sent; the Go side checks
// the switch again and builds the paths itself.

import { signal } from "@preact/signals";
import * as api from "./api";
import { filesWith } from "./filegroups";
import { say } from "./notice";
import { allowDelete } from "./settings";
import * as s from "./state";
import { latest } from "./latest";
import * as problem from "./problem";
import * as rows from "./rows";

/** The files the owner is being asked about. */
export interface Asking {
  ids: readonly number[];
  /** How many files go: those asked about and the files that go with them, their groups' and their source files (board 257). */
  count: number;
  /** The names of the first few, as far as their rows are loaded. */
  names: readonly string[];
}

/** How many names the question shows before it counts the rest. */
export const NAMES_SHOWN = 3;

/** A newer question makes the count for an older one unwanted. */
const counts = latest();

/** The question on screen, or null. */
export const asking = signal<Asking | null>(null);

/** Asks whether these files may go to the recycle bin; while deleting is off, the toast says so and leads to the switch (board 129). */
export function ask(ids: readonly number[]): void {
  if (ids.length === 0) return;
  if (!allowDelete()) {
    say({ kind: "deletingOff" });
    return;
  }
  const names: string[] = [];
  for (const id of ids.slice(0, NAMES_SHOWN)) {
    const name = rows.row(id)?.name;
    if (name !== undefined) names.push(name);
  }
  const picked = [...ids];
  const shown = ids.every((id) => rows.row(id)) ? { ids: picked, count: filesWith(ids), names } : null;
  asking.value = shown;
  // Rows not read yet may lead groups, and the files that go with a picture
  // or a video are on disk: Go knows how many files go.
  void counts.read(
    () => api.countWithGroups(picked),
    (count) => {
      if (asking.value === shown) asking.value = { ids: picked, count, names };
    },
    problem.complain,
  );
}

/** The answer was no. */
export function cancel(): void {
  asking.value = null;
}

/** What the delete did, as a toast. Files left alone are the news when there are any. */
function tell(recycled: number, skipped: number): void {
  if (skipped > 0) say({ kind: "skipped", count: skipped });
  else if (recycled > 0) say({ kind: "deleted", count: recycled });
}

/** The answer was yes: the files go, and leave the list of the open folder. */
export async function confirm(): Promise<void> {
  const now = asking.value;
  if (!now) return;
  asking.value = null;
  try {
    const done = await api.deleteFiles([...now.ids]);
    s.removed(done.recycled);
    tell(done.recycled.length, done.skipped);
  } catch (err) {
    s.refresh(); // some may have gone before the error
    problem.complain(err); // after: reading a folder clears the last problem
  }
}
