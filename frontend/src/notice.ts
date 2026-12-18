// The toast: what just happened, shown for a few seconds.

import { signal } from "@preact/signals";
import type { ExtensionActReply, ExtensionRan, MetadataResult, NsfwFolder, NsfwPlace, Step, UndoLeft } from "./api";
import { isUndoToast, offersOf } from "./noticetext";

/** What just happened, for the toast: paths copied, files moved to the recycle bin, files left alone, missing files removed or found again, copies of a duplicate moved to the recycle bin, images put first in the description model's line (board 83), picked files no longer there or put back first in their lines (board 108). */
export interface Counted {
  kind:
    | "copied"
    | "deleted"
    | "skipped"
    | "removed"
    | "back"
    | "duplicates"
    | "describing"
    | "notThere"
    | "retried"
    | "confirmedAll";
  count: number;
}

/** Missing files removed from the library while some were on disk again and kept (board 170): both counts. */
export interface MissingKept {
  kind: "missingKept";
  removed: number;
  back: number;
}

/** A file or folder renamed: its new name, how many files of its group were renamed with it, and how many kept their names, as theirs was taken. */
export interface Renamed {
  kind: "renamed";
  name: string;
  also?: number;
  kept?: number;
}

/** Subtitles that cannot be read (board 258), by their words in the menu. */
export interface SubtitlesFailed {
  kind: "subtitlesFailed";
  name: string;
}

/** Files marked NSFW, or the marks taken off (board 232): how many; how many stay so by the folder they lie in, and one such folder; and whether such files are hidden now. */
export interface NsfwFiles {
  kind: "nsfwFiles";
  on: boolean;
  count: number;
  stay: number;
  folder: NsfwFolder | null;
  hidden: boolean;
}

/** Folders marked NSFW with everything in them, or their marks taken off: the first one's name, how many, and the files in them. */
export interface NsfwDirs {
  kind: "nsfwDirs";
  on: boolean;
  name: string;
  folders: number;
  count: number;
  hidden: boolean;
}

/** Shift N on a folder inside a marked one: the folder whose mark it is. */
export interface NsfwInside {
  kind: "nsfwInside";
  folder: NsfwFolder;
}

/** Files copied or moved into a folder, or a picture from a web browser saved there (board 136): how many, and the folder, which Show opens. */
export interface Transferred {
  kind: "copiedTo" | "movedTo" | "webSaved";
  count: number;
  dest: string;
  dir: number;
  /** How many of them began or ceased to count as NSFW there (board 232). */
  nsfw?: NsfwPlace;
}

/** Files copied into a folder from its subfolders (board 55): how many, the folder, and how many subfolders. */
export interface CopiedUp {
  kind: "copiedUp";
  count: number;
  dest: string;
  subfolders: number;
}

/** Files imported from a folder into a library folder (board 54). */
export interface Imported {
  kind: "imported";
  count: number;
  dest: string;
}

/** The files an import found already in the library folder, tagged with its tags in place of a copy (board 219): how many, and the folder imported from; Show them and Undo. */
export interface ImportTagged {
  kind: "importTagged";
  count: number;
  from: string;
}

/** Compare closed on the one file left (board 220, 5); Undo brings the comparison back. */
export interface CompareClosed {
  kind: "compareClosed";
}

/** The library exported (board 43): how many files, and the file's name; Show in Explorer. */
export interface Exported {
  kind: "exported";
  files: number;
  name: string;
}

/** An export imported into the library (board 43): how many files matched, and its step, which the toast's Undo undoes. */
export interface ExportImported {
  kind: "exportImported";
  files: number;
  step: number;
}

/** Metadata files written (board 118): what the writing did, whose step the toast's Undo undoes. */
export interface MetadataWritten {
  kind: "metadataWritten";
  result: MetadataResult;
}

/** The data folder was moved, on the first start after it. */
export interface DataMoved {
  kind: "dataMoved";
}

/** A move of the data folder did not happen, on the first start after it. */
export interface DataNotMoved {
  kind: "dataNotMoved";
}

/** A tag answered in the review screen (board 4): its name and on how many files; of a conflict answered for its ticked files, how many stay in it (board 152). */
export interface Reviewed {
  kind: "confirmedTag" | "rejectedTag";
  name: string;
  count: number;
  left?: number;
}

