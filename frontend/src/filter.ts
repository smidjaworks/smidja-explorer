// The filter of the open folder: a part of a name, a kind of file, tags,
// and a site or a batch (board 36). Pure. A site or a batch lists its files
// across the library, not the open folder's alone; one takes the other's
// place. The files are filtered by the library (all of it goes into the
// query); the subfolders, which are not in a query, are filtered here by
// name only. The kind is the folder's own: it is stored with the folder and
// comes back when the folder is opened again (ADR 0020).
//
// The text is a search (ADR 0045, board 37): the chips of tags, a site or a
// batch are terms of it, sent to Go in its syntax with what is typed; while
// it searches, the scope chosen in the strip and "Best match" come with it.

import type { Scope } from "./scope";
import { namesSource, queryText, type SearchTerm } from "./searchterms";

/** The kinds the toolbar offers. "media" is images and video; "other" is everything that is neither. */
export type KindFilter = "all" | "media" | "image" | "video" | "other";

export const kindFilters: readonly KindFilter[] = ["all", "media", "image", "video", "other"];

export interface Filter {
  readonly text: string;
  readonly kind: KindFilter;
  /** Tags every file shown must carry, in the order they were added. */
  readonly tags: readonly number[];
  /** Those of the tags a file may carry suggested or Not sure too, not only confirmed: a click in the sidebar (board 53). */
  readonly withSuggested: readonly number[];
  /** The site the files came from, `-` for not known; "" for any. */
  readonly site: string;
  /** The batch the files were saved in; 0 for any. */
  readonly batch: number;
  /** The chips of the search field: tags, a site or a batch, in the search's syntax. */
  readonly terms: readonly SearchTerm[];
  /** Where a search looks, as the strip under the toolbar chose it. */
  readonly scope: Scope;
  /** "Best match" was picked as the order while words are searched; never stored with the folder. */
  readonly bestMatch: boolean;
  /** The collection listed in place of the folder's files, from every folder; 0 for none (ADR 0046). */
  readonly collection: number;
  /** "Your order" orders the collection listed; never stored with the folder. */
  readonly yourOrder: boolean;
  /** The saved view the tab opened, which names it; 0 for none. */
  readonly savedView: number;
}

export const none: Filter = {
  text: "",
  kind: "all",
  tags: [],
  withSuggested: [],
  site: "",
  batch: 0,
  terms: [],
  scope: "below",
  bestMatch: false,
  collection: 0,
  yourOrder: false,
  savedView: 0,
};

/** The kind a folder stored, as the toolbar names it; every kind for none, or for one this UI does not know. */
export function kindOf(shows: string | undefined): KindFilter {
  const kind = kindFilters.find((k) => k !== "all" && k === shows);
  return kind ?? "all";
}

/** The kind as a folder stores it: "" for every kind. */
export const showsOf = (kind: KindFilter): string => (kind === "all" ? "" : kind);

/** The filter of another folder: the kind it stored, with no text and no tags, which were for this one. */
export const forAnotherFolder = (shows: string | undefined): Filter => ({ ...none, kind: kindOf(shows) });

/** The tag added to the filter, confirmed only or suggested too, or taken out of it when it is there. */
export function toggleTag(filter: Filter, tag: number, suggested = false): Filter {
  if (filter.tags.includes(tag))
    return {
      ...filter,
      tags: filter.tags.filter((t) => t !== tag),
      withSuggested: filter.withSuggested.filter((t) => t !== tag),
    };
  return {
    ...filter,
    tags: [...filter.tags, tag],
    withSuggested: suggested ? [...filter.withSuggested, tag] : filter.withSuggested,
  };
}

/** A tag of the filter matched suggested too, or confirmed only (the chip's menu, board 53). */
export function withTagSuggested(filter: Filter, tag: number, suggested: boolean): Filter {
  if (!filter.tags.includes(tag)) return filter;
  const rest = filter.withSuggested.filter((t) => t !== tag);
  return { ...filter, withSuggested: suggested ? [...rest, tag] : rest };
}

