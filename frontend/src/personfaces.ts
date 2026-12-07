// A person tag in a list (board 146, section 6): for each tag recognised by
// face, one of the faces it is recognised by, drawn in place of the kind's
// icon, and how many pictures wait in Review for it, found by face. Read
// when the tags recognised by face change and when the scoring moves; the
// counts again when tags change.

import { effect, signal, untracked } from "@preact/signals";
import * as api from "./api";
import { people } from "./faces";
import { latest } from "./latest";
import { live } from "./live";
import * as review from "./review";
import { reviewGroup } from "./tabs";
import * as scoring from "./tagscoring";

/** How many tags' faces are read: a library has few people recognised by face. */
export const MOST = 200;

/** What waits in Review for a tag, found by face: the pictures suggested and those not sure. */
export interface Waiting {
  suggested: number;
  unsure: number;
}

/** One face of each tag recognised by face, by the tag's ID; a tag with no face yet is left out. */
export const faceOf = signal<ReadonlyMap<number, api.UsedFace>>(new Map());
/** What waits for each tag, by the tag's ID; a tag nothing waits for is left out. */
export const waiting = signal<ReadonlyMap<number, Waiting>>(new Map());

const faceReads = latest();
const countReads = latest();

/** The first face of each tag, read one tag after another. */
async function firstFaces(tags: readonly api.Tag[]): Promise<Map<number, api.UsedFace>> {
  const found = new Map<number, api.UsedFace>();
  for (const tag of tags.slice(0, MOST)) {
    const face = (await api.facesUsed(tag.id, 0, 1)).faces[0];
    if (face) found.set(tag.id, face);
  }
  return found;
}

/** Reads the faces of the tags recognised by face; nothing is asked while there is none. */
export function loadFaces(tags: readonly api.Tag[] = people()): Promise<void> {
  if (tags.length === 0) {
    faceReads.drop();
    faceOf.value = new Map();
    return Promise.resolve();
  }
  return faceReads.read(
    () => firstFaces(tags),
    (found) => (faceOf.value = found),
    () => undefined,
  );
}

const QUERY: api.ReviewQuery = { ...api.ALL_REVIEW, type: "person", from: "face" };

/** The groups of one kind found by face, as the files of each one's tag. */
async function countOf(kind: "suggested" | "unsure"): Promise<Map<number, number>> {
  const page = await api.reviewGroups(kind, 0, 500, QUERY);
  const counts = new Map<number, number>();
  for (const g of page.groups) {
    const tag = g.tags.length === 1 ? g.tags[0] : undefined;
    if (tag !== undefined) counts.set(tag, g.files);
  }
  return counts;
}

/** Both kinds joined by tag. */
async function counts(): Promise<Map<number, Waiting>> {
  const [suggested, unsure] = await Promise.all([countOf("suggested"), countOf("unsure")]);
  const joined = new Map<number, Waiting>();
  for (const tag of new Set([...suggested.keys(), ...unsure.keys()]))
    joined.set(tag, { suggested: suggested.get(tag) ?? 0, unsure: unsure.get(tag) ?? 0 });
  return joined;
}

/** Reads what waits in Review, found by face; nothing is asked while no tag is recognised by face. */
export function loadWaiting(tags: readonly api.Tag[] = people()): Promise<void> {
  if (tags.length === 0) {
    countReads.drop();
    waiting.value = new Map();
    return Promise.resolve();
  }
  return countReads.read(
    counts,
    (found) => (waiting.value = found),
    () => undefined,
  );
}

/** Reads both. */
export const load = (): Promise<void> => Promise.all([loadFaces(), loadWaiting()]).then(() => undefined);

/** How many pictures wait for a tag, found by face. */
export function waitingFor(tag: number): number {
  const w = waiting.value.get(tag);
  return w ? w.suggested + w.unsure : 0;
}

/** Opens Review on a tag's group with Found from set to the face model: the suggested first, the not sure when nothing is suggested. */
export function openWaiting(tag: number): void {
  const w = waiting.value.get(tag);
  review.tagList.filter("from", "face");
  reviewGroup(w && w.suggested === 0 && w.unsure > 0 ? "unsure" : "suggested", review.tagKey(tag));
}

/** Reads the faces and the counts when the tags recognised by face change and when the scoring moves. Returns the function that stops it. */
export function listen(): () => void {
  return effect(() => {
    const tags = people();
    void scoring.state.value;
    untracked(() => void Promise.all([loadFaces(tags), loadWaiting(tags)]));
  });
}

/** Tags of files changed (tags.changed): what waits in Review is counted again. */
export const tagsChanged = (): void => void loadWaiting();

// Kept up to date with Go (live.ts).
live("personfaces", { listen, after: ["modelwork"], onTags: tagsChanged });