/** A name no longer ignored (board 38): the library is merged again. */
export interface Unignored {
  kind: "unignored";
  name: string;
}

/** A damaged library.db was replaced by the copy made at atMs, on the first start after (board 44). */
export interface Restored {
  kind: "restored";
  atMs: number;
}

/** A restore the owner chose was dropped at the start: the copy made at atMs was gone (board 122). */
export interface RestoreDropped {
  kind: "restoreDropped";
  atMs: number;
}

/** A damaged thumbs.db was set aside and the thumbnails are made again (board 44). */
export interface ThumbsRemade {
  kind: "thumbsRemade";
}

/** A damaged vectors.db was set aside and image search is made again (board 44). */
export interface VectorsRemade {
  kind: "vectorsRemade";
}

/** A folder was added to the library: its pictures are read in the background; the toast leads to the Queue. */
export interface LibraryAdded {
  kind: "libraryAdded";
}

/** A step of undo just made (ADR 0046 §3, board 42): the toast names it and offers Undo. */
export interface StepMade {
  kind: "step";
  step: Step;
}

/** Files added to a collection (board 41): how many went in and how many were in it already; Undo. */
export interface Added {
  kind: "added";
  /** The collection's name; empty for favourites. */
  name: string;
  favourites: boolean;
  added: number;
  already: number;
}

/** A step undone, which Redo does again. */
export interface StepUndone {
  kind: "undone";
  step: Step;
}

/** Several steps undone at once by "Undo to here" (UX review M2): how many. */
export interface StepsUndone {
  kind: "undoneSteps";
  count: number;
}

/** A step done again, which Undo undoes. */
export interface StepRedone {
  kind: "redone";
  step: Step;
}

/** A file step undone in part: how many files were turned, and those left with why; "Show them" (board 42). */
export interface Partly {
  kind: "partly";
  step: Step;
  done: number;
  left: readonly UndoLeft[];
}

/** The photo tagger's rule set on folders (board 48): the mode, the first folder's name, how many, and the files it made due or took JoyTag's tags off; Undo. */
export interface PhotoRuleSet {
  kind: "photoRule";
  mode: "always" | "never" | "";
  name: string;
  folders: number;
  due: number;
  dropped: number;
}

/** An undo or a redo refused, with the reason code; "Show the history". */
export interface Refused {
  kind: "refused";
  step: Step;
  reason: string;
}

/** The models folder was moved (board 45): where to, and whether the old copies went to the recycle bin. */
export interface ModelsMoved {
  kind: "modelsMoved";
  path: string;
  binned: boolean;
}

/** A folder looked at for sequences (board 126): how many it suggests, and how many of them as Maybe; Show them opens the Sequences tab. */
export interface SequencesLooked {
  kind: "sequencesLooked";
  suggested: number;
  maybe: number;
}

/** The look-alike groups made again by Tighter or Looser (board 11): the likeness now, how many groups and files. */
export interface LookalikesMoved {
  kind: "lookalikes";
  tighter: boolean;
  /** The likeness two files need, from 0 to 1. */
  tau: number;
  groups: number;
  files: number;
}

/** The choice after a comparison of the taggers (board 47): the tagger kept, or the one made the default. */
export interface TaggerChosen {
  kind: "taggerChosen";
  name: string;
  made: boolean;
}

/** A kind of background work resumed with "Resume now" (board 61): its name. */
export interface Resumed {
  kind: "resumed";
  name: string;
}

/** Held work run now with "Resume now" (board 61), until the run-now limit; Stop ends it. */
export interface RunningNow {
  kind: "runningNow";
  untilMs: number;
}

/** A search with an outside image not taken (board 72): without the model, not an image, of a format not approved, or too many. */
export interface ImageRefused {
  kind: "imageSearch";
  refusal: "noCard" | "noModel" | "notImage" | "notSearched" | "tooMany";
}

/** A picture dragged from a web browser not saved (board 136): Go's reason, and the host of a fetch that failed. */
export interface WebRefused {
  kind: "webRefused";
  reason: string;
  host: string;
}

/** An outside image saved to a folder (board 72): its name and the folder, which Show opens. */
export interface ImageSaved {
  kind: "imageSaved";
  name: string;
  folder: string;
  /** The folder's ID when the library knows it, 0 otherwise. */
  dir: number;
}

