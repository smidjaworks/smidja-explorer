// What the open folder is narrowed to, and the ways to change it: the typed
// name, the search field (ADR 0045), the kind, the tags, a site or a batch.
// Every change lists the folder again (relisting.ts); state.ts, which lists
// it, gives another folder its own filter and puts a tab's back.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as flt from "./filter";
import { complain } from "./problem";
import { openDir, relist, relistAfter } from "./relisting";
import * as scope from "./scope";

/** What the open folder is narrowed to. The text is for that folder alone; the kind stays. */
export const filter = signal<flt.Filter>(flt.none);
/** Goes up when the keys ask for the name filter, so its field takes them. */
export const filterFocus = signal(0);

/** The list follows the typed name this long after the last key. */
export const FILTER_MS = 200;

/** The typed part of a name. The folders follow at once, the files a moment after the last key. */
export function setFilterText(text: string): void {
  filter.value = { ...filter.value, text };
  relistAfter(text === "" ? 0 : FILTER_MS);
}

/** The search field changed (ADR 0045): its text, its chips, its scope or "Best match". With `typed` the files follow a moment after the last key. */
export function changeFilter(next: flt.Filter, typed = false): void {
  filter.value = next;
  if (typed) relistAfter(flt.searching(next) ? FILTER_MS : 0);
  else relist();
}

/** Where the search looks, as the strip chooses it; it lists again only when it changes what is searched. */
export function setScope(choice: scope.Scope): void {
  if (filter.value.scope === choice) return;
  changeFilter(scope.withScope(filter.value, choice));
}

/** Orders the search by best match, or by the folder's order again; never stored with the folder. */
export function setBestMatch(on: boolean): void {
  if (filter.value.bestMatch === on) return;
  changeFilter({ ...filter.value, bestMatch: on });
}

/** Shows one kind of file, or every kind, and stores the choice with the folder (ADR 0020). */
export function setFilterKind(kind: flt.KindFilter): void {
  filter.value = { ...filter.value, kind };
  relist();
  const dir = openDir();
  if (dir !== undefined) api.setShows(dir, flt.showsOf(kind)).catch(complain);
}

/** Shows only the files with this tag, as well as those of the filter already; or takes the tag out of it. With suggested, files with the tag suggested or Not sure come in too (board 53). */
export function toggleTagFilter(tag: number, suggested = false): void {
  filter.value = flt.toggleTag(filter.value, tag, suggested);
  relist();
}

/** A tag of the filter takes files with it suggested too, or confirmed only (the chip's menu, board 53). */
export function setTagSuggested(tag: number, suggested: boolean): void {
  if (flt.takesSuggested(filter.value, tag) === suggested) return;
  filter.value = flt.withTagSuggested(filter.value, tag, suggested);
  relist();
}

/** Shows only the files of this site, across the library, or takes it out of the filter (board 36). */
export function toggleSiteFilter(site: string): void {
  filter.value = flt.toggleSite(filter.value, site);
  relist();
}

/** Shows only the files of this batch, across the library, or takes it out of the filter (board 36). */
export function toggleBatchFilter(batch: number): void {
  filter.value = flt.toggleBatch(filter.value, batch);
  relist();
}

/** Shows the files of this batch, whatever the filter showed before by site or batch. */
export function showBatch(batch: number): void {
  if (filter.value.batch !== batch) toggleBatchFilter(batch);
}

/** Shows everything the folder holds again. */
export function clearFilter(): void {
  filter.value = flt.none;
  relist();
}

/** Puts the cursor into the name filter. */
export function focusFilter(): void {
  filterFocus.value++;
}
