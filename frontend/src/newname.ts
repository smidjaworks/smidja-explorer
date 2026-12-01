// The New name panel of the review screen (board 4, ADR 0049 §3, §9): what
// it shows before any click. "Create the tag" never takes an existing tag:
// a name a tag of that kind has turns the button into "Another name for
// Shenhe (character)?". The name as found is kept as another name only
// when ticked, ticked at first when its key differs and the kind is the
// stated one or a guess. "Another name for…" lists the name's kind first
// and never crosses a stated kind. Pure but for the pair offered after an
// answer (pixiv's translated pair), which the answers set.

import { signal } from "@preact/signals";
import type * as api from "./api";
import { sameFamily } from "./kinds";
import { normal } from "./tagging";

/** An other name's key, as Go keeps it: lower case, no leading '#', spaces for '_', one space between words. */
export const aliasKey = (text: string): string => normal(text.replace(/^\s*#/, "").replace(/_/g, " "));

/** The tag of that kind that has the name already: then nothing is created, and the panel offers another name for it. */
export function takenBy(name: string, kind: api.TagKind, vocabulary: readonly api.Tag[]): api.Tag | undefined {
  const want = normal(name);
  if (want === "") return undefined;
  return vocabulary.find((t) => t.type === kind && normal(t.name) === want);
}

/** Whether "Keep … as another name" can be ticked: the key differs from the name, and the kind is the stated one or a guess. */
export function keepAllowed(g: api.ReviewGroup, name: string, kind: api.TagKind): boolean {
  if (aliasKey(name) === aliasKey(g.key)) return false;
  return g.kindSource === "guessed" || (g.kindSource === "stated" && sameFamily(g.type, kind));
}

/** Whether "Another name for" the tag is refused: the name's kind is stated, and the tag is of another family. */
export const mapRefused = (g: api.ReviewGroup, tag: api.Tag): boolean =>
  g.kindSource === "stated" && !sameFamily(g.type, tag.type);

/** The series a guess of the rule name_series read from the name: the text in its last brackets. */
export function bracketed(name: string): string {
  const m = /\(([^()]+)\)\s*$/.exec(name);
  return m?.[1]?.trim() ?? "";
}

/** The series proposed with a new character, by name, each once. */
export const proposedSeries = (g: api.ReviewGroup): string[] => [
  ...new Set((g.series ?? []).map((s) => s.trim()).filter((s) => s !== "")),
];

/** The translated name offered after an answer: its key, the tag answered, and on how many files it came. */
export interface PairOffer {
  key: string;
  name: string;
  /** The name just answered, of which it is the translation. */
  translation: string;
  tag: api.Tag;
  files: number;
}

/** The pair offered on the panel after an answer; null when none is. */
export const pairOffer = signal<PairOffer | null>(null);
