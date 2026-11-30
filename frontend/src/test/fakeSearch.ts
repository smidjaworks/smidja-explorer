// Search in the fake API (ADR 0045, board 37): what a listing's text
// searched for, where rows matched, and how far the index is, with
// search.index sent as the Go side does.

import { vi } from "vitest";
import type { ListBy, Listing, RowMatch, SearchIndex, SearchState, SortBy } from "../api";

/** What the tests set: the matches Matches answers, by file. */
export interface SearchData {
  matches: Map<number, RowMatch>;
}

const KEYED = /^-?[a-z]+:/i;

/** The words of a text: its pieces without a key or a minus. */
export const wordsOf = (text: string): string[] =>
  text
    .split(/\s+/)
    .filter((w) => w !== "" && !KEYED.test(w) && !w.startsWith("-"))
    .map((w) => w.replace(/\*$/, "").toLowerCase());

/** The keys of an order that the fake sorts by: best match and "Your order" count as nothing. */
export const sortKeys = (order: readonly ListBy[]): SortBy[] =>
  order.flatMap(({ key, ascending }) => (key === "match" || key === "position" ? [] : [{ key, ascending }]));

/** What Go says a listing searched for: a search at all, words, the scope, and the tags of `tag:` that `known` lacks. */
export function searchStateOf(listing: Listing, known: (name: string) => boolean): SearchState {
  const text = listing.text.trim();
  const active = text !== "" || listing.scope !== "";
  const unknownTags = text
    .split(/\s+/)
    .filter((w) => /^-?tag:/i.test(w))
    .map((w) => w.replace(/^-?tag:"?|"$/gi, ""))
    .filter((name) => !known(name));
  const library = listing.site !== "" || listing.batch !== 0 || /(^|\s)(site|batch):/i.test(text);
  return {
    active,
    words: wordsOf(text).length > 0,
    scope: active ? (library ? "library" : listing.scope || "below") : "",
    unknownTags,
    unknownBatches: [],
    unknownKinds: [],
  };
}

export function fakeSearch() {
  const data: SearchData = { matches: new Map() };
  const sent = new Set<(index: SearchIndex) => void>();
  let index: SearchIndex = { rev: 0, files: 0, indexed: 0 };
  const spies = {
    matches: vi.fn(async (ids: readonly number[], _text: string): Promise<RowMatch[]> =>
      ids.flatMap((id) => {
        const m = data.matches.get(id);
        return m ? [m] : [];
      }),
    ),
    searchIndex: vi.fn(async (): Promise<SearchIndex> => index),
    onSearchIndex: vi.fn((fn: (index: SearchIndex) => void): (() => void) => {
      sent.add(fn);
      return () => sent.delete(fn);
    }),
  };
  /** Sends search.index with the next revision. */
  const send = (files: number, indexed: number): void => {
    index = { rev: index.rev + 1, files, indexed };
    sent.forEach((fn) => fn(index));
  };
  const reset = (): void => {
    data.matches.clear();
    sent.clear();
    index = { rev: 0, files: 0, indexed: 0 };
  };
  return { spies, data, send, reset };
}
