// Renaming in place (design board 15). One thing is renamed at a time: a
// file or folder of the open folder, or a folder of the tree. The name is
// checked by Go while it is typed; Enter saves, Escape cancels. A rename
// never replaces another file: Go refuses a taken name.

import { sameName } from "./folderpath";
import { signal } from "@preact/signals";
import * as api from "./api";
import type { NameCheck } from "./api";
import { latest } from "./latest";
import { say } from "./notice";
import * as s from "./state";
import * as rows from "./rows";

/** Where the field is: among the entries of the open folder, or in the tree. */
export type Where = "entries" | "tree";

/** What is being renamed. */
export interface Target {
  kind: "file" | "dir";
  id: number;
  /** The folder it is in, where its name is checked. */
  parent: number;
  name: string;
  where: Where;
  /** In the tree, the row's place: a folder can show in two places, and only one gets the field. */
  place: string;
}

/** The question when the ending changes: from and to, each with its dot, or empty for none. */
export interface EndingQuestion {
  from: string;
  to: string;
}

/** A rename the disk refused, shown as a banner with Try again. */
export interface Refused {
  target: Target;
  name: string;
  error: api.ApiError;
}

export const target = signal<Target | null>(null);
/** The name as typed so far. */
export const draft = signal("");
/** What is wrong with the name typed, or null while nothing is. */
export const problem = signal<NameCheck | null>(null);
export const ending = signal<EndingQuestion | null>(null);
/** The files of its group that take a new name with the one typed (board 257). */
export const also = signal<readonly api.NewName[]>([]);
export const refused = signal<Refused | null>(null);

/** How long typing rests before the name is checked. */
export const CHECK_MS = 150;

const checks = latest(); // a newer check makes the answer of an older one unwanted
let timer: ReturnType<typeof setTimeout> | undefined;
let saving = false;

/** The ending of a name with its dot, or empty. A name that starts with its only dot has none. */
export function endingOf(name: string): string {
  const dot = name.lastIndexOf(".");
  return dot > 0 ? name.slice(dot) : "";
}

/** The part of a name the field selects: all of a folder's, a file's without its ending. */
export function stemLength(t: Target): number {
  return t.kind === "file" ? t.name.length - endingOf(t.name).length : t.name.length;
}

/** Opens the field on a file or folder, holding its name. */
export function start(next: Target): void {
  refused.value = null;
  ending.value = null;
  problem.value = null;
  also.value = [];
  draft.value = next.name;
  target.value = next;
}

/** Escape: the name stays as it was. */
export function cancel(): void {
  clearTimeout(timer);
  checks.drop();
  target.value = null;
  problem.value = null;
  also.value = [];
  ending.value = null;
}

/** The owner typed: the name is checked once typing rests. */
export function type(text: string): void {
  draft.value = text;
  clearTimeout(timer);
  const now = target.value;
  if (!now) return;
  checks.drop();
  timer = setTimeout(() => {
    void checkNow(now, text);
    void readAlso(now, text).then((files) => {
      if (target.value === now && draft.value === text) also.value = files;
    });
  }, CHECK_MS);
}

/** Checks the name typed; a failed check says nothing: it is a help while typing, and saving checks again. */
function checkNow(now: Target, text: string): Promise<void> {
  return checks.read(
    () => api.checkName(now.parent, text, now.name),
    (found) => {
      if (target.value === now) problem.value = found.problem ? found : null;
    },
  );
}

/** The files a rename takes along: none for a folder, for a file in no group, and when they cannot be read. */
async function readAlso(now: Target, name: string): Promise<readonly api.NewName[]> {
  if (now.kind !== "file" || rows.row(now.id)?.group?.lead !== now.id) return [];
  return api.renamedWith(now.id, name).catch(() => []);
}

/** The question to ask before the rename, if any: only a file whose ending changes. */
function endingChange(now: Target, name: string): EndingQuestion | null {
  const from = endingOf(now.name);
  const to = endingOf(name);
  return now.kind === "file" && !sameName(from, to) ? { from, to } : null;
}

/**
 * Enter, Tab, or the field losing the focus: saves the name typed. True
 * when the field is done with, false when it stays open, on a problem or
 * a question.
 */
export async function commit(): Promise<boolean> {
  const now = target.value;
  if (!now || saving || ending.value) return false;
  const name = draft.value;
  if (name === now.name) {
    cancel();
    return true;
  }
  saving = true;
  try {
    const found = await api.checkName(now.parent, name, now.name);
    if (target.value !== now) return false;
    if (found.problem) {
      problem.value = found;
      return false;
    }
    ending.value = endingChange(now, name);
    return ending.value ? false : await apply(now, name);
  } catch (err) {
    return failed(now, name, err);
  } finally {
    saving = false;
  }
}

/** The answer to the question about the ending: change it, or keep the old one on the new name. */
export async function answerEnding(change: boolean): Promise<boolean> {
  const q = ending.value;
  const now = target.value;
  ending.value = null;
  if (!q || !now) return false;
  const typed = draft.value;
  const name = change ? typed : typed.slice(0, typed.length - q.to.length) + q.from;
  draft.value = name;
  if (name === now.name) {
    cancel();
    return true;
  }
  return apply(now, name);
}

/** Renames on disk and in the library, then shows the result. */
async function apply(now: Target, name: string): Promise<boolean> {
  const along = await readAlso(now, name);
  let kept = 0;
  try {
    if (now.kind === "file") {
      const done = await api.rename(now.id, name);
      rows.rowChanged(done.row);
      kept = done.kept.length;
    } else await s.renamedDir(await api.renameDir(now.id, name));
  } catch (err) {
    return failed(now, name, err);
  }
  if (target.value === now) cancel();
  say({ kind: "renamed", name, also: along.length, kept });
  return true;
}

/** A problem with the name stays under the field; anything else closes it and shows the banner. */
function failed(now: Target, name: string, err: unknown): false {
  const e = api.toApiError(err);
  if (e.reason !== undefined && api.NAME_PROBLEMS.includes(e.reason)) {
    if (target.value !== now) start(now); // after Try again the field opens once more
    draft.value = name;
    problem.value = { problem: e.reason, chars: String(e.values?.["chars"] ?? "") };
    return false;
  }
  if (target.value === now) cancel();
  refused.value = { target: now, name, error: e };
  return false;
}

/** The banner's Try again: the same rename once more. */
export async function tryAgain(): Promise<boolean> {
  const r = refused.value;
  if (!r) return false;
  refused.value = null;
  return apply(r.target, r.name);
}
