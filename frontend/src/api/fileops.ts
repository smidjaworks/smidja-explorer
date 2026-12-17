// The UI's calls to Go: renaming and new folders (board 15); copying and moving (board 23).
// Only the files of this folder talk to Go (ADR 0019).

import { TransferProgress as TransferEvent } from "../../bindings/events";
import type {
  ClipboardFiles,
  DirNode,
  FileRow,
  NameCheck,
  Transfer,
  TransferClash,
  TransferFailure,
} from "../../bindings/reflib/internal/api/models";
import * as FileOpsService from "../../bindings/reflib/internal/app/feature/browse/fileopsservice";
import { on } from "./internal";

/** A rename the owner can fix by typing: the reason is one of these, as the name check gives it. */
export const NAME_PROBLEMS: readonly string[] = [
  "name_empty",
  "name_chars",
  "name_end",
  "name_reserved",
  "name_long",
  "name_taken",
  "name_hidden",
];

/** What is wrong with a name in a folder; no problem when it may be used. current is the name being changed. */
export const checkName = (dir: number, name: string, current: string): Promise<NameCheck> =>
  FileOpsService.CheckName(dir, name, current);
/** Makes a folder; when the name is taken, the first free "name (2)". */
export const newFolder = (parent: number, name: string): Promise<DirNode> => FileOpsService.NewFolder(parent, name);
/** Renames a file without ever replacing another; the row as it now is. */
export const rename = (file: number, name: string): Promise<{ row: FileRow; kept: readonly string[] }> =>
  FileOpsService.Rename(file, name).then((r) => ({ row: r.row, kept: r.kept ?? [] }));
/** Renames a folder without ever replacing another; the folder as it now is. */
export const renameDir = (dir: number, name: string): Promise<DirNode> => FileOpsService.RenameDir(dir, name);

export type { Transfer, TransferClash, TransferFailure };
/** The owner's answer to a name that is taken. */
export type ClashChoice = "skip" | "keep_both" | "replace";
/** Where a transfer is. */
export type TransferPhase = "waiting" | "running" | "asking" | "done" | "cancelled";

/** Copies files and folders into a folder; the transfer's ID. Its progress arrives with onTransfer. */
export const copyTo = (files: readonly number[], dirs: readonly number[], dest: number): Promise<number> =>
  FileOpsService.Copy([...files], [...dirs], dest);
/** Moves files and folders into a folder; they keep their tags and notes. */
export const moveTo = (files: readonly number[], dirs: readonly number[], dest: number): Promise<number> =>
  FileOpsService.Move([...files], [...dirs], dest);
/** The transfers waiting, running and lately ended. */
export const transfers = (): Promise<Transfer[]> => FileOpsService.Transfers().then((t) => t ?? []);
/** Goes on after the taken name numbered clash (its seq); all answers every clash after it the same. Replace needs deleting switched on. */
export const answerClash = (transfer: number, clash: number, choice: ClashChoice, all: boolean): Promise<void> =>
  FileOpsService.AnswerClash(transfer, clash, choice, all);
/** Stops a transfer; what it finished stays. */
export const cancelTransfer = (transfer: number): Promise<void> => FileOpsService.CancelTransfer(transfer);
/** Starts a new transfer of what failed in one; its ID. */
export const retryTransfer = (transfer: number): Promise<number> => FileOpsService.RetryTransfer(transfer);
export type { ClipboardFiles };
/** Puts files and folders on the system's clipboard, copied or cut, so Explorer pastes them; copy_failed when it took nothing. */
export const clipFiles = (files: readonly number[], dirs: readonly number[], cut: boolean): Promise<void> =>
  FileOpsService.ClipFiles([...files], [...dirs], cut);
/** What files the system's clipboard holds: how many, whether cut, and whether the app put them there. */
export const clipboardFiles = (): Promise<ClipboardFiles> => FileOpsService.Clipboard();
/** Pastes the files on the system's clipboard into a folder, moving them when cut; the transfer's ID; no_clip_files when there are none. */
export const pasteFiles = (dest: number): Promise<number> => FileOpsService.PasteFiles(dest);
/** Puts text on the clipboard. */
export const copyText = (text: string): Promise<void> => navigator.clipboard.writeText(text);

/** Calls back on every change of a transfer. Returns the function that stops it. */
export const onTransfer = (fn: (transfer: Transfer) => void): (() => void) => on(TransferEvent, fn);
