// An answer on the People page shows at once (board 163): Confirm, Reject,
// Not <name>, Name… and This is someone else… move the faces answered where
// the answer puts them before Go has stored it, as Go then puts them into
// what the page reads (faceSaid): they leave the part they were in, a Yes
// joins the person's Confirmed (a face of the same photo the person's pick
// took without an answer leaves it, as in Go), the counts of the list
// follow, and a group named down to fewer faces than a group holds leaves
// the list. Should the call fail, what was shown before comes back and the
// problem says why; an answer given meanwhile has the list read again
// instead. Pure moves here; faceanswers.ts runs them.

import { batch } from "@preact/signals";
import * as api from "./api";
import * as parts from "./faceparts";
import * as fv from "./faceview";
import { attempt } from "./problem";

/** The fewest faces a group holds, as Go's facegroups.MinSize: fewer is no group. */
export const GROUP_LEAST = 3;

/** What an answer moves: the faces, and a Yes for a person, a No for one, or a name (tag 0 for a new person). */
export interface Move {
  faces: readonly api.ShownFace[];
  said: "yes" | "no" | "name";
  tag: number;
}

/** What the page showed before a move: what comes back should the call fail. */
interface Shown {
  overview: api.FacesOverview | null;
  parts: readonly parts.Part[] | null;
  chosen: api.FaceSet | null;
  ticks: ReadonlySet<string>;
  cursor: number;
  count: number;
}

/** A face as a person's confirmed face: the owner said it is the person. */
const asConfirmed = (f: api.ShownFace, tag: number): api.ShownFace => ({
  ...f,
  tag,
  said: true,
  score: 0,
  sure: false,
  like: 0,
});

/** Picture first, then the face's number: the order of a person's confirmed faces. */
const byPlace = (a: api.ShownFace, b: api.ShownFace): number => a.file.id - b.file.id || a.number - b.number;

/** A part without the faces of the keys, its total less those it held. */
export function partWithout(part: parts.Part, gone: ReadonlySet<string>): parts.Part {
  const faces = part.faces.filter((f) => !gone.has(parts.keyOf(f)));
  if (faces.length === part.faces.length) return part;
  return { ...part, faces, total: Math.max(0, part.total - (part.faces.length - faces.length)) };
}

/**
 * A person's Confirmed with faces said Yes for: each joins in its place, unless it falls past the faces read
 * (Show more brings it), and a face of the same photo the person's pick took without an answer leaves.
 */
export function confirmedWith(part: parts.Part, yes: readonly api.ShownFace[]): parts.Part {
  const files = new Set(yes.map((f) => f.file.id));
  const kept = part.faces.filter((f) => f.said || !files.has(f.file.id));
  const whole = part.faces.length >= part.total;
  const last = part.faces[part.faces.length - 1];
  const joining = yes
    .map((f) => asConfirmed(f, part.set.tag))
    .filter((f) => whole || (last !== undefined && byPlace(f, last) < 0));
  const faces = [...kept, ...joining].sort(byPlace);
  return { ...part, faces, total: part.total - (part.faces.length - kept.length) + yes.length };
}

/** The parts after a move: the faces leave where they were; a Yes joins the person's Confirmed shown. */
export function partsAfter(list: readonly parts.Part[], move: Move): parts.Part[] {
  const gone = new Set(move.faces.map(parts.keyOf));
  return list.map((p) => {
    const without = partWithout(p, gone);
    const joins = move.said === "yes" && p.key === "confirmed" && p.set.tag === move.tag;
    return joins ? confirmedWith(without, move.faces) : without;
  });
}

/** A person's row after a move of faces from the set shown: Suggested or Confirmed less, Confirmed more for a Yes. */
function personAfter(p: api.FacePerson, move: Move, from: parts.PartKey | undefined, shown: number): api.FacePerson {
  const n = move.faces.length;
  let { faces, waiting } = p;
  if (p.tag === shown && from === "suggested") waiting -= n;
  if (p.tag === shown && from === "confirmed") faces -= n;
  if (p.tag === move.tag && move.said !== "no") faces += n;
  return { ...p, faces: Math.max(0, faces), waiting: Math.max(0, waiting) };
}

