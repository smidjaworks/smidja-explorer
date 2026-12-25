// The UI's calls to Go: tags by hand (ADR 0034); the tag manager, first version (board 32, ADR 0034); tag identity (ADR 0049 §3, §4, §7); the tag manager's second half (board 38, ADR 0045 §9).
// Only the files of this folder talk to Go (ADR 0019).

import type {
  Alias as AliasDTO,
  AliasCheck,
  AutoRule,
  AutoRun,
  AutoWould as AutoWouldDTO,
  FileRow,
  MediumInView as MediumInViewDTO,
  MediumTagInView,
  Related,
  Relation as RelationDTO,
  SkippedAlias,
  TagCompletion as TagCompletionDTO,
  TagCount,
  Tag,
  TagInView,
  TagLink,
  TagSuggestedBy as TagSuggestedByDTO,
} from "../../bindings/reflib/internal/api/models";
import * as TagService from "../../bindings/reflib/internal/app/tagservice";
import type { Stoppable } from "./core";
import { inFolder } from "./internal";
import type { Listing } from "./files";

/** A tag of the vocabulary, with how many files carry it. */
export type { Tag };
/** Every tag, most used first. */
export const tags = (): Promise<Tag[]> => TagService.Tags().then((t) => t ?? []);
/** How many of the files carry each tag. */
export const tagCounts = (files: readonly number[]): Promise<TagCount[]> =>
  TagService.Counts([...files]).then((c) => c ?? []);
export const addTag = (files: readonly number[], tag: number): Promise<void> => TagService.Add([...files], tag);
/** Puts several tags on the files as one step of undo; an unknown tag refuses them all. */
export const addTags = (files: readonly number[], tags: readonly number[]): Promise<void> =>
  TagService.AddMany([...files], [...tags]);
/** Puts the tag typed on the files: a kind prefix (artist:xyz) finds or makes a tag of that kind; without one, the tag of the name, else a new General tag. */
export const addNewTag = (files: readonly number[], name: string): Promise<Tag> => TagService.AddNew([...files], name);
/** What the tag field's list shows for the text typed (ADR 0049 §6): the kind its prefix names ("" for none), the name after it, the tags found, and the one AddNew would put on (0 for a new one). */
export interface TagCompletion extends Omit<TagCompletionDTO, "tags" | "choose"> {
  tags: readonly number[];
  /** An other name of tags of several kinds: AddNew makes nothing; the field shows these to choose from. */
  choose: readonly number[];
}
/** Reads the kind prefix of what is typed in the tag field; Go keeps the one table of keys. */
export const completeTag = (text: string): Promise<TagCompletion> =>
  TagService.Complete(text).then((c) => ({ ...c, tags: c.tags ?? [], choose: c.choose ?? [] }));
export const takeOffTag = (files: readonly number[], tag: number): Promise<void> => TagService.TakeOff([...files], tag);
/** Makes a medium the files' medium, in place of what it was (board 104). */
export const setMedium = (files: readonly number[], tag: number): Promise<void> =>
  TagService.SetMedium([...files], tag);
/** The tags of the files a folder's listing shows, its tag filters left out (board 53): confirmed and suggested, by kind in the kind order, then the most files first. */
export const tagsInView = (dir: number, listing: Listing): Promise<TagInView[]> =>
  TagService.InView(inFolder(dir, listing)).then((c) => c ?? []);
/** A group of the medium filter with how many files of a view are in it, and its tags each with theirs (board 58). */
export interface MediumInView extends Omit<MediumInViewDTO, "tags"> {
  tags: readonly MediumTagInView[];
}
export type { MediumTagInView };
/** The files of a folder's listing in each group of the medium filter and each of its tags, its tag and medium filters left out (board 58). */
export const mediaInView = (dir: number, listing: Listing): Promise<MediumInView[]> =>
  TagService.MediaInView(inFolder(dir, listing)).then((list) =>
    (list ?? []).map((g) => ({ ...g, tags: g.tags ?? [] })),
  );
/** A web page about a tag (board 111): its address and the owner's title, "" for none. */
export type { TagLink };
/** Replaces a tag's links in the order given, one step of undo; an address that is not http or https is refused with tag_link_refused. */
export const setTagLinks = (tag: number, links: readonly TagLink[]): Promise<void> =>
  TagService.SetLinks(tag, [...links]);
