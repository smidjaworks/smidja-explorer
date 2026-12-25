// The set chosen in the Faces view (board 163): its parts, their faces read
// a page at a time, the ticks and the cursor. A person is two parts of one
// grid, Suggested and Confirmed, each read and counted on its own, so the
// confirmed faces show however many wait; a group or one of the others is
// one part. The ticks are Review's (reviewTicks.ts): a suggested face at the
// merge's Suggest score or more starts ticked, one between Not sure and
// Suggest not; every face of a group starts ticked, so naming the whole
// group stays one key; the confirmed and the others start with nothing
// ticked; a face too small, not read or failed has no tick. The face under
// the cursor has its photo's faces read for the pane at the right.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { moveIn, partAt, type MoveKey } from "./facemove";
import { latest } from "./latest";
import { complain } from "./problem";
import { tickRuns, type RunIn } from "./tickruns";

/** How many faces a page of a part holds. */
export const PAGE = 200;

/** The parts of a set: a person's Suggested and Confirmed, or the faces of a group or of the others. */
export type PartKey = "suggested" | "confirmed" | "faces";

/** One part of the set chosen: what it is read from, its faces read so far of total. */
export interface Part {
  key: PartKey;
  set: api.FaceSet;
  faces: readonly api.ShownFace[];
  total: number;
}

/** The set shown in the middle: a person, a group, a group hidden, or one of the others; null for none. */
export const chosen = signal<api.FaceSet | null>(null);
/** Its parts with their faces; null while they are read. */
export const parts = signal<readonly Part[] | null>(null);
/** The faces ticked, by key. */
export const ticks = signal<ReadonlySet<string>>(new Set());
/** The face the keys are on, counted through every part; -1 for none. */
export const cursor = signal(-1);
/** How many faces a row of the grid holds, as the grid measured it. */
export const columns = signal(1);
/** The faces of the photo of the face under the cursor, for the pane at the right; null until read. */
export const photo = signal<{ file: number; faces: api.FileFaces } | null>(null);

/** Where a run of ticks starts: the last face ticked or unticked alone, by its key, else the one under the cursor. */
const runs = tickRuns(ticks);
/** The faces let go when the tab was closed (`trim`), each with its tick as it starts: read again, they take that tick as if still held. */
let setAside = new Set<string>();

/** A face's key among the ticks. */
export const keyOf = (f: api.ShownFace): string => `${f.file.id}:${f.number}`;

/** A shown face as the calls name it. */
export const refOf = (f: api.ShownFace): api.FaceRef => ({ file: f.file.id, face: f.number });

/** A set of a kind, with a tag or a group when it has one. */
export const setOf = (kind: api.FaceSetKind, tag = 0, group: api.FaceRef = api.NO_FACE): api.FaceSet => ({
  kind,
  tag,
  group,
});

/** Whether two sets are the same. */
export const sameSet = (a: api.FaceSet, b: api.FaceSet): boolean =>
  a.kind === b.kind && a.tag === b.tag && a.group.file === b.group.file && a.group.face === b.group.face;

/** The parts a set is shown in, empty: a person's two, else one. */
export function partsOf(set: api.FaceSet): Part[] {
  if (set.kind !== "person") return [{ key: "faces", set, faces: [], total: 0 }];
  return [
    { key: "suggested", set: setOf("waiting", set.tag), faces: [], total: 0 },
    { key: "confirmed", set, faces: [], total: 0 },
  ];
}

/** Whether the faces of a part have ticks: none of a group hidden, nor of the faces not read. */
export function tickable(part: Part): boolean {
  return part.key !== "faces" || part.set.kind === "group" || part.set.kind === "loose";
}

/** Whether a face starts ticked in its part: a sure suggestion, every face of a group. */
export function startsTicked(part: Part, face: api.ShownFace): boolean {
  if (part.key === "suggested") return face.sure;
  return part.key === "faces" && part.set.kind === "group";
}

/** The ticks of faces shown for the first time in a part. */
const initialTicks = (part: Part, faces: readonly api.ShownFace[]): string[] =>
  tickable(part) ? faces.filter((f) => startsTicked(part, f)).map(keyOf) : [];

// ---- reading ----

const reads = latest();
const photos = latest();

