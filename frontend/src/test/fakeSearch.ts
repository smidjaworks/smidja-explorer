// Search in the fake API (ADR 0045, board 37): what a listing's text
// searched for, where rows matched, and how far the index is, with
// search.index sent as the Go side does.

import { vi } from "vitest";
import type { ListBy, Listing, RowMatch, SearchIndex, SearchState, SortBy } from "../api";

/** What the tests set: the matches Matches answers, by file; and a sentence's model, whether it is in use, cuts the sentence, and how well each file fits (board 73). */
export interface SearchData {
  matches: Map<number, RowMatch>;
  sentence: { ready: boolean; tooLong: boolean; fit: Map<number, number> };
}

const KEYED = /^-?[a-z]+:/i;
const LIKE = /(^|\s)-?like:("[^"]*"?|\S+)/i;

/** The sentence of like:"…" in a text; undefined for none. */
export function sentenceIn(text: string): string | undefined {
  const value = LIKE.exec(text)?.[2]?.replace(/"/g, "").trim();
  return value ? value : undefined;
}

/** The words of a text: its pieces without a key or a minus, a sentence left out. */
export const wordsOf = (text: string): string[] =>
  text
    .replace(LIKE, " ")
    .split(/\s+/)
    .filter((w) => w !== "" && !KEYED.test(w) && !w.startsWith("-"))
    .map((w) => w.replace(/\*$/, "").toLowerCase());

/** The keys of an order that the fake sorts by: best match and "Your order" count as nothing. */
export const sortKeys = (order: readonly ListBy[]): SortBy[] =>
  order.flatMap(({ key, ascending }) => (key === "match" || key === "position" ? [] : [{ key, ascending }]));

/** What Go says of a sentence: asked or not, a model to read it or not, and the images it read. */
function sentenceStateOf(text: string, data: SearchData): SearchState["sentence"] {
  const asked = sentenceIn(text) !== undefined;
  const { ready, tooLong, fit } = data.sentence;
  const reason = asked && !ready ? "no_embedder" : "";
  return { ready, asked, reason, tooLong: asked && tooLong, images: asked ? fit.size : 0, read: asked ? fit.size : 0 };
}

/** What Go says a listing searched for: a search at all, words, the scope, the tags of `tag:` that `known` lacks, and a sentence. */
export function searchStateOf(listing: Listing, known: (name: string) => boolean, data: SearchData): SearchState {
  const text = listing.text.trim();
  const active = text !== "" || listing.scope !== "";
  const unknownTags = text
    .split(/\s+/)
    .filter((w) => /^-?tag:/i.test(w))
    .map((w) => w.replace(/^-?tag:"?|"$/gi, ""))
    .filter((name) => !known(name));
  const library = listing.site !== "" || listing.batch !== 0 || /(^|\s)(site|batch):/i.test(text);
  const colours = coloursOf(text);
  return {
    active,
    words: wordsOf(text).length > 0,
    colours: colours.some((c) => !c.negated && HEX.test(c.value)),
    scope: active ? (library ? "library" : listing.scope || "below") : "",
    unknownTags,
    unknownBatches: [],
    unknownKinds: [],
    unknownColours: colours.map((c) => c.value).filter((v) => !HEX.test(v)),
    sentence: sentenceStateOf(text, data),
  };
}

/** A hex code as Go reads one: three or six digits, # optional. */
const HEX = /^#?([0-9a-f]{3}|[0-9a-f]{6})$/i;

/** The values of the color: and colour: terms of a text, each with its minus. */
function coloursOf(text: string): { value: string; negated: boolean }[] {
  return text
    .split(/\s+/)
    .filter((w) => /^-?colou?r:/i.test(w))
    .flatMap((w) =>
      w
        .replace(/^-?colou?r:/i, "")
        .split(",")
        .map((value) => ({ value, negated: w.startsWith("-") })),
    )
    .filter((c) => c.value !== "");
}

/** The files a sentence found among those listed: those the test gave a fit, best first with Best match; their fits. */
export function sentenceFound(
  ids: readonly number[],
  listing: Listing,
  data: SearchData,
): { ids: number[]; fit: number[] } {
  const fit = data.sentence.fit;
  const found = ids.filter((id) => fit.has(id));
  if (listing.order[0]?.key === "match") found.sort((a, b) => (fit.get(b) ?? 0) - (fit.get(a) ?? 0));
  return { ids: found, fit: found.map((id) => fit.get(id) ?? 0) };
}

export function fakeSearch() {
  const data: SearchData = { matches: new Map(), sentence: { ready: true, tooLong: false, fit: new Map() } };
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
    data.sentence = { ready: true, tooLong: false, fit: new Map() };
    sent.clear();
    index = { rev: 0, files: 0, indexed: 0 };
  };
  return { spies, data, send, reset };
}