/** How a tag is suggested from the pictures' descriptions (board 111). */
export interface TagSuggestedBy extends Omit<TagSuggestedByDTO, "phrases"> {
  phrases: readonly string[];
}
/** Reads how a tag is suggested from the descriptions: the text model, whether it read the tag as it is now, the words matched. */
export const howSuggested = (tag: number): Promise<TagSuggestedBy> =>
  TagService.HowSuggested(tag).then((h) => ({ ...h, phrases: h.phrases ?? [] }));
/** Stores what an image with the tag shows (ADR 0036). */
export const setTagDescription = (tag: number, text: string): Promise<void> => TagService.SetDescription(tag, text);
// Every change sends tags.changed as a reset: every view reads its tags again.

/** The kinds a tag can be of (ADR 0049 §1). */
export type TagKind = "character" | "series" | "person" | "artist" | "medium" | "subject" | "general" | "meta";
/** Every tag, those on no file among them, counted over every file, hidden ones too. */
export const managedTags = (): Promise<Tag[]> => TagService.Managed().then((t) => t ?? []);
/** "New tag" (board 49): a tag on no file, of the kind a prefix in the text names, else of the kind given; refused with tag_name_taken or tag_name_is_alias. */
export const createTag = (kind: TagKind, text: string): Promise<Tag> => TagService.Create(kind, text);
/** "Merge into" a name no tag has (board 49): the tag takes the name and keeps its old one as an other name, in one step. */
export const renameTagKeeping = (tag: number, name: string): Promise<void> => TagService.RenameKeeping(tag, name);
/** Renames a tag; a name another tag of its kind has is refused with tag_name_taken, one that is another tag's other name with tag_name_is_alias, their values naming that tag. */
export const renameTag = (tag: number, name: string): Promise<void> => TagService.Rename(tag, name);
/** Which files a tag is for (ADR 0053): any, images only or videos only. */
export type TagMedia = "any" | "image" | "video";
/** Sets which files a tag is for, as one step of undo; the same value makes no step. */
export const setTagMedia = (tag: number, media: TagMedia): Promise<void> => TagService.SetMedia(tag, media);
/** Switches Recognise by face on or off for a tag (ADR 0065 §6), as one step of undo; on is refused with tag_face_not_person for a tag that is not a person. */
export const setTagByFace = (tag: number, on: boolean): Promise<void> => TagService.SetByFace(tag, on);
/** Changes a tag's kind, refused the same way when the name is taken in that kind. */
export const setTagKind = (tag: number, kind: TagKind): Promise<void> => TagService.SetKind(tag, kind);
/** Replaces a character's series; none clears them. */
export const setTagSeries = (tag: number, series: readonly number[]): Promise<void> =>
  TagService.SetSeries(tag, [...series]);
/** Gives a tag another name; refused with alias_taken, alias_is_tag, or alias_kind_stated unless anyway. */
export const addTagAlias = (tag: number, alias: string, anyway = false): Promise<void> =>
  TagService.AddAlias(tag, alias, anyway);
/** Takes another name off a tag. */
export const removeTagAlias = (tag: number, alias: string): Promise<void> => TagService.RemoveAlias(tag, alias);
/** Folds a tag into another of its kind: its files, its names and its description when the other has none; two kinds are refused with tag_merge_kind. */
export const mergeTags = (from: number, into: number): Promise<void> => TagService.Merge(from, into);
/** "Change the kind and merge": folds a tag of another kind into a tag, in one step. */
export const changeKindAndMerge = (from: number, into: number): Promise<void> =>
  TagService.ChangeKindAndMerge(from, into);
/** Folds several tags of one kind into one, in one step (board 74); a name not the kept tag's renames it and keeps its old one as an other name. */
export const mergeManyTags = (from: readonly number[], into: number, name: string): Promise<void> =>
  TagService.MergeMany([...from], into, name);

