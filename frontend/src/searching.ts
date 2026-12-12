// What a search shows beside the files it lists (ADR 0045, board 37): where
// each row on screen matched, how much of the library the index covers,
// and how many files the whole library would give. state.ts lists the
// files and keeps what Go said it searched for (`searched`); this module
// asks Go for the rest.

import { effect, signal } from "@preact/signals";
import * as api from "./api";
import { t, textFor } from "./i18n";
import { latest } from "./latest";
import type { MarkRange } from "./ui";
import * as s from "./state";
import * as problem from "./problem";
import { live } from "./live";

// ---- where each row matched ----

/** The matches held, for the text in `heldFor`; rows the words did not match are held as null. */
const held = new Map<number, api.RowMatch | null>();
const asked = new Set<number>();
let heldFor = "";
/** Goes up when matches arrive, so the rows draw again. */
export const matchesVersion = signal(0);

/** The matches held are for another text than the list on screen: they go. */
function followText(text: string): void {
  if (text === heldFor) return;
  heldFor = text;
  held.clear();
  asked.clear();
  matchesVersion.value++;
}

/** Whether rows have a place they matched: words are searched, or a sentence, whose match is the description's sentence that fits it (board 86). */
const matching = (search: api.SearchState): boolean =>
  search.words || (search.sentence.asked && search.sentence.reason === "");

/**
 * Asks where these rows matched, for the rows on screen only and only while
 * words or a sentence are searched; each row is asked once for the text
 * listed.
 */
export function needMatches(ids: readonly number[]): void {
  const { search, text } = s.searched.value;
  followText(matching(search) ? text : "");
  if (!matching(search)) return;
  const missing = ids.filter((id) => !held.has(id) && !asked.has(id));
  if (missing.length === 0) return;
  for (const id of missing) asked.add(id);
  api
    .matches(missing, text)
    .then((got) => {
      if (text !== heldFor) return;
      const byId = new Map(got.map((m) => [m.id, m]));
      for (const id of missing) held.set(id, byId.get(id) ?? null);
      matchesVersion.value++;
    })
    .catch((err: unknown) => {
      for (const id of missing) asked.delete(id);
      problem.complain(err);
    });
}

/** Where a row matched the words or the sentence of the list on screen; undefined while not known or not matched. */
export function matchOf(id: number): api.RowMatch | undefined {
  void matchesVersion.value;
  const { search, text } = s.searched.value;
  if (!matching(search) || text !== heldFor) return undefined;
  return held.get(id) ?? undefined;
}

/** Whether a sentence is searched by both sources, the pictures and the descriptions: only then does each source's estimate show beside the best (board 86). */
export const bothSources = (search: api.SearchState): boolean => search.sentence.sources.length > 1;

/** Whether Go has said where a row matched the list on screen, or that it did not. */
export function matchKnown(id: number): boolean {
  void matchesVersion.value;
  const { search, text } = s.searched.value;
  return matching(search) && text === heldFor && held.has(id);
}

/** The field of the description model's description, where a sentence matches (board 86). */
export const DESCRIBED = "described";

/** The sentence of a row's description that fits the sentence searched, its words marked; undefined while not known, for a row without a description, or while no sentence is searched. */
export function fittingOf(id: number): api.RowMatch | undefined {
  const { search } = s.searched.value;
  const match = search.sentence.asked && !search.words ? matchOf(id) : undefined;
  return match?.field === DESCRIBED ? match : undefined;
}

/** A line of text and the ranges in it to mark. */
export interface MarkedLine {
  text: string;
  marks: MarkRange[];
}

/**
 * Where `inner` stands in `render(inner)`: found by rendering an empty text
 * too, so a field name that holds the same words does not mislead it.
 */