/** Reads the first page of each part, or with `again` as many as are held; again keeps the ticks of the faces still there and the cursor where it can. */
export function read(set: api.FaceSet | null, again = false): Promise<void> {
  if (!set) {
    batch(() => {
      parts.value = [];
      cursor.value = -1;
    });
    return Promise.resolve();
  }
  const had = again ? (parts.value ?? []) : [];
  const want = (p: Part): number => Math.max(PAGE, had.find((h) => h.key === p.key)?.faces.length ?? 0);
  return reads.read(
    () => Promise.all(partsOf(set).map(async (p) => ({ ...p, ...(await api.facesPage(p.set, 0, want(p))) }))),
    (read) => took(read, again),
    complain,
  );
}

/** The parts read: shown, the ticks started or carried, the cursor put on the first face or kept. */
function took(read: readonly Part[], again: boolean): void {
  const seen = new Set(again ? allOf(parts.value ?? []).map(keyOf) : []);
  const kept = ticks.value;
  const aside = again ? setAside : new Set<string>();
  const ticked = (p: Part, f: api.ShownFace): boolean => {
    if (seen.has(keyOf(f))) return kept.has(keyOf(f));
    return (!again || aside.has(keyOf(f))) && startsTicked(p, f) && tickable(p);
  };
  if (!again) setAside = new Set();
  const next = read.flatMap((p) => p.faces.filter((f) => ticked(p, f)));
  const total = allOf(read).length;
  batch(() => {
    parts.value = read;
    ticks.value = new Set(next.map(keyOf));
    cursor.value = total === 0 ? -1 : again ? Math.min(Math.max(cursor.value, 0), total - 1) : 0;
  });
  if (!again) runs.forget();
  readPhoto(again);
}

/** Shows a set: its parts are read, nothing ticked nor under the cursor until they are. */
export function show(set: api.FaceSet | null): Promise<void> {
  setAside = new Set();
  batch(() => {
    chosen.value = set;
    parts.value = null;
    ticks.value = new Set();
    cursor.value = -1;
    photo.value = null;
  });
  return read(set);
}

/** Show more: the next page of a part, its faces ticked as when first shown; the cursor stays on its face when that is in a part after. */
export async function more(key: PartKey): Promise<void> {
  const part = parts.value?.find((p) => p.key === key);
  if (!part || part.faces.length >= part.total) return;
  const page = await api.facesPage(part.set, part.faces.length, PAGE).catch((err: unknown) => {
    complain(err);
    return null;
  });
  const now = parts.value?.find((p) => p.key === key);
  if (!page || now !== part) return;
  const cursorAt = partAt(lengths(), cursor.value);
  const after = cursorAt !== undefined && cursorAt.part > (parts.value ?? []).indexOf(part);
  batch(() => {
    if (after) cursor.value += page.faces.length;
    parts.value = (parts.value ?? []).map((p) => (p === part ? { ...p, faces: [...p.faces, ...page.faces] } : p));
    ticks.value = new Set([...ticks.value, ...initialTicks(part, page.faces)]);
  });
}

/** How many faces of a part stay when the tab is closed: its first page, and every face up to the cursor and where a run starts. */
function keptOf(i: number, cursorAt: { part: number; at: number } | undefined, runAt: typeof cursorAt): number {
  const upTo = (spot: typeof cursorAt): number => (spot?.part === i ? spot.at + 1 : 0);
  return Math.max(PAGE, upTo(cursorAt), upTo(runAt));
}

/** Whether every face is ticked as it would start: let go, Show more brings it back as it is now. */
const asTheyStart = (part: Part, faces: readonly api.ShownFace[]): boolean =>
  faces.every((f) => ticks.value.has(keyOf(f)) === (tickable(part) && startsTicked(part, f)));

/**
 * The tab was closed: each part keeps its first page and the faces up to the cursor and where a run starts;
 * the faces past them go when each is ticked as it would start, so opened again the tab shows the same
 * faces at once, ticked the same, and Show more brings back the others as they were.
 */
export function trim(): void {
  const list = parts.value;
  if (!list) return;
  const sizes = lengths();
  const cursorAt = partAt(sizes, cursor.value);
  const runAt = partAt(
    sizes,
    allOf(list).findIndex((f) => keyOf(f) === runs.anchor()),
  );
  const dropped = list.map(() => 0);
  const next = list.map((p, i) => {
    const gone = p.faces.slice(keptOf(i, cursorAt, runAt));
    if (gone.length === 0 || !asTheyStart(p, gone)) return p;
    gone.forEach((f) => setAside.add(keyOf(f)));
    dropped[i] = gone.length;
    return { ...p, faces: p.faces.slice(0, p.faces.length - gone.length) };
  });
  if (dropped.every((n) => n === 0)) return;
  const before = dropped.slice(0, cursorAt?.part ?? 0).reduce((a, n) => a + n, 0);
  batch(() => {
    if (cursorAt) cursor.value -= before;
    parts.value = next;
  });
}

