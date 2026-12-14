// The UI's calls to Go: files.
// Only the files of this folder talk to Go (ADR 0019).

import type {
  FileDetail,
  FileRow,
  IdentityChoice as IdentityChoiceDTO,
  MissingFile,
  SourceFit as SourceFitDTO,
} from "../../bindings/reflib/internal/api/models";
import * as LibraryService from "../../bindings/reflib/internal/app/libraryservice";
import * as NavService from "../../bindings/reflib/internal/app/feature/browse/navservice";
import { fitSourceOf, inFolder, noFilter, searchState } from "./internal";
import type { SearchState, SourceFit } from "./search";

export type SortKey = "created" | "modified" | "name" | "size" | "kind" | "ext" | "pixels";
/** A key a listing may be sent in: a folder's keys, "match", best match, or "position", a collection's "Your order"; those two only first and never stored with a folder (ADR 0045, 0046). */
export type ListKey = SortKey | "match" | "position";
/** One key of the order a listing is sent in. */
export interface ListBy {
  key: ListKey;
  ascending: boolean;
}

/** One key of an order, with its direction (ADR 0035). */
export interface SortBy {
  key: SortKey;
  ascending: boolean;
}

/** Stores the order picked in a folder; an empty one gives it back to the default. */
export const setOrder = (dir: number, order: readonly SortBy[]): Promise<void> => NavService.SetOrder(dir, [...order]);

/** Stores the kind filter picked in a folder, which it shows again when opened again; "" is every kind. */
export const setShows = (dir: number, shows: string): Promise<void> => NavService.SetShows(dir, shows);

/** Which of a folder's files are wanted, and in what order. No text and no kinds means all of them. */
export interface Listing {
  order: ListBy[];
  /** The search, in its syntax, which Go parses (ADR 0045): a part of a name outside the library. */
  text: string;
  kinds: string[];
  /** Tags every file must carry, confirmed. */
  allTags: number[];
  /** Tags every file must carry confirmed, suggested or Not sure: a tag clicked in the sidebar (board 53). */
  suggestedTags: number[];
  /** The expanded view: the files of every folder below as well. */
  recursive: boolean;
  /** The site the files came from, `-` for not known; "" for any (board 36). */
  site: string;
  /** The batch the files were saved in; 0 for any. */
  batch: number;
  /** Where a search looks: "folder", "below" or "library"; "" while nothing is searched. */
  scope: string;
  /** The collection whose files are listed, from every folder; 0 for none (ADR 0046). */
  collection: number;
}

/** A folder's files in order, by ID; rows are fetched for what is on screen. */
export interface FileList {
  ids: number[];
  /** When the first sort key is a date: that date of each file, in Unix ms, in the order of `ids`; empty otherwise. */
  times: number[];
  /** What the text searched for. */
  search: SearchState;
  /** With a sentence (like:"…"): how likely the model reckons it that the sentence describes each file, 0 to 1, in the order of `ids`; empty otherwise. */
  fit: number[];
  /** With a sentence: each source that found the file among its best, with its own estimate, in the order of `ids` (board 86); empty otherwise. */
  fitBy: SourceFit[][];
}

const fitOf = (f: SourceFitDTO): SourceFit => ({ source: fitSourceOf(f.source), estimate: f.estimate });

/** The files of a folder, in order, with their dates when the first key is a date (board 30). */
export async function filesIn(dir: number, listing: Listing): Promise<FileList> {
  const res = await LibraryService.Query(inFolder(dir, listing));
  const fitBy = (res.fitBy ?? []).map((by) => (by ?? []).map(fitOf));
  return { ids: res.ids ?? [], times: res.times ?? [], search: searchState(res.search), fit: res.fit ?? [], fitBy };
}

/** FileRow.thumbFailed of a file of its format that carries no embedded preview (contracts.ErrNoPreview, board 81). */
export const THUMB_NO_PREVIEW = "no_preview";

export const rows = (ids: number[]): Promise<FileRow[]> => LibraryService.Rows(ids).then((r) => r ?? []);

/** The files of a batch across the library, oldest first, as its row's small pictures are: what the look-only viewer walks from the Batches tab (board 57). */
export async function batchFiles(batch: number): Promise<number[]> {
  const res = await LibraryService.Query({ ...noFilter, batch, order: [{ key: "created", ascending: true }] });
  return res.ids ?? [];
}

