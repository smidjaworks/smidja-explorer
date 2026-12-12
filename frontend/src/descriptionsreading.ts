// Reading in the Descriptions tab (board 239): one picture of the list
// large, with its whole description beside it. It opens at the chosen row,
// walks the list in the order it had then, and gives it back with the last
// one read chosen and the picks as they were. Edit puts your words in place
// of the model's; a text changed and not saved is never lost: whatever
// would leave it asks first (`leaving`).

import { signal } from "@preact/signals";
import * as api from "./api";
import { DEFAULT, toApi } from "./descriptionsquery";
import * as dv from "./descriptionsview";
import * as dt from "./descriptiontags";
import { latest } from "./latest";
import * as problem from "./problem";
import { STRIP_SIDE } from "./viewer";

/** Reading is open over the list. */
export const reading = signal(false);
/** The whole description of the picture read; null while it is read. */
export const shown = signal<{ file: number; description: api.Description } | null>(null);
/** The text being edited; null while not editing. */
export const editing = signal<string | null>(null);
/** The question before a text not saved is left: what comes after the answer; null while none is open. */
export const leaving = signal<{ then: () => void } | null>(null);

/** The field holds a text that is not the one stored. */
export const unsaved = (): boolean => editing.value !== null && editing.value !== shown.value?.description.text;

/** Leaves the field and goes on with `then`; with a text not saved it asks first. */
export function leave(then: () => void): void {
  if (unsaved()) {
    leaving.value = { then };
    return;
  }
  editing.value = null;
  then();
}

const textRead = latest();
let editWanted = 0; // the file whose field opens once its text is read

/** Reads the whole description of the picture read, and the tags it suggests. */
async function readShown(): Promise<void> {
  const file = dv.fileAt(dv.cursor.value);
  void dt.readSuggested(file ?? 0);
  if (file === undefined) {
    textRead.drop();
    shown.value = null;
    return;
  }
  await textRead.read(
    () => api.readDescription(file),
    (description) => {
      shown.value = { file, description };
      if (editWanted === file) startEdit();
    },
    problem.complain,
  );
}

/** Shows the picture at the cursor, its field open when asked, and reads the rows near it that the strip shows. */
async function show(edit: boolean): Promise<void> {
  editing.value = null;
  editWanted = edit ? (dv.fileAt(dv.cursor.value) ?? 0) : 0;
  wantNear();
  await readShown();
}

/** Enter or a double click in the list: the picture at this place, its field open with F2. */
export async function openAt(place: number, edit = false): Promise<void> {
  if (dv.fileAt(place) === undefined) return;
  dv.moveTo(place);
  shown.value = null;
  reading.value = true;
  await Promise.all([dv.hold().then(wantNear), show(edit)]);
}

/** Reads the rows near the one read, as the strip shows them. */
function wantNear(): void {
  const place = dv.cursor.value;
  if (reading.value) dv.want(Math.max(0, place - STRIP_SIDE), Math.min(dv.total.value ?? 0, place + STRIP_SIDE + 1));
}

/** Whether there is a picture that many places on. */
export const canStep = (by: -1 | 1): boolean => dv.fileAt(dv.cursor.value + by) !== undefined;

/** Reads the picture at a place of the list, the picks staying. */
export function goTo(place: number): void {
  if (place === dv.cursor.value || dv.fileAt(place) === undefined) return;
  leave(() => {
    dv.moveTo(place);
    void show(false);
  });
}

/** Left and Right: the one before, the next. */
export const step = (by: -1 | 1): void => goTo(dv.cursor.value + by);

/** Back on the list, with the last one read chosen. */
export function close(): void {
  if (!reading.value) return;
  editing.value = null;
  leaving.value = null;
  reading.value = false;
  editWanted = 0;
  textRead.drop();
  shown.value = null;
  void dt.readSuggested(0);
}

/** The Back button and the mouse's: the list again. */
export const back = (): void =>
  leave(() => {
    close();
    void dv.letGo();
  });

