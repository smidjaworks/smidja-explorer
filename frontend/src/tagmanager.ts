// The tag manager (design boards 32 and 38, ADR 0034, ADR 0045 §9): every
// tag with its kind, other names, files and suggested files; renaming,
// kinds, a character's series, other names, merging and deleting. Under
// "Needs attention": the possible duplicates (tagpairs.ts), the names from
// sites (in the review tab), the ignored names (tagignored.ts) and the tags
// on no file. It is a tab of its own. Every change is saved at once; the Go
// side then sends tags.changed, and every view reads its tags again.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import * as s from "./state";
import * as ignoring from "./tagignored";
import { normal } from "./tagging";
import * as pairing from "./tagpairs";

/** The kinds, in the order the list on the left shows them. */
export const KINDS: readonly api.TagKind[] = ["character", "series", "artist", "medium", "subject", "general"];

/** What the middle lists: every tag, the tags of one kind, the tags on no file, or a line of "Needs attention". */
export type Shown = "all" | "empty" | "dupes" | "sites" | "ignored" | api.TagKind;

/** The lines under "Needs attention" that list something other than tags. */
export const isTagLine = (which: Shown): boolean => which !== "dupes" && which !== "sites" && which !== "ignored";

/** Every tag, those on no file among them, most used first. */
export const tags = signal<readonly api.Tag[]>([]);
/** Which tags the table lists. */
export const shown = signal<Shown>("all");
/** The text of the search field: names and other names. */
export const query = signal("");
/** The tag on the right; 0 for none. */
export const chosen = signal(0);
/** The tag that has the name a rename or a change of kind asked for: the merge is offered into it. */
export const nameTaken = signal<api.Tag | null>(null);
/** Why the other name just typed was refused. */
export const aliasProblem = signal<api.ApiError | null>(null);
/** "Merge into another tag" was pressed: the field to choose the other tag is shown. */
export const choosingTarget = signal(false);
/** The merge asked about: mergeFrom into this one. */
export const mergeInto = signal<api.Tag | null>(null);
/** The tag the merge asked about folds away: the chosen tag, or one of a pair. */
export const mergeFrom = signal(0);
/** The delete asked about: one tag, or every tag on no file. */
export const deleting = signal<api.Tag | "empty" | null>(null);

/** A question of the manager is open. */
export const asking = (): boolean => mergeInto.value !== null || deleting.value !== null;

/** The tag of this ID in the list. */
export const tagById = (id: number): api.Tag | undefined => tags.value.find((t) => t.id === id);

/** The tag on the right, if it is still there. */
export const current = (): api.Tag | undefined => tagById(chosen.value);

const reads = latest();

/** Reads the tags again, with the pairs and the ignored names; an older read that answers late is dropped. */
export async function load(): Promise<void> {
  await Promise.all([reads.read(api.managedTags, took, s.complain), pairing.load(), ignoring.load()]);
}

/** The list as read. A question about a tag that is gone goes with it: its dialog could not be drawn, yet would hold the keys. */
function took(list: readonly api.Tag[]): void {
  const there = (id: number): boolean => list.some((t) => t.id === id);
  batch(() => {
    tags.value = list;
    if (mergeInto.value && !(there(mergeInto.value.id) && there(mergeFrom.value))) mergeInto.value = null;
    const what = deleting.value;
    if (what !== null && what !== "empty" && !there(what.id)) deleting.value = null;
  });
}

/** Opens the manager afresh, on a tag when one is given. */
export function openOn(tag = 0): void {
  batch(() => {
    shown.value = "all";
    query.value = "";
    choose(tag);
  });
  void load();
}

/** Puts a tag on the right; what was asked about the one before is dropped. */
export function choose(tag: number): void {
  batch(() => {
    chosen.value = tag;
    nameTaken.value = null;
    aliasProblem.value = null;
    choosingTarget.value = false;
  });
}

/** Lists one kind, the tags on no file, or every tag. */
export function show(which: Shown): void {
  shown.value = which;
}

// ---- what the table lists ----

/** How many tags each line of the list on the left has. */
export function counts(list: readonly api.Tag[]): Record<Shown, number> {
  const out: Record<Shown, number> = {
    all: list.length,
    empty: 0,
    dupes: 0,
    sites: 0,
    ignored: 0,
    character: 0,
    series: 0,
    artist: 0,
    general: 0,
    medium: 0,
    subject: 0,
  };
  for (const t of list) {
    if (onNoFile(t)) out.empty++;
    if (isKind(t.type)) out[t.type]++;
  }
  return out;
}

