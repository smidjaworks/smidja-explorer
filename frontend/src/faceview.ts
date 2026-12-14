// The People page (ADR 0070, boards 151, 163, 212 and 214): a tool tab of
// every face found, laid out as Review. The bar's kinds with their counts:
// Named (a person with Recognise by face off listed too, Off in Waiting),
// To name (the groups of faces no one is named for; Hidden a filter of the
// find) and The others (with a row Marked not a face); the list of the kind
// at the left, a Table sorted by its headers; the set chosen in the middle
// (faceparts.ts) with its answers (faceanswers.ts); the face under the
// cursor at the right. The list holds still while the owner works: an
// answer (one of the page's own it does not show at once, one given in the viewer over it, or one an undo
// took back), another kind or person, or the find reads it again; when
// faces.changed brought new faces, or said new suggestions wait (a person's
// fit landed after the answer), and the count held still for 5 seconds, a
// Banner offers them (board 163, section 8). The count of the sidebar's
// People badge follows faces.changed always.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { follow, readMatching } from "./facematching";
import * as parts from "./faceparts";
import { latest } from "./latest";
import { live } from "./live";
import { attempt } from "./problem";
import * as tagging from "./tagging";
import { screen } from "./tabs";
import { onWalked } from "./undo";
import type { TableSort } from "./ui/tableSort";
import { compareText } from "./i18n";

export { PAGE, refOf, sameSet, setOf } from "./faceparts";

/** The kinds of the bar: the people named, the groups to name, the others. */
export type FaceKind = "people" | "toname" | "others";

/** The columns the people are sorted by. */
export type PeopleSort = "name" | "wait" | "faces";
/** The columns the groups are sorted by. */
export type GroupSort = "name" | "photos" | "faces";

/** The heading and the list; null until read. */
export const overview = signal<api.FacesOverview | null>(null);
/** Why the last read failed; null once one succeeds. */
export const loadFailed = signal<api.ApiError | null>(null);
/** The kind shown. */
export const kind = signal<FaceKind>("people");
/** The text of the find: it keeps the people whose name or other name holds it. */
export const find = signal("");
/** The filter Groups of the find is on Hidden: the list holds only the groups hidden. */
export const hiddenShown = signal(false);
/** The order of the people: by Wait, most first, until a header is pressed (board 163, Q8). */
export const peopleSort = signal<TableSort<PeopleSort>>({ key: "wait", dir: "descending" });
/** The order of the groups: the largest first. */
export const groupSort = signal<TableSort<GroupSort>>({ key: "faces", dir: "descending" });
/** The groups picked in the list with Ctrl, for Not the same person on two groups. */
export const picked = signal<readonly api.FaceRef[]>([]);
/** How many new faces came since the list was read, once their count held still; 0 while none shows. */
export const arrived = signal(0);
/** New suggestions wait since the list was read, once the count held still; false while none shows. */
export const suggested = signal(false);
/** How many groups wait for a name: People's badge in the sidebar's In the pictures (board 153). */
export const count = signal(0);
/** Whether faces are in use: a person tag with Recognise by face on, or a face found; People shows in the sidebar while they are. */
export const inUse = signal(false);

/** Takes the sidebar's count and whether faces are in use from the list. */
function tally(o: api.FacesOverview): void {
  batch(() => {
    count.value = o.groups.length;
    inUse.value = o.asked || o.faces > 0;
  });
}

/** The tab is shown: faces.changed is told to the Banner. */
let shown = false;
/** The tab was opened on a set (All faces in the viewer): it is shown once the list is read. */
let aimed: api.FaceSet | null = null;
/** The owner chose a kind, or the tab was aimed: the first read keeps it. */
let kindChosen = false;

/** Whether a face is the one named. */
export const sameFace = (a: api.FaceRef, b: api.FaceRef): boolean => a.file === b.file && a.face === b.face;

/** A person's name by its tag: as the list has it, else as the vocabulary does. */
export const nameOf = (tag: number): string =>
  overview.value?.people.find((p) => p.tag === tag)?.name ?? tagging.tagById(tag)?.name ?? "";

// ---- the list ----

/** Whether a person's name, or one of its tag's other names, holds the text found. */
function found(p: api.FacePerson, text: string): boolean {
  const want = tagging.normal(text);
  if (want === "") return true;
  if (tagging.normal(p.name).includes(want)) return true;
  const tag = tagging.vocabulary.value.find((x) => x.id === p.tag);
  return (tag?.aliases ?? []).some((a) => tagging.normal(a).includes(want));
}

