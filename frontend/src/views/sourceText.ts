// Where a suggestion came from, in the words of its SourceChip (board 60):
// the source, the model by its short name or the format, the score the
// merge took from it (one score per source) and its Why line as the
// tooltip, a model by its whole name; and the lines of review's "Found from" filter, a tagger and
// the image model's two rules each on its own line.

import type { Evidence, ReviewFile, ReviewSources } from "../api";
import { FOUND_FROM, type FoundFrom } from "../api";
import { describerOf, fromChecked, fromNamesRead, fromTagger, taggerOf } from "../foundfrom";
import { compareText, formatPercent, t, textFor } from "../i18n";
import { shortNameOf } from "../modelnames";
import { ofWords } from "../tagscoring";
import type { Source } from "../ui";
import type { FilterOption } from "./ListFind";
import { captionMatchText, describerPiece, evidenceLabel, evidenceValue, fromModel, modelTitle } from "./reviewText";

/** What one SourceChip shows. */
export interface SourceItem {
  source: Source;
  label: string;
  detail: string;
  score: string;
  title: string;
}

/** The image model by its embedding model's short name: "Image model (SigLIP 2)". */
export const imageModel = (model: string): string =>
  model ? t("source.imageModel", { model: shortNameOf(model) }) : t("source.imageModel.plain");

/** The face model by its recogniser's short name: "Face model (SFace)" (ADR 0065). */
export const faceModel = (model: string): string =>
  model ? t("source.faceModel", { model: shortNameOf(model) }) : t("source.faceModel.plain");

/** The description model by its short name: "Description model (Qwen3.5-2B)" (board 92). */
export const describerModel = (model: string): string =>
  model ? t("source.describer", { model: shortNameOf(model) }) : t("source.describer.plain");

/** A source without a model by its producer's code: the icon, the words and what more. */
function plainSource(producer: string, from: string): Pick<SourceItem, "source" | "label" | "detail"> {
  const detail = textFor(`source.detail.${from}`) ?? "";
  switch (producer) {
    case "sidecar":
      return { source: "sidecar", label: t("source.sidecar"), detail: "" };
    case "embedded_metadata":
      return { source: "metadata", label: t("source.metadata"), detail };
    case "filename":
      return { source: "filename", label: t("source.filename"), detail };
    case "origin":
      return { source: "origin", label: t("source.origin"), detail: "" };
    case "source_post":
      return { source: "origin", label: t("source.origin"), detail: t("source.detail.post") };
    case "tagger":
      return { source: "tagger", label: t("source.tagger"), detail: "" };
    case "classifier":
      return { source: "examples", label: imageModel(""), detail: "" };
    case "matcher":
    case "resolver":
      return { source: "caption", label: describerModel(""), detail: "" };
    case "caption_match":
      return { source: "caption", label: t("source.captionMatch"), detail };
    case "face_match":
      return { source: "examples", label: faceModel(""), detail: "" };
    default:
      return { source: "other", label: t("source.other"), detail: "" };
  }
}

/** A model's source: the tagger with its model, or the image model with description or your examples. */
function modelSource(e: Evidence): Pick<SourceItem, "source" | "label" | "detail"> {
  const model = e.model ?? "";
  if (e.producer === "tagger") return { source: "tagger", label: t("source.tagger"), detail: shortNameOf(model) };
  if (describerPiece(e))
    return {
      source: "caption",
      label: describerModel(model),
      detail: t(e.producer === "matcher" ? "source.checked" : "source.nameRead"),
    };
  if (e.producer === "face_match") return { source: "examples", label: faceModel(model), detail: t("source.faces") };
  const described = ofWords(e.rule);
  return {
    source: described ? "description" : "examples",
    label: imageModel(model),
    detail: t(described ? "source.description" : "source.examples"),
  };
}

