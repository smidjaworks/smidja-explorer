// The tag manager (design boards 32 and 38, ADR 0034, ADR 0045 §9): every
// tag with its kind, other names, files and suggested files; renaming,
// kinds, a character's series, other names, merging and deleting. Under
// "Needs attention": the possible duplicates (tagpairs.ts), the names from
// sites (in the review tab), the ignored names (tagignored.ts) and the tags
// on no file. It is a tab of its own. Every change is saved at once; the Go
// side then sends tags.changed, and every view reads its tags again.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import { latest } from "./latest";
import * as problem from "./problem";
import * as ignoring from "./tagignored";
import * as pairing from "./tagpairs";
import { isKind, kindRank } from "./kinds";
import { holds, listState, sortRows, type Columns, type ListState } from "./listview";
import type { TableSort } from "./ui/tableSort";
import { normal } from "./tagging";
import { undescribed } from "./tagcontext";
import { openTags, tagsShown, screen } from "./tabs";
import { live } from "./live";
import { compareText } from "./i18n";

/** The kinds, in the order the list on the left shows them. */
export { isKind, kindOrder, kindRank, KINDS } from "./kinds";

/** What the middle lists: every tag, the tags of one kind, the tags on no file, those used often without a description (board 111), or a line of "Needs attention". */
export type Shown = "all" | "empty" | "undescribed" | "dupes" | "checks" | "sites" | "ignored" | api.TagKind;

/** The lines under "Needs attention" that list something other than tags. */
export const isTagLine = (which: Shown): boolean =>
  which !== "dupes" && which !== "checks" && which !== "sites" && which !== "ignored";

/** Every tag, those on no file among them, most used first. */
export const tags = signal<readonly api.Tag[]>([]);
/** Which tags the table lists. */
export const shown = signal<Shown>("all");
/** The tag on the right; 0 for none. */
export const chosen = signal(0);
/** The tag that has the name a rename or a change of kind asked for: the merge is offered into it. */
export const nameTaken = signal<api.Tag | null>(null);
/** Why the name typed was refused, while nameTaken shows it; null when it is a change of kind that was. */
let nameRefused: api.ApiError | null = null;
/** Why the other name just typed was refused. */
export const aliasProblem = signal<api.ApiError | null>(null);
/** "Merge into another tag" was pressed: the field to choose the other tag is shown. */
export const choosingTarget = signal(false);
/** The tag of this ID in the list. */
export const tagById = (id: number): api.Tag | undefined => tags.value.find((t) => t.id === id);

/** The tag on the right, if it is still there. */
export const current = (): api.Tag | undefined => tagById(chosen.value);

const reads = latest();

/** Why the last read of the tags failed, drawn over the manager with Try again (board 75); null once one works. */
export const loadFailed = failure();

/** Other names to look at (ADR 0049 §7), by tag and text. */
export const checks = signal<readonly api.AliasCheck[]>([]);

const checkReads = latest();

/** Reads the tags again, with the pairs, the other names to check and the ignored names; an older read that answers late is dropped. */
export async function load(): Promise<void> {
  await Promise.all([
    reads.read(api.managedTags, took, loadFailed.fail),
    checkReads.read(api.aliasesToCheck, (l) => (checks.value = l), problem.complain),
    pairing.load(),
    ignoring.load(),
  ]);
}

/** The list as read. */
function took(list: readonly api.Tag[]): void {
  loadFailed.dismiss();
  tags.value = list;
}

/** Opens the manager afresh, on a tag when one is given. */
export function openOn(tag = 0): void {
  batch(() => {
    restoreList(tag !== 0);
    query.value = "";
    choose(tag);
  });
  void load();
}

/** Puts a tag on the right; what was asked about the one before is dropped, but a name refused as its field was left is said by the window. */
export function choose(tag: number): void {
  const lost = nameTaken.value && tag !== chosen.value && current() ? nameRefused : null;
  batch(() => {
    if (lost) problem.problem.value = lost;
    chosen.value = tag;
    nameTaken.value = null;
    aliasProblem.value = null;
    linkProblem.value = null;
    choosingTarget.value = false;
  });
}

