// The UI's calls to Go: library folders.
// Only the files of this folder talk to Go (ADR 0019).

import {
  CollectionsChanged as CollectionsChangedEvent,
  CountsChanged as CountsChangedEvent,
  DescgroupsChanged as DescriptionGroupsChangedEvent,
  DescribeProgress as DescribeProgressEvent,
  DescriptionsChanged as DescriptionsChangedEvent,
  DirsChanged as DirsChangedEvent,
  FilesChanged as FilesChangedEvent,
  LibraryScan as LibraryScanEvent,
  LookalikesChanged as LookalikesChangedEvent,
  ModelsChanged as ModelsChangedEvent,
  SequencesChanged as SequencesChangedEvent,
  PinsChanged as PinsChangedEvent,
  SourcesChanged as SourcesChangedEvent,
  TagsChanged as TagsChangedEvent,
  ThumbsCleanup as ThumbsCleanupEvent,
  ThumbsReady as ThumbsReadyEvent,
  UndoChanged as UndoChangedEvent,
  VideoSupport as VideoSupportEvent,
  ViewsChanged as ViewsChangedEvent,
} from "../../bindings/events";
import type {
  ExcludedDir,
  FolderOverlap,
  LibraryDir,
  ScanStatus,
  ThumbCleanup,
  VideoSupport,
} from "../../bindings/reflib/internal/api/models";
import * as SettingsService from "../../bindings/reflib/internal/app/settingsservice";
import { gapCheck } from "../revs";
import { on } from "./internal";

/** The library folders, with their file counts and how far their walks are. */
export const libraryDirs = (): Promise<LibraryDir[]> => SettingsService.LibraryDirs().then((d) => d ?? []);
/** Asks for a folder with the dialog of the system. Empty means cancelled. */
export const pickFolder = (title: string): Promise<string> => SettingsService.PickFolder(title);
/** Marks a folder as a library folder. The Go side refuses what may not be one (ADR 0025). */
export const addLibraryDir = (path: string): Promise<void> => SettingsService.AddLibraryDir(path);
/** How many files of the library a folder holds, with its subfolders: what the questions of Remove from library and Exclude name (board 170). */
export const libraryFileCount = (path: string): Promise<number> => SettingsService.FolderFiles(path);
/** Takes a folder out of the library as one step of undo. Nothing is deleted. */
export const removeLibraryDir = (path: string): Promise<void> => SettingsService.RemoveLibraryDir(path);
/** The library folders that overlap the data or the models folder, made before Go refused it (board 160). */
export const folderOverlaps = (): Promise<FolderOverlap[]> => SettingsService.FolderOverlaps().then((o) => o ?? []);

/** What is left out of the library: the folders chosen here or holding a .ignore file, and the names. */
export interface Exclusions {
  dirs: ExcludedDir[];
  patterns: string[];
}
/** Reads what is left out of the library. */
export async function exclusions(): Promise<Exclusions> {
  const res = await SettingsService.Exclusions();
  return { dirs: res.dirs ?? [], patterns: res.patterns ?? [] };
}
/** Leaves a folder inside a library folder out of it. The Go side refuses any other folder. */
export const excludeDir = (path: string): Promise<void> => SettingsService.ExcludeDir(path);
/** Takes a folder chosen in the settings off the list of excluded folders. */
export const includeDir = (path: string): Promise<void> => SettingsService.IncludeDir(path);
/** Replaces the excluded names. */
export const setExcludePatterns = (names: string[]): Promise<void> => SettingsService.SetExcludePatterns(names);
/** Whether the clean-up of the thumbnails runs, and what its last run did. */
export const thumbCleanup = (): Promise<ThumbCleanup> => SettingsService.ThumbCleanup();
/** Runs the clean-up of the thumbnails now, in the background. */
export const cleanUpThumbs = (): Promise<void> => SettingsService.CleanUpThumbs();
/** Calls back when a clean-up of the thumbnails starts and ends. Returns the function that stops it. */
export const onThumbCleanup = (fn: (status: ThumbCleanup) => void): (() => void) => on(ThumbsCleanupEvent, fn);
/** The ffmpeg the videos are read with (board 255). */
export const videoSupport = (): Promise<VideoSupport> => SettingsService.VideoSupport();
/** Calls back when the videos are read with another ffmpeg, or none. Returns the function that stops it. */
export const onVideoSupport = (fn: (now: VideoSupport) => void): (() => void) => on(VideoSupportEvent, fn);
/** Shows the .ignore file of a folder in Explorer. */
export const showIgnoreFile = (path: string): Promise<void> => SettingsService.ShowIgnoreFile(path);

