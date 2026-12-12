// The UI's calls to Go: files and folders marked NSFW (ADR 0079, boards 232 to 234).
// Only the files of this folder talk to Go (ADR 0019).

import { NsfwChanged as NsfwChangedEvent } from "../../bindings/events";
import type { NsfwFolder, NsfwMarked, NsfwPlace } from "../../bindings/reflib/internal/api/models";
import * as NsfwService from "../../bindings/reflib/internal/app/nsfwservice";
import { on } from "./internal";

/** A marked folder, the one a file or a folder in it is NSFW by; what a change of the marks did; and what moving or copying files did to what they count as. */
export type { NsfwFolder, NsfwMarked, NsfwPlace };
/** Why a file is NSFW (FileRow.nsfw): its own mark, or only the folder it lies in. */
export const NSFW_OWN = "own";
export const NSFW_BY_FOLDER = "folder";
/** The reason a folder or a file is refused by while such files are hidden. */
export const NSFW_HIDDEN = "nsfw_hidden";

/** Marks every file given, or takes the marks off when every one is NSFW already, as one step of undo. */
export const toggleNsfwFiles = (files: readonly number[]): Promise<NsfwMarked> => NsfwService.ToggleFiles([...files]);
/** Marks folders with everything in them, or takes their own marks off, as one step of undo. */
export const setNsfwDirs = (dirs: readonly number[], to: boolean): Promise<NsfwMarked> =>
  NsfwService.SetDirs([...dirs], to);
/** The nearest folder at or above each of these paths that is not hidden now, in their order. */
export const shownAbove = (paths: readonly string[]): Promise<string[]> =>
  NsfwService.ShownAbove([...paths]).then((r) => r ?? []);

/** The marks or the switch changed, and with them what every list holds. Returns the function that stops it. */
export const onNsfwChanged = (fn: () => void): (() => void) => on(NsfwChangedEvent, () => fn());
