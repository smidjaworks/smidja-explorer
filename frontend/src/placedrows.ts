// The rows of a long list read a page at a time as they come on screen,
// each held by its place in the list: the Batches tab (batchlist.ts) and
// the Descriptions tab (descriptionsview.ts). Which pages to ask for, a
// page put at its places, what a closed tab keeps, and the pictures of the
// rows held. What is read, and which answer still counts, is each list's own.

import type { Signal } from "@preact/signals";
import * as api from "./api";

/** The pages of `size` rows a span of places falls in, from `first` up to, not including, `last`. */
export function pagesOf(first: number, last: number, size: number): number[] {
  if (last <= first) return [];
  const out: number[] = [];
  for (let p = Math.floor(first / size); p <= Math.floor((last - 1) / size); p++) out.push(p);
  return out;
}

/** The rows with a page's put at their places, from `from` on. */
export function placed<T>(into: ReadonlyMap<number, T>, from: number, list: readonly T[]): ReadonlyMap<number, T> {
  const next = new Map(into);
  list.forEach((row, i) => next.set(from + i, row));
  return next;
}

/** What a closed tab keeps: the first page of `size` rows and the chosen one; the same map when nothing goes. */
export function firstPageAnd<T>(rows: ReadonlyMap<number, T>, size: number, chosen: number): ReadonlyMap<number, T> {
  const kept = new Map([...rows].filter(([place]) => place < size || place === chosen));
  return kept.size === rows.size ? rows : kept;
}

/** Which pages of a list were asked for, so each is read once. */
export interface PageAsks {
  /** The list was read again: these pages are read, no other. */
  reset(pages: readonly number[]): void;
  /** The rows from `first` up to `last` are on screen: the pages to read now, asked for from here on. */
  want(first: number, last: number): number[];
  /** A page's read failed: it is asked for again when it next comes on screen, not while it stays there. */
  failed(page: number): void;
}

/** The pages asked for of a list read `size` rows at a time. */
export function pageAsks(size: number): PageAsks {
  let asked = new Set<number>();
  let seen: readonly number[] = []; // the pages on screen
  const failures = new Set<number>(); // failed, and on screen since
  return {
    reset(pages) {
      asked = new Set(pages);
      failures.clear();
    },
    want(first, last) {
      seen = pagesOf(first, last, size);
      for (const page of failures) {
        if (seen.includes(page)) continue;
        failures.delete(page);
        asked.delete(page);
      }
      const due = seen.filter((page) => !asked.has(page));
      for (const page of due) asked.add(page);
      return due;
    },
    failed(page) {
      if (seen.includes(page)) failures.add(page);
      else asked.delete(page);
    },
  };
}

/** The pictures held, by file. */
export type Pictures = ReadonlyMap<number, api.FileRow>;

/** The pictures of these files, of those held: the rest go. */
export function picturesOf(held: Pictures, files: readonly number[]): Pictures {
  const wanted = new Set(files);
  if ([...held.keys()].every((id) => wanted.has(id))) return held;
  return new Map([...held].filter(([id]) => wanted.has(id)));
}

/** Reads the pictures of these files that are not held yet into `pictures`. A failure leaves the tiles empty: they are read again with their page. */
export async function readPictures(pictures: Signal<Pictures>, files: readonly number[]): Promise<void> {
  const missing = files.filter((id) => !pictures.value.has(id));
  if (missing.length === 0) return;
  try {
    const got = await api.rows(missing);
    const next = new Map(pictures.value);
    for (const r of got) next.set(r.id, r);
    pictures.value = next;
  } catch {
    // the tiles stay empty
  }
}
