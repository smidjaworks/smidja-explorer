// What the files of this folder share and the screens do not see: the
// events Go sends, and the conversions more than one service needs. The
// barrel (index.ts) does not export this file.

import { Events } from "@wailsio/runtime";
import type { Filter, SearchState as SearchStateDTO, SimilarResult } from "../../bindings/reflib/internal/api/models";
import type { Listing } from "./files";
import type { FitSource, PersonFaces, SearchState } from "./search";
import type { Similar } from "./similar";

/** The name of an event the Go side sends, and what it carries. */
type EventName = keyof Events.CustomEvents;
type EventData<E extends EventName> = Events.WailsEventData<E>;

/** Calls back with the data of every event of this name. Returns the function that stops it. */
export function on<E extends EventName>(name: E, fn: (data: EventData<E>) => void): () => void {
  return Events.On(name, (event) => fn(event.data));
}

export const noFilter: Filter = {
  missing: false,
  text: "",
  semantic: false,
  dirs: [],
  recursive: false,
  allTags: [],
  anyTags: [],
  noTags: [],
  tagStates: [],
  suggestedTags: [],
  needsReview: false,
  kinds: [],
  site: "",
  batch: 0,
  collection: 0,
  similarTo: 0,
  order: [],
};
/** The query of a listing in a folder: a site or a batch lists its files across the library, which the Go side keeps to library folders (ADR 0043), a collection its own files wherever they are; anything else lists the folder's. */
export const inFolder = (dir: number, listing: Listing): Filter => ({
  ...noFilter,
  ...listing,
  dirs: listing.site !== "" || listing.batch !== 0 || listing.collection !== 0 ? [] : [dir],
});

/** The search state as the screens get it: no list is null. */
export const searchState = (s: SearchStateDTO): SearchState => ({
  active: s.active,
  words: s.words,
  colours: s.colours,
  scope: s.scope,
  unknownTags: s.unknownTags ?? [],
  unknownBatches: s.unknownBatches ?? [],
  unknownKinds: s.unknownKinds ?? [],
  unknownColours: s.unknownColours ?? [],
  unknownSizes: s.unknownSizes ?? [],
  size: s.size,
  sentence: { ...s.sentence, sources: (s.sentence.sources ?? []).map(fitSourceOf) },
  people: (s.people ?? []).map((p) => ({ ...p, faces: personFacesOf(p.faces) })),
  unknownPeople: s.unknownPeople ?? [],
  unknownSites: s.unknownSites ?? [],
  unknownSequences: s.unknownSequences ?? [],
  noMinus: s.noMinus ?? [],
});

/** How a person searched is found, as Go sent it; by the tag alone for a code this UI does not know. */
const personFacesOf = (code: string): PersonFaces => (code === "on" || code === "models" ? code : "off");

/** A source of a sentence's estimates Go sent; the pictures' for one this UI does not know. */
export const fitSourceOf = (code: string): FitSource => (code === "caption" ? "caption" : "image");

/** A result of find similar with its lists never null. */
export const similarOf = (res: SimilarResult): Similar => ({
  files: res.files ?? [],
  similarity: res.similarity ?? [],
  inScope: res.inScope,
  read: res.read,
});
