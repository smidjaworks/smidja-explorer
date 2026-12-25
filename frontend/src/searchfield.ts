// The search field of the toolbar and what it shows around the files
// (ADR 0045, board 37): typing, chips, the list of tags under the field,
// the error for a name the library lacks, the scope strip's line and the
// empty state. In a library folder the field searches; outside it, it
// matches names as it always did, with no chips and no list.

import * as api from "./api";
import { handle } from "./commands";
import * as colours from "./colours";
import { listsCollection, type Filter } from "./filter";
import { t } from "./i18n";
import * as scope from "./scope";
import * as terms from "./searchterms";
import { isSizeKey } from "./sizes";
import * as sizes from "./sizesearch";
import { termName } from "./medium";
import { stripPerson } from "./personsearch";
import * as src from "./sources";
import * as s from "./state";
import * as filtering from "./filtering";
import * as tagging from "./tagging";

/** The open folder is a library folder, or a collection is listed: its files are indexed. */
export function inLibrary(): boolean {
  if (listsCollection(filtering.filter.value)) return true; // a collection is searched as the library is
  const dir = s.location.value?.dir;
  return Boolean(dir?.library && !dir.excluded);
}

/** The chips a completed term makes: one, or one per colour typed at once. */
const madeOf = (done: terms.Completed): terms.SearchTerm[] => [done.term, ...(done.more ?? [])];

/** A chip that picks Best match: a sentence (board 73), a colour the files must have (board 78), or a person (board 159: the tagged first, then by face). */
const picksBestMatch = (term: terms.SearchTerm): boolean =>
  term.key === "like" || ((term.key === "color" || term.key === "person") && !term.negated);

/** The filter with the chips added and the text left; a sentence or a colour picks Best match, its order. A colour is remembered among the recent ones. */
function withTerm(f: Filter, done: terms.Completed): Filter {
  const made = madeOf(done);
  colours.rememberAll(made);
  return {
    ...f,
    terms: made.reduce<terms.SearchTerm[]>((all, term) => terms.addTerm(all, term), [...f.terms]),
    text: done.text,
    bestMatch: made.some(picksBestMatch) ? true : f.bestMatch,
  };
}

/** The text typed: a finished tag, site, batch or sentence becomes a chip in a library folder; the files follow a moment after. */
export function typeText(text: string): void {
  const done = inLibrary() ? terms.complete(text, tagging.vocabulary.value, true) : undefined;
  if (!done) {
    filtering.setFilterText(text);
    return;
  }
  filtering.changeFilter(withTerm(filtering.filter.value, done), true);
}

/** Enter: the term being typed becomes a chip when it names something; the search runs now. */
export function enter(): void {
  const f = filtering.filter.value;
  const done = inLibrary() ? terms.complete(f.text, tagging.vocabulary.value, false) : undefined;
  filtering.changeFilter(done ? withTerm(f, done) : f);
}

/** A tag picked from the list under the field: the piece being typed goes, the tag comes as a chip. */
export function pickSuggestion(suggestion: terms.Suggestion): void {
  const f = filtering.filter.value;
  filtering.changeFilter(withTerm(f, terms.pick(f.text, suggestion)));
}

/** A recent colour picked from the list under the field while color: is typed. */
export function pickRecentColour(hex: string): void {
  const f = filtering.filter.value;
  filtering.changeFilter(withTerm(f, terms.pickColour(f.text, hex)));
}

/** "Pick a colour…" in the list: the color: being typed goes, and the picker opens under its button. */
export function openColourPicker(): void {
  const text = filtering.filter.value.text;
  filtering.setFilterText(text.slice(0, terms.lastTokenStart(text)));
  colours.open();
}

/** The size key being typed and the values the list offers for it (board 114); undefined while none is typed, or outside the library. */
export const sizeSuggestions = (): terms.SizeTyping | undefined =>
  inLibrary() ? terms.typingSize(filtering.filter.value.text) : undefined;

