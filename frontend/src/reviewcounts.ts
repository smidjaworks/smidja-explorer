// The review counts as the screen shows them (ADR 0051 §4): Go's, as of a
// write of the library, less what the screen answered since that Go has not
// counted yet. An answer lowers its kind and the total at once, by what it
// answered; how many files wait follows Go's recount. A count from Go as of
// the answer's write or later ends the screen's own number, and an older
// one does not put the old number back.

import type { ReviewCounts, ReviewKind } from "./api";

/** What an answer took away: so many of a kind and, of new names, so many that came with a site. */
export interface Lowering {
  /** The library's write sequence of the answer. */
  seq: number;
  kind: ReviewKind;
  by: number;
  fromSites: number;
}

/** Go's counts, the sequence they are as of, and the answers they do not count yet. */
export interface Held {
  served: ReviewCounts;
  asOf: number;
  own: readonly Lowering[];
}

/** Takes counts from Go; counts older than those held are left. */
export function took(h: Held, served: ReviewCounts, asOf: number): Held {
  if (asOf < h.asOf) return h;
  return { served, asOf, own: h.own.filter((l) => l.seq > asOf) };
}

/** Adds an answer; one the counts held already count changes nothing. */
export function answered(h: Held, l: Lowering): Held {
  if (l.seq <= h.asOf || l.by <= 0) return h;
  return { ...h, own: [...h.own, l] };
}

/** The field of the counts a kind lowers. */
const fieldOf = {
  suggested: "suggested",
  unsure: "unsure",
  conflict: "conflicts",
  unresolved: "newNames",
  recheck: "recheck",
} as const satisfies Record<ReviewKind, keyof ReviewCounts>;

/** The counts the screen shows: Go's, less the answers Go does not count yet; none goes below zero. */
export function shown(h: Held): ReviewCounts {
  const out = { ...h.served };
  for (const l of h.own) {
    const field = fieldOf[l.kind];
    const less = Math.min(out[field], l.by);
    out[field] -= less;
    out.total = Math.max(0, out.total - less);
    if (l.kind === "unresolved") out.newNamesFromSites = Math.max(0, out.newNamesFromSites - l.fromSites);
  }
  return out;
}