/** A comparison in the way a sort asks. */
const way = (dir: TableSort<string>["dir"], n: number): number => (dir === "ascending" ? n : -n);

/** What Waiting sorts a person by: a person with Recognise by face off has none coming, so they come last (board 214). */
const waitOf = (p: api.FacePerson): number => (p.byFace ? p.waiting : -1);

/** The people the find keeps, in the order of the table. */
export function peopleShown(o: api.FacesOverview): api.FacePerson[] {
  const { key, dir } = peopleSort.value;
  const byName = (a: api.FacePerson, b: api.FacePerson): number => compareText(a.name, b.name);
  const value = (p: api.FacePerson): number => (key === "wait" ? waitOf(p) : p.faces);
  return o.people
    .filter((p) => found(p, find.value))
    .sort((a, b) => (key === "name" ? way(dir, byName(a, b)) : way(dir, value(a) - value(b)) || byName(a, b)));
}

/** The groups the list shows, shown or hidden by the filter, in the order of the table. */
export function groupsShown(o: api.FacesOverview): api.FaceGroupRow[] {
  const { key, dir } = groupSort.value;
  const value = (g: api.FaceGroupRow): number => (key === "photos" ? g.photos : g.faces);
  return [...(hiddenShown.value ? o.hidden : o.groups)].sort((a, b) => way(dir, value(a) - value(b)));
}

/** The kinds of the others: read and in no group, too small or unclear, marked not a face, not read yet, failed. */
export type OtherKind = "loose" | "small" | "notface" | "unread" | "failed";

/** The others the list shows, each with how many faces: none of a count of 0. */
export function othersShown(o: api.FacesOverview): { kind: OtherKind; count: number }[] {
  const all: { kind: OtherKind; count: number }[] = [
    { kind: "loose", count: o.loose },
    { kind: "small", count: o.small },
    { kind: "notface", count: o.notFaces },
    { kind: "unread", count: o.unread },
    { kind: "failed", count: o.failed },
  ];
  return all.filter((x) => x.count > 0);
}

/** How many faces the others hold, for the bar. */
export const othersCount = (o: api.FacesOverview): number => o.loose + o.small + o.notFaces + o.unread + o.failed;

/** Every set of the list of a kind as it is shown, in its order. */
export function listSets(o: api.FacesOverview, of: FaceKind = kind.value): api.FaceSet[] {
  if (of === "people") return peopleShown(o).map((p) => parts.setOf("person", p.tag));
  if (of === "toname")
    return groupsShown(o).map((g) => parts.setOf(hiddenShown.value ? "hidden" : "group", 0, g.group));
  return othersShown(o).map((x) => parts.setOf(x.kind));
}

/** The kind a set is listed under. */
export function kindOf(set: api.FaceSet): FaceKind {
  if (set.kind === "person" || set.kind === "waiting") return "people";
  return set.kind === "group" || set.kind === "hidden" ? "toname" : "others";
}

/** The kind shown first: a person with faces waiting, else a group to name, else the people, else the others. */
export function firstKind(o: api.FacesOverview): FaceKind {
  if (o.people.some((p) => p.waiting > 0)) return "people";
  if (o.groups.length > 0) return "toname";
  return o.people.length > 0 ? "people" : "others";
}

/** Whether the set is in the list of its kind. */
export const stillThere = (o: api.FacesOverview, set: api.FaceSet): boolean =>
  listSets(o, kindOf(set)).some((s) => parts.sameSet(s, set));

/** J and K: the person or group before or after the one shown in the list. */
export function stepSet(delta: number): void {
  const o = overview.value;
  if (!o) return;
  const sets = listSets(o);
  const now = parts.chosen.value;
  const at = now ? sets.findIndex((s) => parts.sameSet(s, now)) : -1;
  const next = sets[Math.min(Math.max(at + delta, 0), sets.length - 1)];
  if (next && (!now || !parts.sameSet(next, now))) void choose(next);
}

// ---- reading ----

const reads = latest();

/** The set to show after a read: one aimed at, the one shown while it is listed, else the first of the kind. */
function nextSet(o: api.FacesOverview): api.FaceSet | null {
  const was = aimed ?? parts.chosen.value;
  aimed = null;
  if (was) {
    const set = was.kind === "waiting" ? parts.setOf("person", was.tag) : was;
    if (stillThere(o, set)) return set;
  }
  return listSets(o)[0] ?? null;
}

