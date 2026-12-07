// What the review screen writes about a group, an item and its evidence
// (board 4), from the codes Go sends: the producer of a piece of evidence,
// the kind of an item, the confidence as a percentage.

import type {
  Candidate,
  EntryKind,
  Evidence,
  FaceBox,
  ModelsState,
  ReviewEntry,
  ReviewFile,
  ReviewGroup,
} from "../api";
import { formatChoices, formatList, formatPercent, t, textFor } from "../i18n";
import type { PropertyItem } from "../ui";
import { nameOf, shortNameOf } from "../modelnames";
import { groupName } from "../review";
import { shownTagName } from "../shipped";
import { tagById } from "../tagging";
import { kindName } from "./kindText";

/** The roles whose models suggest tags of a picture: the taggers and the image model (board 162). */
const TAGGING_ROLES = ["tagger:image", "tagger:image:photo", "embedder:image"];

/** Whether no tagger and no image model hold their roles; false while Models is not read, so the general text shows. */
export const noTaggingModel = (st: ModelsState | null): boolean =>
  st !== null && !st.models.some((m) => m.active.some((role) => TAGGING_ROLES.includes(role)));

/** Whether a piece of evidence is a model's: a tagger's, the classifier's rule (ADR 0047 §3, §8), or the description model's check or reading of a new name (board 92). */
export const fromModel = (e: Evidence): boolean =>
  e.producer === "tagger" || e.producer === "classifier" || e.producer === "face_match" || describerPiece(e);

/** Whether a piece of evidence is the description model's: its check of a tag, or its reading of a new name. */
export const describerPiece = (e: Evidence): boolean => e.producer === "matcher" || e.producer === "resolver";

/** What the description model did, in a sentence, its score last (board 92): "Qwen3.5-2B looked at the picture with the tag's description and saw it · 60%". */
export function describerText(e: Evidence, tag: number): string {
  const model = shortNameOf(e.model ?? "");
  const score = formatPercent(e.score);
  if (e.producer === "matcher") return t("review.why.checkedValue", { model, score });
  const values = { model, name: e.text, tag: tagName(tag), score, format: e.format };
  return textFor(`review.why.nameRead.${e.source ?? ""}`, values) ?? t("review.why.nameRead.other", values);
}

/** What a picture's description said of the tag, in a sentence, its score last (board 111): "Its description has the tag's words · 50%", "Its description reads like the tag's to Qwen3-Embedding-0.6B · 41%". */
export function captionMatchText(e: Evidence): string {
  const score = formatPercent(e.score);
  if (e.from === "words") return t("review.why.captionWords", { score });
  return t("review.why.captionReads", { model: shortNameOf(e.model ?? ""), score });
}

/** Where a model's evidence came from (board 4), the model by the name given: "PixAI v0.9 read pixel_art", "Your examples: 12 confirmed, 3 rejected", "Description". */
function modelLabel(e: Evidence, name: (id: string) => string): string {
  if (e.producer === "tagger") return t("review.from.tagger", { model: name(e.model ?? ""), text: e.text });
  if (describerPiece(e)) return t("source.describer", { model: name(e.model ?? "") });
  if (e.rule === "phrase") return t("review.from.description");
  if (e.producer === "face_match") return t("review.from.faces", { faces: e.positives ?? 0, others: e.negatives ?? 0 });
  return t("review.from.examples", { confirmed: e.positives ?? 0, rejected: e.negatives ?? 0 });
}

/** A model's evidence in its tooltip: the model by its whole name and the score the merge took from it (board 60); the description model's, its Why line (board 92). */
export function modelTitle(e: Evidence, tag = 0): string {
  if (describerPiece(e)) return describerText(e, tag);
  const score = formatPercent(e.score);
  if (e.producer === "tagger") return t("source.title", { label: modelLabel(e, nameOf), value: score });
  const rule = t(
    e.producer === "face_match" ? "source.faces" : e.rule === "phrase" ? "source.description" : "source.examples",
  );
  return t("source.title.model", { model: nameOf(e.model ?? ""), rule, score });
}

/** Where a piece of evidence was found: "Sidecar .txt", "Keyword in the file", "File name", a model by its name. */
export function evidenceLabel(e: Evidence): string {
  if (fromModel(e)) return modelLabel(e, shortNameOf);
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
export const tagName = (id: number): string => {
  const tag = tagById(id);
  return tag ? shownTagName(tag) : "";
};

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

/** The line under a tag's heading: on how many files, and how sure from the least to the most; where it was found is its own line of chips (board 60). */
export function groupBody(g: ReviewGroup, files: readonly ReviewFile[]): string {
  if (files.length === 0) return "";
  return scoreBody(
    g,
    files.map((f) => f.score),
  );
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

/** A model's line in Why: the tagger, the tag's description or your examples, each named as what it is, with the score the merge took from it. */
function modelWhy(p: Evidence, tag: number): PropertyItem {
  if (describerPiece(p))
    return {
      label: t(p.producer === "matcher" ? "review.why.checked" : "review.why.nameRead"),
      value: describerText(p, tag),
    };
  const score = formatPercent(p.score);
  if (p.producer === "tagger")
    return { label: t("review.why.tagger"), value: t("review.why.value", { text: evidenceLabel(p), score }) };
  if (p.rule === "phrase") {
    const model = p.model ? shortNameOf(p.model) : evidenceLabel(p);
    return { label: t("review.why.description"), value: t("review.why.value", { text: model, score }) };
  }
  const label = t(p.producer === "face_match" ? "review.why.face" : "review.why.classifier");
  return { label, value: t("review.why.value", { text: evidenceLabel(p), score }) };
}

/** The model's own reading, on a line of its own under its source: before the tagger's trust or the rule's calibration (board 60). */
function rawWhy(p: Evidence): PropertyItem[] {
  if (p.raw === undefined || describerPiece(p)) return [];
  const words = p.producer === "tagger" ? "review.why.raw.trust" : "review.why.raw.calibration";
  return [{ label: t("review.why.raw"), value: t(words, { score: formatPercent(p.raw) }) }];
}

/** Why an item is on the file: the evidence of its candidate, the sum, and those that disagreed; for a conflict, each candidate. */
export function whyRows(e: ReviewEntry): PropertyItem[] {
  if (e.kind === "conflict") return e.candidates.map(candidateRow);
  const c = e.candidates[0];
  if (!c) return [];
  const pieces = c.evidence.flatMap((p) =>
    fromModel(p) ? [modelWhy(p, c.tag), ...rawWhy(p)] : [{ label: evidenceLabel(p), value: evidenceValue(p) }],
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

/** The face that matched (board 146, section 3): the box of the item's surest evidence found by face; undefined for an item no face found, and for a conflict. */
export function matchedFace(e: ReviewEntry): FaceBox | undefined {
  if (e.kind === "conflict") return undefined;
  const found = (e.candidates[0]?.evidence ?? [])
    .filter((p) => p.producer === "face_match" && p.face !== undefined && p.face.w > 0 && p.face.h > 0)
    .sort((a, b) => b.score - a.score)[0];
  return found?.face;
}
