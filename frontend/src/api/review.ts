// The UI's calls to Go: the review screen (ADR 0045 §7, board 4).
// Only the files of this folder talk to Go (ADR 0019).

import { CountsChanged as CountsChangedEvent } from "../../bindings/events";
import type {
  Candidate as CandidateDTO,
  Evidence as EvidenceDTO,
  NameRead,
  IgnoredName,
  NameFrom,
  ReviewCount as ReviewCountDTO,
  ReviewEntry as ReviewEntryDTO,
  ReviewFile as ReviewFileDTO,
  ReviewGroup as ReviewGroupDTO,
  SiteCount,
} from "../../bindings/reflib/internal/api/models";
import * as ReviewService from "../../bindings/reflib/internal/app/reviewservice";
import { on } from "./internal";
import type { Stoppable } from "./core";
import type { Tag, TagKind } from "./tags";

// Every answer is one call over all its files; Go sends tags.changed after it, and counts.changed once it counted it.

/** What waits: a suggestion (60% and up), an unsure item (30% to 60%), a conflict, a new name, or a confirmed tag to check again (ADR 0049 §7). */
export type ReviewKind = "suggested" | "unsure" | "conflict" | "unresolved" | "recheck";
export const REVIEW_KINDS: readonly ReviewKind[] = ["suggested", "unsure", "conflict", "unresolved", "recheck"];
/** Where a new name came from: its producer, the sidecar's format, what of it, and the text as written. */
export type { NameFrom };
/** What the description model read a new name as (board 92). */
export type { NameRead };
/** What waits on a file: a kind of the screen, or a name of its evidence that is ignored. */
export type EntryKind = ReviewKind | "ignored";
/** How much waits of each kind, in all, and on how many files. */
export type ReviewCounts = Omit<ReviewCountDTO, "asOf">;
/** The review counts Go holds, and the library's write sequence they are as of (ADR 0051). */
export interface HeldReviewCounts {
  counts: ReviewCounts;
  asOf: number;
}
/** The files of one kind that share a key: a tag, a set of candidates, or a new name. */
export interface ReviewGroup extends Omit<ReviewGroupDTO, "kind" | "tags" | "series"> {
  kind: ReviewKind;
  /** For a new character a tagger gave, the series its tagger proposes (phase 4). */
  series?: readonly string[] | null;
  /** The tag of a suggestion or an unsure item; the candidates of a conflict; empty for a new name. */
  tags: readonly number[];
}
/** Part of the groups of a kind, the most files first, with how many there are. */
export interface ReviewGroupPage {
  groups: ReviewGroup[];
  total: number;
}
/** One file of a group, with the item that put it there, its confidence, 0 to 1, and the producers behind it. */
export interface ReviewFile extends Omit<ReviewFileDTO, "producers"> {
  producers: readonly string[];
}
/** One piece of evidence: its producer, the sidecar's format, what of it, the text as written, and what it gives; a model's ID and raw score, or the classifier's rule and its examples (phase 4); the match by face's ("face_match") as the classifier's, with the box of the face that matched (ADR 0065). */
export interface Evidence
  extends
    Omit<EvidenceDTO, "model" | "raw" | "rule" | "positives" | "negatives" | "source" | "face">,
    Partial<Pick<EvidenceDTO, "model" | "raw" | "rule" | "positives" | "negatives" | "source" | "face">> {}
/** A tag an item proposes (0 for a new name), with its confidence and evidence. */
export interface Candidate extends Omit<CandidateDTO, "evidence"> {
  evidence: readonly Evidence[];
}
/** One thing waiting on a file, with its candidates and those of its kind that disagreed. */
export interface ReviewEntry extends Omit<ReviewEntryDTO, "kind" | "candidates" | "disagreed" | "series"> {
  kind: EntryKind;
  /** For a new character a tagger gave, the series its tagger proposes (phase 4). */
  series?: readonly string[] | null;
  candidates: readonly Candidate[];
  disagreed: readonly Candidate[];
}
/** Everything waiting on one file; due while the merge has still to read it. */
export interface FileReview {
  file: number;
  entries: readonly ReviewEntry[];
  due: boolean;
}
/** A tag to make of a new name: its key, the name and kind settled on, whether the key is kept as its other name, and a character's series. */
export interface NewTag {
  key: string;
  name: string;
  kind: TagKind;
  keepKey?: boolean;
  series?: readonly number[];
}

