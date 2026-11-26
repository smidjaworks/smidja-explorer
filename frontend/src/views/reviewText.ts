// What the review screen writes about a group, an item and its evidence
// (board 4), from the codes Go sends: the producer of a piece of evidence,
// the kind of an item, the confidence as a percentage.

import type { Candidate, Evidence, ReviewEntry, ReviewGroup, ReviewKind } from "../api";
import { formatChoices, formatList, formatPercent, t, textFor } from "../i18n";
import { groupName } from "../review";
import { tagById } from "../tagging";
import { kindName } from "./TagField";

/** Where a piece of evidence was found: "Sidecar .txt", "Keyword in the file", "File name". */
export function evidenceLabel(e: Evidence): string {
  if (e.producer === "sidecar")
    return e.format ? t("review.from.sidecar", { format: e.format }) : t("review.from.sidecar.plain");
  return (
    textFor(`review.from.${e.producer}.${e.from}`) ?? textFor(`review.from.${e.producer}`) ?? t("review.from.other")
  );
}

/** Where a candidate was found, each place once. */
export const foundFrom = (c: Candidate | undefined): string =>
  formatList([...new Set((c?.evidence ?? []).map(evidenceLabel))]);

/** A tag by its ID, by name. */
export const tagName = (id: number): string => tagById(id)?.name ?? "";

/** The kind of an item, in a word: Suggested, Not sure, Conflict, New name. */
export function entryKind(kind: ReviewKind): string {
  if (kind === "suggested") return t("review.entry.suggested");
  if (kind === "unsure") return t("review.entry.unsure");
  return kind === "conflict" ? t("review.entry.conflict") : t("review.entry.unresolved");
}

/** What an item on a file is about: its tag, "Artist: alpha or beta", or "Artist: x" for a new name. */
export function entryName(e: ReviewEntry): string {
  if (e.kind === "unresolved") return t("review.entry.typed", { kind: kindName(e.type), name: e.name });
  const names = e.candidates.map((c) => tagName(c.tag)).filter((n) => n !== "");
  if (e.kind === "conflict") return t("review.entry.typed", { kind: kindName(e.type), name: formatChoices(names) });
  return names[0] ?? e.key;
}

/** The kind of a group's tag, and its series when it is a character that has one. */
export function groupMeta(g: ReviewGroup): string {
  const tag = tagById(g.tags[0] ?? 0);
  const series = tag && tag.parent !== 0 ? tagName(tag.parent) : "";
  const kind = kindName(tag?.type ?? g.type);
  return series ? t("review.meta.series", { kind, series }) : kind;
}

/** The line under a tag's heading: on how many files, and how sure, from the least to the most. */
export function groupBody(g: ReviewGroup, scores: readonly number[]): string {
  if (scores.length === 0) return "";
  const count = scores.length;
  const from = formatPercent(scores.reduce((a, b) => Math.min(a, b)));
  const to = formatPercent(scores.reduce((a, b) => Math.max(a, b)));
  const unsure = g.kind === "unsure";
  if (from === to) return t(unsure ? "review.body.unsureAt" : "review.body.suggestedAt", { count, score: from });
  return t(unsure ? "review.body.unsure" : "review.body.suggested", { count, from, to });
}

/** The title of a conflict: "Artist: alpha or beta?". */
export const conflictTitle = (g: ReviewGroup): string =>
  t("review.conflict.title", { kind: kindName(g.type), names: groupName(g) });
