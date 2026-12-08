// The owner's answers in the review screen (board 4, ADR 0045 §7). Confirm
// and Reject act on the ticked files of the group in ONE call, however many
// there are; a conflict's buttons answer every file of its group, also in
// one call, but its keys only the ticked files. Nothing is asked first, however many files: every answer is one
// step of undo, and its toast has Undo (ADR 0046 §9). A new name is made a
// tag, mapped to a tag, or ignored. After each answer the screen is read
// again (ADR 0019) and a toast says what was done; the counts are lowered at
// once by what was answered, until Go's recount is as of it (ADR 0051 §4).

import * as api from "./api";
import { say } from "./notice";
import * as review from "./review";
import * as problem from "./problem";
import { kindOf } from "./kinds";
import { pairOffer } from "./newname";
import { shownTagName } from "./shipped";
import { normal, readVocabulary, tagById, vocabulary } from "./tagging";

/** An answer on files: confirm or reject a tag, or pick one of a conflict's candidates (0: Neither). */
export interface Answer {
  act: "confirm" | "reject" | "pick";
  /** The kind of the group answered: its count is lowered by the files. */
  kind: api.ReviewKind;
  files: readonly number[];
  /** The tag confirmed or rejected, or the candidate picked. */
  tag: number;
  /** The conflict's key. */
  key: string;
  /** What the group is called, for the toast. */
  name: string;
  /** The files of the group left open after it, when it answers only some (a conflict's ticked files, board 152). */
  left?: number;
}

/** What an answer takes off the counts: so many of a kind and, of new names, so many that came with a site. */
interface Lowers {
  kind: api.ReviewKind;
  by: number;
  fromSites?: number;
}

/** Runs a call that returns its write's sequence, lowers the counts by what it answered, then reads the screen and the counts again; a refusal shows as the problem. */
async function settle(call: () => Promise<number>, lowers: Lowers): Promise<boolean> {
  const done = await problem.attempt(async () => {
    review.answered(await call(), lowers.kind, lowers.by, lowers.fromSites ?? 0);
  });
  await review.afterAnswer();
  return done;
}

/** The one call of an answer, for all its files. */
function callOf(a: Answer): Promise<number> {
  if (a.act === "pick") return api.pickTag(a.files, a.key, a.tag);
  return a.act === "confirm" ? api.confirmTag(a.files, a.tag) : api.rejectTag(a.files, a.tag);
}

/** Whether the toast says confirmed: a confirm, or a candidate picked; Reject and Neither say rejected. */
const confirms = (a: Answer): boolean => a.act === "confirm" || (a.act === "pick" && a.tag !== 0);

/** Sends one answer, then the toast. Says whether Go took it. */
async function send(a: Answer): Promise<boolean> {
  if (!(await settle(() => callOf(a), { kind: a.kind, by: a.files.length }))) return false;
  const kind = confirms(a) ? "confirmedTag" : "rejectedTag";
  say({ kind, name: a.name, count: a.files.length, ...(a.left ? { left: a.left } : {}) });
  return true;
}

/** Sends an answer at once, however many files; the toast has Undo. */
export async function answer(a: Answer): Promise<void> {
  if (a.files.length > 0) await send(a);
}

/** Sends an answer and says whether Go took it: the viewer from Review says so on the picture (board 181). */
export const answered = (a: Answer): Promise<boolean> => (a.files.length === 0 ? Promise.resolve(false) : send(a));

/** The tag of the group shown, for a suggestion or an unsure item. */
function groupTag(): api.ReviewGroup | undefined {
  const g = review.current();
  return g && (g.kind === "suggested" || g.kind === "unsure") && g.tags[0] !== undefined ? g : undefined;
}

/** Confirms (A) or rejects (R) the group's tag on its ticked files. */
export function onTicked(act: "confirm" | "reject"): Promise<void> {
  const g = groupTag();
  if (!g) return Promise.resolve();
  const files = review.tickedFiles();
  return answer({ act, kind: g.kind, files, tag: g.tags[0] ?? 0, key: g.key, name: review.groupName(g) });
}

/** Answers the conflict shown: the tag picked, or 0 for Neither; for its ticked files when any is ticked, else for every file of the group (board 152). */
export function pick(tag: number, name: string): Promise<void> {
  const g = review.current();
  if (!g || g.kind !== "conflict") return Promise.resolve();
  const all = review.fileIds();
  const ticked = review.tickedFiles();
  const files = ticked.length > 0 ? ticked : all;
  const left = all.length - files.length;
  return answer({ act: "pick", kind: "conflict", files, tag, key: g.key, name, ...(left > 0 ? { left } : {}) });
}

/** Answers the conflict shown with its first candidate (1) or its second (2) for its ticked files. A key never answers the whole group, as its buttons may: with nothing ticked it says to tick first. */
export function pickNth(at: number): Promise<void> {
  const g = review.current();
  const tag = g?.kind === "conflict" ? g.tags[at] : undefined;
  if (tag === undefined) return Promise.resolve();
  if (review.tickedFiles().length === 0) return tickFirst();
  return pick(tag, candidateName(tag));
}

/** A key that answers the ticked files, pressed with none ticked: the toast says how to tick. */
function tickFirst(): Promise<void> {
  say({ kind: "hint", hint: "tickFirst" });
  return Promise.resolve();
}

/** A (confirm) or R (reject): the group's tag on its ticked files, or with none ticked, the toast that says how to tick. */
export function keyTicked(act: "confirm" | "reject"): Promise<void> {
  if (!groupTag()) return Promise.resolve();
  return review.tickedFiles().length === 0 ? tickFirst() : onTicked(act);
}

/** A candidate's name, as the conflict's buttons say it. */
export const candidateName = (tag: number): string => {
  const found = tagById(tag);
  return found ? shownTagName(found) : "";
};

