// The UI's calls to Go: the comparison of the taggers (board 47; ADR 0047 §3).
// Only the files of this folder talk to Go (ADR 0019).

import { CompareProgress as CompareProgressEvent } from "../../bindings/events";
import type {
  ComparedTagger,
  ComparisonGroup as ComparisonGroupDTO,
  ComparisonProgress as ComparisonProgressDTO,
  ComparisonRow,
  ComparisonScore,
  TaggerComparison as TaggerComparisonDTO,
} from "../../bindings/reflib/internal/api/models";
import * as TagService from "../../bindings/reflib/internal/app/tagservice";
import { on } from "./internal";

export type { ComparedTagger, ComparisonRow, ComparisonScore };
/** The comparison's states: none runs, the taggers read, held by the pause rules, or the last one failed. */
export type ComparisonStateName = "idle" | "running" | "held" | "failed";
/** How far a comparison is: the sample, which tagger reads (0 the active one) and how many each has read. */
export interface ComparisonProgress extends Omit<ComparisonProgressDTO, "state"> {
  state: ComparisonStateName;
}
/** A group of sampled files where the two taggers differ, to open as a view (rule 6). */
export interface ComparisonGroup extends Omit<ComparisonGroupDTO, "files" | "tagger" | "what"> {
  what: "found" | "wrong";
  tagger: "active" | "candidate";
  files: readonly number[];
}
/** The last report; at is 0 when there is none. */
export interface TaggerComparison extends Omit<TaggerComparisonDTO, "kinds" | "groups"> {
  kinds: ComparisonRow[];
  groups: ComparisonGroup[];
}

const COMPARISON_STATES: readonly ComparisonStateName[] = ["idle", "running", "held", "failed"];

const comparisonProgressOf = (p: ComparisonProgressDTO): ComparisonProgress => ({
  ...p,
  state: COMPARISON_STATES.find((st) => st === p.state) ?? "idle",
});

const comparisonGroupOf = (g: ComparisonGroupDTO): ComparisonGroup => ({
  ...g,
  what: g.what === "wrong" ? "wrong" : "found",
  tagger: g.tagger === "candidate" ? "candidate" : "active",
  files: g.files ?? [],
});

/** Starts the comparison of the active tagger with an installed, ready one; only when the owner says so. */
export const compareTaggers = (candidate: string): Promise<void> => TagService.CompareTaggers(candidate);
/** Stops the comparison running; the last report stays. */
export const cancelComparison = (): Promise<void> => TagService.CancelComparison();
/** How far the comparison is now. */
export const comparisonState = (): Promise<ComparisonProgress> =>
  TagService.ComparisonState().then(comparisonProgressOf);
/** The last report of the comparison; at is 0 when there is none. */
export const comparisonReport = (): Promise<TaggerComparison> =>
  TagService.ComparisonReport().then((r) => ({
    ...r,
    kinds: r.kinds ?? [],
    groups: (r.groups ?? []).map(comparisonGroupOf),
  }));
/** Calls back with every compare.progress. Returns the function that stops it. */
export const onComparisonProgress = (fn: (p: ComparisonProgress) => void): (() => void) =>
  on(CompareProgressEvent, (p) => fn(comparisonProgressOf(p)));