const reviewKindOf = (code: string): ReviewKind => REVIEW_KINDS.find((k) => k === code) ?? "suggested";
const countsOf = ({
  suggested,
  unsure,
  conflicts,
  newNames,
  newNamesFromSites,
  recheck,
  total,
  files,
  waiting,
}: ReviewCountDTO): ReviewCounts => ({
  suggested,
  unsure,
  conflicts,
  newNames,
  newNamesFromSites,
  recheck,
  total,
  files,
  waiting,
});
const heldOf = (d: ReviewCountDTO): HeldReviewCounts => ({ counts: countsOf(d), asOf: d.asOf });
const entryKindOf = (code: string): EntryKind => (code === "ignored" ? code : reviewKindOf(code));
const candidateOf = (c: CandidateDTO): Candidate => ({ ...c, evidence: c.evidence ?? [] });
const entryOf = (e: ReviewEntryDTO): ReviewEntry => ({
  ...e,
  kind: entryKindOf(e.kind),
  candidates: (e.candidates ?? []).map(candidateOf),
  disagreed: (e.disagreed ?? []).map(candidateOf),
});

/** How much waits in the review screen: the counts Go holds, at once. */
export const reviewCounts = (): Promise<HeldReviewCounts> => ReviewService.Counts().then(heldOf);
/** The library's write sequence now: what an answer that returns something else is counted by (ADR 0051 §4). */
export const reviewSeq = (): Promise<number> => ReviewService.Seq();
/** Where a group was found from (boards 50 and 60, "Found from"): a source without a model, one tagger by its model's ID, the image model's description or your examples. */
export type FoundFrom =
  | "sidecar"
  | "keyword"
  | "filename"
  | "download"
  | "tagger"
  | `tagger:${string}`
  | "description"
  | "examples"
  | "caption_match"
  | "face"
  | `matcher:${string}`
  | `resolver:${string}`;
/** The "found from" of the sources without a model, in the order the picker lists them. */
export const FOUND_FROM: readonly FoundFrom[] = ["filename", "keyword", "sidecar", "download"];
/** The models "Found from" names (boards 60 and 92): the taggers the merge counts, by model ID, the image model, the description model and the face recogniser (ADR 0065), "" when none. */
export interface ReviewSources {
  taggers: readonly string[];
  embedder: string;
  describer: string;
  recogniser: string;
}
/** The models "Found from" names. */
export const reviewSources = (): Promise<ReviewSources> =>
  ReviewService.Sources().then((s) => ({ ...s, taggers: s.taggers ?? [] }));
/** What the description model read a new name as: the tag on the most of its files and on how many; tag 0 for none (board 92). */
export const nameRead = (key: string): Promise<NameRead> => ReviewService.NameRead(key);
/** How the groups of one kind are narrowed and ordered (board 50). */
export interface ReviewQuery {
  /** Only new names that came with a site (the tag manager's "Names from sites"). */
  fromSites: boolean;
  find: string;
  /** A kind of tag; "" for every kind. */
  type: TagKind | "";
  /** A site's ID; "" for every site. */
  site: string;
  from: FoundFrom | "";
  /** "name", "type", "score", "files", "site", or "" for the most files first. */
  sort: "" | "name" | "type" | "score" | "files" | "site";
  desc: boolean;
}
/** Every group, the most files first. */
export const ALL_REVIEW: ReviewQuery = {
  fromSites: false,
  find: "",
  type: "",
  site: "",
  from: "",
  sort: "",
  desc: false,
};
/** The groups of one kind that the query keeps, in its order, from offset, at most limit (500 at most). */
export const reviewGroups = (
  kind: ReviewKind,
  offset: number,
  limit: number,
  q: ReviewQuery = ALL_REVIEW,
): Stoppable<ReviewGroupPage> =>
  ReviewService.Groups(kind, q, offset, limit).then((page) => ({
    groups: (page.groups ?? []).map((g) => ({ ...g, kind: reviewKindOf(g.kind), tags: g.tags ?? [] })),
    total: page.total,
  }));