/** The tags suggested on a file, leaving Not sure items out. */
export const suggestedTags = (entries: readonly api.ReviewEntry[]): number[] =>
  entries
    .filter((e) => e.kind === "suggested")
    .map((e) => e.candidates[0]?.tag ?? 0)
    .filter((tag) => tag !== 0);

/** Confirms every suggestion on the file under the cursor, in one call. */
export async function confirmFile(): Promise<void> {
  const r = review.fileReview.value;
  if (!r) return;
  const tags = suggestedTags(r.entries);
  if (tags.length > 0) await settle(() => api.confirmFile(r.file, tags), { kind: "suggested", by: tags.length });
}

// ---- new names (ADR 0049 §3, §9) ----

/** The new name shown, when the group shown is one. */
function newName(): api.ReviewGroup | undefined {
  const g = review.current();
  return g && g.kind === "unresolved" ? g : undefined;
}

/** The series of these names, each the library's series of that name or a new one (Q2: made with the character). */
async function seriesIds(names: readonly string[]): Promise<number[]> {
  const out: number[] = [];
  for (const name of names) {
    const there = vocabulary.value.find((t) => t.type === "series" && normal(t.name) === normal(name));
    out.push(there ? there.id : (await api.addNewTag([], `series:${name}`)).id);
  }
  return out;
}

/** What "Create the tag" makes: the name and kind settled on, the key kept as its other name or not, a character's series by name. */
export interface Draft {
  name: string;
  kind: api.TagKind;
  keepKey: boolean;
  series: readonly string[];
}

/** Makes a tag of the new name shown; Go refuses a name a tag of the kind has (the panel says so before). */
export async function createTag(d: Draft): Promise<void> {
  const g = newName();
  if (!g) return;
  let made: api.Tag | undefined;
  const call = async (): Promise<number> => {
    const series = d.kind === "character" ? await seriesIds(d.series) : [];
    [made] = await api.createTags([{ key: g.key, name: d.name, kind: d.kind, keepKey: d.keepKey, series }]);
    return api.reviewSeq();
  };
  if (await created(call, namesOf([g]))) await offerPair(g, made);
}

/** "Create xyz as an artist": the refusal's answer, the name as found and of the kind its source stated. */
export function createAsStated(): Promise<void> {
  const g = newName();
  if (!g) return Promise.resolve();
  return createTag({ name: g.name, kind: kindOf(g.type), keepKey: false, series: [] });
}

/** Makes a tag of each new name picked, as found and of its kind. */
export async function createPicked(kindOfType: (type: string) => api.TagKind): Promise<void> {
  const picked = review.pickedGroups();
  const names = picked.map((g) => ({ key: g.key, name: g.name, kind: kindOfType(g.type) }));
  if (names.length > 0) await created(() => api.createTags(names).then(api.reviewSeq), namesOf(picked));
}

/** Makes the new name shown another name of a tag; a stated name is refused onto another kind. */
export async function mapTo(tag: api.Tag): Promise<void> {
  const g = newName();
  if (!g) return;
  if (await created(() => api.mapName(g.key, tag.id), namesOf([g]))) await offerPair(g, tag);
}

/** "Another name for…" a tag no one has yet (board 49): the tag of the kind and name is made and the name shown mapped to it, one step. */
export async function mapToNew(name: string, kind: api.TagKind): Promise<void> {
  const g = newName();
  if (!g) return;
  let made: api.Tag | undefined;
  const call = async (): Promise<number> => {
    made = await api.mapToNewTag(g.key, kind, name);
    return api.reviewSeq();
  };
  if (await created(call, namesOf([g]))) await offerPair(g, made);
}

/** After an answer: the translated name the shown one came with is offered for the same tag, while it waits as a new name. */
async function offerPair(g: api.ReviewGroup, tag: api.Tag | undefined): Promise<void> {
  pairOffer.value = null;
  if (!tag || g.pair === "") return;
  try {
    const files = await api.reviewGroupFiles("unresolved", g.pair);
    if (files.length > 0)
      pairOffer.value = { key: g.pair, name: g.pair, translation: g.name, tag, files: files.length };
  } catch {
    // nothing to offer
  }
}

/** "Another name too": the pair becomes another name of the tag answered. */
export async function answerPair(): Promise<void> {
  const offer = pairOffer.value;
  pairOffer.value = null;
  if (offer) await created(() => api.mapName(offer.key, offer.tag.id), { kind: "unresolved", by: 1 });
}

// ---- Check again (ADR 0049 §7) ----

/** Keeps the tag of the group shown on its ticked files, or takes it off them; the items go either way. */
export async function recheck(keep: boolean): Promise<void> {
  const g = review.current();
  const files = review.tickedFiles();
  if (!g || g.kind !== "recheck" || files.length === 0) return;
  await settle(() => api.recheck(files, g.tags[0] ?? 0, keep), { kind: "recheck", by: files.length });
}

/** Ignores the new names picked, or the one shown: they are not offered again. */
export async function notATag(): Promise<void> {
  const picked = review.pickedGroups();
  const keys = picked.map((g) => g.key);
  if (keys.length > 0) await settle(() => api.notATag(keys), namesOf(picked));
}

/** What answering these new names takes off the counts. */
const namesOf = (groups: readonly api.ReviewGroup[]): Lowers => ({
  kind: "unresolved",
  by: groups.length,
  fromSites: groups.filter((g) => g.site !== "").length,
});

/** Changes the vocabulary, then reads it again with the screen; whether it was done. */
async function created(call: () => Promise<number>, lowers: Lowers): Promise<boolean> {
  const done = await settle(call, lowers);
  if (done) await readVocabulary();
  return done;
}