/** Whether a tag of the filter takes files with it suggested too. */
export const takesSuggested = (filter: Filter, tag: number): boolean => filter.withSuggested.includes(tag);

/** The tags of the filter as a listing sends them: those confirmed only, and those suggested too. */
export const tagsSent = (filter: Filter): { allTags: number[]; suggestedTags: number[] } => ({
  allTags: filter.tags.filter((t) => !takesSuggested(filter, t)),
  suggestedTags: filter.tags.filter((t) => takesSuggested(filter, t)),
});

const kinds: Readonly<Record<KindFilter, readonly string[]>> = {
  all: [],
  media: ["image", "video"],
  image: ["image"],
  video: ["video"],
  other: ["document", "text", "other"],
};

/** The chips without a site or a batch: one picked in the sidebar takes their place. */
const termsWithoutSource = (filter: Filter): readonly SearchTerm[] =>
  filter.terms.filter((t) => t.key !== "site" && t.key !== "batch");

/** The site as the filter, in place of the site or batch there; none when it is there already. */
export const toggleSite = (filter: Filter, site: string): Filter => ({
  ...filter,
  site: filter.site === site ? "" : site,
  batch: 0,
  terms: termsWithoutSource(filter),
});

/** The batch as the filter, in place of the site or batch there; none when it is there already. */
export const toggleBatch = (filter: Filter, batch: number): Filter => ({
  ...filter,
  site: "",
  batch: filter.batch === batch ? 0 : batch,
  terms: termsWithoutSource(filter),
});

/** The filter without its site or batch, picked or typed. */
export const withoutSource = (filter: Filter): Filter => ({
  ...filter,
  site: "",
  batch: 0,
  terms: termsWithoutSource(filter),
});

/** A site or a batch is chosen: the files are listed across the library, and the folder's subfolders are not shown. */
export const acrossLibrary = (filter: Filter): boolean =>
  filter.site !== "" || filter.batch !== 0 || namesSource(filter.terms);

/** A collection is listed in place of the folder's files. */
export const listsCollection = (filter: Filter): boolean => filter.collection !== 0;

/** The filter that lists a collection: its kind kept, "Your order" or the order last picked in it. */
export const ofCollection = (filter: Filter, collection: number, yourOrder: boolean): Filter => ({
  ...none,
  kind: filter.kind,
  collection,
  yourOrder,
});

/** The kind filter whose kinds are these; every kind for a list no filter has. */
export function kindFromKinds(list: readonly string[]): KindFilter {
  const wanted = [...list].sort().join(",");
  return kindFilters.find((k) => [...kinds[k]].sort().join(",") === wanted) ?? "all";
}

/** The kinds of file a query asks for; none means every kind. */
export const kindsOf = (kind: KindFilter): string[] => [...kinds[kind]];

/** The text as it is searched for: without the blanks around it. */
export const wanted = (text: string): string => text.trim();

/** What the field searches for, as Go is sent it: the chips, then the text typed. */
export const searchText = (filter: Filter): string => queryText(filter.terms, filter.text);

/** Something is typed or picked in the field. */
export const searching = (filter: Filter): boolean => searchText(filter) !== "";

/** True while the folder shows less than it holds. */
export const isActive = (filter: Filter): boolean =>
  searching(filter) ||
  filter.kind !== "all" ||
  filter.tags.length > 0 ||
  acrossLibrary(filter) ||
  listsCollection(filter);

/** The folders whose name holds the text, whatever its case. The same list when there is no text. */
export function byName<D extends { readonly name: string }>(dirs: readonly D[], text: string): readonly D[] {
  const part = wanted(text).toLowerCase();
  return part === "" ? dirs : dirs.filter((d) => d.name.toLowerCase().includes(part));
}
