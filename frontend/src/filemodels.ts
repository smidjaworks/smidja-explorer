// "Taggers on this file" in the viewer's panel (boards 39 and 48): which
// models read the file shown, when and with how many tags, and why one did
// not: the photo tagger's rule, its score, a hold of the graphics card. It
// is read with the file, and again when its tags change. Its fold is kept
// with the panel's other folds (metadata.ts), closed at first; a missing
// photo tagger is a row in it, never a card in the panel (board 88).

import * as api from "./api";
import { fileRead } from "./fileread";
import { live } from "./live";

/** A failure shows no models: the fold then says the file was not read. */
const reader = fileRead<readonly api.ModelOnFile[]>(
  (file) => api.fileModels(file),
  () => {
    const file = reader.wanted();
    if (file !== undefined) reader.shown.value = { file, data: [] };
  },
);

/** The models of the file shown, with the file's ID; null until read. */
export const shown = reader.shown;

/** Reads the models of a file; an older read that answers late is dropped, a failure shows none. */
export const read = (file: number): Promise<void> => reader.read(file);

/** The file's tags changed: its models are read again when it is the one shown. */
export function tagsChanged(files: readonly number[], all: boolean): void {
  const now = shown.value;
  if (now && (all || files.includes(now.file))) void reader.again();
}

/** The viewer closed: nothing is wanted, and a read under way is dropped. */
export const forget = (): void => reader.forget();

/** Whether the role reads only some files: the photo tagger. */
export const conditional = (m: api.ModelOnFile): boolean => m.role === api.ROLE_PHOTO;

/** Whether the photo tagger would read the file, had it a model: the owner said it is a photo, its folder says always, or its photo score reaches the bar. Its row then says the photo has the main tagger's tags only (board 88). */
export const wouldRead = (m: api.ModelOnFile): boolean =>
  m.why === "confirmed" || m.why === "folder_always" || (m.why === "score" && m.score >= m.min);

// Kept up to date with Go (live.ts).
live("filemodels", { readAgain: () => tagsChanged([], true), onTags: tagsChanged, after: ["tagging"] });