/** A piece of evidence of the tag (0 for a new name) as a chip: its source, the score the merge took from it, its Why line as the tooltip (a model by its whole name). */
export function evidenceSource(e: Evidence, tag = 0): SourceItem {
  const model = fromModel(e);
  const parts = model ? modelSource(e) : plainSource(e.producer, e.from);
  if (!model && e.producer === "sidecar" && e.format) parts.label = t("review.from.sidecar", { format: e.format });
  const score = formatPercent(e.score);
  const title = model
    ? modelTitle(e, tag)
    : e.producer === "caption_match"
      ? captionMatchText(e)
      : t("source.title", { label: evidenceLabel(e), value: evidenceValue(e) });
  return { ...parts, score, title };
}

/** The chips of a candidate's evidence for the tag (0 for a new name), one source once, the surest first. */
export function evidenceSources(evidence: readonly Evidence[], tag = 0): SourceItem[] {
  const out = new Map<string, { item: SourceItem; score: number }>();
  for (const e of evidence) {
    const item = evidenceSource(e, tag);
    const key = `${item.source}\u0000${item.label}\u0000${item.detail}`;
    const score = e.score;
    const had = out.get(key);
    if (!had || had.score < score) out.set(key, { item, score });
  }
  return [...out.values()].sort((a, b) => b.score - a.score).map((x) => x.item);
}

/** The sources behind a group's files, by source, the most files first, each with on how many as its tooltip; the description model's two ways are one source (board 92). */
export function producerSources(files: readonly ReviewFile[]): SourceItem[] {
  const counts = new Map<string, { parts: ReturnType<typeof plainSource>; count: number }>();
  for (const f of files) {
    const seen = new Set<string>();
    for (const p of f.producers) {
      const parts = plainSource(p, "");
      const key = `${parts.source}\u0000${parts.label}`;
      if (seen.has(key)) continue;
      seen.add(key);
      counts.set(key, { parts, count: (counts.get(key)?.count ?? 0) + 1 });
    }
  }
  const sorted = [...counts.values()].sort((a, b) => b.count - a.count || compareText(a.parts.label, b.parts.label));
  return sorted.map(({ parts, count }) => ({ ...parts, score: "", title: t("source.onFiles", { count }) }));
}

/** A source without a model as Found from names it. */
function plainLine(from: FoundFrom): string {
  if (from === "filename") return t("source.filename");
  if (from === "keyword") return t("source.metadata");
  if (from === "sidecar") return t("source.sidecar");
  return t("source.origin");
}

/** The lines of Found from (board 60): any source; the sources without a model; a line per tagger; the image model's description and your examples. A tagger chosen that is no longer counted keeps its line. */
export function foundFromOptions(sources: ReviewSources, chosen: string): FilterOption[] {
  const taggers = [...sources.taggers];
  const asked = taggerOf(chosen);
  if (asked !== "" && !taggers.includes(asked)) taggers.push(asked);
  const out: FilterOption[] = [
    { value: "", label: t("review.filter.anyFrom") },
    ...FOUND_FROM.map((x, i) => ({ value: x, label: plainLine(x), divided: i === 0 })),
    ...taggers.map((m, i) => ({
      value: fromTagger(m),
      label: t("source.line.tagger", { model: shortNameOf(m) }),
      divided: i === 0,
    })),
  ];
  if (sources.embedder !== "" || chosen === "description" || chosen === "examples") {
    const model = imageModel(sources.embedder);
    out.push(
      { value: "description", label: t("source.line.rule", { model, rule: t("source.description") }), divided: true },
      { value: "examples", label: t("source.line.rule", { model, rule: t("source.examples") }) },
    );
  }
  out.push({ value: "caption_match", label: t("source.captionMatch"), divided: true });
  if (sources.recogniser !== "" || chosen === "face")
    out.push({
      value: "face",
      label: t("source.line.rule", { model: faceModel(sources.recogniser), rule: t("source.faces") }),
    });
  return [...out, ...describerOptions(sources.describer || describerOf(chosen))];
}

/** The description model's two lines of Found from, in a part of their own (board 92): what it checked, and the new names it read; none without one. */
function describerOptions(model: string): FilterOption[] {
  if (model === "") return [];
  const name = describerModel(model);
  return [
    { value: fromChecked(model), label: t("source.line.checked", { model: name }), divided: true },
    { value: fromNamesRead(model), label: t("source.line.namesRead", { model: name }) },
  ];
}
