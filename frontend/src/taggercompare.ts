// The comparison of the taggers (board 47): offered once enough files have
// answers (Q2), it reads a sample with both and checks their tags against
// the answers. The comparison itself waits for the owner's answers; this
// holds what the screen shows until then: no report yet, or not enough
// answers to compare.

import { signal } from "@preact/signals";
import type { Model } from "./api";
import { TAGGER, installed } from "./modelrows";

/** The files with answers a comparison needs (Q2). */
export const MIN_ANSWERED = 200;

/** The files with confirmed or rejected tags; null while not known. */
export const answered = signal<number | null>(null);

/** What the screen shows. */
export type CompareState = { kind: "none" } | { kind: "few"; answered: number };

/** No report yet, or too few answers to make one. */
export function stateOf(count: number | null): CompareState {
  return count !== null && count < MIN_ANSWERED ? { kind: "few", answered: count } : { kind: "none" };
}

/** The two taggers compared: the active one, and the other installed (or offered) for the role. */
export function pairOf(list: readonly Model[]): { active: Model | undefined; other: Model | undefined } {
  const taggers = list.filter((m) => m.kind === "model" && m.roles.includes(TAGGER));
  const active = taggers.find((m) => m.active.includes(TAGGER));
  const others = taggers.filter((m) => m !== active);
  return { active, other: others.find(installed) ?? others[0] };
}
