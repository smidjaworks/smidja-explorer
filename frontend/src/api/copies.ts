// The UI's calls to Go: the copies of the library and the restore of one
// (board 122). Only the files of this folder talk to Go (ADR 0019).

import { LibraryCopies as LibraryCopiesEvent } from "../../bindings/events";
import type { CopySettings, LibraryCopies, LibraryCopy } from "../../bindings/reflib/internal/api/models";
import * as SettingsService from "../../bindings/reflib/internal/app/settingsservice";
import * as StartupService from "../../bindings/reflib/internal/app/feature/datafolder/startupservice";
import * as StorageService from "../../bindings/reflib/internal/app/feature/datafolder/storageservice";
import { on } from "./internal";
import { storageOf, type Storage } from "./storage";

export type { CopySettings, LibraryCopies, LibraryCopy };

/** The kinds of copy: made on the schedule, before a database update, or the library as it was before a restore. */
export type CopyKind = "scheduled" | "update" | "before_restore";
/** Why the last scheduled copy was not made. */
export type CopyFailed = "check_failed" | "disk_full" | "folder_away" | "write_failed";

/** The copies as Settings › Backup and transfer shows them. */
export const libraryCopies = (): Promise<LibraryCopies> => SettingsService.LibraryCopies();
/** Stores how often the library is copied and how many copies are kept; Go refuses what the setting does not offer. */
export const setLibraryCopies = (s: CopySettings): Promise<void> => SettingsService.SetLibraryCopies(s);
/** Has the copies go to a folder, "" for beside the library; those made before stay where they are. */
export const setCopiesFolder = (path: string): Promise<void> => SettingsService.SetCopiesFolder(path);
/** Makes a copy now, in the background, once the library passes its quick check. */
export const copyLibraryNow = (): Promise<void> => SettingsService.CopyLibraryNow();
/** Every copy of the library, of every kind, newest first. */
export const copyList = (): Promise<LibraryCopy[]> => SettingsService.CopyList().then((l) => l ?? []);
/** Writes the restore of a copy for the next start; with restart the app starts again now. */
export const restoreAtNextStart = (path: string, restart: boolean): Promise<void> =>
  SettingsService.RestoreAtNextStart(path, restart);
/** Clears a restore that waits for the next start. */
export const cancelRestore = (): Promise<void> => SettingsService.CancelRestore();
/** Calls back when a copy starts or ends, the settings change, or a restore is chosen or cancelled. */
export const onLibraryCopies = (fn: (status: LibraryCopies) => void): (() => void) => on(LibraryCopiesEvent, fn);
/** Removes the library as it was before a restore, and measures Storage again. */
export const removeBeforeRestore = (): Promise<Storage> => StorageService.RemoveBeforeRestore().then(storageOf);

/** The start-up window: every copy a restore can go back to, newest first. */
export const startupRestoreCopies = (): Promise<LibraryCopy[]> => StartupService.RestoreCopies().then((l) => l ?? []);
/** The start-up window: checks another copy and puts it in the library's place. */
export const startupRestoreFrom = (path: string): Promise<void> => StartupService.RestoreFrom(path);
/** The start-up window: drops the restore and starts with the library as it was. */
export const startupKeepLibrary = (): Promise<void> => StartupService.KeepLibrary();
