// Tags added by hand (ADR 0034, design boards 24 and 26). The whole
// vocabulary is kept here and what is typed is matched against it without a
// call; adding and taking off go to the Go side and the vocabulary is read
// again after. The tag editor on a selection is open while `editing` holds
// its files.

import { batch, computed, effect, signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { menuState } from "./menus";
import type { Point } from "./ui";
import { shownTagName } from "./shipped";
import * as s from "./state";
import * as problem from "./problem";
import * as rows from "./rows";
import * as filtering from "./filtering";
import { live } from "./live";

/** Every tag, most used first, as the Go side lists them. */
export const vocabulary = signal<readonly api.Tag[]>([]);
/** Goes up after every change of tags made here, so what shows tags reads them again. */
export const changes = signal(0);
/** Asks the tag field that is on screen to take the cursor. */
export const fieldWanted = signal(0);

/** How many lines the field's list shows before "New tag". */
export const OFFERED = 8;

/** Text as tags are compared: lower case, one space between words. */
export const normal = (text: string): string => text.trim().replace(/\s+/g, " ").toLowerCase();

/** The alias of a tag that holds the text, when its name does not. */
export function aliasHolding(tag: api.Tag, text: string): string | undefined {
  const want = normal(text);
  if (want === "" || normal(tag.name).includes(want) || normal(shownTagName(tag)).includes(want)) return undefined;
  return (tag.aliases ?? []).find((a) => normal(a).includes(want));
}

/** The tags whose name or an alias holds the text, most used first, without the ones already on. */
export function offered(
  text: string,
  tags: readonly api.Tag[],
  on: ReadonlySet<number>,
  limit: number = OFFERED,
): api.Tag[] {
  const want = normal(text);
  if (want === "") return [];
  const holds = (t: api.Tag): boolean =>
    normal(t.name).includes(want) || normal(shownTagName(t)).includes(want) || aliasHolding(t, want) !== undefined;
  return tags.filter((t) => !on.has(t.id) && holds(t)).slice(0, limit);
}

/** The tag the text names exactly, by its name, the name it is shown by or an alias. Then no new tag is offered. */
export function named(text: string, tags: readonly api.Tag[]): api.Tag | undefined {
  const want = normal(text);
  const names = (t: api.Tag): string[] => [t.name, shownTagName(t), ...(t.aliases ?? [])];
  return tags.find((t) => names(t).some((name) => normal(name) === want));
}

const vocabularyReads = latest();

/** Go's completion of the typed text, while it is typed; a refusal rejects. */
export const completeTag = (text: string): Promise<api.TagCompletion> => api.completeTag(text);

/** Go's completion of the typed text, for Enter in a tag field; a refusal shows as the window's problem and gives null. */
export async function completeNow(text: string): Promise<api.TagCompletion | null> {
  try {
    return await api.completeTag(text);
  } catch (err) {
    problem.complain(err);
    return null;
  }
}

/** Gives a character just made the series its tagger proposed: the library's tag of that name, else a new series (board 4, Q2). */
export async function withSeries(made: readonly api.Tag[], series: string): Promise<void> {
  const character = made[0];
  if (!character || series.trim() === "") return;
  let parent = named(series, vocabulary.value);
  if (!parent) {
    parent = await api.addNewTag([], series);
    await api.setTagKind(parent.id, "series");
  }
  await api.setTagSeries(character.id, [parent.id]);
}

/** Reads the vocabulary again; an older read that answers late is dropped. */
export function readVocabulary(): Promise<void> {
  return vocabularyReads.read(api.tags, (got) => (vocabulary.value = got), problem.complain);
}

/** After a change to files: the vocabulary and their rows are read again, and every view of tags is told. */
async function changed(files: readonly number[]): Promise<void> {
  rows.reread(files);
  await readVocabulary();
  changes.value++;
}

/**
 * Tags of these files changed (tags.changed), all of them when too many to name: their rows (the details
 * column), the vocabulary (the counts of the tags), the tags in the sidebar and the tag editor read again.
 * A tag filter is listed again, since files may have come into it or left it.
 */
export async function changedElsewhere(files: readonly number[], all: boolean): Promise<void> {
  if (all) rows.rereadAll();
  else rows.reread(files);
  if (filtering.filter.value.tags.length > 0) s.reloadAfterDisk();
  if (editing.value) void readCounts();
  // The uses of the tag list follow counts.changed (ADR 0051); a change of every
  // file is also one of the vocabulary: a tag renamed, merged or deleted.
  if (all) await readVocabulary();
  changes.value++;
}

// ---- a tag for images or videos put on the other kind by hand (ADR 0053, board 59, Q4) ----

/** The question before a tag for one kind of file goes on files of the other: how many there are, and the answer. */
export interface MediaAsk {
  tag: api.Tag;
  media: "image" | "video";
  count: number;
  answer: (yes: boolean) => void;
}

/** The question shown; null while none is asked. */
export const mediaAsk = signal<MediaAsk | null>(null);

/** How many of the files are of the kind a tag for `media` is not for: videos for a tag for images, images for one for videos. */
export function othersOf(
  files: readonly number[],
  media: api.TagMedia,
  kindOf: (id: number) => string | undefined,
): number {
  if (media === "any") return 0;
  const other = media === "image" ? "video" : "image";
  return files.filter((f) => kindOf(f) === other).length;
}

/** Whether the tag may go on the files: at once when it fits them all, else once the owner says so. */
function mediaFits(files: readonly number[], tag: api.Tag): Promise<boolean> {
  const media = mediaOf(tag);
  const count = othersOf(files, media, (id) => rows.row(id)?.kind);
  if (media === "any" || count === 0) return Promise.resolve(true);
  return new Promise((resolve) => {
    mediaAsk.value = {
      tag,
      media,
      count,
      answer: (yes) => {
        mediaAsk.value = null;
        resolve(yes);
      },
    };
  });
}

/** Puts a tag on files by hand: an existing one, or a new one of the kind General by its name. A tag for images or videos asks first when some files are of the other kind. */
export async function add(files: readonly number[], tag: api.Tag | string): Promise<boolean> {
  if (files.length === 0) return false;
  if (typeof tag !== "string" && !(await mediaFits(files, tag))) return false;
  const put = (): Promise<unknown> => (typeof tag === "string" ? api.addNewTag(files, tag) : api.addTag(files, tag.id));
  if (!(await problem.attempt(put))) return false;
  await changed(files);
  return true;
}

/** The tags not offered for the files though they do not have them: the media, for videos alone, which take none (ADR 0082). */
export const notFor = (files: readonly number[]): readonly number[] =>
  files.length > 0 && files.every((f) => rows.row(f)?.kind === "video")
    ? vocabulary.value.filter((tag) => tag.type === "medium").map((tag) => tag.id)
    : [];

/** Makes a medium the files' medium by hand, in place of what it was (board 104): one step of undo. */
export async function setMedium(files: readonly number[], tag: number): Promise<boolean> {
  if (files.length === 0) return false;
  if (!(await problem.attempt(() => api.setMedium(files, tag)))) return false;
  await changed(files);
  return true;
}

/** Takes a tag off files by hand. */
export async function takeOff(files: readonly number[], tag: number): Promise<boolean> {
  if (files.length === 0) return false;
  if (!(await problem.attempt(() => api.takeOffTag(files, tag)))) return false;
  await changed(files);
  return true;
}

// ---- the tags of the open folder: the sidebar's "Tags in this view" ----

/** The tags of the files the open folder shows, its tag filters left out (board 53): confirmed and suggested, by kind, the most files first; the sidebar lays them out (tagdisplay.inViewLayout). */
export const inView = signal<readonly api.TagInView[]>([]);

const counting = latest();

/** Counts the tags of the open folder again. Only the newest count is shown: an older one, or one for a folder left, is dropped. */
export function readInView(): Promise<void> {
  const dir = s.location.value?.dir.id;
  if (dir === undefined) return Promise.resolve();
  const listing = s.currentListing();
  const take = (got: readonly api.TagInView[]): void => {
    if (s.location.value?.dir.id === dir) inView.value = got;
  };
  return counting.read(() => api.tagsInView(dir, listing), take, problem.complain);
}

/** Counts the tags of the open folder whenever its list or its tags change; for the plain views Go holds the count and answers at once, and counts.changed says when it moved (ADR 0051). Returns the function that stops it. */
export function start(): () => void {
  return effect(() => {
    void s.ids.value; // a new list: another folder, another filter, files come and go
    void changes.value;
    void readInView();
  });
}

// ---- a tag's description (ADR 0036, board 27) ----

/** The tag whose description is being written; null while the dialog is closed. */
export const describing = signal<api.Tag | null>(null);

export function describe(tag: api.Tag): void {
  describing.value = tag;
}

export function stopDescribing(): void {
  describing.value = null;
}

/** Stores the description and closes the dialog. */
export async function saveDescription(text: string): Promise<void> {
  const tag = describing.value;
  if (!tag) return;
  if (!(await problem.attempt(() => api.setTagDescription(tag.id, text)))) return;
  describing.value = null;
  await readVocabulary();
}

/** Which files a tag is for, as the choices offer them (ADR 0053); an unknown value is any. */
export const MEDIA: readonly api.TagMedia[] = ["any", "image", "video"];
export const mediaOf = (tag: api.Tag): api.TagMedia => MEDIA.find((m) => m === tag.media) ?? "any";

/** Sets which files a tag is for, one step of undo; the vocabulary is read again after. */
export async function setMedia(tag: number, media: api.TagMedia): Promise<void> {
  if (!(await problem.attempt(() => api.setTagMedia(tag, media)))) return;
  await readVocabulary();
  changes.value++;
}

/** The vocabulary by ID, made again when it is read again. */
const byId = computed(() => new Map(vocabulary.value.map((t) => [t.id, t])));

/** A tag of the vocabulary by its ID. */
export const tagById = (id: number): api.Tag | undefined => byId.value.get(id);

/** A tag's name as the app shows it, by the tag's ID; "" for a tag not known. */
export function shownNameOf(id: number): string {
  const tag = tagById(id);
  return tag ? shownTagName(tag) : "";
}

// ---- the menu of a tag: in the sidebar and on a file ----

export const { menu, open: openMenu, close: closeMenu } = menuState<{ tag: number }>();

/** What the commands of a tag's menu act on (commands.ts): the tag, and where its menu was opened, where About this tag floats. */
export interface TagTarget {
  tag: number;
  at: Point;
}

/** The menu of a tag chip of the filter (board 53), at the chip; null while closed. */
export const { menu: filterMenu, open: openFilterMenu, close: closeFilterMenu } = menuState<{ tag: number }>();

// ---- the tag editor on a selection (board 24) ----

/** The files the editor works on; null while it is closed. */
export const editing = signal<readonly number[] | null>(null);
/** How many of those files carry each tag. */
export const counts = signal<readonly api.TagCount[]>([]);

const countReads = latest();

/** Reads how many of the edited files carry each tag; an answer for files no longer edited, or an older one, is dropped. */
export function readCounts(): Promise<void> {
  const files = editing.value;
  if (!files) return Promise.resolve();
  const take = (got: readonly api.TagCount[]): void => {
    if (editing.value === files) counts.value = got;
  };
  return countReads.read(() => api.tagCounts(files), take, problem.complain);
}

/** Opens the editor on files. */
export function openEditor(files: readonly number[]): void {
  if (files.length === 0) return;
  batch(() => {
    editing.value = files;
    counts.value = [];
  });
  void readVocabulary();
  void readCounts();
}

export function closeEditor(): void {
  editing.value = null;
}

/** A tag on all the edited files, or on some, with how many. */
export interface Held {
  tag: api.Tag;
  count: number;
}

/** The tags of the edited files, split into those on all of them and those on some. */
export function split(
  found: readonly api.TagCount[],
  tags: readonly api.Tag[],
  total: number,
): { all: Held[]; some: Held[] } {
  const byId = new Map(tags.map((t) => [t.id, t]));
  const all: Held[] = [];
  const some: Held[] = [];
  for (const { tag, count } of found) {
    const known = byId.get(tag);
    if (known) (count >= total ? all : some).push({ tag: known, count });
  }
  return { all, some };
}

/** In the editor: a tag goes on every edited file. */
export async function addToAll(tag: api.Tag | string): Promise<void> {
  const files = editing.value;
  if (files && (await add(files, tag))) await readCounts();
}

/** In the editor: a tag comes off every edited file that has it. */
export async function takeOffAll(tag: number): Promise<void> {
  const files = editing.value;
  if (files && (await takeOff(files, tag))) await readCounts();
}

// Kept up to date with Go (live.ts).
live("tagging", {
  early: () => {
    void readVocabulary();
    start();
  },
  readAgain: () => void changedElsewhere([], true),
  onTags: (files, all) => void changedElsewhere(files, all),
  onCounts: (change) => {
    if (change.tagUses) void readVocabulary();
    if (change.inView) void readInView();
  },
});
