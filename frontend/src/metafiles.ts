// Writing metadata files beside the pictures (board 118, ADR 0061 §5):
// the dialog for the pictures picked, a folder or a sequence, with Go's
// counts read before it opens and again when a tick changes them; Write
// starts the job, whose progress, toast and failures are the exchange's
// (exchange.ts). Nothing is written until the button.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as ex from "./exchange";
import * as problem from "./problem";

/** The ticks of the dialog that say what goes in the files. */
export type ContentChoice = "tags" | "sources" | "description" | "modelDescription" | "note" | "sequence";
export const CONTENT_CHOICES: readonly ContentChoice[] = [
  "tags",
  "sources",
  "description",
  "modelDescription",
  "note",
  "sequence",
];
/** The ticks of which files. */
export type FileChoice = "sidecars" | "sequenceFiles" | "xmp" | "mergeXmp";

/**
 * The dialog's ticks as it opens: everything of the owner's, the model's description only when ticked (D5), a file
 * there skipped; XMP when ticked, another program's XMP merged while deleting is allowed (board 133, D5).
 */
export const FIRST_CHOICES: api.MetadataChoices = {
  sidecars: true,
  sequenceFiles: true,
  xmp: false,
  mergeXmp: true,
  tags: true,
  sources: true,
  description: true,
  modelDescription: false,
  note: true,
  sequence: true,
  again: false,
};

/** The dialog open: its scope, Go's plan for it (null while read), and the ticks. */
export interface Asking {
  scope: api.MetadataScope;
  plan: api.MetadataPlan | null;
  choices: api.MetadataChoices;
}

/** The dialog; null while none is open. */
export const asking = signal<Asking | null>(null);

/** Reads the plan of the scope open; an answer or a failure for a scope no longer open is dropped. */
async function plan(scope: api.MetadataScope): Promise<void> {
  try {
    const got = await api.metadataPlan(scope);
    const now = asking.value;
    if (now?.scope === scope) asking.value = { ...now, plan: got };
  } catch (err: unknown) {
    if (asking.value?.scope !== scope) return; // a dialog opened since is not closed by an earlier one's failure
    asking.value = null;
    problem.complain(err);
  }
}

/** Opens the dialog for a scope, the ticks kept when it is opened again from the dialog itself. */
function open(scope: api.MetadataScope, choices = FIRST_CHOICES): void {
  asking.value = { scope, plan: null, choices };
  void plan(scope);
}

/** "Write metadata files…" on the pictures picked. */
export const openFiles = (files: readonly number[]): void => open(api.filesScope(files));
/** "Write metadata files…" on a folder; its subfolders by the dialog's tick, off at first. */
export const openFolder = (dir: number): void => open(api.dirScope(dir, false));
/** "Write metadata files…" on a confirmed sequence (board 117's part). */
export const openSequence = (sequence: number): void => open(api.sequenceScope(sequence));

/** A tick of the dialog changed. */
export function setChoice(choice: ContentChoice | FileChoice | "again", on: boolean): void {
  const now = asking.value;
  if (now) asking.value = { ...now, choices: { ...now.choices, [choice]: on } };
}

/** The folder's subfolders taken or not: the counts are read again. */
export function setBelow(below: boolean): void {
  const now = asking.value;
  if (now && now.scope.dir !== 0) open({ ...now.scope, below }, now.choices);
}

/** How many files the counts of one kind would write with the ticks. */
const writes = (c: api.MetadataCounts, again: boolean): number => c.new + (again ? c.ours : 0);

/** Whether another program's XMP files are merged: ticked, and deleting allowed. */
export const merging = (p: api.MetadataPlan, ch: api.MetadataChoices): boolean =>
  ch.xmp && ch.mergeXmp && p.deleteAllowed;

/** How many XMP files Write would write: new, the app's own again, and another program's merged. */
export function xmpToWrite(p: api.MetadataPlan, ch: api.MetadataChoices): number {
  if (!ch.xmp) return 0;
  return writes(p.xmp, ch.again) + (merging(p, ch) ? p.xmp.theirs : 0);
}

/** How many files Write would write: those beside the pictures, the XMP and the sequences', as ticked. */
export function toWrite(p: api.MetadataPlan, ch: api.MetadataChoices): number {
  const side = ch.sidecars ? writes(p.sidecars, ch.again) : 0;
  return side + xmpToWrite(p, ch) + (ch.sequenceFiles ? writes(p.sequenceFiles, ch.again) : 0);
}

/** The counts of the files ticked, added up. */
export function ticked(p: api.MetadataPlan, ch: api.MetadataChoices): api.MetadataCounts {
  const kinds = [ch.sidecars ? p.sidecars : null, ch.xmp ? p.xmp : null, ch.sequenceFiles ? p.sequenceFiles : null];
  const sum = { new: 0, ours: 0, theirs: 0, cannot: 0 };
  for (const k of kinds) {
    if (!k) continue;
    sum.new += k.new;
    sum.ours += k.ours;
    sum.theirs += k.theirs;
    sum.cannot += k.cannot;
  }
  return sum;
}

/** Whether anything goes in the files: one file kind and one content tick. */
export const canWrite = (ch: api.MetadataChoices): boolean =>
  (ch.sidecars || ch.sequenceFiles || ch.xmp) && CONTENT_CHOICES.some((c) => ch[c]);

/** Cancel: nothing is written. */
export function cancel(): void {
  asking.value = null;
}

/** Write: the job starts and its progress shows; a refusal (another export or import running) says why. */
export async function confirm(): Promise<void> {
  const now = asking.value;
  if (!now?.plan || !canWrite(now.choices)) return;
  asking.value = null;
  try {
    await api.writeMetadata(now.scope, now.choices);
    ex.show();
  } catch (err: unknown) {
    problem.complain(err);
  }
}