/** Opens the tag manager's tab listing one kind: the people, from the viewer's toast when P has no face to draw (board 183). */
export function openKind(kind: api.TagKind): void {
  openTags();
  show(kind);
}

/** Lists one kind, the tags on no file, or every tag; a kind and "On no file" are remembered as the list's filters (board 50). */
export function show(which: Shown): void {
  shown.value = which;
  if (which === "empty") {
    list.filter("files", "none");
    return;
  }
  if (!isTagLine(which)) return;
  list.filter("kind", isKind(which) ? which : "");
  if (list.filters.value.files === "none") list.filter("files", "");
}

// ---- what the table lists ----

/** The columns the list sorts by (board 248): the name, the kind, what a tag applies to, its files and its suggested files; a list kept sorted by a column the list does not show at its width still sorts by it. */
export type TagSort = "name" | "kind" | "media" | "files" | "suggested";
/** How many files the Files filter keeps: any, none ("On no file"), 1 to 9, 10 to 99, 100 or more. */
export type FilesFilter = "" | "none" | "few" | "some" | "many";
/** The Files filter's choices, in the picker's order. */
export const FILES_FILTERS: readonly FilesFilter[] = ["", "none", "few", "some", "many"];

/** The table's sort, its kind, Files and rule filters, and the find, kept as the tag list in the settings. */
export const list: ListState<TagSort, "kind" | "files" | "rule"> = listState(
  "tags",
  ["name", "kind", "media", "files", "suggested"],
  { key: "files", dir: "descending" },
  { kind: "", files: "", rule: "" },
);
/** The text of the search field: names and other names. */
export const query = list.find;

/** The Files filter in force. */
export const filesFilter = (): FilesFilter => FILES_FILTERS.find((f) => f === list.filters.value.files) ?? "";

/** Sets the Files filter: "On no file" is the line of that name; another leaves it for every tag. */
export function setFiles(value: FilesFilter): void {
  if (value === "none") {
    show("empty");
    return;
  }
  if (shown.value === "empty") shown.value = "all";
  list.filter("files", value);
}

/** Whether a tag is on as many confirmed files as the filter keeps. */
function onFiles(t: api.Tag, files: FilesFilter): boolean {
  if (files === "none") return onNoFile(t);
  if (files === "few") return t.count >= 1 && t.count <= 9;
  if (files === "some") return t.count >= 10 && t.count <= 99;
  if (files === "many") return t.count >= 100;
  return true;
}

/** What each column sorts by. */
const sortBy: Columns<api.Tag, TagSort> = {
  name: (t) => t.name,
  kind: (t) => kindRank(t.type),
  media: (t) => t.media,
  files: (t) => t.count,
  suggested: (t) => t.suggested,
};

/** How many tags each line of the list on the left has. */
export function counts(list: readonly api.Tag[]): Record<Shown, number> {
  const out: Record<Shown, number> = {
    all: list.length,
    empty: 0,
    undescribed: undescribed(list).length,
    dupes: 0,
    checks: 0,
    sites: 0,
    ignored: 0,
    character: 0,
    series: 0,
    person: 0,
    artist: 0,
    medium: 0,
    subject: 0,
    general: 0,
    meta: 0,
  };
  for (const t of list) {
    if (onNoFile(t)) out.empty++;
    if (isKind(t.type)) out[t.type]++;
  }
  return out;
}

/** Whether no file has the tag, confirmed or suggested: "On no file" and "Delete them all" spare a tag only suggested. */
export const onNoFile = (t: api.Tag): boolean => t.count === 0 && t.suggested === 0;

/** Whether the tag's name or one of its other names holds the text, folded as search folds it. */
export const matches = (tag: api.Tag, text: string): boolean => holds(text, [tag.name, ...(tag.aliases ?? [])]);

