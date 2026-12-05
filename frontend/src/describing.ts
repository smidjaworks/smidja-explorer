// The descriptions (ADR 0008, 0059; boards 83 and 85): the description of
// the file the viewer shows, read with the file's detail and again when
// Go says it was written (descriptions.changed); and "Describe now" on a
// picture or a selection, which puts them first in the description
// model's line. During a full-screen program or on battery Go asks first;
// on yes the models run past that hold until those pictures are described
// (Q4). The description is the model's: nothing here writes it.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as ask from "./describeask";
import { say } from "./notice";
import { folderPath } from "./folderpath";
import * as resume from "./resumenow";
import { sentenceTerm } from "./searchterms";
import * as problem from "./problem";
import { live } from "./live";

/** The role of the description model. */
export const CAPTIONER = ask.CAPTIONER;

/** The description of one file, as it was read. */
export interface Shown {
  file: number;
  data: api.Description;
}

/** The description of the file the viewer shows; null until its detail is read. */
export const shown = signal<Shown | null>(null);

/** Takes the description that came with a file's detail. */
export function take(file: number, d: api.FileDetail["description"]): void {
  shown.value = { file, data: api.descriptionOf(d) };
}

/** Another file is shown: its description is not known yet. */
export function forget(): void {
  shown.value = null;
}

/** The description of a file, once read for it; undefined otherwise. */
export function of(file: number): api.Description | undefined {
  const now = shown.value;
  return now?.file === file ? now.data : undefined;
}

/** Whether a description model is in use: "Describe now" is offered only then. */
export const inUse = ask.inUse;

/** Puts the pictures first in the description model's line; asks first past a full-screen program or the battery, else says how many went first. */
export async function describeNow(files: readonly number[]): Promise<void> {
  if (files.length === 0 || ask.askFirst(files)) return;
  try {
    const got = await api.describeNow(files, false);
    const hold = got.ask === api.REASON_GAME ? "game" : got.ask === api.REASON_BATTERY ? "battery" : null;
    if (hold) {
      resume.asking.value = { action: "describe", kind: "", name: "", hold, files: [...files] };
      return;
    }
    say({ kind: "describing", count: got.queued });
  } catch (err: unknown) {
    problem.complain(err);
  }
}

/** Yes to the question: the pictures go first, and the models run past the hold until they are described. */
async function describePast(files: readonly number[]): Promise<void> {
  try {
    const got = await api.describeNow(files, true);
    say({ kind: "describing", count: got.queued });
  } catch (err: unknown) {
    problem.complain(err);
  }
}

resume.onDescribePast(describePast);

/** "Copy the description": its text on the clipboard. */
export async function copy(text: string): Promise<void> {
  if (await problem.attempt(() => api.copyText(text))) say({ kind: "descriptionCopied" });
}

/** "Search with this description" (board 83): a new browser tab in the picture's folder, the whole library searched by its text as a sentence, best match first (board 86). */
export async function searchWith(file: number, text: string): Promise<void> {
  let path = "";
  if (!(await problem.attempt(async () => (path = (await api.detail(file)).path)))) return;
  const dir = folderPath(path);
  if (dir === "") return;
  const { openSearchIn } = await import("./tabs"); // not at the top: the tabs reach the viewer, which needs this module first
  await openSearchIn(dir, (f) => ({ ...f, text: "", terms: [sentenceTerm(text)], scope: "library", bestMatch: true }));
}

/** Your words being written over a file's description from the viewer (board 96): the file and the text; null while none is. */
export const editing = signal<{ file: number; text: string } | null>(null);

/** Edit, from the viewer's menu: your words or the model's to start from. */
export function startEdit(file: number, text: string): void {
  editing.value = { file, text };
}

/** Save: your words in place of the model's, shown and searched; the viewer reads the file again. */
export async function saveEdit(): Promise<void> {
  const now = editing.value;
  if (!now) return;
  if (await problem.attempt(() => api.editDescription(now.file, now.text))) {
    editing.value = null;
    reread(now.file);
  }
}

/** Cancel: nothing changes. */
export const cancelEdit = (): void => void (editing.value = null);

let reread: (file: number) => void = () => {};

/** Sets how the viewer reads a file's detail again, once a description of it was written. */
export function onWritten(fn: (file: number) => void): void {
  reread = fn;
}

/** Descriptions were written (descriptions.changed): the file shown is read again when it is one. */
export function changed(files: readonly number[], all: boolean): void {
  const now = shown.value;
  if (now && (all || files.includes(now.file))) reread(now.file);
}

let stops: (() => void)[] = [];

/** Listens to descriptions.changed. */
export function listen(): void {
  stops.forEach((stop) => stop());
  stops = [api.onDescriptionsChanged(changed)];
}

// Kept up to date with Go (live.ts).
live("describing", { listen });
