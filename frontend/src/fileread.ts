// A detail of the file the viewer shows, read from Go: its metadata, its
// source, the taggers that read it, what waits on it. The file is wanted
// from read() to forget(); an answer for a file no longer wanted, or one a
// newer read overtook, is dropped, so a late answer never shows on another
// file or after the viewer closed.

import { signal, type Signal } from "@preact/signals";
import { latest } from "./latest";

/** What was read of one file. */
export interface OfFile<T> {
  file: number;
  data: T;
}

/** The reads of one detail of the file shown. */
export interface FileRead<T> {
  /** What was read of the file wanted; null until it is. */
  readonly shown: Signal<OfFile<T> | null>;
  /** The file wanted, or undefined when none is. */
  wanted(): number | undefined;
  /** Wants this file: what was shown goes, and its detail is read. */
  read(file: number): Promise<void>;
  /** Reads the file wanted again, keeping what is shown meanwhile; nothing when none is wanted. */
  again(): Promise<void>;
  /** Nothing is wanted: what is shown goes, and a read under way is dropped. */
  forget(): void;
}

/** A new detail read by `fetch`; a failure for the file still wanted goes to `fail`. */
export function fileRead<T>(
  fetch: (file: number) => Promise<T>,
  fail: (err: unknown, file: number) => void,
): FileRead<T> {
  const shown = signal<OfFile<T> | null>(null);
  const reads = latest();
  let wanted: number | undefined;
  const fetchFor = (file: number): Promise<void> =>
    reads.read(
      () => fetch(file),
      (data) => {
        if (wanted === file) shown.value = { file, data };
      },
      (err) => {
        if (wanted === file) fail(err, file);
      },
    );
  return {
    shown,
    wanted: () => wanted,
    read(file) {
      wanted = file;
      shown.value = null;
      return fetchFor(file);
    },
    again: () => (wanted === undefined ? Promise.resolve() : fetchFor(wanted)),
    forget() {
      wanted = undefined;
      reads.drop();
      shown.value = null;
    },
  };
}
