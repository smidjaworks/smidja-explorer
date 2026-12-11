// The UI's calls to Go: find similar and the look-alike groups (ADR 0047 §5, §7; boards 25 and 11).
// Only the files of this folder talk to Go (ADR 0019).

import { LookalikesChanged as LookalikesChangedEvent } from "../../bindings/events";
import type {
  FileRow,
  LookalikeGroup as LookalikeGroupDTO,
  LookalikeMember as LookalikeMemberDTO,
} from "../../bindings/reflib/internal/api/models";
import * as LookalikeService from "../../bindings/reflib/internal/app/feature/lookalikes/lookalikeservice";
import { on, similarOf } from "./internal";
import type { Stoppable } from "./core";

/** Where find similar looks: every library folder, the folder it was asked from, or that folder and every one below it. */
export type SimilarScope = "library" | "folder" | "below";
export const SIMILAR_SCOPES: readonly SimilarScope[] = ["library", "folder", "below"];

/** No image similarity model is in use. */
export const REASON_NO_EMBEDDER = "no_embedder";
/** None of the files asked about has been read by the model yet. */
export const REASON_NOT_EMBEDDED = "not_embedded";
/** The group is no longer there: the groups were made again. */
export const REASON_LOOKALIKE_GROUP = "lookalike_group";
/** None of the files asked about has its layout read yet (ADR 0077). */
export const REASON_LAYOUT_NOT_READ = "layout_not_read";

/** What find similar orders by (board 221): the image similarity model's likeness, or where the lines and edges are, colour left out. */
export type SimilarBy = "content" | "layout";
export const SIMILAR_BY: readonly SimilarBy[] = ["content", "layout"];

/** What find similar is asked: one file, or several ("images like these"); dir is the folder of the scope. */
export interface SimilarQuery {
  files: readonly number[];
  scope: SimilarScope;
  dir: number;
}

/** The files found, most alike first, each with its cosine similarity; how many the scope holds and how many of them the model has read. */
export interface Similar {
  files: FileRow[];
  similarity: number[];
  inScope: number;
  read: number;
}

/** The best 200 files like the ones asked about, most alike first; the files asked about are left out. */
export const findSimilar = (q: SimilarQuery): Stoppable<Similar> =>
  LookalikeService.FindSimilar({ files: [...q.files], scope: q.scope, dir: q.dir, limit: 0 }).then(similarOf);

/** The best 200 files like the ones asked about in layout (board 221), most alike first, each with its layout likeness from 0 to 1; no model is needed. */
export const findSimilarByLayout = (q: SimilarQuery): Stoppable<Similar> =>
  LookalikeService.FindSimilarByLayout({ files: [...q.files], scope: q.scope, dir: q.dir, limit: 0 }).then(similarOf);

/** Why a file was found by layout (board 221): its likeness, the 256 cells of the files asked about and of it, each 0 to 1, and the cells that differ most. */
export interface LayoutWhy {
  score: number;
  asked: readonly number[];
  file: readonly number[];
  marked: readonly number[];
}

/** Why the file was found by layout from the files asked about. */
export async function layoutWhy(asked: readonly number[], file: number): Promise<LayoutWhy> {
  const res = await LookalikeService.LayoutWhy([...asked], file);
  return { score: res.score, asked: res.asked ?? [], file: res.file ?? [], marked: res.marked ?? [] };
}

/** Whether find similar can start (board 71): an image similarity model is in use, and the files it has read. */
export interface SimilarReady {
  inUse: boolean;
  read: readonly number[];
}

/** Whether an image similarity model is in use, and which of the files it has read. */
export async function similarReady(files: readonly number[]): Promise<SimilarReady> {
  const res = await LookalikeService.SimilarReady([...files]);
  return { inUse: res.inUse, read: res.read ?? [] };
}

/** The folder a file is in: the scope of a find similar from a screen with no folder open. */
export interface SimilarFolder {
  dir: number;
  name: string;
}

/** The folder the file is in. */
export const similarFolder = (file: number): Promise<SimilarFolder> => LookalikeService.SimilarFolder(file);

/** The order of the groups: the most files first, or the most alike first. */
export type LookalikeOrder = "largest" | "alike";

/** One group as the list shows it: by its medoid, the file most like the others, and two more of its files. */
export interface LookalikeGroup extends Omit<LookalikeGroupDTO, "others"> {
  others: FileRow[];
}

/** A page of the groups, how many there are and how many files they hold, the likeness two files need to be joined (0 to 1), and the bounds Looser and Tighter stop at. */
export interface LookalikePage {
  groups: LookalikeGroup[];
  total: number;
  files: number;
  tau: number;
  minTau: number;
  maxTau: number;
}

/** The groups in an order, from offset, at most limit of them (100 at most). */
export const lookalikeGroups = (order: LookalikeOrder, offset: number, limit: number): Stoppable<LookalikePage> =>
  LookalikeService.LookalikeGroups(order, offset, limit).then((page) => ({
    groups: (page.groups ?? []).map((g) => ({ ...g, others: g.others ?? [] })),
    total: page.total,
    files: page.files,
    tau: page.tau,
    minTau: page.minTau,
    maxTau: page.maxTau,
  }));
/** Why a file is in a look-alike group: the file it is named by, joined by mutual nearest pairs, or taken from a larger group that was split. */
export type LookalikeReason = "named" | "mutual" | "split";

/** A file of a group, its cosine similarity to the medoid (1 for the medoid), whether the two are each among the other's nearest at the group's likeness, why it is in the group, and its copies of one picture there: the copy shown lists the others, each of them names it (board 64). */
export interface LookalikeMember extends Omit<LookalikeMemberDTO, "reason" | "copies"> {
  reason: LookalikeReason;
  copies: readonly number[];
}

/** The narrowing of a reason Go sent; an unknown one reads as mutual. */
const lookalikeReason = (r: string): LookalikeReason => (r === "named" || r === "split" ? r : "mutual");

/** The files of a group, by its ID, each with its likeness to the medoid and why it is there. */
export const lookalikeGroupMembers = (id: number): Promise<LookalikeMember[]> =>
  LookalikeService.LookalikeGroupFiles(id).then((r) =>
    (r ?? []).map((m) => ({ ...m, reason: lookalikeReason(m.reason), copies: m.copies ?? [] })),
  );
/** The files of a group, by its ID. */
export const lookalikeGroupFiles = (id: number): Promise<FileRow[]> =>
  lookalikeGroupMembers(id).then((ms) => ms.map((m) => m.file));
/** Raises the likeness two files need by a step and makes the groups again; the new likeness. */
export const lookalikesTighter = (): Promise<number> => LookalikeService.LookalikesTighter();
/** Lowers the likeness two files need by a step and makes the groups again; the new likeness. */
export const lookalikesLooser = (): Promise<number> => LookalikeService.LookalikesLooser();
/** Says a group's files are not alike: the group goes. One step of undo. */
export const notAlike = (id: number): Promise<void> => LookalikeService.NotAlike(id);
/** Takes one file out of a group. One step of undo. */
export const takeOutOfGroup = (id: number, files: readonly number[]): Promise<void> =>
  LookalikeService.TakeOutOfGroup(id, [...files]);
/** Calls back when the groups were made again. Returns the function that stops it. */
export const onLookalikesChanged = (fn: () => void): (() => void) => on(LookalikesChangedEvent, () => fn());