/** Del, or Move to the recycle bin, while deleting is switched off (board 129): Open Settings leads to the switch. */
export interface DeletingOff {
  kind: "deletingOff";
}

/** The suggested copy kept in every exact group shown (board 173): the copies moved to the recycle bin and from how many groups, and those that stayed, refused by the bin or changed on disk. Undo while some moved. */
export interface BulkKept {
  kind: "bulkKept";
  recycled: number;
  groups: number;
  left: number;
}

/** Settings put back to their defaults (UX I5): the Limits of background work, or where tags show; Put back restores what was there. */
export interface DefaultsBack {
  kind: "defaultsBack";
  what: "limits" | "tagDisplay";
}

/** A key or a command that did nothing, and why: nothing ticked for Review's keys, nothing to undo, only folders to recycle; P with no face looked for, as no person tag has Recognise by face on or the picture is no photo (board 183). */
export interface Hinted {
  kind: "hint";
  hint: "tickFirst" | "nothingToUndo" | "foldersKept" | "nothingToPaste" | "facesOff" | "facesNotPhoto";
}

/** A colour's code put on the clipboard (board 79). */
export interface ColourCopied {
  kind: "colourCopied";
  hex: string;
}

/** The addresses of a model's files put on the clipboard (board 87). */
export interface AddressesCopied {
  kind: "addressesCopied";
  count: number;
}

/** The SHA-256 of one of a model's files put on the clipboard (board 217). */
export interface ShaCopied {
  kind: "shaCopied";
  name: string;
}

/** Files and folders cut or copied (board 23): how many, whether cut, and whether only the app holds them, the system's clipboard having taken nothing. */
export interface FilesClipped {
  kind: "filesClipped";
  count: number;
  cut: boolean;
  appOnly: boolean;
}

/** A picture's description put on the clipboard (board 83). */
export interface DescriptionCopied {
  kind: "descriptionCopied";
}

/** "Suggest tags" ran (board 91): files scored by the rules, and whether the description model looks at them next, has looked at them all, or is not in use. */
export interface Suggested {
  kind: "suggested";
  end: "noModel" | "allChecked" | "checking";
  count: number;
  /** The pictures the description model looks at next. */
  checks: number;
}

/** The description model's checks ran out (board 91, 5): how many it looked at, and how many could not be read. */
export interface Checked {
  kind: "checked";
  count: number;
  failed: number;
}

/** Pictures asked to be described (board 97): how many go in the line, how many were described already, and the folder or tag; "" for picked ones. */
export interface Asked {
  kind: "asked";
  count: number;
  already: number;
  name: string;
}

/** The app was updated, at the first start after it (board 120, 8): What's new opens its notes. */
export interface Updated {
  kind: "updated";
  version: string;
}

/** An install that did not finish, at the next start of the old version (board 120, 16). */
export interface UpdateNotInstalled {
  kind: "updateNotInstalled";
  from: string;
  to: string;
}

/** A downloaded update that did not pass its check (board 120, 15): it was thrown away. */
export interface UpdateCheckFailed {
  kind: "updateCheckFailed";
  version: string;
}

/** An extension's command ended (board 195, 5, 6 and 9): how, with the names of the extension and the command as the owner reads them; Undo while it wrote. */
export interface ExtensionRanTold {
  kind: "extensionRan";
  ran: ExtensionRan;
  extension: string;
  command: string;
}

/** A press of an extension's dialog or place was answered (board 198, 196, 197): the tool's words, what it wrote with Undo, the first refusal; with the extension's name and the dialog's or the place's title. */
export interface PlaceReplied {
  kind: "placeReplied";
  reply: Pick<ExtensionActReply, "toast" | "written" | "refused">;
  extension: string;
  command: string;
}

/** A toast an extension's own component asked for (board 199, smidja.toast): its words, the extension named after them. */
export interface CanvasSaid {
  kind: "canvasSaid";
  text: string;
  extension: string;
}

/** A call of an extension's component the app refused for a permission it lacks (board 199, "A call refused"): the app's words, and Open its permissions. At most one a minute per extension (extensioncanvas.ts). */
export interface CanvasDenied {
  kind: "canvasDenied";
  id: string;
  name: string;
  permission: string;
}

