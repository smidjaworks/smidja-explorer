// What the review screen writes about a group, an item and its evidence
// (board 4), from the codes Go sends: the producer of a piece of evidence,
// the kind of an item, the confidence as a percentage.

import type { Candidate, EntryKind, Evidence, ReviewEntry, ReviewFile, ReviewGroup } from "../api";
import { formatChoices, formatList, formatPercent, t, textFor } from "../i18n";
import type { PropertyItem } from "../ui";
import { nameOf } from "../modelnames";
import { groupName } from "../review";
import { tagById } from "../tagging";
import { kindName } from "./TagField";

/** Whether a piece of evidence is a model's: a tagger's, or the classifier's rule (ADR 0047 §3, §8). */
export const fromModel = (e: Evidence): boolean => e.producer === "tagger" || e.producer === "classifier";

/** Where a model's evidence came from (board 4): "PixAI tagger v0.9, 92 %", "Your examples: 12 confirmed, 3 rejected", "Description". */
function modelLabel(e: Evidence): string {
  if (e.producer === "tagger")
    return t("review.from.tagger", { model: nameOf(e.model ?? ""), score: formatPercent(e.raw ?? e.score) });
  if (e.rule === "phrase") return t("review.from.description");
  return t("review.from.examples", { confirmed: e.positives ?? 0, rejected: e.negatives ?? 0 });
}

/** Where a piece of evidence was found: "Sidecar .txt", "Keyword in the file", "File name", a model by its name. */
export function evidenceLabel(e: Evidence): string {
  if (fromModel(e)) return modelLabel(e);
  if (e.producer === "sidecar")
    return e.format ? t("review.from.sidecar", { format: e.format }) : t("review.from.sidecar.plain");
  return (
    textFor(`review.from.${e.producer}.${e.from}`) ?? textFor(`review.from.${e.producer}`) ?? t("review.from.other")
  );
}

/** What a piece of evidence says and gives: "hatsune_miku · 80%", or "…, a tag in the name · 50%". */
export function evidenceValue(e: Evidence): string {
  const score = formatPercent(e.score);
  return e.from === "name_tag"
    ? t("review.why.nameTag", { text: e.text, score })
    : t("review.why.value", { text: e.text, score });
}

/** Where a candidate was found, each place once. */
export const foundFrom = (c: Candidate | undefined): string =>
  formatList([...new Set((c?.evidence ?? []).map(evidenceLabel))]);

/** A tag by its ID, by name. */
export const tagName = (id: number): string => tagById(id)?.name ?? "";

/** The kind of an item, in a word: Suggested, Not sure, Conflict, New name, Ignored. */
export function entryKind(kind: EntryKind): string {
  if (kind === "suggested") return t("review.entry.suggested");
  if (kind === "unsure") return t("review.entry.unsure");
  if (kind === "ignored") return t("review.entry.ignored");
  return kind === "conflict" ? t("review.entry.conflict") : t("review.entry.unresolved");
}

/** How sure an item is; nothing for an ignored name, which has no score. */
export const entryScore = (e: ReviewEntry): string => (e.kind === "ignored" ? "" : formatPercent(e.score));

/** What an item on a file is about: its tag, "Artist: alpha or beta", or "Artist: x" for a new name. */
export function entryName(e: ReviewEntry): string {
  if (e.kind === "ignored") return e.name;
  if (e.kind === "unresolved") return t("review.entry.typed", { kind: kindName(e.type), name: e.name });
  if (e.kind === "conflict") {
    // In the group's order (its key's, by tag ID), not by score, so the file says what the heading says.
    const ids = e.candidates.map((c) => c.tag).sort((a, b) => a - b);
    const names = ids.map(tagName).filter((n) => n !== "");
    return t("review.entry.typed", { kind: kindName(e.type), name: formatChoices(names) });
  }
  const first = e.candidates[0];
  return (first ? tagName(first.tag) : "") || e.key;
}

/** The kind of a group's tag, and its series when it is a character that has one. */
export function groupMeta(g: ReviewGroup): string {
  const tag = tagById(g.tags[0] ?? 0);
  const first = tag?.series?.[0] ?? 0;
  const series = first !== 0 ? tagName(first) : "";
  const kind = kindName(tag?.type ?? g.type);
  return series ? t("review.meta.series", { kind, series }) : kind;
}

/** Each producer behind the files, with on how many, the most first: "sidecar on 30, file name on 21". */
export function foundOn(files: readonly ReviewFile[]): string {
  const counts = new Map<string, number>();
  for (const f of files) for (const p of f.producers) counts.set(p, (counts.get(p) ?? 0) + 1);
  const sorted = [...counts].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]));
  return formatList(
    sorted.map(([p, count]) =>
      t("review.found.on", { source: textFor(`review.source.${p}`) ?? t("review.source.other"), count }),
    ),
  );
}

/** The line under a tag's heading: on how many files, how sure from the least to the most, and found from where. */
export function groupBody(g: ReviewGroup, files: readonly ReviewFile[]): string {
  if (files.length === 0) return "";
  const found = foundOn(files);
  const body = scoreBody(
    g,
    files.map((f) => f.score),
  );
  return found ? `${body} ${t("review.found", { list: found })}` : body;
}

/** On how many files, and how sure, from the least to the most. */
function scoreBody(g: ReviewGroup, scores: readonly number[]): string {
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

/** Why an item is on the file: the evidence of its candidate, the sum, and those that disagreed; for a conflict, each candidate. */
export function whyRows(e: ReviewEntry): PropertyItem[] {
  if (e.kind === "conflict") return e.candidates.map(candidateRow);
  const c = e.candidates[0];
  if (!c) return [];
  const pieces = c.evidence.map((p) =>
    fromModel(p)
      ? {
          label: t(`review.why.${p.producer === "tagger" ? "tagger" : "classifier"}`),
          value: t("review.why.value", { text: evidenceLabel(p), score: formatPercent(p.score) }),
        }
      : { label: evidenceLabel(p), value: evidenceValue(p) },
  );
  const sum = {
    label: t("review.why.together"),
    value: t("review.why.sum", { score: formatPercent(e.score), count: c.evidence.length }),
  };
  const against = e.disagreed.map((d) => ({
    label: t("review.why.disagreed"),
    value: t("review.why.value", { text: tagName(d.tag), score: formatPercent(d.score) }),
  }));
  return [...pieces, sum, ...against];
}

/** A candidate of a conflict: its tag, where it was found and how sure. */
export const candidateRow = (c: Candidate): PropertyItem => ({
  label: tagName(c.tag),
  value: t("review.why.value", { text: foundFrom(c), score: formatPercent(c.score) }),
});
