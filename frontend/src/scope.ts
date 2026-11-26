// Where a search looks (ADR 0045, board 37): the open folder, it and every
// folder below it (the default), or the whole library. Pure. The strip
// under the toolbar shows while a search is typed in a library folder; a
// site or a batch searches the whole library, as the sidebar does. Outside
// the library the field matches names as it always did: in the folder, or
// below it in the expanded view, with no strip.

import type { SearchState } from "./api";
import { acrossLibrary, searching, type Filter } from "./filter";

export type Scope = "folder" | "below" | "library";

/** The strip's choices, in its order. */
export const scopes: readonly Scope[] = ["folder", "below", "library"];

/** What the open folder is, as far as the scope goes. */
export interface Place {
  /** A library folder: its files are indexed, and the strip is offered. */
  inLibrary: boolean;
  /** The expanded view is on: outside the library, the name filter looks below too. */
  expanded: boolean;
}

/** A site or a batch, picked or typed, makes the search look across the library, whatever the strip says. */
export const forced = (filter: Filter): boolean => acrossLibrary(filter);

/** The scope the strip shows as chosen. */
export const shownScope = (filter: Filter): Scope => (forced(filter) ? "library" : filter.scope);

/** The scope a query is sent with: none while nothing is searched; outside the library the view's own. */
export function scopeSent(filter: Filter, place: Place): Scope | "" {
  if (!searching(filter)) return "";
  if (!place.inLibrary) return place.expanded ? "below" : "folder";
  return shownScope(filter);
}

/** The strip shows: Go searched, in a library folder. */
export const stripShown = (search: SearchState, place: Place): boolean => search.active && place.inLibrary;

/** The open folder's own subfolders are listed only while the files listed are its own: not while a search looks below it or across the library. */
export const listsOwnFolders = (filter: Filter, place: Place): boolean => {
  const scope = scopeSent(filter, place);
  return scope === "" || scope === "folder";
};

/** The filter with another scope chosen in the strip. */
export const withScope = (filter: Filter, scope: Scope): Filter => ({ ...filter, scope });