/** An extension switched off after three failures in a minute (board 193): Switch on, or open its page. */
export interface ExtensionOff {
  kind: "extensionOff";
  id: string;
  name: string;
}

/** An extension its source revoked, switched off (board 211): the version ("" when its key was revoked) and the source's name; Open its page. */
export interface ExtensionRevoked {
  kind: "extensionRevoked";
  id: string;
  name: string;
  version: string;
  source: string;
}

/** The daily check of the marketplace found updates not told before (board 210): Open Updates. */
export interface ExtensionUpdates {
  kind: "extensionUpdates";
  count: number;
}

/** An extension installed after its review (board 190), switched on or left off as the review said. */
export interface ExtensionAdded {
  kind: "extensionAdded";
  id: string;
  name: string;
  on: boolean;
}

/** An extension updated to a version, or gone back to the one kept (board 192). */
export interface ExtensionVersion {
  kind: "extensionVersion";
  id: string;
  name: string;
  version: string;
  back: boolean;
}

/** An extension answered with a view the app does not draw (board 198, "The answer did not fit"): logged; Open its page. */
export interface ExtensionMisfit {
  kind: "extensionMisfit";
  id: string;
  name: string;
}

/** The app ended during a call to an extension (board 193): switch them off, or keep them on. */
export interface ExtensionsCrashed {
  kind: "extensionsCrashed";
  id: string;
  name: string;
}

export type Notice =
  | NsfwFiles
  | NsfwDirs
  | NsfwInside
  | CompareClosed
  | ImportTagged
  | ExtensionRanTold
  | PlaceReplied
  | CanvasSaid
  | CanvasDenied
  | ExtensionsCrashed
  | ExtensionOff
  | ExtensionRevoked
  | ExtensionUpdates
  | ExtensionMisfit
  | ExtensionAdded
  | ExtensionVersion
  | Updated
  | UpdateNotInstalled
  | UpdateCheckFailed
  | Asked
  | ColourCopied
  | DescriptionCopied
  | Suggested
  | Checked
  | AddressesCopied
  | ShaCopied
  | FilesClipped
  | ImageRefused
  | ImageSaved
  | WebRefused
  | DeletingOff
  | DefaultsBack
  | BulkKept
  | Hinted
  | Counted
  | MissingKept
  | Renamed
  | SubtitlesFailed
  | Transferred
  | CopiedUp
  | Imported
  | Exported
  | ExportImported
  | MetadataWritten
  | DataMoved
  | DataNotMoved
  | Reviewed
  | Unignored
  | Restored
  | RestoreDropped
  | ThumbsRemade
  | VectorsRemade
  | LibraryAdded
  | StepMade
  | Added
  | StepUndone
  | StepsUndone
  | StepRedone
  | Partly
  | Refused
  | PhotoRuleSet
  | ModelsMoved
  | LookalikesMoved
  | SequencesLooked
  | TaggerChosen
  | Resumed
  | RunningNow;

export const notice = signal<Notice | null>(null);

let said = 0;

/** Which toast this is, counted up: a new one, even with the same words, is a new Toast with its own time. */
export const noticeKey = (): number => said;

/** The toasts that wait for a toast with Undo to go, oldest first (UX review M1); at most WAITING. */
const waiting: Notice[] = [];
const WAITING = 3;

/** Whether a toast offers Undo: a toast without it waits behind it rather than take its Undo away. */
const holdsUndo = (n: Notice): boolean => offersOf(n).some((o) => o.act.id === "undo" || o.act.id === "undoImport");

/** Puts the toast up, as a new one with its own time. */
function show(next: Notice | null): void {
  said += 1;
  notice.value = next;
}

/** Takes the toast away: its close button, or its time is up (the Toast keeps the time); a toast that waited behind it comes up. */
export function dismiss(): void {
  show(waiting.shift() ?? null);
}

/** Shows a toast, in place of the one that is there; one without Undo waits while a toast with Undo is up, unless it is undo's own (Undid: …). */
export function say(next: Notice): void {
  const now = notice.value;
  if (now && holdsUndo(now) && !holdsUndo(next) && !isUndoToast(next)) {
    waiting.push(next);
    if (waiting.length > WAITING) waiting.shift();
    return;
  }
  show(next);
}
