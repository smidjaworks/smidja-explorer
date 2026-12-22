// How each tag is scored (board 38, ADR 0044): not scored, from its
// description, or from its examples, with the rule's numbers for the tag
// chosen. Read with the tag manager and again when tags change; without an
// image similarity model there is nothing to show and the column is hidden.

import { signal } from "@preact/signals";
import * as api from "./api";
import { live } from "./live";

/** The scoring as read; null until read, or when it could not be. */
export const state = signal<api.TagScoringState | null>(null);

/** Reads the scoring again; a failure hides the column. */
export async function load(): Promise<void> {
  try {
    state.value = await api.tagScoring();
  } catch {
    state.value = null;
  }
}

/** Whether an image similarity model is in use: the column and "Find images for this tag" are shown. */
export const shown = (st: api.TagScoringState | null = state.value): boolean => Boolean(st?.embedder);

/** How a tag is scored, in a word. */
export type How = "none" | "description" | "trained" | "examples";

/** What the table and the panel say of a tag. */
export interface Scored {
  how: How;
  /** The rule as stored; undefined for a tag not scored. */
  rule: api.TagScoring | undefined;
  /** Confirmed files: the examples a rule was fitted on, or counted now for "2 of 5". */
  examples: number;
  /** How many confirmed files make a rule. */
  needed: number;
}

/** Whether a rule is made of words, a description's, ready made for the model or taught beforehand, and not of examples (ADR 0085). */
export const ofWords = (rule: string | undefined): boolean =>
  rule === "phrase" || rule === "ready" || rule === "trained";

/** The media that offer Balanced or Extra sure, where the app's trained scoring says what they are (board 263). */
const TWO_SCORES: readonly string[] = ["photo", "illustration"];

/** Whether a rule of the tag can ask both of the trained scores. */
export const hasTwoScores = (tag: api.Tag, st: api.TagScoringState | null = state.value): boolean =>
  tag.type === "medium" && TWO_SCORES.includes(tag.name) && st?.tags.find((r) => r.tag === tag.id)?.rule === "trained";

/** The rules learned from the owner's examples. */
const OF_EXAMPLES: readonly string[] = ["centroid", "linear", "taught"];

/** How a tag with these confirmed files and this description is scored. */
export function scoredOf(tag: api.Tag, st: api.TagScoringState | null = state.value): Scored {
  const rule = st?.tags.find((r) => r.tag === tag.id);
  const needed = st?.minExamples ?? 5;
  if (rule && OF_EXAMPLES.includes(rule.rule)) return { how: "examples", rule, examples: rule.positives, needed };
  if (rule?.rule === "trained") return { how: "trained", rule, examples: tag.count, needed };
  if (ofWords(rule?.rule) || tag.description.trim() !== "")
    return { how: "description", rule, examples: tag.count, needed };
  return { how: "none", rule, examples: tag.count, needed };
}

/** The order of the column: not scored first, as the tags that need examples, then by description, then by examples, fewest first. */
export function sortKey(sc: Scored): number {
  if (sc.how === "none") return sc.examples;
  if (sc.how === "description" || sc.how === "trained") return 1_000_000 + sc.examples;
  return 2_000_000 + sc.examples;
}

// Kept up to date with Go (live.ts).
live("tagscoring", { listen: () => void load(), readAgain: () => void load() });
