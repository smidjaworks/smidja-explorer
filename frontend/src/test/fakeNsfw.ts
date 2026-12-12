// Files and folders marked NSFW in the fake API (ADR 0079): the marks of the
// fake disk and the switch, with the hiding done as the Go side does it.

import { vi } from "vitest";
import type { NsfwFolder, NsfwMarked } from "../api";

/** What is marked on the fake disk, and whether it is shown. */
export const marks = { files: new Set<number>(), dirs: new Set<number>(), shown: true };

/** What the marks need of the fake disk. */
export interface NsfwDisk {
  parentOf: (dir: number) => number;
  dirOf: (file: number) => number;
  /** The files in a folder and below it, the hidden ones too. */
  below: (dir: number) => number[];
  describe: (dir: number) => NsfwFolder;
  dirAt: (path: string) => number | undefined;
  act: () => Promise<void>;
}

/** The nearest marked folder at or above one; none for 0. */
export function markedAt(dir: number, parentOf: (dir: number) => number): number {
  for (let at = dir; at !== 0; at = parentOf(at)) if (marks.dirs.has(at)) return at;
  return 0;
}

export function fakeNsfw({ parentOf, dirOf, below, describe, dirAt, act }: NsfwDisk) {
  const listeners = new Set<() => void>();
  const changed = (): void => listeners.forEach((fn) => fn());
  const over = (file: number): number => markedAt(dirOf(file), parentOf);

  const toggleNsfwFiles = async (files: readonly number[]): Promise<NsfwMarked> => {
    await act();
    const on = !files.every((f) => marks.files.has(f) || over(f) !== 0);
    const own = files.filter((f) => marks.files.has(f) !== on);
    own.forEach((f) => (on ? marks.files.add(f) : marks.files.delete(f)));
    const stay = on ? [] : files.filter((f) => over(f) !== 0);
    const first = stay[0];
    changed();
    return { on, files: own.length, stay: stay.length, folder: first === undefined ? null : describe(over(first)) };
  };
  const setNsfwDirs = async (dirs: readonly number[], on: boolean): Promise<NsfwMarked> => {
    await act();
    dirs.forEach((d) => (on ? marks.dirs.add(d) : marks.dirs.delete(d)));
    changed();
    return { on, files: dirs.flatMap(below).length, stay: 0, folder: null };
  };
  const shownAbove = async (paths: readonly string[]): Promise<string[]> =>
    paths.map((path) => {
      const dir = dirAt(path);
      let at = dir === undefined || marks.shown ? 0 : markedAt(dir, parentOf);
      if (at === 0) return path;
      while (markedAt(at, parentOf) !== 0) at = parentOf(at);
      return describe(at).path;
    });

  return {
    spies: {
      toggleNsfwFiles: vi.fn(toggleNsfwFiles),
      setNsfwDirs: vi.fn(setNsfwDirs),
      shownAbove: vi.fn(shownAbove),
      onNsfwChanged: vi.fn((fn: () => void): (() => void) => {
        listeners.add(fn);
        return () => listeners.delete(fn);
      }),
    },
    reset: (): void => {
      marks.files.clear();
      marks.dirs.clear();
      marks.shown = true;
      listeners.clear();
    },
  };
}
