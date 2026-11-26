// The owner's answers in the review screen (board 4, ADR 0045 §7). Confirm
// and Reject act on the ticked files of the group in ONE call, however many
// there are; a conflict is answered for every file of its group, also in
// one call. Until undo (phase 3b), an answer of more than 100 files is asked
// first, Cancel the default. A new name is made a tag, mapped to a tag, or
// ignored. After each answer the screen is read again (ADR 0019) and a toast
// says what was done.

import { signal } from "@preact/signals";
import * as api from "./api";
import { say } from "./notice";
import * as review from "./review";
import * as s from "./state";
import { readVocabulary } from "./tagging";

/** An answer of more files than this is asked first. */
export const ASK_OVER = 100;

/** An answer on files: confirm or reject a tag, or pick one of a conflict's candidates (0: Neither). */
export interface Answer {
  act: "confirm" | "reject" | "pick";
  files: readonly number[];
  /** The tag confirmed or rejected, or the candidate picked. */
  tag: number;
  /** The conflict's key. */
  key: string;
  /** What the group is called, for the question and the toast. */
  name: string;
}

/** The answer waiting for the owner's yes; null while none is asked. */
export const asking = signal<Answer | null>(null);

/** Runs a call, then reads the screen and the counts again; a refusal shows as the problem. */
async function settle(call: () => Promise<unknown>): Promise<boolean> {
  let done = true;
  try {
    await call();
  } catch (err) {
    s.complain(err);
    done = false;
  }
  await Promise.all([review.load(), review.recount()]);
  return done;
}

/** The one call of an answer, for all its files. */
function callOf(a: Answer): Promise<void> {
  if (a.act === "pick") return api.pickTag(a.files, a.key, a.tag);
  return a.act === "confirm" ? api.confirmTag(a.files, a.tag) : api.rejectTag(a.files, a.tag);
}

/** Whether the toast says confirmed: a confirm, or a candidate picked; Reject and Neither say rejected. */
const confirms = (a: Answer): boolean => a.act === "confirm" || (a.act === "pick" && a.tag !== 0);

/** Sends one answer, then the toast. */
async function send(a: Answer): Promise<void> {
  if (!(await settle(() => callOf(a)))) return;
  say({ kind: confirms(a) ? "confirmedTag" : "rejectedTag", name: a.name, count: a.files.length });
}

/** Sends an answer, or asks first when it is of more than ASK_OVER files. */
export function answer(a: Answer): Promise<void> {
  if (a.files.length === 0) return Promise.resolve();
  if (a.files.length > ASK_OVER) {
    asking.value = a;
    return Promise.resolve();
  }
  return send(a);
}

/** The question was answered no. */
export function cancel(): void {
  asking.value = null;
}

/** The question was answered yes. */
export function confirmAsked(): Promise<void> {
  const a = asking.value;
  asking.value = null;
  return a ? send(a) : Promise.resolve();
}

/** The tag of the group shown, for a suggestion or an unsure item. */
function groupTag(): api.ReviewGroup | undefined {
  const g = review.current();
  return g && (g.kind === "suggested" || g.kind === "unsure") && g.tags[0] !== undefined ? g : undefined;
}

/** Confirms (A) or rejects (R) the group's tag on its ticked files. */
export function onTicked(act: "confirm" | "reject"): Promise<void> {
  const g = groupTag();
  if (!g) return Promise.resolve();
  return answer({ act, files: review.tickedFiles(), tag: g.tags[0] ?? 0, key: g.key, name: review.groupName(g) });
}

/** Answers the conflict shown for every file of its group: the tag picked, or 0 for Neither. */
export function pick(tag: number, name: string): Promise<void> {
  const g = review.current();
  if (!g || g.kind !== "conflict") return Promise.resolve();
  return answer({ act: "pick", files: review.fileIds(), tag, key: g.key, name });
}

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
  if (tags.length > 0) await settle(() => api.confirmFile(r.file, tags));
}

// ---- new names ----

/** Makes a tag of the new name shown, with the name and kind settled on. */
export async function createTag(name: string, kind: api.TagKind): Promise<void> {
  const g = review.current();
  if (!g || g.kind !== "unresolved") return;
  await created(() => api.createTags([{ key: g.key, name, kind }]));
}

/** Makes a tag of each new name picked, as found and of its kind. */
export async function createPicked(kindOf: (type: string) => api.TagKind): Promise<void> {
  const names = review.pickedGroups().map((g) => ({ key: g.key, name: g.name, kind: kindOf(g.type) }));
  if (names.length > 0) await created(() => api.createTags(names));
}

/** Makes the new name shown another name of a tag. */
export async function mapTo(tag: api.Tag): Promise<void> {
  const g = review.current();
  if (!g || g.kind !== "unresolved") return;
  await created(() => api.mapName(g.key, tag.id));
}

/** Ignores the new names picked, or the one shown: they are not offered again. */
export async function notATag(): Promise<void> {
  const keys = review.pickedGroups().map((g) => g.key);
  if (keys.length > 0) await settle(() => api.notATag(keys));
}

/** Changes the vocabulary, then reads it again with the screen. */
async function created(call: () => Promise<unknown>): Promise<void> {
  if (await settle(call)) await readVocabulary();
}