export function offsetIn(render: (text: string) => string, inner: string): number {
  const full = render(inner);
  const empty = render("");
  for (let p = 0; p <= empty.length; p++) {
    const fits =
      full.slice(0, p) === empty.slice(0, p) &&
      full.slice(p, p + inner.length) === inner &&
      full.slice(p + inner.length) === empty.slice(p);
    if (fits) return p;
  }
  return Math.max(0, full.indexOf(inner));
}

/** A match's excerpt set in a text around it, with its marks moved to where the excerpt now stands. */
export function placeMarks(match: api.RowMatch, render: (text: string) => string): MarkedLine {
  const at = offsetIn(render, match.excerpt);
  return {
    text: render(match.excerpt),
    marks: match.marks.map((m) => ({ start: m.start + at, end: m.end + at })),
  };
}

/** The excerpt with the marks of text left out before or after it. */
export function cutText(match: Pick<api.RowMatch, "cutStart" | "cutEnd">, text: string): string {
  if (match.cutStart && match.cutEnd) return t("search.excerpt.both", { text });
  if (match.cutStart) return t("search.excerpt.start", { text });
  return match.cutEnd ? t("search.excerpt.end", { text }) : text;
}

/** The field a row matched in, in words; the code itself when the catalogue has no name for it. */
export const fieldName = (code: string): string => textFor(`search.field.${code}`) ?? code;

/** The excerpt as a list cell shows it: cut marks, the words marked. */
export const excerptLine = (match: api.RowMatch): MarkedLine => placeMarks(match, (text) => cutText(match, text));

/** The caption of a tile: the field and the excerpt ("Title: Golden armor at dusk"), the words marked. */
export const captionLine = (match: api.RowMatch): MarkedLine =>
  placeMarks(match, (text) => t("search.where", { field: fieldName(match.field), text: cutText(match, text) }));

// ---- the index ----

/** How much of the library the search index covers; null until known. */
export const index = signal<api.SearchIndex | null>(null);

/** The index does not cover every library file yet. */
export const building = (idx: api.SearchIndex | null): boolean => idx !== null && idx.indexed < idx.files;

/** "Text search covers N of M files so far": while the index is filled; null once it covers them all. */
export function coverText(idx: api.SearchIndex | null): string | null {
  if (!idx || !building(idx)) return null;
  return t("search.index.covers", { indexed: idx.indexed, count: idx.files });
}

const indexReads = latest();

/** Reads how far the index is, and follows search.index; an older state that arrives late is dropped. Returns the function that stops it. */
export function listenToIndex(): () => void {
  const take = (next: api.SearchIndex): void => {
    if (!index.value || next.rev === 0 || next.rev >= index.value.rev) index.value = next;
  };
  const stop = api.onSearchIndex((next) => {
    indexReads.drop();
    take(next);
  });
  void indexReads.read(api.searchIndex, take, () => undefined);
  return stop;
}

// ---- the whole library ----

/** How many files the search would find in the whole library, for the strip's button; null while not known or not wanted. */
export const libraryCount = signal<number | null>(null);

const countReads = latest();

/** Follows how far the index is, and counts each search over the whole library. Returns the function that stops it. */
export function listen(): () => void {
  const stopIndex = listenToIndex();
  const stopCount = effect(() => {
    const { dir, listing, search } = s.searched.value;
    if (listing) countLibrary(dir, listing, search);
  });
  return () => {
    stopIndex();
    stopCount();
  };
}

/** Counts the search over the whole library when the list on screen looks narrower; nothing otherwise. */
export function countLibrary(dir: number, listing: api.Listing, search: api.SearchState): void {
  countReads.drop();
  libraryCount.value = null;
  if (!search.active || search.scope === "library") return;
  void countReads.read(
    () => api.filesIn(dir, { ...listing, scope: "library" }),
    (list) => (libraryCount.value = list.ids.length),
    () => undefined,
  );
}

// Kept up to date with Go (live.ts).
live("searching", {
  listen,
  onNsfw: () => {
    const { dir, listing, search } = s.searched.value;
    if (listing) countLibrary(dir, listing, search);
  },
});
