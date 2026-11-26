// Files that came back matching more than one missing file (ADR 0043,
// design board 36): the tie rules could not choose, so the owner does,
// over the list of missing files. One file is asked about at a time.

import { computed, signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import * as s from "./state";

/** The files waiting for a choice, each with its candidates. */
export const choices = signal<readonly api.IdentityChoice[]>([]);
/** The question is open: the first choice is asked. */
export const asking = signal(false);
/** The candidate selected for the file asked about; 0 while none is. */
export const picked = signal(0);

/** The choice asked about now; null while none is asked. */
export const current = computed<api.IdentityChoice | null>(() => (asking.value ? (choices.value[0] ?? null) : null));

const reads = latest();

/** Reads the choices again; a question whose file was settled meanwhile moves on to the next. */
export function load(): Promise<void> {
  const take = (got: api.IdentityChoice[]): void => {
    const before = choices.value[0]?.file.id;
    choices.value = got;
    if (got[0]?.file.id !== before) picked.value = firstOf(got[0]);
    if (got.length === 0) asking.value = false;
  };
  return reads.read(api.identityChoices, take, s.report);
}

/** The candidate selected at first: the first listed. */
const firstOf = (choice: api.IdentityChoice | undefined): number => choice?.candidates[0]?.id ?? 0;

/** Asks about the first file. */
export function ask(): void {
  asking.value = true;
  picked.value = firstOf(choices.value[0]);
}

/** Selects a candidate for the file asked about. */
export function pick(id: number): void {
  picked.value = id;
}

/** Settles the file asked about: it takes the row chosen, or 0 keeps it as a new file. Then the next is asked. */
async function settle(chosen: number): Promise<void> {
  const now = current.value;
  if (!now) return;
  try {
    await api.resolveIdentityChoice(now.file.id, chosen);
  } catch (err) {
    s.complain(err);
  }
  await load();
}

/** The file is the missing file selected: it takes its tags, note, sources and batch. */
export const chooseSelected = (): Promise<void> => (picked.value === 0 ? Promise.resolve() : settle(picked.value));

/** The file is none of them: it stays a new file and they stay missing. */
export const chooseNone = (): Promise<void> => settle(0);