/** A value picked from the list while a size key is typed: the piece being typed goes, the term comes as a chip. */
export function pickSize(typing: terms.SizeTyping, value: string): void {
  const f = filtering.filter.value;
  filtering.changeFilter(withTerm(f, terms.pickSize(f.text, typing.key, value)));
}

/** "Pick a size…" in the list: the size key being typed goes, and the popover opens under its button. */
export function openSizePicker(): void {
  const text = filtering.filter.value.text;
  filtering.setFilterText(text.slice(0, terms.lastTokenStart(text)));
  sizes.open();
}

/** The recent colours the color: being typed may be meant as; undefined while no color: is typed, or outside the library. */
export const colourSuggestions = (): string[] | undefined =>
  inLibrary() ? terms.suggestColours(filtering.filter.value.text, colours.recent()) : undefined;

/** The list's last line: the text typed becomes a sentence's chip, ordering the files by what the pictures show (board 73). */
export function pickSentence(): void {
  const f = filtering.filter.value;
  if (terms.asSentence(f.text) === "") return;
  filtering.changeFilter(withTerm(f, { term: terms.sentenceTerm(f.text), text: "" }));
}

/** Shift+Enter in the field (board 182): the whole text a sentence, as the list's last line, while that line is offered and a model reads it; else nothing. */
export function searchByMeaning(): void {
  if (offersSentence() && sentenceReady()) pickSentence();
}

/** A model that reads a sentence is in use, as Go said with the list on screen. */
export const sentenceReady = (): boolean => s.searched.value.search.sentence.ready;

/** The list offers the text typed as a sentence: in a library folder, while plain text is typed. */
export const offersSentence = (): boolean => inLibrary() && terms.offersSentence(filtering.filter.value.text);

/** A chip's cross. */
export function removeTerm(term: terms.SearchTerm): void {
  const f = filtering.filter.value;
  filtering.changeFilter({ ...f, terms: terms.removeTerm(f.terms, term) });
}

/** Backspace in the empty field takes the last chip out. */
export function removeLastTerm(): void {
  const last = filtering.filter.value.terms.at(-1);
  if (last) removeTerm(last);
}

/** Escape with text typed: the text goes and the chips stay, as a tag field's Escape empties it; a chip goes only by its cross or Backspace. */
export function clearText(): void {
  const f = filtering.filter.value;
  if (f.text === "") return;
  filtering.changeFilter({ ...f, text: "" });
}

/** The tags the piece being typed may be meant as; none outside the library. */
export const suggestions = (): terms.Suggestion[] =>
  inLibrary() ? terms.suggest(filtering.filter.value.text, tagging.vocabulary.value) : [];

/** What a chip shows: a tag's name, a medium's group or tag, a site's name, a batch's label, "Looks like: …" for a sentence. */
export function chipName(term: terms.SearchTerm): string {
  if (term.key === "like") return t("search.chip.like", { text: term.value });
  if (term.key === "site") return src.siteNamed(term.value);
  if (term.key === "medium") return termName(term.value);
  if (term.key === "color") return t("search.chip.colour", { hex: term.value });
  if (isSizeKey(term.key)) return sizes.chipName(term.key, term.value);
  return terms.tagChipName(term, tagging.vocabulary.value);
}

/** Whether a person chip's person is found by face too, as Go said with the list on screen (board 159). */
export function searchedByFace(term: terms.SearchTerm): boolean {
  const tags = terms.tagsNamed("person", term.value, tagging.vocabulary.value).map((x) => x.id);
  return s.searched.value.search.people.some((p) => p.faces === "on" && tags.includes(p.tag));
}

/** The error under the field: a sentence no model reads, or the first name the search used that the library lacks; either makes it find nothing. */
export function unknownText(search: api.SearchState): string | undefined {
  if (search.sentence.reason !== "") return t("search.sentence.noModel");
  const person = search.unknownPeople[0];
  if (person !== undefined) return t("search.unknown.person", { name: terms.shownName(person) });
  const tag = search.unknownTags[0];
  if (tag !== undefined) return t("search.unknown.tag", { name: terms.shownName(tag) });
  const batch = search.unknownBatches[0];
  if (batch !== undefined) return t("search.unknown.batch", { name: batch });
  const kind = search.unknownKinds[0];
  if (kind !== undefined) return t("search.unknown.kind", { name: kind });
  const colour = search.unknownColours[0];
  if (colour !== undefined) return t("search.unknown.colour", { name: colour });
  const minus = search.noMinus[0];
  if (minus !== undefined) return t("search.unknown.minus", { name: minus });
  return sourceText(search) ?? badSizeText(search.unknownSizes[0]);
}