/** An other name of a tag: its text, where it came from, its site, and whether it is under suspicion. */
export type OtherName = AliasDTO;
/** A row of Other names to look at: the name, its tag, why, the count behind it, and the kind to preset. */
export type { AliasCheck };
/** A tag of a relation, with the files it shares with the tag (0 for the stored ones). */
export type { Related };
/** One relation of a tag: its code ("series", "drawn_by", ...), the kind of its tags, at most 50 of them and how many more. */
export interface Relation extends Omit<RelationDTO, "tags"> {
  tags: readonly Related[];
}
/** An other name an import did not add, and why. */
export type { SkippedAlias };
/** "This is a different tag": the other name comes off the tag and names a tag of the kind and name, made or found; one step. */
export const splitAlias = (tag: number, alias: string, kind: TagKind, name: string): Promise<Tag> =>
  TagService.SplitAlias(tag, alias, kind, name);
/** Other names to look at, by tag and text. */
export const aliasesToCheck = (): Promise<AliasCheck[]> => TagService.AliasesToCheck().then((l) => l ?? []);
/** "It is the same": the other name is not listed again until its count doubles. */
export const keepAlias = (tag: number, alias: string): Promise<void> => TagService.KeepAlias(tag, alias);
/** A tag's relations: stored series and characters, the others from the files' confirmed tags. */
export const relatedTags = (tag: number): Promise<Relation[]> =>
  TagService.Related(tag).then((l) => (l ?? []).map((r) => ({ ...r, tags: r.tags ?? [] })));
/** Deletes a tag from every file, with its other names; the files stay. */
export const deleteTag = (tag: number): Promise<void> => TagService.Delete(tag);
/** Deletes those of the tags that are on no file, confirmed or suggested, and gives how many went. */
export const deleteEmptyTags = (tags: readonly number[]): Promise<number> => TagService.DeleteEmpty([...tags]);

/** Why two tags may be the same: names alike, the same name in two kinds, or A's name is an other name of B. */
export type PairReason = "alike" | "kind" | "alias";
export const PAIR_REASONS: readonly PairReason[] = ["alike", "kind", "alias"];
/** Two tags that may be the same, and why. */
export interface TagPair {
  a: number;
  b: number;
  reason: PairReason;
  /** The two are of two kinds: never offered a plain merge. */
  across?: boolean;
}
const pairReasonOf = (code: string): PairReason => PAIR_REASONS.find((r) => r === code) ?? "alike";
/** The possible duplicates, by reason, without the pairs answered "Not the same". */
export const tagDuplicates = (): Promise<TagPair[]> =>
  TagService.Duplicates().then((list) => (list ?? []).map((p) => ({ ...p, reason: pairReasonOf(p.reason) })));
/** Keeps "Not the same" for two tags, until either is deleted or merged. */
export const notDuplicates = (a: number, b: number): Promise<void> => TagService.NotDuplicates(a, b);

/** A rule of the owner's that puts a tag on every file the image model is sure enough of, and one run of it (board 262). */
export type { AutoRule, AutoRun };
/** What a rule of a tag would do now: how many files from each percentage, the first from 50, and some of them, the least sure first. */
export interface AutoWould extends Omit<AutoWouldDTO, "counts" | "files" | "scores"> {
  counts: readonly number[];
  files: readonly FileRow[];
  scores: readonly number[];
}
/** The owner's rules. */
export const autoRules = (): Promise<AutoRule[]> => TagService.AutoRules().then((l) => l ?? []);
/** Reads what a rule of the tag would do now, with at most limit files from the percentage; nothing is written. */
export const autoWould = (tag: number, percent: number, sure: boolean, limit: number): Stoppable<AutoWould> =>
  TagService.AutoWould(tag, percent, sure, limit).then((w) => ({
    counts: w.counts ?? [],
    files: w.files ?? [],
    scores: w.scores ?? [],
  }));
/** Stores a tag's rule; one that is on is carried out in the background. */
export const setAutoRule = (rule: AutoRule): Promise<void> => TagService.SetAutoRule(rule);
/** The runs of a tag's rule with files left, newest first. */
export const autoRuns = (tag: number): Promise<AutoRun[]> => TagService.AutoRuns(tag).then((l) => l ?? []);
/** Takes the tag off the files a run put it on, one step of undo; what the owner answered for since stays. */
export const takeBackAutoRun = (tag: number, atMs: number): Promise<void> => TagService.TakeBackAutoRun(tag, atMs);
