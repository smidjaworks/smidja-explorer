// Sequences (ADR 0061, boards 117 and 124): the pictures that are the
// steps of one drawing. The viewer's strip and part draw the sequence of
// the file shown; Up and Down step through it. The open folder's
// suggestions are listed in the sidebar (board 124), each opened alone in
// the viewer as a film. The grid's tile says "2 / 5" for a confirmed
// sequence, and for a suggested one too while "Suggested sequences" is
// on. Every change is one step of undo, whose toast says it and offers
// Undo; Go sends sequences.changed after it.

import { computed, effect, signal, untracked } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { updateSettings } from "./settings";
import * as s from "./state";

/** The sequence of the file the viewer shows; null for none or until it is read. */
export const shown = signal<api.Sequence | null>(null);

export { roleOf } from "./api";

let file: number | undefined; // the file whose sequence is shown or read
const reads = latest();

/** Reads the sequence of the file the viewer shows now; undefined forgets it. A step of the one shown keeps it drawn meanwhile, so Up and Down go on. */
export function read(id: number | undefined): void {
  const kept = id !== undefined && shown.value?.steps.some((st) => st.row.id === id);
  if (id !== file && !kept) shown.value = null; // a step of the sequence shown keeps it while it is read again
  file = id;
  if (id === undefined) {
    reads.drop();
    return;
  }
  void reads.read(
    () => api.sequenceOfFile(id),
    (seq) => {
      if (file === id) shown.value = seq;
    },
    s.complain,
  );
}

/** Files' steps changed (sequences.changed): their rows are read again, the viewer's sequence when it holds one of them, the film's and the open folder's list. */
export function changed(files: readonly number[], all: boolean): void {
  if (all) s.rereadAll();
  else s.reread(files);
  const steps = shown.value?.steps.map((st) => st.row.id) ?? [];
  if (all || files.some((f) => f === file || steps.includes(f))) read(file);
  const filmed = film.value;
  if (filmed) readFilm(filmed.id);
  readFolder(folder);
}

// ---- the open folder's sequences, for the sidebar (board 124) ----

/** The sequences with a step in the open folder, suggested and confirmed. */
export const inFolder = signal<readonly api.SequenceBrief[]>([]);
/** The open folder's suggestions: "This might be a sequence". */
export const suggestedHere = computed(() => inFolder.value.filter((b) => b.state === "suggested"));

let folder: string | undefined; // the folder whose sequences are listed
const folderReads = latest();

/** Reads the sequences of the folder at the path; undefined forgets them. */
export function readFolder(path: string | undefined): void {
  if (path !== folder) inFolder.value = [];
  folder = path;
  if (path === undefined) {
    folderReads.drop();
    return;
  }
  void folderReads.read(
    () => api.sequencesIn(path),
    (list) => {
      if (folder === path) inFolder.value = list;
    },
  );
}

effect(() => {
  const path = s.location.value?.dir.path;
  untracked(() => readFolder(path));
});

// ---- the film: one sequence alone in the viewer (board 124) ----

/** The sequence the viewer walks alone; null when it walks another list. */
export const film = signal<api.Sequence | null>(null);
const filmReads = latest();

/** Reads the film's sequence again by its ID; one gone leaves the film empty, which closes the viewer. */
export function readFilm(id: number): void {
  void filmReads.read(
    () => api.sequenceById(id),
    (seq) => {
      if (film.value?.id === id) film.value = seq;
    },
    s.complain,
  );
}

/** Reads a sequence to show as the film; null when it went. */
export async function filmOf(id: number): Promise<api.Sequence | null> {
  filmReads.drop();
  try {
    film.value = await api.sequenceById(id);
  } catch (err) {
    s.complain(err);
    film.value = null;
  }
  return film.value;
}

/** The film's files in order, as the viewer walks them. */
export const filmIds = (): readonly number[] => film.value?.steps.map((st) => st.row.id) ?? [];

/** Listens to sequences.changed. Returns the call that stops it. */
export const listen = (): (() => void) => api.onSequencesChanged(changed);

/** The place of a file among the steps shown; -1 for none. */
const placeOf = (id: number): number => shown.value?.steps.findIndex((st) => st.row.id === id) ?? -1;

/** Up and Down: the step before or after the file shown in its sequence; undefined at an end or without one. */
export function stepFrom(id: number, by: -1 | 1): number | undefined {
  const at = placeOf(id);
  if (at < 0) return undefined;
  return shown.value?.steps[at + by]?.row.id;
}

// ---- the tile's badge (D5) ----

/** Whether a suggested sequence's step shows on the tiles too. Off until the owner turns it on. */
export const suggestedShown = (): boolean => s.info.value?.settings?.suggestedSequences ?? false;

/** Stores the switch; the tiles follow once the Go side has it. */
export async function setSuggestedShown(on: boolean): Promise<void> {
  await updateSettings({ suggestedSequences: on });
}

