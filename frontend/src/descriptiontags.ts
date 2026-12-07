// The tags and the descriptions side by side (board 111): "Tags like this
// sentence" over a search by meaning, and "Tags it suggests" beside the
// chosen description, with the words that matched marked in it (D10, D12).

import { signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { attempt } from "./problem";

/** The tags whose descriptions read most like the sentence searched by meaning; none while words are searched. */
export const like = signal<readonly api.TagLike[]>([]);
/** The tags the chosen description suggests, and the words that matched; null until read. */
export const suggested = signal<{ file: number; tags: api.DescriptionTags } | null>(null);

const likeReads = latest();
const suggestedReads = latest();

/** Reads the tags like the sentence; none for words or an empty sentence. A failure leaves none. */
export function readLike(sentence: string, byMeaning: boolean): Promise<void> {
  if (!byMeaning || sentence.trim() === "") {
    likeReads.drop();
    like.value = [];
    return Promise.resolve();
  }
  return likeReads.read(
    () => api.likeTags(sentence),
    (tags) => (like.value = tags),
    () => (like.value = []),
  );
}

/** Reads the tags the file's description suggests; 0 for none. A failure leaves none. */
export function readSuggested(file: number): Promise<void> {
  if (file === 0) {
    suggestedReads.drop();
    suggested.value = null;
    return Promise.resolve();
  }
  return suggestedReads.read(
    () => api.suggestedTags(file),
    (tags) => (suggested.value = { file, tags }),
    () => (suggested.value = null),
  );
}

/** The trust of one signal of the descriptions, as the merge gives it (Go's merge rules: rank 6, 0.5). */
const TRUST = 0.5;
/** The rank's cap the descriptions' signals share (Go's merge caps: 60%). */
const CAP = 0.6;

/** What the merge makes of a tag a description suggests: one signal its trust times its score, both together their noisy-OR, at most the rank's cap. */
export function shareOf(like: api.TagLike): number {
  const one = TRUST * like.score;
  const words = TRUST;
  return Math.min(CAP, like.by === "both" ? 1 - (1 - one) * (1 - words) : one);
}

/** Leaves a tag answered out of the side's tags at once. */
export function drop(tag: number): void {
  const now = suggested.value;
  if (now) suggested.value = { ...now, tags: { ...now.tags, tags: now.tags.tags.filter((l) => l.tag !== tag) } };
}

/** Confirms or rejects a suggested tag on the file; once Go has it, the tag leaves the side at once and the file's tags are read again. A refusal shows as the window's problem. */
export async function answer(file: number, tag: number, yes: boolean): Promise<void> {
  if (!(await attempt(() => (yes ? api.confirmTag([file], tag) : api.rejectTag([file], tag))))) return;
  drop(tag);
  await readSuggested(file);
}