/** The tags of a line of the list that hold the text and pass the Files filter, in the sort's order (the list's own without one). */
export function listed(
  tags: readonly api.Tag[],
  which: Shown,
  text: string,
  files: FilesFilter = "",
  sort: TableSort<TagSort> = { key: "", dir: "ascending" },
): api.Tag[] {
  if (!isTagLine(which)) return [];
  if (which === "undescribed" && sort.key === "")
    return undescribed(tags).filter((t) => onFiles(t, files) && matches(t, text));
  const line = which === "undescribed" ? new Set(undescribed(tags)) : null;
  const inLine = (t: api.Tag): boolean =>
    which === "all" || (line ? line.has(t) : which === "empty" ? onNoFile(t) : t.type === which);
  const kept = tags.filter((t) => inLine(t) && onFiles(t, files) && matches(t, text));
  return sortRows(kept, sort, sortBy, (t) => t.name);
}

/** The series a character can belong to, by name. */
export const series = (list: readonly api.Tag[]): api.Tag[] =>
  list.filter((t) => t.type === "series").sort((a, b) => compareText(a.name, b.name));

// ---- changes ----

/** Runs a change; a refusal goes to `refused`, or to the window's problem when it returns false. */
async function change(
  call: () => Promise<unknown>,
  refused: (e: api.ApiError) => boolean = () => false,
): Promise<boolean> {
  try {
    await call();
  } catch (err) {
    const e = api.toApiError(err);
    if (!refused(e)) problem.problem.value = e;
    return false;
  }
  await load();
  return true;
}

/**
 * What a refusal of a change to `tag` does with a name taken in the kind: the tag that has it is shown, so the
 * merge into it is offered. Once another tag is chosen it is the window's problem, never the other tag's.
 */
const takenBy =
  (tag: number, typed: boolean) =>
  (e: api.ApiError): boolean => {
    if (e.reason !== "tag_name_taken" || chosen.value !== tag) return false;
    const other = tagById(Number(e.values?.tag ?? 0));
    if (!other) return false;
    nameRefused = typed ? e : null;
    nameTaken.value = other;
    return true;
  };

/** Renames the chosen tag; the same name, or an empty one, changes nothing. */
export function rename(name: string): Promise<boolean> {
  const tag = current();
  nameTaken.value = null;
  const clean = name.trim().replace(/\s+/g, " ");
  if (!tag || clean === "" || clean === tag.name) return Promise.resolve(false);
  return change(() => api.renameTag(tag.id, clean), takenBy(tag.id, true));
}

/** Changes the kind of the chosen tag. */
export function setKind(kind: api.TagKind): Promise<boolean> {
  const tag = current();
  nameTaken.value = null;
  if (!tag || tag.type === kind) return Promise.resolve(false);
  return change(() => api.setTagKind(tag.id, kind), takenBy(tag.id, false));
}

/** Sets which files the chosen tag is for (ADR 0053), one step of undo; the same value does nothing. */
export function setMedia(media: api.TagMedia): Promise<boolean> {
  const tag = current();
  if (!tag || tag.media === media) return Promise.resolve(false);
  return change(() => api.setTagMedia(tag.id, media));
}

/** Switches Recognise by face on or off for the chosen tag, a person (ADR 0065 §6), one step of undo; the same value does nothing. */
export function setByFace(on: boolean): Promise<boolean> {
  const tag = current();
  if (!tag || tag.byFace === on) return Promise.resolve(false);
  return change(() => api.setTagByFace(tag.id, on));
}

/** Puts the chosen character in one more series (ADR 0049 §4: a character may have several). */
export function addSeries(id: number): Promise<boolean> {
  const tag = current();
  const now = tag?.series ?? [];
  if (!tag || now.includes(id)) return Promise.resolve(false);
  return change(() => api.setTagSeries(tag.id, [...now, id]));
}

/** Takes the chosen character out of one series. */
export function removeSeries(id: number): Promise<boolean> {
  const tag = current();
  const now = tag?.series ?? [];
  if (!tag || !now.includes(id)) return Promise.resolve(false);
  return change(() =>
    api.setTagSeries(
      tag.id,
      now.filter((x) => x !== id),
    ),
  );
}

/** Gives the chosen tag another name; one that is refused shows under the field. "Add it anyway" passes over a kind the sources state. */
export function addAlias(text: string, anyway = false): Promise<boolean> {
  const tag = current();
  aliasProblem.value = null;
  if (!tag || text.trim() === "") return Promise.resolve(false);
  return change(
    () => api.addTagAlias(tag.id, text, anyway),
    (e) => {
      if (chosen.value !== tag.id) return false; // another tag is shown: the window says it
      aliasProblem.value = e;
      return e.code === "invalid";
    },
  );
}