/** A file's step as its tile shows it: confirmed always, suggested only while the switch is on; null for none. */
export function tileMark(mark: api.SequenceMark | null | undefined, suggested: boolean): api.SequenceMark | null {
  if (!mark) return null;
  return mark.state === "confirmed" || suggested ? mark : null;
}

// ---- changes, each one step of undo ----

/** Runs a change of the sequences; a refusal shows as the window's problem. Says whether it went through. */
async function change(call: () => Promise<unknown>): Promise<boolean> {
  try {
    await call();
    return true;
  } catch (err) {
    s.complain(err);
    return false;
  }
}

/** "Make a sequence" of the files picked, in the grid's order; a picture in another sequence leaves it. */
export const make = (files: readonly number[]): Promise<boolean> =>
  files.length < 2 ? Promise.resolve(false) : change(() => api.makeSequence(files));

/** Runs a change of the sequence shown. */
function onShown(call: (seq: api.Sequence) => Promise<void>): Promise<boolean> {
  const seq = shown.value;
  return seq ? change(() => call(seq)) : Promise.resolve(false);
}

/** Confirm: a sequence by its ID, with any step offered to it. */
export const confirmOf = (id: number): Promise<boolean> => change(() => api.confirmSequence(id));
/** "Not a sequence" for a sequence by its ID. */
export const notSequenceOf = (id: number): Promise<boolean> => change(() => api.notSequence(id));
/** "Not a step of this": a picture leaves the sequence of the ID, remembered. */
export const notStepOf = (id: number, file: number): Promise<boolean> => change(() => api.notStep(id, file));
/** Puts pictures at the end of the sequence of the ID. */
export const addTo = (id: number, files: readonly number[]): Promise<boolean> =>
  files.length === 0 ? Promise.resolve(false) : change(() => api.addToSequence(id, files));

/** Confirm: the sequence shown, with any step offered to it. */
export const confirm = (): Promise<boolean> => onShown((seq) => api.confirmSequence(seq.id));
/** "Not a sequence": the sequence shown goes, and its pictures are not suggested together again. */
export const notSequence = (): Promise<boolean> => onShown((seq) => api.notSequence(seq.id));
/** "Not a step of this": a picture leaves the sequence shown, remembered. */
export const notStep = (id: number): Promise<boolean> => onShown((seq) => api.notStep(seq.id, id));
/** Gives a step of the sequence shown a role. */
export const setRole = (id: number, role: api.StepRole): Promise<boolean> =>
  onShown((seq) => api.setStepRole(seq.id, id, role));
/** Names the sequence shown. */
export const rename = (name: string): Promise<boolean> => onShown((seq) => api.renameSequence(seq.id, name));

/** Moves a step of the sequence shown by one place, earlier or later; nothing past an end. */
export function moveBy(id: number, by: -1 | 1): Promise<boolean> {
  const at = placeOf(id);
  const to = at + by;
  if (at < 0 || to < 0 || to >= (shown.value?.steps.length ?? 0)) return Promise.resolve(false);
  return onShown((seq) => api.moveStep(seq.id, id, to));
}

/** Puts a step at another place of the sequence shown, as a drag in the part leaves it. */
export function moveTo(id: number, to: number): Promise<boolean> {
  if (placeOf(id) === to) return Promise.resolve(false);
  return onShown((seq) => api.moveStep(seq.id, id, to));
}

// ---- Add a picture… (board 124) ----

/** The question of "Add a picture…": the sequence, the other pictures of its folder (null while read), those picked. */
export interface Picking {
  id: number;
  name: string;
  rows: readonly api.FileRow[] | null;
  picked: readonly number[];
}

/** "Add a picture…" open; null when not. */
export const picking = signal<Picking | null>(null);

/** Opens "Add a picture…" for a sequence and reads what it offers. */
export function askPick(id: number, name: string): void {
  picking.value = { id, name, rows: null, picked: [] };
  api.pickableFor(id).then(
    (rows) => {
      const now = picking.value;
      if (now?.id === id) picking.value = { ...now, rows };
    },
    (err: unknown) => {
      picking.value = null;
      s.complain(err);
    },
  );
}

/** A click on a picture of "Add a picture…": picked, or left again. */
export function togglePick(file: number): void {
  const now = picking.value;
  if (!now) return;
  const picked = now.picked.includes(file) ? now.picked.filter((f) => f !== file) : [...now.picked, file];
  picking.value = { ...now, picked };
}

/** Cancel: nothing is added. */
export function cancelPick(): void {
  picking.value = null;
}

/** Adds the pictures picked at the end of the sequence, in the order picked, as one step of undo. */
export function confirmPick(): Promise<boolean> {
  const now = picking.value;
  picking.value = null;
  return now ? addTo(now.id, now.picked) : Promise.resolve(false);
}
