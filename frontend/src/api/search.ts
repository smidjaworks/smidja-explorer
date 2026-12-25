// The UI's calls to Go: search (ADR 0045, board 37).
// Only the files of this folder talk to Go (ADR 0019).

import { SearchIndex as SearchIndexEvent } from "../../bindings/events";
import type {
  BadSize,
  PersonMatch,
  PersonSearch as PersonSearchDTO,
  RowMatch as RowMatchDTO,
  SearchIndex,
  SentenceState,
  SizeState,
} from "../../bindings/reflib/internal/api/models";
import * as LibraryService from "../../bindings/reflib/internal/app/libraryservice";
import { on } from "./internal";

export type { BadSize, PersonMatch, SearchIndex, SizeState };

/** How a person searched is found (board 159): tagged or by face; by the tag alone, Recognise by face off; by the tag alone, no face models. */
export type PersonFaces = "on" | "off" | "models";

/** A person the search asks for (board 159): its tag and name, how it is found, and, found by face, how many of the files are tagged and how many by face, how many more are Not sure, how many photos the face models have left. */
export interface PersonSearch extends Omit<PersonSearchDTO, "faces"> {
  faces: PersonFaces;
}

/** A source of a sentence's estimates: the pictures, by the image similarity model, or their descriptions, by the text model (board 86). */
export type FitSource = "image" | "caption";

/** One source's estimate that a sentence describes a file. */
export interface SourceFit {
  source: FitSource;
  estimate: number;
}

/** What a search by a sentence did (board 73), with the sources it was searched by (board 86). */
export interface Sentence extends Omit<SentenceState, "sources"> {
  sources: FitSource[];
}
/** What the text of a filter searched for: a search at all, words (best match is offered), the scope used, the names the library lacks, and a sentence (ADR 0059, board 73). */
export interface SearchState {
  active: boolean;
  words: boolean;
  /** A colour a file must have is searched (ADR 0057): best match is offered, the tiles show their palettes. */
  colours: boolean;
  /** "folder", "below" or "library"; "" when nothing was searched. */
  scope: string;
  unknownTags: string[];
  unknownBatches: string[];
  unknownKinds: string[];
  /** color: values that are not hex codes, as typed. */
  unknownColours: string[];
  /** Size terms whose value cannot be read, each with its code: "size", "ratio" or "orientation" (board 114). */
  unknownSizes: BadSize[];
  /** A search by a picture's size: asked, and what it left out (board 114). */
  size: SizeState;
  sentence: Sentence;
  /** The people asked for by person:, cosplayer: or model:, without a minus (board 159). */
  people: PersonSearch[];
  /** Names after those keys that no person tag has, as typed. */
  unknownPeople: string[];
  /** The site of site: when no file comes from it, as typed. */
  unknownSites: string[];
  /** Names after sequence: that no sequence has, as typed. */
  unknownSequences: string[];
  /** Terms with a minus whose key takes none, as typed: -site:pixiv. */
  noMinus: string[];
}
/** No sentence asked for, and none can be. */
const noSentence: Sentence = {
  ready: false,
  asked: false,
  reason: "",
  tooLong: false,
  images: 0,
  read: 0,
  sources: [],
  described: 0,
};
/** Nothing searched. */
export const notSearched: SearchState = {
  active: false,
  words: false,
  colours: false,
  scope: "",
  unknownTags: [],
  unknownBatches: [],
  unknownKinds: [],
  unknownColours: [],
  unknownSizes: [],
  size: { asked: false, unknown: 0, unread: 0, others: 0 },
  sentence: noSentence,
  people: [],
  unknownPeople: [],
  unknownSites: [],
  unknownSequences: [],
  noMinus: [],
};
/** Where a row matched the words: the field, as a code; a short excerpt, with text cut before or after it; the words in it by UTF-16 offsets. */
export interface RowMatch extends Omit<RowMatchDTO, "marks"> {
  marks: { start: number; end: number }[];
}
/** Where each of the rows on screen matched the words of the text; a row the words do not match is left out. */
export async function matches(ids: readonly number[], text: string): Promise<RowMatch[]> {
  const got = (await LibraryService.Matches([...ids], text)) ?? [];
  return got.map((m) => ({ ...m, marks: m.marks ?? [] }));
}
/** How each of the rows on screen was found by the first person the text searches by face (board 159); a row found neither way is left out. */
export async function personMatches(ids: readonly number[], text: string): Promise<PersonMatch[]> {
  return (await LibraryService.PersonMatches([...ids], text)) ?? [];
}
/** How many library files there are and how many the search index covers. */
export const searchIndex = (): Promise<SearchIndex> => LibraryService.SearchIndex();
/** Calls back while the search index is filled, and when it is done. Returns the function that stops it. */
export const onSearchIndex = (fn: (index: SearchIndex) => void): (() => void) => on(SearchIndexEvent, fn);
