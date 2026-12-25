// Search in the fake API (ADR 0045, board 37): what a listing's text
// searched for, where rows matched, and how far the index is, with
// search.index sent as the Go side does.

import { vi } from "vitest";
import type {
  FitSource,
  ListBy,
  Listing,
  PersonMatch,
  PersonSearch,
  RowMatch,
  SearchIndex,
  SearchState,
  SortBy,
  SourceFit,
} from "../api";
import { isSizeKey, readSize } from "../sizes";

/** A sentence as the tests set it: whether a model reads it, cuts it, how well each file fits (board 73); the sources it is searched by, how many images the text model read, and each file's estimate by source (board 86), the pictures' alone when not given. */
export interface SentenceData {
  ready: boolean;
  tooLong: boolean;
  fit: Map<number, number>;
  sources?: FitSource[];
  described?: number;
  by?: Map<number, SourceFit[]>;
}

/** What the tests set: the matches Matches answers, by file; and a sentence. */
export interface SearchData {
  matches: Map<number, RowMatch>;
  sentence: SentenceData;
  /** What a size search leaves out (board 114): files with no known size, those not read yet, and the files the other terms allow when none fits. */
  sizes?: { unknown: number; unread: number; others: number };
  /** The people Go says a text with person: asks for (board 159), and how each row was found by the first. */
  people?: PersonSearch[];
  personMatches?: Map<number, PersonMatch>;
}

/** The people a text asks for: those the test set while it holds person:, none otherwise. */
const peopleOf = (text: string, data: SearchData): PersonSearch[] =>
  /(^|\s)person:/i.test(text) ? (data.people ?? []) : [];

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
  const { ready, tooLong, fit, sources = ["image"], described = 0 } = data.sentence;
  const reason = asked && !ready ? "no_embedder" : "";
  const images = asked ? fit.size : 0;
  return {
    ready,
    asked,
    reason,
    tooLong: asked && tooLong,
    images,
    read: images,
    sources: asked && ready ? sources : [],
    described,
  };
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
    ...sizeStateOf(text, data),
    sentence: sentenceStateOf(text, data),
    people: peopleOf(text, data),
    unknownPeople: [],
    unknownSites: [],
    unknownSequences: [],
    noMinus: [],
  };
}

/** What Go says of the size terms of a text (board 114): asked while one can be read, the others named back with their codes; what was left out as the data says. */
function sizeStateOf(text: string, data: SearchData): Pick<SearchState, "size" | "unknownSizes"> {
  const read = text
    .split(/\s+/)
    .map((w) => /^-?(width|height|long|ratio|orientation):(.+)$/i.exec(w))
    .filter((m): m is RegExpExecArray => m !== null)
    .map((m) => {
      const key = (m[1] ?? "").toLowerCase();
      const value = m[2] ?? "";
      return { key, value, ok: isSizeKey(key) && readSize(key, value) !== undefined };
    });
  const unknownSizes = read
    .filter((r) => !r.ok)
    .map((r) => ({ code: r.key === "ratio" || r.key === "orientation" ? r.key : "size", value: r.value }));
  const asked = read.length > 0 && unknownSizes.length === 0;
  return {
    unknownSizes,
    size: asked
      ? { asked, ...(data.sizes ?? { unknown: 0, unread: 0, others: 0 }) }
      : { asked, unknown: 0, unread: 0, others: 0 },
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
): { ids: number[]; fit: number[]; fitBy: SourceFit[][] } {
  const { fit, by } = data.sentence;
  const found = ids.filter((id) => fit.has(id));
  if (listing.order[0]?.key === "match") found.sort((a, b) => (fit.get(b) ?? 0) - (fit.get(a) ?? 0));
  const fitBy = found.map((id): SourceFit[] => by?.get(id) ?? [{ source: "image", estimate: fit.get(id) ?? 0 }]);
  return { ids: found, fit: found.map((id) => fit.get(id) ?? 0), fitBy };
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
    personMatches: vi.fn(async (ids: readonly number[], _text: string): Promise<PersonMatch[]> =>
      ids.flatMap((id) => {
        const m = data.personMatches?.get(id);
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
    delete data.people;
    delete data.personMatches;
    data.sentence = { ready: true, tooLong: false, fit: new Map() };
    sent.clear();
    index = { rev: 0, files: 0, indexed: 0 };
  };
  return { spies, data, send, reset };
}