/** Reads the list; the set shown stays while it is there and is read again in place, else the first is shown. */
export function load(): Promise<void> {
  void readMatching();
  return reads.read(
    () => api.facesOverview(),
    (o) => {
      const first = !kindChosen && parts.chosen.value === null;
      batch(() => {
        overview.value = o;
        loadFailed.value = null;
        tally(o);
        arrived.value = 0;
        suggested.value = false;
        suggestionsCame = false;
        picked.value = picked.value.filter((g) => o.groups.some((x) => sameFace(x.group, g)));
        if (first) kind.value = firstKind(o);
        if (aimed) kind.value = kindOf(aimed);
      });
      const next = nextSet(o);
      const was = parts.chosen.value;
      if (next && was && parts.sameSet(next, was) && parts.parts.value !== null) void parts.read(next, true);
      else void parts.show(next);
    },
    (err) => (loadFailed.value = api.toApiError(err)),
  );
}

// ---- after an answer shown at once (faceoptimistic.ts) ----

/** The rows of the people read again, put in place of theirs; a tag read and not returned is no person of the list now. */
export function patchPeople(
  o: api.FacesOverview,
  tags: readonly number[],
  rows: readonly api.FacePerson[],
): api.FacesOverview {
  const read = new Set(tags);
  const kept = o.people.filter((p) => !read.has(p.tag));
  return { ...o, people: [...kept, ...rows] };
}

/**
 * Go stored an answer shown at once: only the rows of the people it touched are read again, with whose faces
 * are being matched; a set the answer took out of the list gives way to the next, and the photo in the pane is
 * read again. A failure leaves the list as the answer showed it; the next read puts it right.
 */
export async function afterAnswer(tags: readonly number[]): Promise<void> {
  void readMatching();
  const rows = tags.length > 0 ? await api.facesPeople(tags).catch(() => null) : [];
  const o = overview.value;
  if (rows !== null && o !== null) {
    overview.value = patchPeople(o, tags, rows);
    tally(overview.value);
  }
  const now = overview.value;
  const set = parts.chosen.value;
  if (now && set && !stillThere(now, set.kind === "waiting" ? parts.setOf("person", set.tag) : set)) {
    await parts.show(listSets(now)[0] ?? null);
    return;
  }
  parts.readPhoto(true);
}

// ---- naming a person from the empty tab (board 172, G1) ----

/** Whether Name a person… is open under the empty state. */
export const naming = signal(false);

/** Makes a person tag of the name, Recognise by face on when asked, as This is… does in the viewer; the list is read again. */
export async function namePerson(name: string, byFace: boolean): Promise<boolean> {
  const text = name.trim();
  if (text === "") return false;
  const made = await attempt(async () => {
    const tag = await api.createTag("person", text);
    if (byFace) await api.setTagByFace(tag.id, true);
  });
  if (!made) return false;
  naming.value = false;
  await load();
  return true;
}

/** Shows a person or a group of the list; what was ticked goes. */
export const choose = (set: api.FaceSet | null): Promise<void> => parts.show(set);

/** Another kind of the bar: its list is read again and its first set shown. */
export function setKind(next: FaceKind): Promise<void> {
  kindChosen = true;
  batch(() => {
    kind.value = next;
    picked.value = [];
  });
  return reload();
}

/** The list read again, the set shown kept while it is listed under the kind. */
function reload(): Promise<void> {
  const now = parts.chosen.value;
  if (now && kindOf(now) !== kind.value) parts.chosen.value = null;
  return load();
}

/** The find's text: it finds a person, so it shows the people; the list is read again. */
export function findText(text: string): Promise<void> {
  if (text !== "") kindChosen = true;
  batch(() => {
    find.value = text;
    if (text !== "") kind.value = "people";
  });
  return reload();
}

/** The filter Groups of the find: Shown or Hidden; the list is read again. */
export function setHidden(on: boolean): Promise<void> {
  kindChosen = true;
  batch(() => {
    hiddenShown.value = on;
    kind.value = "toname";
    picked.value = [];
  });
  return reload();
}

/** Picks a group with Ctrl, or lets it go: two picked can be kept apart. */
export function pickGroup(group: api.FaceRef): void {
  const had = picked.value.some((g) => sameFace(g, group));
  picked.value = had ? picked.value.filter((g) => !sameFace(g, group)) : [...picked.value, group].slice(-2);
}