/** The group rows after faces of the group shown were named: its count less, and gone below a group's least. */
function groupsAfter(o: api.FacesOverview, group: api.FaceRef, n: number): Pick<api.FacesOverview, "groups" | "loose"> {
  const row = o.groups.find((g) => fv.sameFace(g.group, group));
  if (!row) return { groups: o.groups, loose: o.loose };
  const left = row.faces - n;
  if (left < GROUP_LEAST) return { groups: o.groups.filter((g) => g !== row), loose: o.loose + Math.max(0, left) };
  return { groups: o.groups.map((g) => (g === row ? { ...g, faces: left } : g)), loose: o.loose };
}

/** The list after a move of faces from a part of the set shown. */
export function overviewAfter(o: api.FacesOverview, move: Move, from: parts.Part | undefined): api.FacesOverview {
  const set = from?.set;
  const shown = set?.tag ?? 0;
  const people = o.people.map((p) => personAfter(p, move, from?.key, shown));
  const waiting = from?.key === "suggested" ? Math.max(0, o.waiting - move.faces.length) : o.waiting;
  const named = move.said === "name" && set?.kind === "group";
  return { ...o, people, waiting, ...(named ? groupsAfter(o, set.group, move.faces.length) : {}) };
}

// ---- running a move ----

/** How many moves were made: a failed call puts back what it showed only while no other came after it. */
let moves = 0;

/** What the page shows now. */
const shownNow = (): Shown => ({
  overview: fv.overview.value,
  parts: parts.parts.value,
  chosen: parts.chosen.value,
  ticks: parts.ticks.value,
  cursor: parts.cursor.value,
  count: fv.count.value,
});

/** What the page showed comes back. */
function putBack(was: Shown): void {
  batch(() => {
    fv.overview.value = was.overview;
    fv.count.value = was.count;
    parts.chosen.value = was.chosen;
    parts.parts.value = was.parts;
    parts.ticks.value = was.ticks;
    parts.cursor.value = was.cursor;
  });
  parts.readPhoto(true);
}

/** The move shown: the faces where the answer puts them, the ticks of those that left gone, the cursor kept where it can be. */
function show(move: Move, from: parts.Part | undefined): void {
  const list = parts.parts.value;
  const o = fv.overview.value;
  if (!list) return;
  const next = partsAfter(list, move);
  const gone = new Set(move.faces.map(parts.keyOf));
  const total = parts.allOf(next).length;
  batch(() => {
    parts.parts.value = next;
    parts.ticks.value = new Set([...parts.ticks.value].filter((k) => !gone.has(k)));
    parts.cursor.value = total === 0 ? -1 : Math.min(Math.max(parts.cursor.value, 0), total - 1);
    if (o) {
      fv.overview.value = overviewAfter(o, move, from);
      fv.count.value = fv.overview.value.groups.length;
    }
  });
  parts.readPhoto();
}

/**
 * Runs an answer with its move shown at once. The call returns the person the faces went to (the tag made by
 * a name); then only the rows of the people it touched are read again, and a set the move emptied out of the
 * list gives way to the next. A failure puts back what was shown, or reads the list again when another answer
 * came meanwhile; the problem says why. Resolves to whether it worked.
 */
export async function answerShown(
  move: Move,
  from: parts.Part | undefined,
  call: () => Promise<number>,
): Promise<boolean> {
  const was = shownNow();
  const mine = ++moves;
  show(move, from);
  let tag = 0;
  const done = await attempt(async () => {
    tag = await call();
  });
  if (!done) {
    if (mine === moves) putBack(was);
    else await fv.load();
    return false;
  }
  await fv.afterAnswer([from?.set.tag ?? 0, tag].filter((t) => t > 0));
  return true;
}
