// The UI's calls to Go for the descriptions' tab (board 96) and the asks
// of the description model (board 97). Only the files of this folder talk
// to Go (ADR 0019).

import type {
  DescribeAsk as DescribeAskDTO,
  DescribeAsked,
  DescribeLibrary,
  DescribePlan,
  DescribeScope,
  DescriptionCounts as DescriptionCountsDTO,
  DescriptionModel,
  DescriptionPage as DescriptionPageDTO,
  DescriptionQuery,
  DescriptionRow as DescriptionRowDTO,
  DescriptionTags as DescriptionTagsDTO,
  TagLike as TagLikeDTO,
} from "../../bindings/reflib/internal/api/models";
import { DescgroupsChanged } from "../../bindings/events";
import * as DescribeService from "../../bindings/reflib/internal/app/describeservice";
import * as DescriptionsService from "../../bindings/reflib/internal/app/descriptionsservice";
import type { Stoppable } from "./core";
import { descriptionOf, type Description } from "./describe";
import { on } from "./internal";
import type { LookalikeGroup, LookalikeOrder, LookalikePage } from "./similar";

export type { DescribeAsked, DescribeLibrary, DescribePlan, DescriptionModel, DescriptionQuery };

/** What the tab shows (its Show menu): described by the model in use or in your words, by an earlier model only, could not be described, not described yet. */
export const SHOWS = ["described", "earlier", "failed", "none"] as const;
export type Show = (typeof SHOWS)[number];

/** The tab's orders. */
export const DESCRIPTION_SORTS = ["best", "newest", "name"] as const;
export type DescriptionSort = (typeof DESCRIPTION_SORTS)[number];

/** The Model filter's value for the descriptions in your own words. */
export const MODEL_BY_YOU = "you";

/** One picture of the tab's list: its description on one line, the words searched marked, its state. */
export interface DescriptionRow extends Omit<DescriptionRowDTO, "marks" | "state"> {
  marks: { start: number; end: number }[];
  state: Show;
}

/** A page of the list, and how many pictures the query finds. */
export interface DescriptionPage {
  rows: DescriptionRow[];
  total: number;
}

/** The heading's and the menus' counts. */
export interface DescriptionCounts extends Omit<DescriptionCountsDTO, "models"> {
  models: DescriptionModel[];
}

const showOf = (code: string): Show => SHOWS.find((s) => s === code) ?? "described";

const rowOf = (r: DescriptionRowDTO): DescriptionRow => ({ ...r, marks: r.marks ?? [], state: showOf(r.state) });

/** A page of the pictures the query finds, from offset, at most limit. Stopped when a newer read starts. */
export const descriptionList = (q: DescriptionQuery, offset: number, limit: number): Stoppable<DescriptionPageDTO> =>
  DescriptionsService.List(q, offset, limit);

/** The IDs of every picture the query finds, in the list's order: what Ctrl+A picks (board 113, D6). */
export const descriptionFiles = (q: DescriptionQuery): Promise<number[]> =>
  DescriptionsService.Files(q).then((ids) => ids ?? []);

/** The rows of these files, in their order, as the list has them but without a score: what Reading walks (board 239). */
export const descriptionRowsOf = (q: DescriptionQuery, files: readonly number[]): Promise<DescriptionRow[]> =>
  DescriptionsService.RowsOf(q, [...files]).then((rows) => (rows ?? []).map(rowOf));

/** A page as the tab holds it: its lists never null. */
export const descriptionPageOf = (p: DescriptionPageDTO): DescriptionPage => ({
  rows: (p.rows ?? []).map(rowOf),
  total: p.total,
});

/** The heading's and the menus' counts. */
export const descriptionCounts = (): Promise<DescriptionCounts> =>
  DescriptionsService.Counts().then((c) => ({ ...c, models: c.models ?? [] }));

/** A file's whole description, for Reading. */
export const readDescription = (file: number): Promise<Description> => DescriptionsService.Of(file).then(descriptionOf);

/** Puts your words in place of the model's description: shown and searched; the model's stays under Earlier. */
export const editDescription = (file: number, text: string): Promise<void> => DescriptionsService.Edit(file, text);

/** Takes your words away: the model's description is shown again. */
export const removeDescription = (file: number): Promise<void> => DescriptionsService.Remove(file);

/** How a description suggests a tag (board 111): its words, read like the tag by the text model, or both; "" in Tags like this sentence. */
export type TagBy = "words" | "reads_like" | "both" | "";
/** A tag and the text model's estimate, 0 to 1, that a text reads like it. */
export interface TagLike extends Omit<TagLikeDTO, "by"> {
  by: TagBy;
}
/** The tags a description suggests, best first, and where its text has their words (UTF-16 offsets). */
export interface DescriptionTags {
  tags: readonly TagLike[];
  marks: readonly { start: number; end: number }[];
}
const TAG_BYS: readonly TagBy[] = ["words", "reads_like", "both"];
const likeOf = (l: TagLikeDTO): TagLike => ({ ...l, by: TAG_BYS.find((b) => b === l.by) ?? "" });
/** "Tags like this sentence" (board 111): the five tags whose descriptions read most like it; none without a text model. */
export const likeTags = (sentence: string): Promise<TagLike[]> =>
  DescriptionsService.LikeTags(sentence).then((l) => (l ?? []).map(likeOf));