/** The file whose faces were asked for last, so an answer still coming for another never stands in for it. */
let photoOf = 0;

/** Reads the faces of the photo of the face under the cursor, for the pane at the right; one read already is read only `again`, after an answer, and shows until the new one comes. */
export function readPhoto(again = false): void {
  const face = faceAt(cursor.value);
  if (!face) {
    photos.drop();
    photo.value = null;
    return;
  }
  const file = face.file.id;
  if (!again && photo.value?.file === file && photoOf === file) return;
  photoOf = file;
  void photos.read(
    () => api.fileFaces(file),
    (faces) => (photo.value = { file, faces }),
    () => (photo.value = null),
  );
}

// ---- the faces, the cursor and the ticks ----

/** Every face of the parts, in their order. */
export const allOf = (list: readonly Part[]): api.ShownFace[] => list.flatMap((p) => p.faces);

/** How many faces each part holds now. */
export const lengths = (): number[] => (parts.value ?? []).map((p) => p.faces.length);

/** The face at a place counted through every part. */
export function faceAt(index: number): api.ShownFace | undefined {
  const at = partAt(lengths(), index);
  return at ? parts.value?.[at.part]?.faces[at.at] : undefined;
}

/** The part a place is in. */
export function partOf(index: number): Part | undefined {
  const at = partAt(lengths(), index);
  return at ? parts.value?.[at.part] : undefined;
}

/** The part the cursor is in, else the first: what A, R and T answer for. */
export const cursorPart = (): Part | undefined => partOf(cursor.value) ?? parts.value?.[0];

/** The place of a part's first face, counted through every part. */
export function startOf(key: PartKey): number {
  let before = 0;
  for (const p of parts.value ?? []) {
    if (p.key === key) return before;
    before += p.faces.length;
  }
  return before;
}

/** The faces of a part that are ticked, in its order. */
export const tickedIn = (part: Part | undefined): api.ShownFace[] =>
  part ? part.faces.filter((f) => ticks.value.has(keyOf(f))) : [];

/** The cursor goes to a face; the photo of it is read. */
export function moveTo(index: number): void {
  if (index < 0 || !faceAt(index)) return;
  cursor.value = index;
  readPhoto();
}

/** An arrow, Home or End: the cursor moves through the parts as one grid; with Shift the faces passed take the tick of the face ticked or unticked last. */
export function move(key: MoveKey, extend = false): void {
  const to = moveIn(lengths(), columns.value, cursor.value, key);
  if (to < 0) return;
  if (extend) tickPassing(to);
  else moveTo(to);
}

/** A face's tick turned; it becomes where a run starts. */
export function toggleTick(index: number): void {
  const face = faceAt(index);
  const part = partOf(index);
  if (!face || !part || !tickable(part)) return;
  runs.toggle(keyOf(face));
}

/** Space: the face under the cursor ticked or unticked. */
export const tickCursor = (): void => toggleTick(cursor.value);

/** The box All N of a part, or Ctrl+A in it: every face read of the part ticked, or none. */
export function tickAll(key: PartKey, on: boolean): void {
  const part = parts.value?.find((p) => p.key === key);
  if (!part || !tickable(part)) return;
  const keys = part.faces.map(keyOf);
  const next = new Set([...ticks.value].filter((k) => !keys.includes(k)));
  if (on) keys.forEach((k) => next.add(k));
  ticks.value = next;
}

/** The faces of a part as a run crosses them, and the cursor among them; -1 when it is in another part. */
function amongIn(part: Part): RunIn<string> {
  const at = cursor.value - startOf(part.key);
  return { items: part.faces.map(keyOf), cursor: at >= 0 && at < part.faces.length ? at : -1 };
}

/** Shift and a click: the faces from where the run starts to this one take its tick, in the part of the run; the cursor goes there. */
export function tickRun(index: number): void {
  const part = partOf(index);
  if (part && tickable(part)) runs.run(amongIn(part), index - startOf(part.key));
  moveTo(index);
}

/** Shift and the arrows: the faces from the cursor to `index` take the tick of the face ticked or unticked last, else of the one it left, in its part. */
function tickPassing(index: number): void {
  const part = partOf(cursor.value);
  if (part && tickable(part) && partOf(index) === part) runs.pass(amongIn(part), index - startOf(part.key));
  moveTo(index);
}
