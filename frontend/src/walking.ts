// The walk behind the expanded view of a folder outside the library (ADR
// 0020, board 8): the Go side lists everything below the folder, says how
// far it is, and stops when asked; what it found stays listed. One walk at
// a time: the one of the view on screen. state.ts says which folder that
// is; the views read `walk` and call `stop`.

import { signal } from "@preact/signals";
import * as api from "./api";

/** How far a walk is. */
export interface Walk {
  dir: number;
  folders: number;
  files: number;
}

/** The walk of the expanded view on screen, while it runs; null otherwise. */
export const walk = signal<Walk | null>(null);

/** Told when the walk of a folder found more, and once more when it is done. */
export type Found = (dir: number, done: boolean) => void;

let lastRev = 0;
let found: Found = () => undefined;
let stopListening: (() => void) | null = null;

/** Starts following the walks; `onFound` is told what they found. */
export function listen(onFound: Found): void {
  found = onFound;
  stopListening?.();
  stopListening = api.onWalk(heard);
}

/** One walk.progress: the walk on screen counts up, or ends. */
function heard(status: api.WalkStatus): void {
  if (status.rev <= lastRev) return;
  lastRev = status.rev;
  if (walk.value?.dir !== status.dir) return;
  walk.value = status.done ? null : { dir: status.dir, folders: status.folders, files: status.files };
  found(status.dir, status.done);
}

/** Walks this folder, or none: the walk of another folder stops. A folder already being walked goes on. */
export function follow(dir: number | null): void {
  const now = walk.value;
  if (now?.dir === dir) return;
  if (now) api.stopWalk(now.dir).catch(() => undefined);
  walk.value = dir === null ? null : { dir, folders: 0, files: 0 };
  if (dir === null) return;
  api.walk(dir).catch(() => {
    if (walk.value?.dir === dir) walk.value = null;
  });
}

/** Stops the walk on screen (board 8, "Stop"). It ends with what it found listed. */
export function stop(): void {
  const now = walk.value;
  if (now) api.stopWalk(now.dir).catch(() => undefined);
}