/** "Tags it suggests" (board 111): the tags the file's description suggests, and the words that matched. */
export const suggestedTags = (file: number): Promise<DescriptionTags> =>
  DescriptionsService.SuggestedTags(file).then((d: DescriptionTagsDTO) => ({
    tags: (d.tags ?? []).map(likeOf),
    marks: d.marks ?? [],
  }));

// ---- the asks (board 97) ----

export type { DescribeScope };

/** The kinds of an ask: the pictures picked, a folder, a tag. */
export type ScopeKind = "files" | "dir" | "tag";

/** One ask in the Queue's "Asked for": its state narrowed. */
export interface DescribeAsk extends Omit<DescribeAskDTO, "state" | "scope"> {
  scope: DescribeScope;
  state: AskState;
}
/** Working on it, waiting its turn, done, or done for now and following a folder. */
export type AskState = "working" | "waiting" | "done" | "following";
const ASK_STATES: readonly AskState[] = ["working", "waiting", "done", "following"];

const askOf = (a: DescribeAskDTO): DescribeAsk => ({
  ...a,
  state: ASK_STATES.find((s) => s === a.state) ?? "waiting",
});

/** An ask's scope with nothing set: what each kind fills in. */
export const scopeOf = (kind: ScopeKind, part: Partial<DescribeScope> = {}): DescribeScope => ({
  kind,
  files: [],
  dir: 0,
  below: false,
  tag: 0,
  suggested: false,
  again: false,
  follow: false,
  pastHolds: false,
  ...part,
});

/** What an ask would do: the pictures, those described already, the time; a folder's path or a tag's name. */
export const describePlan = (scope: DescribeScope): Promise<DescribePlan> => DescribeService.Plan(scope);

/** Asks for the scope's pictures to be described; picked ones go first, then folders and tags in the order asked. */
export const describeAsk = (scope: DescribeScope): Promise<DescribeAsked> => DescribeService.Ask(scope);

/** The asks, the first asked first. */
export const describeAsks = (): Promise<DescribeAsk[]> => DescribeService.Asks().then((l) => (l ?? []).map(askOf));

/** Takes an ask's pictures not described yet out of the line; what is described stays. */
export const cancelAsk = (id: number): Promise<void> => DescribeService.Cancel(id);

/** The whole-library switch, how much is described and what the rest would take. */
export const describeLibrary = (): Promise<DescribeLibrary> => DescribeService.Library();

/** Switches describing the whole library on or off. */
export const setDescribeLibrary = (on: boolean): Promise<void> => DescribeService.SetLibrary(on);

/** Go refuses Cancel of an ask that is over with this. */
export const REASON_ASK_UNKNOWN = "ask_unknown";

// ---- the description groups (ADR 0080, board 241) ----

/** Go refuses the description groups with this while no text model is in use. */
export const REASON_NO_TEXT_MODEL = "no_text_model";

/** One description group as the side lists it: a look-alike group's row, and the description it is named by. */
export interface DescriptionGroup extends LookalikeGroup {
  /** The description of the file the group is named by, on one line, cut at 160 characters. */
  text: string;
}

/** A page of the description groups, as a page of the look-alike groups. */
export interface DescriptionGroupPage extends Omit<LookalikePage, "groups"> {
  groups: DescriptionGroup[];
}

/** The description groups in an order, from offset, at most limit of them (100 at most). */
export const descriptionGroups = (
  order: LookalikeOrder,
  offset: number,
  limit: number,
): Stoppable<DescriptionGroupPage> =>
  DescriptionsService.Groups(order, offset, limit).then(({ page, texts }) => ({
    groups: (page.groups ?? []).map((g, i) => ({ ...g, others: g.others ?? [], text: texts?.[i] ?? "" })),
    total: page.total,
    files: page.files,
    tau: page.tau,
    minTau: page.minTau,
    maxTau: page.maxTau,
  }));

/** Raises the likeness two descriptions need by a step and makes the groups again; the new likeness. */
export const descriptionGroupsTighter = (): Promise<number> => DescriptionsService.GroupsTighter();
/** Lowers it by a step, as descriptionGroupsTighter. */
export const descriptionGroupsLooser = (): Promise<number> => DescriptionsService.GroupsLooser();
/** Calls back when the description groups were made again. Returns the function that stops it. */
export const onDescriptionGroupsChanged = (fn: () => void): (() => void) => on(DescgroupsChanged, () => fn());
