// The comparison of the taggers (board 47): offered once enough files have
// answers (Q2), it reads a sample with both and checks their tags against
// the answers, per kind. The comparison itself waits for the owner's
// answers; this holds what the screen shows until then: no report yet, or
// how many files have answers of the 200 it needs.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { Model } from "./api";
import { TAGGER, installed } from "./modelrows";

/** The files with answers a kind needs before it is compared (Q2). */
export const MIN_ANSWERED = 200;

/** The kinds of tag the report gives (ADR 0047 §3). */
export const KINDS = ["general", "character"] as const;

/** The files with answers in the kind that has most; null while not known. */
export const answered = signal<number | null>(null);
/** Why the count could not be read; null when it was. */
export const failed = signal<api.ApiError | null>(null);

/** The count a comparison waits on: the kind with the most answered files, since each kind is reported alone. */
export function answeredOf(byType: Readonly<Record<string, number>>): number {
  return Math.max(0, ...KINDS.map((k) => byType[k] ?? 0));
}

/** Reads how many files have answers. */
export async function load(): Promise<void> {
  if (await api.failInto(failed, async () => (answered.value = answeredOf(await api.answeredFiles())))) {
    failed.value = null;
  }
}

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
