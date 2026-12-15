// How far an extension is with the formats it draws (file.preview, board
// 249): for its page, its review and Remove. Go counts the files at each
// read, so one read runs at a time and the next waits a moment, however
// often the pictures arrive.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { Extension, ExtensionFormat } from "./api";
import { complain } from "./problem";

/** The least time between two reads, in ms. */
export const READ_EVERY = 3000;

/** The formats as last read, with the extension they are of; null before. */
export const formats = signal<{ id: string; rows: readonly ExtensionFormat[] } | null>(null);

let wantedNow: Extension | null = null;
let reading = false;

/** The formats of e as last read; null until they are. */
export const formatsOf = (e: Extension): readonly ExtensionFormat[] | null =>
  formats.value?.id === e.id ? formats.value.rows : null;

const pause = (ms: number): Promise<void> => new Promise((done) => setTimeout(done, ms));

/** Reads the formats of e; asked while a read runs, it reads once more after it. The read of an extension no longer wanted is dropped. */
export async function readFormats(e: Extension): Promise<void> {
  wantedNow = e;
  if (reading) return;
  reading = true;
  try {
    while (wantedNow !== null) {
      const of: Extension = wantedNow;
      wantedNow = null;
      await readOnce(of);
      if (stillFor(of)) await pause(READ_EVERY);
    }
  } finally {
    reading = false;
  }
}

/** Whether the read waiting is of the same extension again: another's is not kept waiting. */
const stillFor = (e: Extension): boolean => wantedNow?.id === e.id;

async function readOnce(e: Extension): Promise<void> {
  try {
    const rows = await api.extensionFormats(e.id, e.formats);
    if (wantedNow === null || stillFor(e)) formats.value = { id: e.id, rows };
  } catch (err) {
    complain(err);
  }
}

/** The formats it was given first, in the manifest's order, then those it was not (board 249, rule 1). */
export const inOrder = (rows: readonly ExtensionFormat[]): ExtensionFormat[] => [
  ...rows.filter((f) => f.refused === ""),
  ...rows.filter((f) => f.refused !== ""),
];

/** How many pictures it made, of every format. */
export const picturesOf = (rows: readonly ExtensionFormat[]): number => rows.reduce((n, f) => n + f.made, 0);

/** Whether every file of the formats it was given has its answer. */
export const allAnswered = (rows: readonly ExtensionFormat[]): boolean => rows.every((f) => f.made + f.none >= f.files);

/** For the tests: as at the start. */
export function reset(): void {
  formats.value = null;
  wantedNow = null;
}