/** Escape: out of the field first, then back to the list. */
export function escape(): void {
  if (editing.value === null) back();
  else leave(() => undefined);
}

/** Ctrl F: the list again, with the keys in its search. */
export const find = (): void =>
  leave(() => {
    back();
    dv.findFocus.value++;
  });

// ---- edit ----

/** Edit: the text in a field, your words or the model's to start from. */
export function startEdit(): void {
  const now = shown.value;
  if (!now || editing.value !== null || now.file !== dv.fileAt(dv.cursor.value)) return;
  editWanted = 0;
  editing.value = now.description.text;
}

/** Cancel: the text as it was. */
export const cancelEdit = (): void => void (editing.value = null);

let saving = false;

/** Changes a description, then reads its row, its text and the counts again, the list keeping its order. */
async function change(file: number, call: () => Promise<void>): Promise<boolean> {
  if (saving) return false;
  saving = true;
  const done = await problem.attempt(call);
  saving = false;
  if (done) dv.touch();
  if (done) void Promise.all([dv.refresh(file), dv.readCounts()]);
  return done;
}

/** Stores the field's text as your words, shown and searched; a text left as it was is not made yours. Says whether the field can be left. */
async function store(): Promise<boolean> {
  const now = shown.value;
  const text = editing.value;
  if (!now || text === null || text.trim() === "") return false;
  if (!unsaved()) return true;
  return (await change(now.file, () => api.editDescription(now.file, text))) && editing.value === text;
}

/** Save: your words in place of the model's. */
export async function saveEdit(): Promise<void> {
  if (!(await store())) return;
  editing.value = null;
  await readShown();
}

/** Save and go on: the next picture's field opens; on the last one it is Save. */
export async function saveNext(): Promise<void> {
  if (!canStep(1)) return saveEdit();
  if (!(await store())) return;
  dv.moveTo(dv.cursor.value + 1);
  await show(true);
}

/** Takes your words away: the model's description is shown again. */
export async function removeEdit(): Promise<void> {
  const now = shown.value;
  if (now && (await change(now.file, () => api.removeDescription(now.file)))) await readShown();
}

// ---- the question before a text not saved is left ----

/** Save: your words are kept, then on. */
export async function saveAndLeave(): Promise<void> {
  const then = leaving.value?.then;
  leaving.value = null;
  if (!(await store())) return;
  await saveEdit();
  then?.();
}

/** Don't save: the text as it was, then on. */
export function dropAndLeave(): void {
  const then = leaving.value?.then;
  leaving.value = null;
  editing.value = null;
  then?.();
}

/** Escape in the question: back in the field. */
export const stay = (): void => void (leaving.value = null);

/** Files are hidden this moment: the one read gives way to the next, or to the list when none is left; a text not saved is asked about first. */
export function without(gone: (file: number) => boolean): void {
  const file = dv.fileAt(dv.cursor.value);
  if (!reading.value || file === undefined || !gone(file)) {
    dv.without(gone);
    return;
  }
  leave(() => {
    dv.without(gone);
    shown.value = null;
    if (dv.fileAt(dv.cursor.value) !== undefined) {
      void show(false);
      return;
    }
    close();
    void dv.letGo();
  });
}

/** What is marked NSFW, or whether it is shown, changed while Reading walks the list it holds: those no longer listed leave it. */
export async function askAgain(): Promise<void> {
  dv.touch();
  await problem.attempt(async () => {
    const listed = new Set(await api.descriptionFiles(toApi(DEFAULT)));
    if (reading.value) without((file) => !listed.has(file));
  });
}

/** Descriptions were written meanwhile: the one read again, unless its text is being edited. */
export async function changed(): Promise<void> {
  dv.touch();
  const file = dv.fileAt(dv.cursor.value);
  if (editing.value === null && file !== undefined) await Promise.all([readShown(), dv.refresh(file)]);
}