/** The files of a folder and every folder below it, by name: what an import's result shows and the look-only viewer walks from it (boards 57 and 63). */
export async function folderFiles(dir: number): Promise<number[]> {
  const order: SortBy[] = [{ key: "name", ascending: true }];
  const res = await LibraryService.Query({ ...noFilter, dirs: [dir], recursive: true, order });
  return res.ids ?? [];
}
/** The files a tag is on, or only suggested on, across the library, newest first: the tag manager's third region (board 248). The settings' hidden and NSFW filters apply as to every read. */
export async function tagFiles(tag: number, suggested: boolean): Promise<number[]> {
  const res = await LibraryService.Query({ ...noFilter, allTags: [tag], tagStates: suggested ? ["suggested"] : [] });
  return res.ids ?? [];
}
/** Shows a file in Explorer. */
export const reveal = (id: number): Promise<void> => LibraryService.Reveal(id);
/** Opens a file with the program Windows has for its type. */
export const openExternal = (id: number): Promise<void> => LibraryService.OpenExternal(id);
/** Why the viewer could not draw an image at full size (board 181): the file gone or unreadable, its data damaged, a format the window cannot draw, or not known. */
export type PictureFailure = "gone" | "unreadable" | "damaged" | "format" | "unknown";

/** Narrows Go's code; one this build does not know is unknown. */
const failureOf = (code: string): PictureFailure =>
  code === "gone" || code === "unreadable" || code === "damaged" || code === "format" ? code : "unknown";

/** Asks Go why a file's full picture failed: the file on disk first, then its thumbnail's failure, then its format. */
export const pictureFailure = async (id: number): Promise<PictureFailure> =>
  failureOf(await LibraryService.PictureFailure(id));
/** Puts the paths of files and folders on the clipboard, one per line. */
export const copyPaths = (files: number[], dirs: number[]): Promise<void> => LibraryService.CopyPaths(files, dirs);
/** What a delete did: the files now in the recycle bin, and how many were left alone. */
export interface Deleted {
  recycled: number[];
  skipped: number;
}

/**
 * Moves files to the Windows recycle bin. The Go side refuses unless deleting
 * is switched on in the settings, and never deletes for good (ADR 0033).
 */
export async function deleteFiles(ids: number[]): Promise<Deleted> {
  const res = await LibraryService.Delete(ids);
  return { recycled: res.recycled ?? [], skipped: res.skipped };
}

/** The files a listing no longer found, last seen first (ADR 0024). */
export const missing = (): Promise<MissingFile[]> => LibraryService.Missing().then((r) => r ?? []);
/** How many files are missing. */
export const missingCount = (): Promise<number> => LibraryService.MissingCount();
/** What a removal of missing files did: the rows removed, and how many files were on disk again and kept. */
export interface Removed {
  removed: number[];
  back: number;
}
/** Removes the rows of missing files, with everything stored for them; never a file on disk. */
export async function removeMissing(ids: number[]): Promise<Removed> {
  const res = await LibraryService.RemoveMissing(ids);
  return { removed: res.removed ?? [], back: res.back };
}
/** Walks every library folder again, in the background. */
export const rescan = (): Promise<void> => LibraryService.Rescan();

/** A file that came back matching several missing files, and those files (ADR 0043, board 36). */
export interface IdentityChoice {
  file: MissingFile;
  candidates: MissingFile[];
}
/** The files that came back matching more than one missing file. */
export async function identityChoices(): Promise<IdentityChoice[]> {
  const got: IdentityChoiceDTO[] = (await LibraryService.IdentityChoices()) ?? [];
  return got.map((c) => ({ file: c.file, candidates: c.candidates ?? [] }));
}
/** Gives the file the row of the missing file chosen, with its tags, note, sources and batch; 0 keeps it as a new file. */
export const resolveIdentityChoice = (file: number, chosen: number): Promise<void> =>
  LibraryService.ResolveIdentityChoice(file, chosen);

/** Everything about one file: the viewer reads its note here. */
export const detail = (id: number): Promise<FileDetail> => LibraryService.Detail(id);
/** Tells the job queue which files the grid draws, in order: their jobs go first (ADR 0026). Sent by onscreen.ts, debounced. */
export const setVisible = (ids: readonly number[]): Promise<void> => LibraryService.SetVisible([...ids]);
/** Stores the note of a file. An empty text removes it. */
export const setNote = (id: number, note: string): Promise<void> => LibraryService.SetNote(id, note);
/** Keeps how the viewer turns a file: quarter turns clockwise. The file is never written (ADR 0042). */
export const setTurn = (id: number, turn: number): Promise<void> => LibraryService.SetTurn(id, turn);