// ---- tag identity (ADR 0049 §7): split an other name off, keep one, change the kind and merge ----

/** The dialog of "This is a different tag": the tag, its other name, and the kind preset. */
export interface Splitting {
  tag: api.Tag;
  alias: string;
  kind: api.TagKind;
  /** On how many files the sources state the kind preset; 0 when none. */
  stated: number;
}

/** "Make “xyz” a separate tag" is open; null when not. */
export const splitting = signal<Splitting | null>(null);

/** Opens the dialog for an other name of a tag, preset to the kind its check names, else to the tag's. */
export function askSplit(tag: api.Tag, alias: string): void {
  const check = checks.value.find((c) => c.tag === tag.id && c.text === alias);
  const kind = check && isKind(check.kind) ? check.kind : isKind(tag.type) ? tag.type : "general";
  const stated = check?.reason === "stated_kind" || check?.reason === "legacy" ? check.count : 0;
  splitting.value = { tag, alias, kind, stated };
}

/** Makes the other name a tag of its own, of the name and kind settled on; one step, the toast has Undo. */
export async function split(name: string, kind: api.TagKind): Promise<boolean> {
  const open = splitting.value;
  splitting.value = null;
  if (!open || name.trim() === "") return false;
  return change(() => api.splitAlias(open.tag.id, open.alias, kind, name.trim()));
}

/** "It is the same": the other name stays and leaves the list until its count doubles. */
export function keepAlias(check: api.AliasCheck): Promise<boolean> {
  return change(() => api.keepAlias(check.tag, check.text));
}

/** "Change the kind and merge" of a pair across kinds: the tag takes the kind of the one kept and is merged into it. */
export async function changeKindAndMerge(from: number, into: number): Promise<boolean> {
  const done = await change(() => api.changeKindAndMerge(from, into));
  if (done && chosen.value === from) choose(into);
  return done;
}

/** The relations of the tag on the right: its series or characters, who drew, shows or appears with it. */
export const relations = signal<readonly api.Relation[]>([]);

const relationReads = latest();

/** Reads the relations of a tag afresh, as the panel opens on it. */
export function loadRelations(tag: number): Promise<void> {
  relations.value = [];
  return relationReads.read(
    () => api.relatedTags(tag),
    (l) => (relations.value = l),
    problem.complain,
  );
}

/** Takes another name off the chosen tag. */
export function removeAlias(text: string): Promise<boolean> {
  const tag = current();
  if (!tag) return Promise.resolve(false);
  return change(() => api.removeTagAlias(tag.id, text));
}

/** Stores the description of the chosen tag, unless it is the same. */
export function describe(text: string): Promise<boolean> {
  const tag = current();
  if (!tag || text.trim() === tag.description) return Promise.resolve(false);
  return change(() => api.setTagDescription(tag.id, text));
}

/** Why the links just given were refused: an address that is not http or https (board 111). */
export const linkProblem = signal<api.ApiError | null>(null);

/** Stores the chosen tag's links in the order given, one step of undo; a refused address goes to linkProblem. */
export function setLinks(links: readonly api.TagLink[]): Promise<boolean> {
  const tag = current();
  linkProblem.value = null;
  if (!tag) return Promise.resolve(false);
  return change(
    () => api.setTagLinks(tag.id, links),
    (e) => {
      if (e.reason !== "tag_link_refused" || chosen.value !== tag.id) return false;
      linkProblem.value = e;
      return true;
    },
  );
}

// ---- merging and deleting: not asked first; the toast has Undo (ADR 0046 §9) ----

/** Merges a tag, the chosen one unless another is given, into another; the tag kept is chosen after. */
export async function merge(into: api.Tag, from = chosen.value): Promise<boolean> {
  batch(() => {
    choosingTarget.value = false;
    nameTaken.value = null;
  });
  if (into.id === from) return false;
  const done = await change(() => api.mergeTags(from, into.id));
  if (done) choose(into.id);
  return done;
}