/** Whether no file has the tag, confirmed or suggested: "On no file" and "Delete them all" spare a tag only suggested. */
export const onNoFile = (t: api.Tag): boolean => t.count === 0 && t.suggested === 0;

/** Whether a tag's type is one of the kinds. */
export const isKind = (type: string): type is api.TagKind => KINDS.some((k) => k === type);

/** Whether the tag's name or one of its other names holds the text. */
export function matches(tag: api.Tag, text: string): boolean {
  const want = normal(text);
  if (want === "") return true;
  return normal(tag.name).includes(want) || (tag.aliases ?? []).some((a) => normal(a).includes(want));
}

/** The tags of a line of the list that hold the text, in the order of the list. */
export function listed(list: readonly api.Tag[], which: Shown, text: string): api.Tag[] {
  if (!isTagLine(which)) return [];
  const inLine = (t: api.Tag): boolean => which === "all" || (which === "empty" ? onNoFile(t) : t.type === which);
  return list.filter((t) => inLine(t) && matches(t, text));
}

/** The series a character can belong to, by name. */
export const series = (list: readonly api.Tag[]): api.Tag[] =>
  list.filter((t) => t.type === "series").sort((a, b) => a.name.localeCompare(b.name));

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
    if (!refused(e)) s.problem.value = e;
    return false;
  }
  await load();
  return true;
}

/** A name taken in the kind: the tag that has it, so the merge into it is offered. */
function takenBy(e: api.ApiError): boolean {
  if (e.reason !== "tag_name_taken") return false;
  const other = tagById(Number(e.values?.tag ?? 0));
  if (!other) return false;
  nameTaken.value = other;
  return true;
}

/** Renames the chosen tag; the same name, or an empty one, changes nothing. */
export function rename(name: string): Promise<boolean> {
  const tag = current();
  nameTaken.value = null;
  const clean = name.trim().replace(/\s+/g, " ");
  if (!tag || clean === "" || clean === tag.name) return Promise.resolve(false);
  return change(() => api.renameTag(tag.id, clean), takenBy);
}

/** Changes the kind of the chosen tag. */
export function setKind(kind: api.TagKind): Promise<boolean> {
  const tag = current();
  nameTaken.value = null;
  if (!tag || tag.type === kind) return Promise.resolve(false);
  return change(() => api.setTagKind(tag.id, kind), takenBy);
}

/** Puts the chosen character in a series; 0 takes it out. */
export function setSeries(id: number): Promise<boolean> {
  const tag = current();
  if (!tag || tag.parent === id) return Promise.resolve(false);
  return change(() => api.setTagSeries(tag.id, id));
}

/** Gives the chosen tag another name; one that is refused shows under the field. */
export function addAlias(text: string): Promise<boolean> {
  const tag = current();
  aliasProblem.value = null;
  if (!tag || text.trim() === "") return Promise.resolve(false);
  return change(
    () => api.addTagAlias(tag.id, text),
    (e) => {
      aliasProblem.value = e;
      return e.code === "invalid";
    },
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

// ---- merging and deleting, each asked first ----

/** Asks whether to merge a tag, the chosen one unless another is given, into another. */
export function askMerge(into: api.Tag, from = chosen.value): void {
  batch(() => {
    choosingTarget.value = false;
    nameTaken.value = null;
    mergeFrom.value = from;
    mergeInto.value = into.id === from ? null : into;
  });
}

/** The tag the merge asked about folds away, if it is still there. */
export const mergeSource = (): api.Tag | undefined => tagById(mergeFrom.value);

/** Merges the tag asked about into the other; the tag kept is chosen after. */
export async function confirmMerge(): Promise<boolean> {
  const into = mergeInto.value;
  const from = mergeFrom.value;
  mergeInto.value = null;
  if (!into) return false;
  const done = await change(() => api.mergeTags(from, into.id));
  if (done) choose(into.id);
  return done;
}

/** Asks whether to delete a tag, or every tag on no file. */
export function askDelete(what: api.Tag | "empty"): void {
  deleting.value = what;
}

/** The question goes unanswered. */
export function cancel(): void {
  batch(() => {
    mergeInto.value = null;
    deleting.value = null;
  });
}

/** Deletes what was asked about. */
export async function confirmDelete(): Promise<boolean> {
  const what = deleting.value;
  deleting.value = null;
  if (what === null) return false;
  if (what === "empty") return change(() => api.deleteEmptyTags());
  const done = await change(() => api.deleteTag(what.id));
  if (done && chosen.value === what.id) choose(0);
  return done;
}
