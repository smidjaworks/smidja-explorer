// The Faces view (ADR 0070, board 151): a tool tab of every face found. At
// the left the people named, the groups of faces no one is named for, and
// the others; at the right the chosen set's faces, 200 at a time. Name…
// says who a group is, This is… who the faces selected are, Yes and Not
// answer a face the match suggests, Not the same person takes faces out of
// a group or keeps two groups apart, Hide these faces puts a group of
// strangers out of the list and Show again brings it back (section 13):
// each one step of undo, whose toast the history announces. Go makes the groups; after faces.changed the list is
// read again while the tab is shown, and the count for the sidebar always.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { live } from "./live";
import { attempt, complain } from "./problem";
import * as sel from "./selection";
import * as tagging from "./tagging";
import { openGroupView, screen } from "./tabs";

/** How many faces a page of a set holds. */
export const PAGE = 200;

/** Which part of the list is shown: all, the people named, what is to name (the groups and the faces in no group), what was not read. */
export type FaceFilter = "all" | "named" | "toname" | "unread";

/** The heading and the list; null until read. */
export const overview = signal<api.FacesOverview | null>(null);
/** Why the last read failed; null once one succeeds. */
export const loadFailed = signal<api.ApiError | null>(null);
/** The set shown at the right; null for none. */
export const chosen = signal<api.FaceSet | null>(null);
/** The chosen set's faces read so far; null while they are read. */
export const faces = signal<readonly api.ShownFace[] | null>(null);
/** How many faces the chosen set has. */
export const total = signal(0);
/** The faces selected, by their place in the list. */
export const selection = signal<sel.Selection>(sel.none);
/** The part of the list shown. */
export const filter = signal<FaceFilter>("all");
/** The text of the find: it keeps the people whose name or other name holds it. */
export const find = signal("");
/** Where the field of Name… or This is… is open: for the whole group, for the faces selected, or nowhere. */
export const naming = signal<"group" | "selected" | null>(null);
/** The groups picked in the list with Ctrl, for Not the same person on two groups. */
export const picked = signal<readonly api.FaceRef[]>([]);
/** The toggle Hidden is pressed: the list holds only the groups hidden. */
export const hiddenShown = signal(false);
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

/** The tab is shown: the list follows faces.changed. */
let shown = false;

/** Whether two sets are the same. */
export const sameSet = (a: api.FaceSet, b: api.FaceSet): boolean =>
  a.kind === b.kind && a.tag === b.tag && a.group.file === b.group.file && a.group.face === b.group.face;

/** A set of a kind, with a tag or a group when it has one. */
export const setOf = (kind: api.FaceSetKind, tag = 0, group: api.FaceRef = api.NO_FACE): api.FaceSet => ({
  kind,
  tag,
  group,
});

/** Whether a face is the one named. */
export const sameFace = (a: api.FaceRef, b: api.FaceRef): boolean => a.file === b.file && a.face === b.face;

/** A shown face as the calls name it. */
export const refOf = (f: api.ShownFace): api.FaceRef => ({ file: f.file.id, face: f.number });

// ---- the list ----

/** Whether a person's name, or one of its tag's other names, holds the text found. */
function found(p: api.FacePerson, text: string): boolean {
  const want = tagging.normal(text);
  if (want === "") return true;
  if (tagging.normal(p.name).includes(want)) return true;
  const tag = tagging.vocabulary.value.find((x) => x.id === p.tag);
  return (tag?.aliases ?? []).some((a) => tagging.normal(a).includes(want));
}

/** The people the list shows: all, or those the find keeps; none under To name and Not read, or while Hidden is pressed. */
export function peopleShown(o: api.FacesOverview): readonly api.FacePerson[] {
  if (hiddenShown.value || filter.value === "toname" || filter.value === "unread") return [];
  return o.people.filter((p) => found(p, find.value));
}

/** Whether the groups are shown: under All and To name, without a find, Hidden not pressed. */
export const groupsShown = (): boolean =>
  !hiddenShown.value && (filter.value === "all" || filter.value === "toname") && find.value === "";

/** Whether the toggle Hidden is drawn: while a group is hidden, or while it is pressed. */
export const hiddenToggled = (o: api.FacesOverview): boolean => o.hidden.length > 0 || hiddenShown.value;