/** "Delete them all": deletes the tags listed that are on no file; one that got a file since stays. */
export function removeEmpty(list: readonly api.Tag[]): Promise<boolean> {
  return list.length === 0 ? Promise.resolve(false) : change(() => api.deleteEmptyTags(list.map((t) => t.id)));
}

/** Deletes a tag. */
export async function remove(what: api.Tag): Promise<boolean> {
  const done = await change(() => api.deleteTag(what.id));
  if (done && chosen.value === what.id) choose(0);
  return done;
}

/** Shows the list as the settings keep it: its sort, its kind and its Files filter; opened on a tag, every tag, so the tag is in it. */
function restoreList(onTag: boolean): void {
  list.restore();
  if (onTag) {
    list.filters.value = { kind: "", files: "", rule: "" };
    shown.value = "all";
    return;
  }
  const kind = list.filters.value.kind;
  shown.value = list.filters.value.files === "none" ? "empty" : isKind(kind) ? kind : "all";
}

// ---- new tags and "Merge into" a name no tag has (board 49) ----

/** "New tag" is open: the dialog of a name and a kind. */
export const creating = signal(false);
/** Why Go refused the new tag, when the dialog did not see it coming; null when it did not. */
export const createRefused = signal<api.ApiError | null>(null);
/** The tag just made, whose "Add a name" takes the cursor; 0 for none. */
export const justMade = signal(0);

/** The kind a new tag starts as: the one chosen at the left, General under All tags and the lines of Needs attention (Q2). */
export const startKind = (which: Shown = shown.value): api.TagKind => (isKind(which) ? which : "general");

/** Opens "New tag" (the button, or Ctrl+N while the Tags tab is open). */
export function askNew(): void {
  batch(() => {
    createRefused.value = null;
    creating.value = true;
  });
}

/** Closes "New tag" without making anything. */
export function stopNew(): void {
  creating.value = false;
}

/** Makes the tag; the list then shows its kind with the tag chosen, and the toast has Undo. */
export async function create(kind: api.TagKind, text: string): Promise<boolean> {
  let made: api.Tag;
  try {
    made = await api.createTag(kind, text);
  } catch (err) {
    createRefused.value = api.toApiError(err);
    return false;
  }
  creating.value = false;
  await load();
  openMade(made);
  return true;
}

/** Shows a tag at the right, listed under its kind: the one just made, or the one that has the name. */
export function openMade(tag: api.Tag): void {
  batch(() => {
    creating.value = false;
    if (list.filters.value.rule !== "") list.filter("rule", "");
    if (filesFilter() !== "") list.filter("files", ""); // a tag just made is on no file yet: every number shows it
    show(isKind(tag.type) ? tag.type : "all");
    query.value = "";
    choose(tag.id);
    justMade.value = tag.id;
  });
}

/** Whether a tag of the kind has the very name: then no rename row is offered in "Merge into…". */
export const kindHas = (list: readonly api.Tag[], kind: string, name: string): boolean =>
  list.some((t) => t.type === kind && normal(t.name) === normal(name));

/** "Merge into" a name no tag has: the chosen tag takes the name and keeps its old one as an other name; one step. */
export function renameKeeping(name: string): Promise<boolean> {
  const tag = current();
  batch(() => {
    choosingTarget.value = false;
    nameTaken.value = null;
  });
  const clean = name.trim().replace(/\s+/g, " ");
  if (!tag || clean === "" || clean === tag.name) return Promise.resolve(false);
  return change(() => api.renameTagKeeping(tag.id, clean), takenBy(tag.id, false));
}

// The tag manager's tab (board 38): it reads when it comes on screen, and opens on a tag.
screen("tags", { shown: () => void load(), aim: (tag) => openOn(tag) });

// Kept up to date with Go (live.ts).
live("tagmanager", {
  readAgain: () => {
    if (tagsShown()) void load();
  },
  onTags: (_files, all) => {
    if (all && tagsShown()) void load(); // its uses follow counts.changed
  },
  onCounts: (change) => {
    if ((change.tagUses || change.suggested) && tagsShown()) void load();
  },
});
