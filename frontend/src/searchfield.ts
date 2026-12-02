// The search field of the toolbar and what it shows around the files
// (ADR 0045, board 37): typing, chips, the list of tags under the field,
// the error for a name the library lacks, the scope strip's line and the
// empty state. In a library folder the field searches; outside it, it
// matches names as it always did, with no chips and no list.

import * as api from "./api";
import { listsCollection, searching, type Filter } from "./filter";
import { t } from "./i18n";
import * as scope from "./scope";
import * as terms from "./searchterms";
import { termName } from "./medium";
import * as src from "./sources";
import * as s from "./state";
import * as tagging from "./tagging";

/** The open folder is a library folder, or a collection is listed: its files are indexed. */
export function inLibrary(): boolean {
  if (listsCollection(s.filter.value)) return true; // a collection is searched as the library is
  const dir = s.location.value?.dir;
  return Boolean(dir?.library && !dir.excluded);
}

/** The filter with a chip added and the text left; a sentence picks Best match, its order (board 73). */
const withTerm = (f: Filter, done: terms.Completed): Filter => ({
  ...f,
  terms: terms.addTerm(f.terms, done.term),
  text: done.text,
  bestMatch: done.term.key === "like" ? true : f.bestMatch,
});

/** The text typed: a finished tag, site, batch or sentence becomes a chip in a library folder; the files follow a moment after. */
export function typeText(text: string): void {
  const done = inLibrary() ? terms.complete(text, tagging.vocabulary.value, true) : undefined;
  if (!done) {
    s.setFilterText(text);
    return;
  }
  s.changeFilter(withTerm(s.filter.value, done), true);
}

/** Enter: the term being typed becomes a chip when it names something; the search runs now. */
export function enter(): void {
  const f = s.filter.value;
  const done = inLibrary() ? terms.complete(f.text, tagging.vocabulary.value, false) : undefined;
  s.changeFilter(done ? withTerm(f, done) : f);
}

/** A tag picked from the list under the field: the piece being typed goes, the tag comes as a chip. */
export function pickSuggestion(suggestion: terms.Suggestion): void {
  const f = s.filter.value;
  s.changeFilter(withTerm(f, terms.pick(f.text, suggestion)));
}

/** The list's last line: the text typed becomes a sentence's chip, ordering the files by what the pictures show (board 73). */
export function pickSentence(): void {
  const f = s.filter.value;
  if (terms.asSentence(f.text) === "") return;
  s.changeFilter(withTerm(f, { term: terms.sentenceTerm(f.text), text: "" }));
}

/** A model that reads a sentence is in use, as Go said with the list on screen. */
export const sentenceReady = (): boolean => s.searched.value.search.sentence.ready;

/** The list offers the text typed as a sentence: in a library folder, while plain text is typed. */
export const offersSentence = (): boolean => inLibrary() && terms.offersSentence(s.filter.value.text);

/** A chip's cross. */
export function removeTerm(term: terms.SearchTerm): void {
  const f = s.filter.value;
  s.changeFilter({ ...f, terms: terms.removeTerm(f.terms, term) });
}

/** Backspace in the empty field takes the last chip out. */
export function removeLastTerm(): void {
  const last = s.filter.value.terms.at(-1);
  if (last) removeTerm(last);
}

/** Escape: the text and the chips go, and the folder shows as it was. */
export function clearSearch(): void {
  const f = s.filter.value;
  if (!searching(f)) return;
  s.changeFilter({ ...f, text: "", terms: [], bestMatch: false });
}

/** The tags the piece being typed may be meant as; none outside the library. */
export const suggestions = (): terms.Suggestion[] =>
  inLibrary() ? terms.suggest(s.filter.value.text, tagging.vocabulary.value) : [];

/** What a chip shows: a tag's name, a medium's group or tag, a site's name, a batch's label, "Looks like: …" for a sentence. */
export function chipName(term: terms.SearchTerm): string {
  if (term.key === "like") return t("search.chip.like", { text: term.value });
  if (term.key === "site") return src.siteNamed(term.value);
  if (term.key === "medium") return termName(term.value);
  return terms.tagChipName(term, tagging.vocabulary.value);
}

/** The error under the field: a sentence no model reads, or the first name the search used that the library lacks; either makes it find nothing. */
export function unknownText(search: api.SearchState): string | undefined {
  if (search.sentence.reason !== "") return t("search.sentence.noModel");
  const tag = search.unknownTags[0];
  if (tag !== undefined) return t("search.unknown.tag", { name: terms.shownName(tag) });
  const batch = search.unknownBatches[0];
  if (batch !== undefined) return t("search.unknown.batch", { name: batch });
  const kind = search.unknownKinds[0];
  return kind === undefined ? undefined : t("search.unknown.kind", { name: kind });
}

/** The hint under the field while the sentence is longer than the model reads. */
export const sentenceHint = (search: api.SearchState): string | undefined =>
  search.sentence.tooLong ? t("search.sentence.tooLong") : undefined;

/** The scope Go used, as one of the strip's. */
const usedScope = (search: api.SearchState): scope.Scope => scope.scopes.find((x) => x === search.scope) ?? "below";

/** The line of the strip: how many files match, and where; of a sentence only while it was searched, not when a name the library lacks stopped the search (the error under the field says why). */
export function foundText(search: api.SearchState, count: number, folder: string): string {
  const where = usedScope(search);
  if (search.sentence.asked && unknownText(search) === undefined)
    return t(`search.sentence.found.${where}`, { found: count, count: search.sentence.read, folder });
  if (where === "library") return t("search.found.library", { count });
  return t(where === "folder" ? "search.found.folder" : "search.found.below", { count, folder });
}

/** The title of the empty state of a search, named after where it looked. */
export function emptyTitle(search: api.SearchState, folder: string): string {
  const where = usedScope(search);
  if (where === "library") return t("search.empty.library");
  return t(where === "folder" ? "search.empty.folder" : "search.empty.below", { folder });
}

/** The open folder's name, as the strip and the empty state name it. */
export const folderName = (): string => {
  const dir = s.location.value?.dir;
  return dir ? dir.name || dir.path : "";
};

/** Searches the whole library: the strip's button and the empty state's. */
export const searchWholeLibrary = (): void => s.setScope("library");