/** The kinds of the others: read and in no group, too small or unclear, not read yet, failed. */
export type OtherKind = "loose" | "small" | "unread" | "failed";

/** The other sets the list shows, each with how many faces: none of a count of 0. */
export function othersShown(o: api.FacesOverview): { kind: OtherKind; count: number }[] {
  if (hiddenShown.value || find.value !== "" || filter.value === "named") return [];
  const read: { kind: OtherKind; count: number }[] =
    filter.value === "unread" ? [] : [{ kind: "loose", count: o.loose }];
  const notRead: { kind: OtherKind; count: number }[] =
    filter.value === "toname"
      ? []
      : [
          { kind: "small", count: o.small },
          { kind: "unread", count: o.unread },
          { kind: "failed", count: o.failed },
        ];
  return [...read, ...notRead].filter((x) => x.count > 0);
}

/** The set shown first: the largest group, else that which waits, else the first person, else the first of the others; while Hidden is pressed, the largest group hidden. */
export function firstSet(o: api.FacesOverview): api.FaceSet | null {
  if (hiddenShown.value) {
    const hid = o.hidden[0];
    return hid ? setOf("hidden", 0, hid.group) : null;
  }
  const group = o.groups[0];
  if (group) return setOf("group", 0, group.group);
  if (o.waiting > 0) return setOf("waiting");
  const person = o.people[0];
  if (person) return setOf("person", person.tag);
  const other = othersShown(o)[0];
  return other ? setOf(other.kind) : null;
}

/** Whether the set is still in the list read. */
export function stillThere(o: api.FacesOverview, set: api.FaceSet): boolean {
  switch (set.kind) {
    case "group":
      return o.groups.some((g) => sameFace(g.group, set.group));
    case "hidden":
      return o.hidden.some((g) => sameFace(g.group, set.group));
    case "person":
      return o.people.some((p) => p.tag === set.tag);
    case "waiting":
      return o.waiting > 0;
    default:
      return o[set.kind] > 0;
  }
}

/** Every set of the list as it is shown, in its order: that which waits and the people, the groups, the others; while Hidden is pressed, the groups hidden. */
export function listSets(o: api.FacesOverview): api.FaceSet[] {
  if (hiddenShown.value) return o.hidden.map((g) => setOf("hidden", 0, g.group));
  const people = peopleShown(o);
  const waits = o.waiting > 0 && people.length > 0 && find.value === "" ? [setOf("waiting")] : [];
  return [
    ...waits,
    ...people.map((p) => setOf("person", p.tag)),
    ...(groupsShown() ? o.groups.map((g) => setOf("group", 0, g.group)) : []),
    ...othersShown(o).map((x) => setOf(x.kind)),
  ];
}

/** Up and Down: the set before or after the one shown in the list. */
export function stepSet(delta: number): void {
  const o = overview.value;
  if (!o) return;
  const sets = listSets(o);
  const at = chosen.value ? sets.findIndex((s) => chosen.value !== null && sameSet(s, chosen.value)) : -1;
  const next = sets[Math.min(Math.max(at + delta, 0), sets.length - 1)];
  if (next && (!chosen.value || !sameSet(next, chosen.value))) void choose(next);
}

/** Left and Right: the cursor moves among the faces. */
export function moveCursor(delta: number): void {
  const n = faces.value?.length ?? 0;
  if (n === 0) return;
  const at = selection.value.cursor;
  moveTo(Math.min(Math.max(at < 0 ? 0 : at + delta, 0), n - 1));
}

// ---- reading ----

const reads = latest();
const pages = latest();

/** Reads the list; the set shown stays while it is there, else the first is shown. */
export function load(): Promise<void> {
  return reads.read(
    () => api.facesOverview(),
    (o) => {
      batch(() => {
        overview.value = o;
        loadFailed.value = null;
        tally(o);
        picked.value = picked.value.filter((g) => o.groups.some((x) => sameFace(x.group, g)));
      });
      const was = chosen.value;
      const next = was && stillThere(o, was) ? was : firstSet(o);
      if (next && was && sameSet(next, was) && faces.value !== null) void readFaces(next, true);
      else void choose(next);
    },
    (err) => (loadFailed.value = api.toApiError(err)),
  );
}