/** The files of one group, the most confident first. */
export const reviewGroupFiles = (kind: ReviewKind, key: string): Promise<ReviewFile[]> =>
  ReviewService.GroupFiles(kind, key).then((f) => (f ?? []).map((r) => ({ ...r, producers: r.producers ?? [] })));
/** Everything waiting on one file, with its evidence. */
export async function fileReview(file: number): Promise<FileReview> {
  const got = await ReviewService.FileReview(file);
  return { file: got.file, entries: (got.entries ?? []).map(entryOf), due: got.due };
}
// Each answer returns the library's write sequence of its write (ADR 0051 §4).
/** Confirms tags on one file, in one call: "Confirm all" in the viewer, "Confirm N suggested" in review. */
export const confirmFile = (file: number, tags: readonly number[]): Promise<number> =>
  ReviewService.ConfirmFile(file, [...tags]);
/** Confirms a tag on files, in one call. */
export const confirmTag = (files: readonly number[], tag: number): Promise<number> =>
  ReviewService.Confirm([...files], tag);
/** Rejects a tag on files, in one call: it is never suggested on them again. */
export const rejectTag = (files: readonly number[], tag: number): Promise<number> =>
  ReviewService.Reject([...files], tag);
/** Answers a conflict on files: the tag chosen is confirmed and the other candidates rejected; 0 rejects them all. */
export const pickTag = (files: readonly number[], key: string, chosen: number): Promise<number> =>
  ReviewService.Pick([...files], key, chosen);
/** Makes a new name another name of a tag; every file with it then gets the tag suggested. */
export const mapName = (key: string, tag: number): Promise<number> => ReviewService.MapName(key, tag);
/** Makes a tag of each new name, of its kind. */
export const createTags = (names: readonly NewTag[]): Promise<Tag[]> =>
  ReviewService.CreateTags(
    names.map((n) => ({ ...n, keepKey: n.keepKey ?? false, series: [...(n.series ?? [])] })),
  ).then((t) => t ?? []);
/** The last row of "Another name for…" (board 49): makes a tag of the kind and name, and the new name its other name, in one step. */
export const mapToNewTag = (key: string, kind: TagKind, name: string): Promise<Tag> =>
  ReviewService.MapToNewTag(key, kind, name);
/** Answers Check again for a tag on files: kept, or taken off. */
export const recheck = (files: readonly number[], tag: number, keep: boolean): Promise<number> =>
  ReviewService.Recheck([...files], tag, keep);
/** Ignores names: they are not offered again. */
export const notATag = (keys: readonly string[]): Promise<number> => ReviewService.NotATag([...keys]);
/** Takes a name off the ignored names. */
export const stopIgnoring = (key: string): Promise<void> => ReviewService.StopIgnoring(key);
/** A name the merge drops, by key, and whether it came with the app or from the owner. */
export type { IgnoredName };
/** The ignored names: the owner's, then the built-in ones. */
export const ignoredNames = (): Promise<IgnoredName[]> => ReviewService.Ignored().then((k) => k ?? []);
/** What changed in one recount round of Go's counts (counts.changed, ADR 0051 §4): the small counts with their values, null when unchanged; the large ones named, to be read again. */
export interface CountsChange {
  asOf: number;
  review: HeldReviewCounts | null;
  sites: SiteCount[] | null;
  tagUses: boolean;
  suggested: boolean;
  inView: boolean;
}
/** Calls back with what changed whenever Go's counts change (counts.changed). Returns the function that stops it. */
export const onCountsChanged = (fn: (change: CountsChange) => void): (() => void) =>
  on(CountsChangedEvent, (d) =>
    fn({
      asOf: d.asOf,
      review: d.review ? heldOf(d.review) : null,
      sites: d.sites,
      tagUses: d.tagUses,
      suggested: d.suggested,
      inView: d.inView,
    }),
  );