/** The site or the sequence a search named that no file has. */
function sourceText(search: api.SearchState): string | undefined {
  const site = search.unknownSites[0];
  if (site !== undefined) return t("search.unknown.site", { name: site });
  const sequence = search.unknownSequences[0];
  return sequence === undefined ? undefined : t("search.unknown.sequence", { name: sequence });
}

/** The error of a size term Go could not read, by its code; a code this UI does not know reads as a size. */
function badSizeText(bad: api.BadSize | undefined): string | undefined {
  if (bad === undefined) return undefined;
  if (bad.code === "ratio") return t("size.unknown.ratio", { name: bad.value });
  if (bad.code === "orientation") return t("size.unknown.orientation", { name: bad.value });
  return t("size.unknown.size", { name: bad.value });
}

/** The error under the field outside the library while a color: or a size term is typed: palettes and sizes are searched in library files only (boards 78, 114). */
export function libraryOnlyError(): string | undefined {
  const text = filtering.filter.value.text;
  if (terms.typesColour(text)) return t("colour.libraryOnly");
  return terms.typesSize(text) ? t("size.libraryOnly") : undefined;
}

/** The hint under the field while the sentence is longer than the model reads. */
export const sentenceHint = (search: api.SearchState): string | undefined =>
  search.sentence.tooLong ? t("search.sentence.tooLong") : undefined;

/** The scope Go used, as one of the strip's. */
const usedScope = (search: api.SearchState): scope.Scope => scope.scopes.find((x) => x === search.scope) ?? "below";

/** The line of the strip: how many files match, and where; of a sentence only while it was searched, not when a name the library lacks stopped the search (the error under the field says why); of a person found by face, how many tagged and how many by face (board 159). */
export function foundText(search: api.SearchState, count: number, folder: string): string {
  const where = usedScope(search);
  if (search.sentence.asked && unknownText(search) === undefined)
    return t(`search.sentence.found.${where}`, { found: count, count: search.sentence.read, folder });
  const person = stripPerson(search);
  if (person) return t(`person.found.${where}`, { count, tagged: person.tagged, faces: person.byFace, folder });
  if (where === "library") return t("search.found.library", { count });
  return t(where === "folder" ? "search.found.folder" : "search.found.below", { count, folder });
}

/** What a size search left out, for the strip: how many files with no known size; undefined when none or no size is searched (board 114). */
export const leftOutText = (search: api.SearchState): string | undefined =>
  search.size.asked && search.size.unknown > 0 ? t("size.leftOut", { count: search.size.unknown }) : undefined;

/** The title of the empty state of a search, named after where it looked; of a colour search, naming the colours (board 78); of a size search, "No pictures of this size" (board 114). */
export function emptyTitle(search: api.SearchState, folder: string): string {
  const where = usedScope(search);
  const count = colours.picked().length;
  if (search.colours && count > 0) return t(`colour.empty.${where}`, { count, folder });
  if (search.size.asked) return t(`size.empty.${where}`, { folder });
  if (where === "library") return t("search.empty.library");
  return t(where === "folder" ? "search.empty.folder" : "search.empty.below", { folder });
}

/** The open folder's name, as the strip and the empty state name it. */
export const folderName = (): string => {
  const dir = s.location.value?.dir;
  return dir ? dir.name || dir.path : "";
};

/** Searches the whole library: the strip's button and the empty state's. */
export const searchWholeLibrary = (): void => filtering.setScope("library");

handle("searchField", { sentence: { run: searchByMeaning, enabled: () => offersSentence() && sentenceReady() } });
