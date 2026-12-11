// The faces the viewer opened from People walks (board 213, P1): the
// faces of the set chosen in its order, each with its part, as they were
// when it opened. The face opened is one of them, drawn strong. Tab moves
// to the next face without answering; after Yes or Not the walk goes on
// to the next face of the same part, the person's next suggested face,
// whichever photo it is on. Stepping to another photo opens its first
// face. The viewer shows the photo of the face; this module only keeps
// which face is opened.

import { batch, signal } from "@preact/signals";
import type { PartKey } from "./faceparts";
import * as faces from "./faces";

/** A face of the walk: its photo, its number there, and the part it was in. */
export interface WalkStop {
  file: number;
  face: number;
  part: PartKey;
}

const stops = signal<readonly WalkStop[]>([]);
const at = signal(-1);

/** The face a stop names is the one opened; the pointer's face no longer stands in for it. */
function open(index: number): WalkStop | undefined {
  const stop = stops.value[index];
  if (!stop) return undefined;
  batch(() => {
    at.value = index;
    faces.pointed.value = null;
    faces.opened.value = { file: stop.file, face: stop.face };
  });
  return stop;
}

/** The walk of these faces, opened on the one at index. */
export function begin(list: readonly WalkStop[], index: number): void {
  stops.value = list;
  open(index);
}

/** The viewer closed: there is no walk. */
export function end(): void {
  batch(() => {
    stops.value = [];
    at.value = -1;
  });
}

/** Whether a walk is under way. */
export const walking = (): boolean => stops.value.length > 0;

/** The face opened, of the walk; undefined for none. */
export const current = (): WalkStop | undefined => stops.value[at.value];

/** The viewer shows a photo: unless the face opened is on it, its first face of the walk is opened. */
export function onFile(file: number): void {
  if (current()?.file === file) return;
  const first = stops.value.findIndex((s) => s.file === file);
  if (first >= 0) open(first);
}

/** The index of the next face after the one opened: of the same part, or any. -1 for none. */
function nextIndex(samePart: boolean): number {
  const now = current();
  const list = stops.value;
  for (let i = at.value + 1; i < list.length; i++) if (!samePart || list[i]?.part === now?.part) return i;
  return -1;
}

/** Moves on to the next face, of the same part after an answer, any with Tab; returns it, undefined at the end. */
export const moveOn = (samePart: boolean): WalkStop | undefined => open(nextIndex(samePart));