/** The tab is shown: the list is read; what was shown stays until the new one replaces it. */
export function open(): Promise<void> {
  shown = true;
  follow(true);
  return load();
}

/** The tab is hidden: the Banner no longer counts. */
export function hide(): void {
  shown = false;
  follow(false);
  clearTimeout(arriving);
  arrived.value = 0;
}

/** The tab is opened on a set (All faces in the viewer): it is shown once the list is read. */
export function aim(on: api.FaceSet | undefined): void {
  if (!on) return;
  aimed = on;
  kindChosen = true;
  batch(() => {
    find.value = "";
    hiddenShown.value = on.kind === "hidden";
    kind.value = kindOf(on);
  });
}

// ---- what came while the list holds still (board 163, section 8) ----

/** How long the count of the faces must hold still before the Banner says how many came. */
export const ARRIVED_WAIT_MS = 5000;
let arriving: ReturnType<typeof setTimeout> | undefined;
/** faces.changed said new suggestions wait since the list was read. */
let suggestionsCame = false;

/** How many faces came since the list was read, of a count now. */
const newSince = (now: number): number => Math.max(0, now - (overview.value?.faces ?? now));

/** The Banner says what came: how many faces, and whether new suggestions wait. */
function offer(now: number): void {
  batch(() => {
    arrived.value = newSince(now);
    suggested.value = suggestionsCame;
  });
}

/** The faces were made again: once their count held still, the Banner says how many came and whether new suggestions wait; while it shows, at once. */
async function noteArrivals(news: boolean): Promise<void> {
  const now = await api.facesFound().catch(() => null);
  if (now === null || !shown || overview.value === null) return;
  suggestionsCame ||= news;
  clearTimeout(arriving);
  const showing = arrived.value > 0 || suggested.value;
  if ((newSince(now) === 0 && !suggestionsCame) || showing) {
    offer(now);
    return;
  }
  arriving = setTimeout(() => {
    if (shown) offer(now);
  }, ARRIVED_WAIT_MS);
}

/** Show them: the list is read again, as after an answer. */
export const showArrived = (): Promise<void> => load();

// ---- the count for the sidebar ----

let listening = false;

/** Counts the groups once, and whether faces are in use. A failure counts none and leaves the use as it was. */
async function countOnce(): Promise<void> {
  try {
    tally(await api.facesOverview());
  } catch {
    count.value = 0;
  }
}

/** The count under way, and the one asked for while it was, which runs after it; null for none. */
let counting: Promise<void> | null = null;
let countAfter: Promise<void> | null = null;

/**
 * Counts the groups now, and whether faces are in use. One count runs at a time: asked for while one is
 * under way, one more runs once it ends, for every ask meanwhile, so the last count is as of the last ask.
 */
export function recount(): Promise<void> {
  if (counting === null) {
    counting = countOnce().finally(() => {
      counting = null;
    });
    return counting;
  }
  countAfter ??= counting.then(() => {
    countAfter = null;
    return recount();
  });
  return countAfter;
}

/** The groups were made again: the sidebar's count follows, and while the tab is shown the Banner counts what came. */
export function changed(news = false): void {
  void recount();
  if (!shown) return;
  void noteArrivals(news);
  void readMatching();
}

/**
 * An answer for a face was given outside the page: in the viewer opened over it (board 213), or taken back or
 * given again by an undo or a redo. The tab shown reads its list and its set again, as after the answers it does not show at once,
 * so the face answered leaves the part it was in; else the sidebar's count follows.
 */
export function answeredOutside(): void {
  if (shown) void load();
  else void recount();
}

/** An event was missed: the count is read again, and the tab shown reads everything again. */
export function readAgain(): void {
  if (shown) void load();
  else void recount();
}

/** Counts the groups now, and again whenever they are made again. */
export function listen(): void {
  void recount();
  if (listening) return;
  listening = true;
  api.onFacesChanged(changed);
  onWalked(answeredOutside);
}

// The Faces tab: it reads when it comes on screen and lets go when another does; closed, its set keeps its first pages.
screen("faces", { shown: () => void open(), hidden: hide, aim, closed: parts.trim });

/** Files are hidden this moment: the people, the groups and the faces shown go until they are read again. */
function forgetFaces(): void {
  batch(() => {
    overview.value = null;
    parts.parts.value = null;
    parts.photo.value = null;
  });
}

// Kept up to date with Go (live.ts).
live("faceview", {
  onHiding: (_gone, all) => {
    if (all) forgetFaces();
  },
  listen,
  readAgain,
});
