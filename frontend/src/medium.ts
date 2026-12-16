// The medium filter and badge (board 58, variant A): the sidebar's Medium
// section counts the files of the open folder in each group (Photo, Art,
// AI-generated, Screenshot, and Video by the kind of file, board 253) and in each art tag; a click puts the group in
// the search field as a chip (medium:art), Ctrl and a click adds a second
// one. A file is in a group by its medium confirmed or, while it has none
// confirmed, suggested or Not sure, as "Tags in this view" counts a tag
// (board 58, rule 4); its tile shows a confirmed or suggested medium as a
// badge, as Settings › Tags sets the medium kind's tiles.

import { effect, signal } from "@preact/signals";
import * as api from "./api";
import type { Filter } from "./filter";
import { t } from "./i18n";
import { latest } from "./latest";
import { live } from "./live";
import {
  addTerm,
  MEDIUM_KEYS,
  mediaNamed,
  mediumGroupOf,
  removeTerm,
  tagKeyOf,
  type MediumKey,
  type SearchTerm,
} from "./searchterms";
import { shownTagName } from "./shipped";
import * as s from "./state";
import * as problem from "./problem";
import * as filtering from "./filtering";
import type { Display } from "./tagdisplay";
import * as tagging from "./tagging";

/** A group of the section: its key, how many files of the view are in it, and its tags with theirs. */
export interface MediumGroup {
  key: MediumKey;
  count: number;
  tags: readonly api.MediumTagInView[];
}

/** The groups as Go counted them, those this UI does not know left out. */
export const groupsOf = (list: readonly api.MediumInView[]): MediumGroup[] =>
  list.flatMap((g) => {
    const key = mediumGroupOf(g.key);
    return key ? [{ key, count: g.count, tags: g.tags }] : [];
  });

/** Every group at 0, as before the first count. */
const atZero = (): MediumGroup[] => MEDIUM_KEYS.map((key) => ({ key, count: 0, tags: [] }));

/** The groups of the open folder; every group at 0 until counted. */
export const groups = signal<readonly MediumGroup[]>(atZero());

/** Whether no file of the view has a medium yet: every group at 0 but Video, which is known without a look at the file. */
export const noneYet = (list: readonly MediumGroup[]): boolean => list.every((g) => g.key === "video" || g.count === 0);

const counting = latest();

/** Counts the media of the open folder again; only the newest count is shown. */
export function readMedia(): Promise<void> {
  const dir = s.location.value?.dir.id;
  if (dir === undefined) return Promise.resolve();
  const listing = s.currentListing();
  const take = (got: readonly api.MediumInView[]): void => {
    if (s.location.value?.dir.id === dir) groups.value = groupsOf(got);
  };
  return counting.read(() => api.mediaInView(dir, listing), take, problem.complain);
}

/** Counts the media whenever the list or the tags change. Returns the function that stops it. */
export function start(): () => void {
  return effect(() => {
    void s.ids.value;
    void tagging.changes.value;
    void readMedia();
  });
}

// ---- the filter: medium: chips in the search field ----

const termOf = (value: string): SearchTerm => ({ key: "medium", value, negated: false });

/** The media the filter takes: its medium chips without a minus. */
export const chosen = (filter: Filter): readonly SearchTerm[] =>
  filter.terms.filter((term) => term.key === "medium" && !term.negated);

/** Whether a group or a medium tag, by its value in the syntax, is in the filter. */
export const isChosen = (filter: Filter, value: string): boolean =>
  chosen(filter).some((term) => tagKeyOf(term.value) === tagKeyOf(value));

/**
 * The filter after a click on a group or a tag of the section: one chosen
 * already is taken out; else it takes the place of the media chosen, or,
 * with Ctrl, comes beside them.
 */
export function choose(filter: Filter, value: string, add: boolean): Filter {
  const term = termOf(value);
  if (isChosen(filter, value)) return { ...filter, terms: removeTerm(filter.terms, term) };
  const kept = add ? filter.terms : filter.terms.filter((x) => x.key !== "medium" || x.negated);
  return { ...filter, terms: addTerm(kept, term) };
}

/** A click in the section: the filter changed as choose says, the list read again. */
export function pick(value: string, add: boolean): void {
  filtering.changeFilter(choose(filtering.filter.value, value, add));
}

// ---- names ----

/** A group's name: Photo, Art, AI-generated, Screenshot, Video. */
export const groupName = (key: MediumKey): string => t(`medium.group.${key}`);

/** What a medium chip says: the group's name, or the tag's own name. */
export function termName(value: string): string {
  const group = mediumGroupOf(value);
  if (group) return groupName(group);
  const tag = mediaNamed(value, tagging.vocabulary.value)[0];
  return tag ? shownTagName(tag) : value;
}

/** The group a medium tag is in, by the groups Go counted; undefined for one in none. */
export const groupOfTag = (list: readonly MediumGroup[], tag: number): MediumKey | undefined =>
  list.find((g) => g.tags.some((x) => x.tag === tag))?.key;

// ---- the badge on a tile ----

/** A tile's medium badge: what it says, filled or dashed, and its tooltip. */
export interface Badge {
  label: string;
  state: "confirmed" | "suggested";
  title: string;
}

/** The first medium tag of a list of tag IDs. */
const firstMedium = (ids: readonly number[] | null, tagOf: (id: number) => api.Tag | undefined): api.Tag | undefined =>
  (ids ?? []).map(tagOf).find((tag) => tag?.type === "medium");

/** A file's medium by tag as the filter reads it: confirmed, or suggested while none is; undefined for none, and for a video, whose length says what it is. */
export function mediumOf(
  row: Pick<api.FileRow, "kind" | "tags" | "suggested">,
  tagOf: (id: number) => api.Tag | undefined,
): { tag: api.Tag; suggested: boolean } | undefined {
  if (row.kind === "video") return undefined;
  const confirmed = firstMedium(row.tags, tagOf);
  if (confirmed) return { tag: confirmed, suggested: false };
  const suggested = firstMedium(row.suggested, tagOf);
  return suggested ? { tag: suggested, suggested: true } : undefined;
}

/** The badge of a file's tile, as Settings › Tags sets the medium kind's tiles; null for none. */
export function badgeOf(
  row: Pick<api.FileRow, "kind" | "tags" | "suggested">,
  tagOf: (id: number) => api.Tag | undefined,
  d: Display,
  list: readonly MediumGroup[],
): Badge | null {
  const shows = d.medium.tiles;
  const medium = mediumOf(row, tagOf);
  if (shows === "none" || !medium || (medium.suggested && shows !== "suggested")) return null;
  const group = groupOfTag(list, medium.tag.id);
  const name = shownTagName(medium.tag);
  const label = group ? groupName(group) : name;
  const state = medium.suggested ? "suggested" : "confirmed";
  return { label, state, title: t(`medium.badge.${state}`, { group: label, tag: name }) };
}

// Kept up to date with Go (live.ts).
live("medium", { early: () => void start() });