/** Reads the first page of a set's faces; again keeps the selection where it can. */
function readFaces(set: api.FaceSet | null, again = false): Promise<void> {
  if (!set) {
    batch(() => {
      faces.value = [];
      total.value = 0;
    });
    return Promise.resolve();
  }
  const want = Math.max(PAGE, again ? (faces.value?.length ?? 0) : 0);
  return pages.read(
    () => api.facesPage(set, 0, want),
    (p) =>
      batch(() => {
        faces.value = p.faces;
        total.value = p.total;
        selection.value = again ? sel.clear(selection.value) : sel.none;
      }),
    complain,
  );
}

/** Shows a set at the right; what was selected or being named goes. */
export function choose(set: api.FaceSet | null): Promise<void> {
  batch(() => {
    chosen.value = set;
    faces.value = null;
    selection.value = sel.none;
    naming.value = null;
  });
  return readFaces(set);
}

/** Shows 200 more faces of the set. */
export async function more(): Promise<void> {
  const set = chosen.value;
  const have = faces.value ?? [];
  if (!set || have.length >= total.value) return;
  const page = await api.facesPage(set, have.length, PAGE).catch((err: unknown) => {
    complain(err);
    return null;
  });
  if (page && chosen.value === set) faces.value = [...have, ...page.faces];
}

/** The tab is shown: the list is read; what was shown stays until the new one replaces it. */
export function open(): Promise<void> {
  shown = true;
  return load();
}

/** The tab is hidden: the list no longer follows the changes. */
export function hide(): void {
  shown = false;
}

/** The tab is opened on a set: it is shown once the list is read. */
export function aim(on: api.FaceSet | undefined): void {
  if (!on) return;
  batch(() => {
    chosen.value = on;
    faces.value = null;
    filter.value = "all";
    find.value = "";
    hiddenShown.value = on.kind === "hidden";
  });
}

/** Shows another part of the list; Hidden lets go. */
export function setFilter(next: FaceFilter): void {
  batch(() => {
    filter.value = next;
    hiddenShown.value = false;
  });
}

/** Hidden pressed or let go: the list holds the groups hidden, or all again; its first set is shown. */
export function toggleHidden(): Promise<void> {
  hiddenShown.value = !hiddenShown.value;
  const o = overview.value;
  return choose(o ? firstSet(o) : null);
}

/** Picks a group with Ctrl, or lets it go: two picked can be kept apart. */
export function pickGroup(group: api.FaceRef): void {
  const had = picked.value.some((g) => sameFace(g, group));
  picked.value = had ? picked.value.filter((g) => !sameFace(g, group)) : [...picked.value, group].slice(-2);
}

// ---- the selection ----

/** What a click reads of its event. */
export interface Held {
  ctrlKey: boolean;
  shiftKey: boolean;
}

/** A click on a face: alone, with Ctrl to add or take out, with Shift to stretch. */
export function click(index: number, held: Held): void {
  const was = selection.value;
  selection.value = held.shiftKey ? sel.extendTo(was, index) : held.ctrlKey ? sel.toggle(was, index) : sel.only(index);
}

/** The arrow keys took the cursor to a face; with Shift the selection stretches to it. */
export function moveTo(index: number, extend = false): void {
  selection.value = extend ? sel.extendTo(selection.value, index) : sel.moveTo(selection.value, index);
}

/** Space: the face under the cursor joins the selection or leaves it. */
export function toggleCursor(): void {
  const at = selection.value.cursor;
  if (at >= 0 && at < (faces.value?.length ?? 0)) selection.value = sel.toggle(selection.value, at);
}

/** Ctrl+A: every face read of the set. */
export function selectAll(): void {
  selection.value = sel.all(selection.value, faces.value?.length ?? 0);
}

/** Escape and the bar's Clear: nothing selected; whether anything was. */
export function clearSelection(): boolean {
  if (sel.size(selection.value) === 0) return false;
  selection.value = sel.clear(selection.value);
  return true;
}

/** The faces selected, in the set's order. */
export function selectedFaces(): api.ShownFace[] {
  return (faces.value ?? []).filter((_, i) => sel.has(selection.value, i));
}

/** The faces an answer acts on: those selected, else the one under the cursor. */
export function targets(): api.ShownFace[] {
  const picks = selectedFaces();
  const at = faces.value?.[selection.value.cursor];
  return picks.length > 0 ? picks : at ? [at] : [];
}

// ---- the answers ----

