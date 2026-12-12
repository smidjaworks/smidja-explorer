// The UI's calls to Go: the picture the owner gives a tag (ADR 0078, boards 230 and 231).
// Only the files of this folder talk to Go (ADR 0019).

import type { FaceBox, HeldPicture, TagPicture } from "../../bindings/reflib/internal/api/models";
import * as LibraryService from "../../bindings/reflib/internal/app/libraryservice";
import * as TagService from "../../bindings/reflib/internal/app/tagservice";
import { noFilter } from "./internal";

/** The owner's picture of a tag: the version of the app's copy, the library's file it is from (0 for a file on disk) and whether that is gone, and the box cut. */
export type { TagPicture };
/** A file chosen on disk: held under `id` to place the square, or the library's own `file`; both 0 when cancelled. */
export type { HeldPicture };
/** What a tag's picture is cut from: a file of the library or the file held, the other 0, and the box in the picture before the owner's turn. */
export interface TagPictureCut {
  file: number;
  held: number;
  box: FaceBox;
}

/** Gives a tag a picture, in place of the one it had, as one step of undo. */
export const setTagPicture = (tag: number, cut: TagPictureCut): Promise<void> => TagService.SetPicture(tag, cut);
/** Takes the owner's picture of a tag away, as one step of undo. */
export const clearTagPicture = (tag: number): Promise<void> => TagService.ClearPicture(tag);
/** Asks for a picture on disk with the system's dialog, and holds it. */
export const chooseTagPicture = (title: string, filter: string): Promise<HeldPicture> =>
  TagService.ChoosePicture(title, filter);
/** Holds again the file on disk a tag's picture was cut from; tag_picture_gone when it is not there. */
export const holdTagPicture = (tag: number): Promise<HeldPicture> => TagService.HoldPictureOf(tag);
/** The small picture of the file held. */
export const heldPictureUrl = (id: number): string => `/heldpicture/${id}`;

/** The images with a tag across the library, the most recent first. */
export const imagesWithTag = (tag: number): Promise<number[]> =>
  LibraryService.Query({ ...noFilter, allTags: [tag], kinds: ["image"] }).then((r) => r.ids ?? []);
/** The images of the library a search finds, as the search field finds them, the most recent first. */
export const imagesFound = (text: string): Promise<number[]> =>
  LibraryService.Query({ ...noFilter, text, kinds: ["image"], scope: "library" }).then((r) => r.ids ?? []);
