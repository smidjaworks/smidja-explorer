// Sequences (ADR 0061, board 117): the pictures that are the steps of one
// drawing. The viewer's strip and part draw the sequence of the file
// shown; Up and Down step through it. The grid's tile says "2 / 5" for a
// confirmed sequence, and for a suggested one too while "Suggested
// sequences" is on. Every change is one step of undo, whose toast says it
// and offers Undo; Go sends sequences.changed after it.

import { signal } from "@preact/signals";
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

/** Files' steps changed (sequences.changed): their rows are read again, and the viewer's sequence when it holds one of them. */
export function changed(files: readonly number[], all: boolean): void {
  if (all) s.rereadAll();
  else s.reread(files);
  const steps = shown.value?.steps.map((st) => st.row.id) ?? [];
  if (all || files.some((f) => f === file || steps.includes(f))) read(file);
}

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