/** After an answer: the list is read again; Go made the groups again already. */
async function answered(call: () => Promise<unknown>): Promise<boolean> {
  const done = await attempt(call);
  if (done) {
    naming.value = null;
    await load();
  }
  return done;
}

/** Every face of the set shown, read whole: what Name… on a group names. */
async function everyFace(set: api.FaceSet): Promise<api.FaceRef[]> {
  const have = faces.value ?? [];
  if (have.length >= total.value) return have.map(refOf);
  const all = await api.facesPage(set, 0, total.value);
  return all.faces.map(refOf);
}

/** Name… or This is…, answered in the field: a person chosen, or a new person of the name typed. */
export async function name(who: api.Tag | string): Promise<boolean> {
  const set = chosen.value;
  const scope = naming.value;
  if (!set || !scope) return false;
  return answered(async () => {
    const refs = scope === "group" ? await everyFace(set) : targets().map(refOf);
    if (refs.length === 0) return;
    await (typeof who === "string" ? api.nameFaces(refs, 0, who) : api.nameFaces(refs, who.id, ""));
    await tagging.readVocabulary();
  });
}

/** Not the same person: the faces of a group selected, or two groups picked in the list. */
export function apart(): Promise<boolean> {
  const set = chosen.value;
  const two = picked.value;
  if (two.length === 2 && two[0] && two[1]) {
    const [a, b] = two;
    return answered(() => api.facesApart([b], a)).then((done) => {
      if (done) picked.value = [];
      return done;
    });
  }
  if (set?.kind !== "group") return Promise.resolve(false);
  const out = targets()
    .map(refOf)
    .filter((f) => !sameFace(f, set.group));
  if (out.length === 0) return Promise.resolve(false);
  return answered(() => api.facesApart(out, set.group));
}

/** Open the photos: those of the faces read of the set shown, each once, in a tab of their own. */
export function openPhotos(): void {
  const seen = new Map<number, api.FileRow>();
  for (const f of faces.value ?? []) seen.set(f.file.id, f.file);
  openGroupView([...seen.values()]);
}

/** Whether the set shown is a group, shown or hidden: what Open the photos acts on. */
export const groupChosen = (): boolean => chosen.value?.kind === "group" || chosen.value?.kind === "hidden";

/** Hide these faces: the group shown leaves the list and the count; the next set is shown. */
export function hideGroup(): Promise<boolean> {
  const set = chosen.value;
  if (set?.kind !== "group") return Promise.resolve(false);
  return answered(() => api.hideFaces(set.group));
}

/** Show again: a hidden group, the one shown or one of the list, comes back. */
export function showGroup(group?: api.FaceRef): Promise<boolean> {
  const set = chosen.value;
  const which = group ?? (set?.kind === "hidden" ? set.group : undefined);
  if (!which) return Promise.resolve(false);
  return answered(() => api.showFaces(which));
}

/** Yes or Not on faces that wait under a person: each one step of undo. */
export function answer(said: api.FaceSaid): Promise<boolean> {
  const list = targets().filter((f) => f.tag !== 0 && f.score > 0);
  if (list.length === 0) return Promise.resolve(false);
  return answered(async () => {
    for (const f of list) await api.setFace(f.file.id, f.tag, f.box, said);
  });
}

/** Clear: the owner's Yes for the faces selected of a person is taken back. */
export function clearAnswer(): Promise<boolean> {
  const list = targets().filter((f) => f.said);
  if (list.length === 0) return Promise.resolve(false);
  return answered(async () => {
    for (const f of list) await api.clearFace(f.file.id, f.tag, f.box);
  });
}

// ---- the count for the sidebar ----

let listening = false;

/** Counts the groups now, and whether faces are in use. A failure counts none and leaves the use as it was. */
export async function recount(): Promise<void> {
  try {
    tally(await api.facesOverview());
  } catch {
    count.value = 0;
  }
}

/** The groups were made again, or that news was missed: the list is read again while it is shown, and counted always. */
export function changed(): void {
  if (shown) void load();
  else void recount();
}

/** Counts the groups now, and again whenever they are made again. */
export function listen(): void {
  void recount();
  if (listening) return;
  listening = true;
  api.onFacesChanged(changed);
}

// The Faces tab (board 151): it reads when it comes on screen and lets go when another does.
screen("faces", { shown: () => void open(), hidden: hide, aim });

// Kept up to date with Go (live.ts).
live("faceview", { listen, readAgain: changed });
