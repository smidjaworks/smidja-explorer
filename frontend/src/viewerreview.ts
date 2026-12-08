// Answers from the look-only viewer opened from Review (board 181, C7):
// Confirm and Reject (A and R) on a suggestion or a Not sure item, It is …
// (1 and 2) on a conflict, each for the picture shown only, through
// Review's own call for one file, one step of undo. The group is kept as
// the viewer opened on it, so an answer never goes to another group read
// under it; what was said shows on the picture until Undo puts the file
// back in the group. New names and Check again stay read only.

import { batch, signal } from "@preact/signals";
import type * as api from "./api";
import { commandFor, type KeyPress } from "./keymap";
import * as review from "./review";
import * as answers from "./reviewAnswers";

/** What the viewer may answer on its group: the group's tag, one of a conflict's two candidates, or nothing. */
export type Answers = "tag" | "pick" | "none";

/** What was said on a picture: confirmed (a candidate picked too) or rejected, and the name it was said of. */
export interface Said {
  said: "confirmed" | "rejected";
  name: string;
}

/** The group the viewer was opened on, kept while it is open; null while it is not open from Review. */
export const group = signal<api.ReviewGroup | null>(null);

/** What was said on each picture shown, by file. */
export const said = signal<ReadonlyMap<number, Said>>(new Map());

/** The viewer opens from Review on this group: nothing is said yet. */
export function begin(g: api.ReviewGroup): void {
  batch(() => {
    group.value = g;
    said.value = new Map();
  });
}

/** The viewer closed: nothing is kept. */
export function end(): void {
  batch(() => {
    group.value = null;
    said.value = new Map();
  });
}

/** A conflict's candidate as its button names it. */
export const candidate = (tag: number): string => answers.candidateName(tag);

/** What a group's answers in the viewer are, by its kind. */
export function answersOf(g: api.ReviewGroup): Answers {
  if ((g.kind === "suggested" || g.kind === "unsure") && g.tags[0] !== undefined) return "tag";
  return g.kind === "conflict" && g.tags.length >= 2 ? "pick" : "none";
}

/** Whether Review's group shown still has the file: an answer takes it out, Undo puts it back. */
const inGroup = (file: number): boolean =>
  review.current()?.key === group.value?.key && review.fileIds().includes(file);

/** What was said on the file and stands; undefined before an answer and once Undo put the file back. */
export function saidOn(file: number): Said | undefined {
  const s = said.value.get(file);
  return s !== undefined && !inGroup(file) ? s : undefined;
}

/** Records what was said on a file. */
function mark(file: number, s: Said): void {
  said.value = new Map(said.value).set(file, s);
}

/** Confirm (A) or Reject (R) the group's tag on the picture shown only. */
export async function answerShown(file: number, act: "confirm" | "reject"): Promise<void> {
  const g = group.value;
  if (!g || answersOf(g) !== "tag" || saidOn(file)) return;
  const name = review.groupName(g);
  const a: answers.Answer = { act, kind: g.kind, files: [file], tag: g.tags[0] ?? 0, key: g.key, name };
  if (await answers.answered(a)) mark(file, { said: act === "confirm" ? "confirmed" : "rejected", name });
}

/** It is … (1 or 2): the conflict's first or second candidate on the picture shown only. */
export async function pickShown(file: number, at: number): Promise<void> {
  const g = group.value;
  const tag = g && answersOf(g) === "pick" ? g.tags[at] : undefined;
  if (!g || tag === undefined || saidOn(file)) return;
  const name = answers.candidateName(tag);
  const a: answers.Answer = { act: "pick", kind: "conflict", files: [file], tag, key: g.key, name };
  if (await answers.answered(a)) mark(file, { said: "confirmed", name });
}

/** A key of Review's (A, R, 1, 2) pressed in the viewer from Review: answers the picture shown. Says whether the key was one; the others stay the viewer's. */
export function keyAnswer(file: number, press: KeyPress): boolean {
  const g = group.value;
  if (!g || review.current() === undefined) return false;
  const command = commandFor("review", press);
  const how = answersOf(g);
  if (how === "tag" && (command === "confirm" || command === "reject")) {
    void answerShown(file, command);
    return true;
  }
  if (how === "pick" && (command === "pickFirst" || command === "pickSecond")) {
    void pickShown(file, command === "pickFirst" ? 0 : 1);
    return true;
  }
  return false;
}
