// "Taggers on this file" in the viewer's panel (boards 39 and 48): which
// models read the file shown, when and with how many tags, and why one did
// not: the photo tagger's rule, its score, a hold of the graphics card. It
// is read with the file, and again when its tags change. Its fold is kept
// with the panel's other folds (metadata.ts), closed at first; a missing
// photo tagger is a row in it, never a card in the panel (board 88).

import { signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";

/** The models of the file shown, with the file's ID; null until read. */
export const shown = signal<{ file: number; models: readonly api.ModelOnFile[] } | null>(null);

const reads = latest();
/** The file whose models are wanted; an answer for another, or after the viewer closed, is dropped. */
let wanted: number | undefined;

/** Reads the models of a file; an older read that answers late is dropped, a failure shows nothing. */
export function read(file: number): Promise<void> {
  wanted = file;
  const take = (models: readonly api.ModelOnFile[]): void => {
    if (wanted === file) shown.value = { file, models };
  };
  return reads.read(
    () => api.fileModels(file),
    take,
    () => take([]),
  );
}

/** The file's tags changed: its models are read again when it is the one shown. */
export function tagsChanged(files: readonly number[], all: boolean): void {
  const now = shown.value;
  if (now && (all || files.includes(now.file))) void read(now.file);
}

/** The viewer closed: nothing is wanted, and a read under way is dropped. */
export function forget(): void {
  wanted = undefined;
  reads.drop();
  shown.value = null;
}

/** Whether the role reads only some files: the photo tagger. */
export const conditional = (m: api.ModelOnFile): boolean => m.role === api.ROLE_PHOTO;

/** Whether the photo tagger would read the file, had it a model: the owner said it is a photo, its folder says always, or its photo score reaches the bar. Its row then says the photo has the main tagger's tags only (board 88). */
export const wouldRead = (m: api.ModelOnFile): boolean =>
  m.why === "confirmed" || m.why === "folder_always" || (m.why === "score" && m.score >= m.min);
