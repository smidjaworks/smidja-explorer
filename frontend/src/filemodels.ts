// "Taggers on this file" in the viewer's panel (boards 39 and 48): which
// models read the file shown, when and with how many tags, and why one did
// not: the photo tagger's rule, its score, a hold of the graphics card. It
// is read with the file, and again when its tags change; open at first.

import { signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";

/** The models of the file shown, with the file's ID; null until read. */
export const shown = signal<{ file: number; models: readonly api.ModelOnFile[] } | null>(null);

/** The part is open; open at first, kept for the session. */
export const open = signal(true);

const reads = latest();

/** Reads the models of a file; an older read that answers late is dropped, a failure shows nothing. */
export function read(file: number): Promise<void> {
  return reads.read(
    () => api.fileModels(file),
    (models) => {
      shown.value = { file, models };
    },
    () => {
      shown.value = { file, models: [] };
    },
  );
}

/** The file's tags changed: its models are read again when it is the one shown. */
export function tagsChanged(files: readonly number[], all: boolean): void {
  const now = shown.value;
  if (now && (all || files.includes(now.file))) void read(now.file);
}

/** The viewer closed. */
export function forget(): void {
  shown.value = null;
}

/** Whether the role reads only some files: the photo tagger. */
export const conditional = (m: api.ModelOnFile): boolean => m.role === api.ROLE_PHOTO;

/** Whether the photo tagger is in the list without a model: "The photo tagger is not installed." */
export const photoMissing = (list: readonly api.ModelOnFile[]): boolean =>
  list.some((m) => conditional(m) && m.state === "not_present");