/** Calls back on every library.scan event. Returns the function that stops it. */
export const onLibraryScan = (fn: (status: ScanStatus) => void): (() => void) => on(LibraryScanEvent, fn);

/** Calls back with the folders a change on disk was listed in again. Returns the function that stops it. */
export const onDirsChanged = (fn: (dirs: number[]) => void): (() => void) =>
  on(DirsChangedEvent, (d) => fn(d.ids ?? []));

/** Calls back when too much changed on disk to name it. Returns the function that stops it. */
export const onFilesReset = (fn: () => void): (() => void) =>
  on(FilesChangedEvent, (d) => {
    if (d.reset) fn();
  });

/** Calls back with the files whose thumbnails were stored; all says too many to name. Returns the function that stops it. */
export const onThumbsReady = (fn: (files: number[], all: boolean) => void): (() => void) =>
  on(ThumbsReadyEvent, (d) => fn(d.ids ?? [], d.reset));

/** Calls back with the files whose tags changed; all says too many to name. Returns the function that stops it. */
export const onTagsChanged = (fn: (files: number[], all: boolean) => void): (() => void) =>
  on(TagsChangedEvent, (d) => fn(d.ids ?? [], d.reset));

/**
 * Calls back when an event that says what changed was missed, found by a gap in its revisions (ADR 0019):
 * what is shown should be read again. Returns the function that stops it.
 */
export function onMissedEvent(fn: () => void): () => void {
  const gap = gapCheck();
  const check = (name: string, rev: number): void => {
    if (gap(name, rev)) fn();
  };
  const stops = [
    on(FilesChangedEvent, (d) => check(FilesChangedEvent, d.rev)),
    on(DirsChangedEvent, (d) => check(DirsChangedEvent, d.rev)),
    on(ThumbsReadyEvent, (d) => check(ThumbsReadyEvent, d.rev)),
    on(TagsChangedEvent, (d) => check(TagsChangedEvent, d.rev)),
    on(PinsChangedEvent, (d) => check(PinsChangedEvent, d.rev)),
    on(SourcesChangedEvent, (d) => check(SourcesChangedEvent, d.rev)),
    on(CountsChangedEvent, (d) => check(CountsChangedEvent, d.rev)),
    on(ViewsChangedEvent, (d) => check(ViewsChangedEvent, d.rev)),
    on(CollectionsChangedEvent, (d) => check(CollectionsChangedEvent, d.rev)),
    on(UndoChangedEvent, (d) => check(UndoChangedEvent, d.rev)),
    on(DescribeProgressEvent, (d) => check(DescribeProgressEvent, d.rev)),
    on(DescriptionsChangedEvent, (d) => check(DescriptionsChangedEvent, d.rev)),
    on(ModelsChangedEvent, (d) => check(ModelsChangedEvent, d.rev)),
    on(LookalikesChangedEvent, (d) => check(LookalikesChangedEvent, d.rev)),
    on(DescriptionGroupsChangedEvent, (d) => check(DescriptionGroupsChangedEvent, d.rev)),
    on(SequencesChangedEvent, (d) => check(SequencesChangedEvent, d.rev)),
  ];
  return () => stops.forEach((stop) => stop());
}
