// The only module that talks to Go (ADR 0019). Screens import from here,
// never from the generated bindings or from @wailsio/runtime.

import { Events, Window } from "@wailsio/runtime";
import * as AppService from "../bindings/reflib/internal/app/appservice";
import * as StartupService from "../bindings/reflib/internal/app/startupservice";
import * as NavService from "../bindings/reflib/internal/app/navservice";
import * as LibraryService from "../bindings/reflib/internal/app/libraryservice";
import * as SettingsService from "../bindings/reflib/internal/app/settingsservice";
import * as JobService from "../bindings/reflib/internal/app/jobservice";
import * as TagService from "../bindings/reflib/internal/app/tagservice";
import * as FileOpsService from "../bindings/reflib/internal/app/fileopsservice";
import * as PinService from "../bindings/reflib/internal/app/pinservice";
import * as SourceService from "../bindings/reflib/internal/app/sourceservice";
import * as ReviewService from "../bindings/reflib/internal/app/reviewservice";
import * as CollectionService from "../bindings/reflib/internal/app/collectionservice";
import * as UndoService from "../bindings/reflib/internal/app/undoservice";
import * as ViewService from "../bindings/reflib/internal/app/viewservice";
import {
  AppRequest as AppRequestEvent,
  BackgroundState as BackgroundStateEvent,
  CollectionsChanged as CollectionsChangedEvent,
  CountsChanged as CountsChangedEvent,
  DirsChanged as DirsChangedEvent,
  JobsProgress as JobsProgressEvent,
  FilesChanged as FilesChangedEvent,
  LibraryScan as LibraryScanEvent,
  ListingProgress as ListingEvent,
  PinsChanged as PinsChangedEvent,
  SourcesChanged as SourcesChangedEvent,
  TagsChanged as TagsChangedEvent,
  ThumbsCleanup as ThumbsCleanupEvent,
  ThumbsReady as ThumbsReadyEvent,
  TransferProgress as TransferEvent,
  UndoChanged as UndoChangedEvent,
  ViewsChanged as ViewsChangedEvent,
  WalkProgress as WalkEvent,
  WorkerState as WorkerStateEvent,
} from "../bindings/events";
import { SearchIndex as SearchIndexEvent } from "../bindings/events";
import type { BackgroundLimits, BackgroundLimitsDTO } from "../bindings/reflib/internal/api/models";
// The export and the import (board 43)
import * as ExportService from "../bindings/reflib/internal/app/exportservice";
import { ExchangeProgress as ExchangeEvent } from "../bindings/events";
import type {
  Exchange,
  ExportHeader as ExportHeaderDTO,
  ExportPlan,
  ExportRoot,
  LastExport,
  RootChoice,
  UnmatchedFile as UnmatchedFileDTO,
} from "../bindings/reflib/internal/api/models";
// Phase 4 screens, part 2 (WP11b): the governor's overrides, the backlog per model, the photo rule, the models on a file, tag scoring
import * as RoleService from "../bindings/reflib/internal/app/roleservice";
import type {
  DescribeProgress as DescribeProgressDTO,
  GPUReading,
  ModelOnFile as ModelOnFileDTO,
  RoleRuleChange,
  RoleRuleDTO,
  TagMatches as TagMatchesDTO,
  TagScoring,
  TagScoringState as TagScoringStateDTO,
} from "../bindings/reflib/internal/api/models";
// Find similar and the look-alike groups (boards 25 and 11)
import * as LookalikeService from "../bindings/reflib/internal/app/lookalikeservice";
import { LookalikesChanged as LookalikesChangedEvent } from "../bindings/events";
import type {
  LookalikeGroup as LookalikeGroupDTO,
  LookalikeMember as LookalikeMemberDTO,
} from "../bindings/reflib/internal/api/models";
// Tag identity (ADR 0049): other names, their checks and the relations
import type {
  AliasCheckDTO,
  AliasDTO,
  NameFromDTO,
  RelationDTO,
  RelatedDTO,
  SkippedAliasDTO,
  TagCompletion as TagCompletionDTO,
  TagInView,
  MediumInView as MediumInViewDTO,
  MediumTagInView,
} from "../bindings/reflib/internal/api/models";
import { gapCheck } from "./revs";
import type {
  AboutApp,
  AboutData,
  AboutLibrary,
  AboutWorker,
  BackgroundState,
  BatchDTO,
  BootInfo,
  CandidateDTO,
  Diagnostics,
  DirNode,
  DuplicateCopy as DuplicateCopyDTO,
  DuplicateGroup as DuplicateGroupDTO,
  FileDetail,
  FileRow,
  FileSource as FileSourceDTO,
  Filter,
  IdentityChoice as IdentityChoiceDTO,
  IgnoredNameDTO,
  JobFailure,
  JobStatus,
  EvidenceDTO,
  ExcludedDir,
  DataFolderInfo,
  MoveProgress,
  UpdateProgress,
  LibraryCheck,
  LibraryHealth,
  MoveTarget,
  LibraryDir,
  LicensedPart,
  Licences,
  ListingStatus,
  Location,
  MetadataExposure as MetadataExposureDTO,
  MetadataField as MetadataFieldDTO,
  MetadataPart as MetadataPartDTO,
  MissingFile,
  NameCheck,
  PanelDTO,
  PinDTO,
  PinList as PinListDTO,
  Problem,
  ReviewCount as ReviewCountDTO,
  ReviewEntryDTO,
  ReviewFileDTO,
  ReviewGroupDTO,
  Roots,
  ScanStatus,
  StartupChoice,
  StartupProblem,
  SettingsDTO,
  TagShowDTO,
  ListViewDTO as ListView,
  SiteCount,
  TagCount,
  TagDTO,
  TagOnFile,
  ThumbCleanup,
  Transfer,
  TransferClash,
  TransferFailure,
  TrayText,
  WalkStatus,
  WorkerState,
} from "../bindings/reflib/internal/api/models";
import type {
  AddResult as AddResultDTO,
  CollectionDTO,
  SavedQueryDTO,
  StepDTO,
  UndoHistory as UndoHistoryDTO,
  UndoLeft as UndoLeftDTO,
  UndoResult as UndoResultDTO,
  ViewDTO,
} from "../bindings/reflib/internal/api/models";
import type {
  RowMatch as RowMatchDTO,
  SearchIndex,
  SearchState as SearchStateDTO,
  SentenceState,
} from "../bindings/reflib/internal/api/models";

export type {
  AboutApp,
  AboutData,
  AboutLibrary,
  AboutWorker,
  BackgroundState,
  BootInfo,
  Diagnostics,
  DirNode,
  FileDetail,
  FileRow,
  JobFailure,
  JobStatus,
  ExcludedDir,
  DataFolderInfo,
  MoveProgress,
  UpdateProgress,
  LibraryCheck,
  LibraryHealth,
  MoveTarget,
  LibraryDir,
  LicensedPart,
  Licences,
  ListingStatus,
  Location,
  MissingFile,
  NameCheck,
  Problem,
  Roots,
  ScanStatus,
  StartupChoice,
  StartupProblem,
  SiteCount,
  TagCount,
  TagInView,
  TagOnFile,
  ThumbCleanup,
  TrayText,
  WalkStatus,
  WorkerState,
};

export { failInto, toApiError, type ApiError, type ErrorValues, type FailureSink } from "./apiError";

/** The name of an event the Go side sends, and what it carries. */
type EventName = keyof Events.CustomEvents;
type EventData<E extends EventName> = Events.WailsEventData<E>;

/** Calls back with the data of every event of this name. Returns the function that stops it. */
function on<E extends EventName>(name: E, fn: (data: EventData<E>) => void): () => void {
  return Events.On(name, (event) => fn(event.data));
}

export const boot = (): Promise<BootInfo> => AppService.Boot();
/** What the page "About and diagnostics" shows (board UiAbout). */
export const diagnostics = (): Promise<Diagnostics> => AppService.Diagnostics();
/** The last check of library.db, a full check running, and what the start did to a damaged file. */
export const libraryHealth = (): Promise<LibraryHealth> => AppService.LibraryHealth();
/** Starts the full check of library.db ("Check the library"). */
export const checkLibrary = (): Promise<void> => AppService.CheckLibrary();
/** What the app is built from that others made, with the licences' texts. */
export const licences = (): Promise<Licences> => AppService.Licences();

/** The settings, as the boot information carries them. */
export type Settings = SettingsDTO;
/** Stores the settings. */
export const saveSettings = (next: Settings): Promise<void> => SettingsService.Set(next);
/** Stores the UI's record of its open tabs; it comes back in the settings' `tabs`. */
export const saveTabs = (tabs: string): Promise<void> => SettingsService.SaveTabs(tabs);
/** Which parts of the viewer's panel are open: the file's and the metadata (board 31). */
export type Panel = PanelDTO;
/** Stores which parts of the viewer's panel are open; they come back in the settings' `panel`. */
export const savePanel = (panel: Panel): Promise<void> => SettingsService.SavePanel(panel);
/** Stores which headings of the sidebar are folded; they come back in the settings' `folded`. */
export const saveFolded = (folded: readonly string[]): Promise<void> => SettingsService.SaveFolded([...folded]);
/** Where one kind's tags show (ADR 0054): in the sidebar or not, on the tiles none, confirmed or suggested too, in the viewer confirmed or suggested too. */
export type TagShow = TagShowDTO;
/** Stores the tags pinned to the top of "Tags in this view", in order; they come back in the settings' `sidebarTags`. */
export const saveSidebarTags = (tags: readonly number[]): Promise<void> => SettingsService.SaveSidebarTags([...tags]);
/** Stores the one size of the tiles, the height of a tile's picture (board 66); it comes back in the settings' `tileSize`. */
export const saveTileSize = (px: number): Promise<void> => SettingsService.SaveTileSize(px);
/** How one list is shown: its sort and filters, by the list's name (board 50); it comes back in the settings' `lists`. */
export const saveList = (name: string, view: ListView): Promise<void> => SettingsService.SaveList(name, view);
export type { ListView };

/** Calls back on every worker.state event. Returns the function that stops it. */
export const onWorkerState = (fn: (state: WorkerState) => void): (() => void) => on(WorkerStateEvent, fn);

// ---- the window ----

export const minimiseWindow = (): Promise<void> => Window.Minimise();
export const toggleMaximiseWindow = (): Promise<void> => Window.ToggleMaximise();
export const closeWindow = (): Promise<void> => Window.Close();
/** The window over the whole screen, taskbar too, for the viewer's full screen (ADR 0042). */
export const fullScreen = (): Promise<void> => Window.Fullscreen();
export const leaveFullScreen = (): Promise<void> => Window.UnFullscreen();

// ---- the tray, closing and quitting (ADR 0040) ----

/** What Go asks of the UI (api.AskClose, AskQuit, ShowQueue). */
export const ASK_CLOSE = "ask_close";
export const ASK_QUIT = "ask_quit";
export const SHOW_QUEUE = "show_queue";
/** What closing the window does (Settings.closeAction). */
export const CLOSE_TO_TRAY = "tray";
export const CLOSE_QUITS = "quit";

/** Hands Go the text of the tray icon and its menu, from the catalogue. */
export const setTray = (text: TrayText): Promise<void> => AppService.SetTray(text);
/** Answers the first close: keep running in the tray, or quit; with dontAsk it is not asked again. */
export const answerClose = (keep: boolean, dontAsk: boolean): Promise<void> => AppService.AnswerClose(keep, dontAsk);
/** Ends the app as Quit in the tray's menu does: Go asks first while a copy or move runs. */
export const quit = (): Promise<void> => AppService.Quit();
/** Ends the app without asking. */
export const quitNow = (): Promise<void> => AppService.QuitNow();
/** The queue was opened: the tray stops asking for attention for the files failed so far. */
export const queueSeen = (): Promise<void> => AppService.QueueSeen();
/** Has the app start with Windows, in the tray, or not. */
export const setStartWithWindows = (on: boolean): Promise<void> => SettingsService.SetStartWithWindows(on);
/** Calls back with what Go asks of the UI. Returns the function that stops it. */
export const onAppRequest = (fn: (kind: string) => void): (() => void) => on(AppRequestEvent, (r) => fn(r.kind));

// ---- background work ----

/** The reasons of a pause (api.ReasonUserPause, ReasonGame, ReasonBattery). */
export const REASON_USER_PAUSE = "user_pause";
export const REASON_GAME = "game";
export const REASON_BATTERY = "battery";
export const REASON_DISK_FULL = "disk_full";
export const REASON_WRITE_FAILED = "write_failed";
export const REASON_LIBRARY_DAMAGED = "library_damaged";
/** The worker's state after it exited three times within a minute. */
export const WORKER_FAILED = "failed";

/** How far each kind of background work is. */
export const jobStatus = (): Promise<JobStatus[]> => JobService.Status().then((s) => s ?? []);
/** Whether background work runs, and why not. */
export const background = (): Promise<BackgroundState> => JobService.Background();
/** Holds all background work. What is on screen is made all the same (ADR 0026). */
export const pauseBackground = (): Promise<void> => JobService.Pause("");
export const resumeBackground = (): Promise<void> => JobService.Resume("");
/** Pauses one kind of work (board 61); a kind with no pause of its own is refused with kind_not_pausable. */
export const pauseKind = (kind: string): Promise<void> => JobService.Pause(kind);
/** Lets one kind go on; while all work is paused the other kinds stay paused. */
export const resumeKind = (kind: string): Promise<void> => JobService.Resume(kind);
/** Ends the kind's pause ("" all) and a timed pause, nothing more; with overrideHolds all work also runs on battery and past a full-screen program until the run-now limit (ADR 0021). */
export const resumeNow = (kind: string, overrideHolds: boolean): Promise<void> =>
  JobService.ResumeNow(kind, overrideHolds);
/** The kinds with a pause of their own (api.JobThumbnail, ...); the rest are refused with kind_not_pausable. */
export const PAUSABLE_KINDS: readonly string[] = [
  "thumbnail",
  "sources",
  "hash",
  "describe",
  "classify",
  "merge",
  "census",
  "lookalike",
  "search",
  "cleanup",
  "compare",
];
/** Refusals of a pause or a limit (api.ReasonKindNotPausable, ReasonLimitOutOfRange). */
export const REASON_KIND_NOT_PAUSABLE = "kind_not_pausable";
export const REASON_LIMIT_OUT_OF_RANGE = "limit_out_of_range";

/** The governor's numbers (Settings › Background work › Limits, board 61), and the limits as stored with their defaults and bounds. */
export type { BackgroundLimits, BackgroundLimitsDTO as LimitsState };
/** The limits as stored, with their defaults and bounds. */
export const backgroundLimits = (): Promise<BackgroundLimitsDTO> => SettingsService.BackgroundLimits();
/** Stores the limits; one out of its bounds refuses all with limit_out_of_range, its values naming the limit, min and max. */
export const setBackgroundLimits = (l: BackgroundLimits): Promise<void> => SettingsService.SetBackgroundLimits(l);
/** Goes back to the defaults and returns them. */
export const resetBackgroundLimits = (): Promise<BackgroundLimits> => SettingsService.ResetBackgroundLimits();
/** Lets the background work go on after a write failed. */
export const tryWritesAgain = (): Promise<void> => JobService.TryAgain();
/** Starts the worker again after it gave up. */
export const restartWorker = (): Promise<void> => JobService.RestartWorker();
/** The thumbnails that could not be made, the latest first. */
export const failures = (limit: number): Promise<JobFailure[]> => JobService.Failures("", limit).then((f) => f ?? []);
/** Puts every thumbnail that could not be made back in the queue. */
export const retryFailed = (): Promise<void> => JobService.RetryFailed("");
/** Shows the log in the file manager, in its folder. */
export const showLog = (): Promise<void> => AppService.ShowLog();
/** Where the data folder is and how much its databases hold. */
export const dataFolder = (): Promise<DataFolderInfo> => AppService.DataFolder();
/** Opens the data folder in Explorer. */
export const openDataFolder = (): Promise<void> => AppService.OpenDataFolder();
/** Asks for a folder to move the data folder to, and checks it; nothing moves yet. An empty path is cancelled. */
export const chooseDataFolder = (title: string): Promise<MoveTarget> => AppService.ChooseDataFolder(title);
/** Records the move and restarts the app, which copies the databases first. The old folder is kept. */
export const moveDataFolder = (path: string): Promise<void> => AppService.MoveDataFolder(path);
/** Opens the old data folder a move kept. */
export const openKeptCopy = (): Promise<void> => AppService.OpenKeptCopy();
/** Stops naming the old data folder; the folder is not touched. */
export const hideKeptCopy = (): Promise<void> => AppService.HideKeptCopy();

// ---- the start-up window ----

/** What stopped the start. */
export const startupProblem = (): Promise<StartupProblem> => StartupService.Problem();
/** Starts the app when the data folder is there now; false when it is still away. */
export const startupTryAgain = (): Promise<boolean> => StartupService.TryAgain();
/** Asks for another data folder; one with a library is used at once. */
export const startupChoose = (title: string): Promise<StartupChoice> => StartupService.Choose(title);
/** Starts a new, empty library in a folder the owner agreed to. */
export const startupStartNew = (path: string): Promise<void> => StartupService.StartNew(path);
export const startupQuit = (): Promise<void> => StartupService.Quit();
/** Starts moving the data folder, once; the app starts again when it is done. */
export const startupBeginMove = (): Promise<void> => StartupService.BeginMove();
/** How far moving the data folder is. */
export const startupMoveProgress = (): Promise<MoveProgress> => StartupService.MoveProgress();
/** Starts bringing the databases up to date, once; the app starts again when it is done. */
export const startupBeginUpdate = (): Promise<void> => StartupService.BeginUpdate();
/** How far bringing the databases up to date is, and why it failed. */
export const startupUpdateProgress = (): Promise<UpdateProgress> => StartupService.UpdateProgress();
/** Starts the check of library.db, once, then the update when one is due; the app starts again when both pass. */
export const startupBeginCheck = (): Promise<void> => StartupService.BeginCheck();
/** How far the check of library.db is, and what can be done when it failed. */
export const startupCheckProgress = (): Promise<LibraryCheck> => StartupService.CheckProgress();
/** Puts the copy from before the last update in the damaged file's place and starts the app. */
export const startupUseCopy = (): Promise<void> => StartupService.UseCopy();
/** Sets the damaged file aside and starts the app with a new library. */
export const startupStartFresh = (): Promise<void> => StartupService.StartFresh();
/** Starts the app with the damaged file, its background work paused. */
export const startupOpenAnyway = (): Promise<void> => StartupService.OpenAnyway();
/** Opens the folder of the log, from the start-up window. */
export const startupShowLog = (): Promise<void> => StartupService.ShowLog();

/** Why library.db is checked in the start-up window (LibraryCheck.reason). */
export type CheckReason = "updated" | "unclean" | "damaged";
/** Where the check in the start-up window is (LibraryCheck.state). */
export type CheckState = "checking" | "updating" | "passed" | "damaged";

/** Calls back on every jobs.progress event with its revision. Returns the function that stops it. */
export const onJobsProgress = (fn: (rev: number, jobs: JobStatus[]) => void): (() => void) =>
  on(JobsProgressEvent, (d) => fn(d.rev, d.jobs ?? []));

/** Calls back on every background.state event. Returns the function that stops it. */
export const onBackground = (fn: (state: BackgroundState) => void): (() => void) => on(BackgroundStateEvent, fn);

// ---- library folders ----

/** The library folders, with their file counts and how far their walks are. */
export const libraryDirs = (): Promise<LibraryDir[]> => SettingsService.LibraryDirs().then((d) => d ?? []);
/** Asks for a folder with the dialog of the system. Empty means cancelled. */
export const pickFolder = (title: string): Promise<string> => SettingsService.PickFolder(title);
/** Marks a folder as a library folder. The Go side refuses what may not be one (ADR 0025). */
export const addLibraryDir = (path: string): Promise<void> => SettingsService.AddLibraryDir(path);
/** Takes a folder out of the library. Nothing is deleted. */
export const removeLibraryDir = (path: string): Promise<void> => SettingsService.RemoveLibraryDir(path);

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
    on(ModelsChangedEvent, (d) => check(ModelsChangedEvent, d.rev)),
    on(LookalikesChangedEvent, (d) => check(LookalikesChangedEvent, d.rev)),
  ];
  return () => stops.forEach((stop) => stop());
}

// ---- navigation ----

export const roots = (): Promise<Roots> => NavService.Roots();
/** A call that can be stopped while it runs: the Go side's context is then done. */
export interface Stoppable<T> extends Promise<T> {
  cancel(): void;
}
export const openPath = (path: string): Stoppable<Location> => NavService.Open(path);
export const openDir = (dir: number): Stoppable<Location> => NavService.OpenDir(dir);
/** A folder as the library holds it, without reading the disk: during a long first listing, what is written so far. */
export const stored = (dir: number): Promise<Location> => NavService.Stored(dir);
/** Calls back while a long listing of a folder is written, with how many files it has so far. Returns the function that stops it. */
export const onListing = (fn: (status: ListingStatus) => void): (() => void) => on(ListingEvent, fn);
/** Walks everything below a folder outside the library, for its expanded view; walk.progress says how far. */
export const walk = (dir: number): Promise<void> => NavService.Walk(dir);
/** Stops the walk of a folder; what it found stays stored. */
export const stopWalk = (dir: number): Promise<void> => NavService.StopWalk(dir);
/** Calls back while a folder is walked for its expanded view, and once when the walk is done. Returns the function that stops it. */
export const onWalk = (fn: (status: WalkStatus) => void): (() => void) => on(WalkEvent, fn);
/** The subfolders of a folder, read from the disk: what the tree shows below it. */
export const children = (dir: number): Promise<DirNode[]> => NavService.Children(dir).then((d) => d ?? []);
/** Shows a folder in Explorer. */
export const revealDir = (dir: number): Promise<void> => NavService.Reveal(dir);

// ---- files ----

export type SortKey = "created" | "modified" | "name" | "size" | "kind" | "ext";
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

const noFilter: Filter = {
  missing: false,
  text: "",
  semantic: false,
  dirs: [],
  recursive: false,
  allTags: [],
  anyTags: [],
  noTags: [],
  tagStates: [],
  suggestedTags: [],
  needsReview: false,
  kinds: [],
  site: "",
  batch: 0,
  collection: 0,
  similarTo: 0,
  order: [],
};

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

/** The query of a listing in a folder: a site or a batch lists its files across the library, which the Go side keeps to library folders (ADR 0043), a collection its own files wherever they are; anything else lists the folder's. */
const inFolder = (dir: number, listing: Listing): Filter => ({
  ...noFilter,
  ...listing,
  dirs: listing.site !== "" || listing.batch !== 0 || listing.collection !== 0 ? [] : [dir],
});

/** A folder's files in order, by ID; rows are fetched for what is on screen. */
export interface FileList {
  ids: number[];
  /** When the first sort key is a date: that date of each file, in Unix ms, in the order of `ids`; empty otherwise. */
  times: number[];
  /** What the text searched for. */
  search: SearchState;
  /** With a sentence (like:"…"): how likely the model reckons it that the sentence describes each file, 0 to 1, in the order of `ids`; empty otherwise. */
  fit: number[];
}

/** The files of a folder, in order, with their dates when the first key is a date (board 30). */
export async function filesIn(dir: number, listing: Listing): Promise<FileList> {
  const res = await LibraryService.Query(inFolder(dir, listing));
  return { ids: res.ids ?? [], times: res.times ?? [], search: searchState(res.search), fit: res.fit ?? [] };
}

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
/** Shows a file in Explorer. */
export const reveal = (id: number): Promise<void> => LibraryService.Reveal(id);
/** Opens a file with the program Windows has for its type. */
export const openExternal = (id: number): Promise<void> => LibraryService.OpenExternal(id);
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
/** Stores the note of a file. An empty text removes it. */
export const setNote = (id: number, note: string): Promise<void> => LibraryService.SetNote(id, note);
/** Keeps how the viewer turns a file: quarter turns clockwise. The file is never written (ADR 0042). */
export const setTurn = (id: number, turn: number): Promise<void> => LibraryService.SetTurn(id, turn);

// ---- sources: sites and batches (ADR 0043, board 36) ----

/** The site of the files whose sources were read and named none: "Not known". */
export const SITE_UNKNOWN = "-";
/** A batch: files saved close together, from one site, into one folder. */
export type Batch = BatchDTO;
/** Where a file came from, and its batch. */
export interface FileSource extends Omit<FileSourceDTO, "sources" | "found" | "batch"> {
  sources: NonNullable<FileSourceDTO["sources"]>;
  found: string[];
  batch: Batch | null;
}
/** Part of the batches, newest first, with how many there are. */
export interface BatchPage {
  batches: Batch[];
  total: number;
}
/** The sites files of the library came from, with their counts, "not known" last. */
export const sites = (): Promise<SiteCount[]> => SourceService.Sites().then((r) => r ?? []);
/** The batches newest first, from offset, at most limit (500 at most). */
export async function batches(offset: number, limit: number): Promise<BatchPage> {
  const page = await SourceService.Batches(offset, limit);
  return { batches: page.batches ?? [], total: page.total };
}
/** When a batch of the Batches tab started (board 52): local time, a week from Monday. */
export type BatchWhen = "all" | "today" | "week" | "month" | "year";
/** What the Batches tab is sorted by: the start, the site, the files, the label or folder. */
export type BatchSort = "date" | "site" | "files" | "name";
/** What the Batches tab lists: the find, the site (SITE_UNKNOWN for none, empty for every one), When and the sort. */
export interface BatchListQuery {
  find: string;
  site: string;
  when: BatchWhen;
  sort: BatchSort;
  ascending: boolean;
}
/** A month the batches of a list by date start in: its first moment, local time, and how many. */
export interface BatchMonth {
  startMs: number;
  batches: number;
}
/** A site with how many batches came from it; SITE_UNKNOWN with no name for none. */
export interface BatchSiteCount {
  site: string;
  name: string;
  batches: number;
}
/** What a list of batches counts: those picked, every one, by site, and by month while sorted by date. */
export interface BatchSummary {
  total: number;
  all: number;
  sites: BatchSiteCount[];
  months: BatchMonth[];
}
/** Counts the batches a query picks (board 52), once per query. */
export async function batchSummary(q: BatchListQuery): Promise<BatchSummary> {
  const got = await SourceService.BatchSummary(q);
  return { total: got.total, all: got.all, sites: got.sites ?? [], months: got.months ?? [] };
}
/** The batches a query picks, in its order, from offset, at most limit (500 at most). */
export const batchList = (q: BatchListQuery, offset: number, limit: number): Promise<Batch[]> =>
  SourceService.BatchList(q, offset, limit).then((r) => r ?? []);
/** A batch by its ID, for one shown that the list does not hold. Rejects with REASON_BATCH_UNKNOWN once a grouping replaced it. */
export const batch = (id: number): Promise<Batch> => SourceService.Batch(id);
/** The reason of a batch the library no longer has. */
export const REASON_BATCH_UNKNOWN = "batch_unknown";
/** Opens a web address, such as a file's post, in the system's browser; Go opens only http and https. */
export const openURL = (url: string): Promise<void> => SourceService.OpenURL(url);
/** Labels a batch; an empty label takes it off. A labelled batch is never split or merged again. */
export const setBatchLabel = (id: number, label: string): Promise<void> => SourceService.SetBatchLabel(id, label);
/** Where a file came from and its batch, for the viewer's panel. */
export async function fileSource(id: number): Promise<FileSource> {
  const got = await SourceService.FileSource(id);
  return { ...got, sources: got.sources ?? [], found: got.found ?? [], batch: got.batch ?? null };
}
/** Calls back when the sites, the batches or a file's source may have changed (sources.changed). Returns the function that stops it. */
export const onSourcesChanged = (fn: () => void): (() => void) => on(SourcesChangedEvent, () => fn());

// ---- duplicates (ADR 0043, design board 12) ----

/** Why the copy suggested to keep was chosen: the largest; as large, with tags or a note; as large and as owned, the oldest. */
export type KeepReason = "largest" | "tags_or_note" | "oldest";
const keepReasons: readonly KeepReason[] = ["largest", "tags_or_note", "oldest"];
const keepReasonOf = (code: string): KeepReason => keepReasons.find((r) => r === code) ?? "oldest";

/** One file of a group: its row, its folder inside its library folder, its note, its site and the files it is a pair of. */
export interface DuplicateCopy extends Omit<DuplicateCopyDTO, "pairs"> {
  row: FileRow;
  /** The other files of the group it is a pair of; only these go when it is the copy kept. */
  pairs: readonly number[];
}
/** Files offered as copies of one picture: the same file (exact), or the same picture (near). */
export interface DuplicateGroup extends Omit<DuplicateGroupDTO, "files" | "copies" | "keepReason"> {
  copies: readonly DuplicateCopy[];
  keepReason: KeepReason;
}
/** Part of the groups, the same file first, with how many there are. */
export interface DuplicatePage {
  groups: DuplicateGroup[];
  total: number;
}
/** What became of one copy: in the recycle bin, and why not, or why its tags stayed with it. */
export interface DuplicateRemoval {
  id: number;
  recycled: boolean;
  /** A reason code; empty when all went well. */
  reason: string;
}

/** A group with each row beside what its card shows. */
function duplicateGroup(g: DuplicateGroupDTO): DuplicateGroup {
  const rows = new Map((g.files ?? []).map((r) => [r.id, r]));
  const copies: DuplicateCopy[] = [];
  for (const c of g.copies ?? []) {
    const row = rows.get(c.id);
    if (row) copies.push({ ...c, row, pairs: c.pairs ?? [] });
  }
  return { exact: g.exact, keep: g.keep, keepReason: keepReasonOf(g.keepReason), copies };
}

/** How the list of groups is narrowed and ordered (board 50): a copy's name, the kind, a library folder, the sort within each kind. */
export interface DuplicateQuery {
  find: string;
  /** "exact", "near", or "" for both. */
  kind: "" | "exact" | "near";
  /** The path of a library folder; "" for every one. */
  folder: string;
  /** "name" (the copy suggested to keep), "copies", "size" (the largest), or "" for the order found. */
  sort: "" | "name" | "copies" | "size";
  desc: boolean;
}
/** Every group, in the order found. */
export const ALL_DUPLICATES: DuplicateQuery = { find: "", kind: "", folder: "", sort: "", desc: false };

/** The groups not answered yet that the query keeps, the same file first, from offset, at most limit (100 at most). */
export async function duplicateGroups(q: DuplicateQuery, offset: number, limit: number): Promise<DuplicatePage> {
  const page = await LibraryService.DuplicateGroups(q, offset, limit);
  return { groups: (page.groups ?? []).map(duplicateGroup), total: page.total };
}
/** Keeps one copy beside the others of its group (board 51); one step of undo. */
export const keepCopy = (id: number): Promise<void> => LibraryService.KeepCopy(id);
/** Takes Keep on one copy back; one step of undo. */
export const unkeepCopy = (id: number): Promise<void> => LibraryService.UnkeepCopy(id);
/** Takes one copy out of its group for good: not a duplicate (not for the same file); one step of undo. */
export const notADuplicate = (id: number): Promise<void> => LibraryService.NotADuplicate(id);
/** How many groups there are. It finds them all: a quarter of a second at 150,000 files. */
export const duplicateCount = (): Promise<number> => LibraryService.DuplicateCount();
/** Remembers that every one of the files is kept: they are not offered together again. */
export const keepAllDuplicates = (ids: readonly number[]): Promise<void> => LibraryService.KeepAllDuplicates([...ids]);

/** Keeps one file and moves each of the others to the recycle bin, one at a time; each gets its own result. */
export async function removeDuplicates(keep: number, remove: readonly number[]): Promise<DuplicateRemoval[]> {
  const res = await LibraryService.RemoveDuplicates(keep, [...remove]);
  return (res.files ?? []).map((f) => ({ id: f.id, recycled: f.recycled, reason: f.reason ?? "" }));
}

// ---- metadata in the file (design board 31) ----

/** What the app knows of a file's metadata: no image, not read yet (it is read with the thumbnail), none in it, or found. */
export type MetadataState = "not_image" | "not_read" | "none" | "found";
/** The parts of the panel: camera (EXIF), text in the file (PNG text), description and rights (XMP, then IPTC and EXIF). */
export type MetadataPartCode = "camera" | "text" | "rights";
/** A field with a well-known meaning, which the UI names; "" for any other, shown under its own name. */
export type MetadataFieldCode =
  | ""
  | "camera"
  | "lens"
  | "taken"
  | "edited"
  | "exposure"
  | "software"
  | "location"
  | "title"
  | "creator"
  | "rights"
  | "description"
  | "comment";

const metadataStates: readonly MetadataState[] = ["not_image", "not_read", "none", "found"];
const metadataParts: readonly MetadataPartCode[] = ["camera", "text", "rights"];
const metadataFieldCodes: readonly MetadataFieldCode[] = [
  "camera",
  "lens",
  "taken",
  "edited",
  "exposure",
  "software",
  "location",
  "title",
  "creator",
  "rights",
  "description",
  "comment",
];

/** The parts of an exposure; each 0 when the file does not give it. */
export type MetadataExposure = MetadataExposureDTO;

/** One value of the metadata. */
export interface MetadataField {
  code: MetadataFieldCode;
  /** Where it was read: "exif", "xmp", "iptc" or "png". */
  origin: string;
  /** Its name as the file has it ("parameters", "Orientation", "xmp:CreatorTool"). */
  name: string;
  /** The value as written; empty for "exposure" and "location". */
  text: string;
  /** "taken" and "edited": the date in Unix ms; 0 when the text is no date, then the text is shown. */
  ms: number;
  /** "exposure" only. */
  exposure: MetadataExposure;
  /** "location" only: degrees, south and west negative. */
  lat: number;
  lon: number;
}

/** A part of the panel with its fields, in the order shown. */
export interface MetadataPart {
  code: MetadataPartCode;
  fields: MetadataField[];
}

/** The metadata embedded in a file, read-only. Parts are only those with a field. */
export interface FileMetadata {
  state: MetadataState;
  parts: MetadataPart[];
  /** IPTC keywords and XMP subjects, each once. They are not tags. */
  keywords: string[];
  /** Every other field, under its own name. */
  other: MetadataField[];
}

const isOneOf = <T extends string>(all: readonly T[], s: string): s is T => all.some((v) => v === s);

function toMetadataField(f: MetadataFieldDTO): MetadataField {
  return { ...f, code: isOneOf(metadataFieldCodes, f.code) ? f.code : "" };
}

function toMetadataParts(parts: MetadataPartDTO[] | null): MetadataPart[] {
  const out: MetadataPart[] = [];
  for (const p of parts ?? []) {
    if (isOneOf(metadataParts, p.code)) out.push({ code: p.code, fields: (p.fields ?? []).map(toMetadataField) });
  }
  return out;
}

/** The metadata embedded in a file, as the worker read it when it made the thumbnail. */
export async function fileMetadata(id: number): Promise<FileMetadata> {
  const m = await LibraryService.FileMetadata(id);
  return {
    state: isOneOf(metadataStates, m.state) ? m.state : "none",
    parts: toMetadataParts(m.parts),
    keywords: m.keywords ?? [],
    other: (m.other ?? []).map(toMetadataField),
  };
}

// ---- tags by hand (ADR 0034) ----

/** A tag of the vocabulary, with how many files carry it. */
export type Tag = TagDTO;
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
/** Stores what an image with the tag shows (ADR 0036). */
export const setTagDescription = (tag: number, text: string): Promise<void> => TagService.SetDescription(tag, text);

// ---- the tag manager, first version (board 32, ADR 0034) ----
// Every change sends tags.changed as a reset: every view reads its tags again.

/** The kinds a tag can be of (ADR 0049 §1). */
export type TagKind = "character" | "series" | "person" | "artist" | "medium" | "subject" | "general" | "meta";
/** Every tag, those on no file among them, counted over every file, hidden ones too. */
export const managedTags = (): Promise<Tag[]> => TagService.Managed().then((t) => t ?? []);
/** "New tag" (board 49): a tag on no file, of the kind a prefix in the text names, else of the kind given; refused with tag_name_taken or tag_name_is_alias. */
export const createTag = (kind: TagKind, text: string): Promise<Tag> => TagService.Create(kind, text);
/** "Merge into" a name no tag has (board 49): the tag takes the name and keeps its old one as an other name, in one step. */
export const renameTagKeeping = (tag: number, name: string): Promise<void> => TagService.RenameKeeping(tag, name);
/** Renames a tag; a name another tag of its kind has is refused with tag_name_taken, its values naming that tag. */
export const renameTag = (tag: number, name: string): Promise<void> => TagService.Rename(tag, name);
/** Which files a tag is for (ADR 0053): any, images only or videos only. */
export type TagMedia = "any" | "image" | "video";
/** Sets which files a tag is for, as one step of undo; the same value makes no step. */
export const setTagMedia = (tag: number, media: TagMedia): Promise<void> => TagService.SetMedia(tag, media);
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

// ---- tag identity (ADR 0049 §3, §4, §7) ----

/** An other name of a tag: its text, where it came from, its site, and whether it is under suspicion. */
export type OtherName = AliasDTO;
/** A row of Other names to check: the name, its tag, why, the count behind it, and the kind to preset. */
export type AliasCheck = AliasCheckDTO;
/** A tag of a relation, with the files it shares with the tag (0 for the stored ones). */
export type Related = RelatedDTO;
/** One relation of a tag: its code ("series", "drawn_by", ...), the kind of its tags, at most 50 of them and how many more. */
export interface Relation extends Omit<RelationDTO, "tags"> {
  tags: readonly Related[];
}
/** An other name an import did not add, and why. */
export type SkippedAlias = SkippedAliasDTO;
/** "This is a different tag": the other name comes off the tag and names a tag of the kind and name, made or found; one step. */
export const splitAlias = (tag: number, alias: string, kind: TagKind, name: string): Promise<Tag> =>
  TagService.SplitAlias(tag, alias, kind, name);
/** Other names to check, by tag and text. */
export const aliasesToCheck = (): Promise<AliasCheck[]> => TagService.AliasesToCheck().then((l) => l ?? []);
/** "It is the same": the other name is not listed again until its count doubles. */
export const keepAlias = (tag: number, alias: string): Promise<void> => TagService.KeepAlias(tag, alias);
/** A tag's relations: stored series and characters, the others from the files' confirmed tags. */
export const relatedTags = (tag: number): Promise<Relation[]> =>
  TagService.Related(tag).then((l) => (l ?? []).map((r) => ({ ...r, tags: r.tags ?? [] })));
/** Deletes a tag from every file, with its other names; the files stay. */
export const deleteTag = (tag: number): Promise<void> => TagService.Delete(tag);
/** Deletes every tag on no file, confirmed or suggested, and gives how many went. */
export const deleteEmptyTags = (): Promise<number> => TagService.DeleteEmpty();

// ---- the tag manager's second half (board 38, ADR 0045 §9) ----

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

// ---- the review screen (ADR 0045 §7, board 4) ----
// Every answer is one call over all its files; Go sends tags.changed after it, and counts.changed once it counted it.

/** What waits: a suggestion (60% and up), an unsure item (30% to 60%), a conflict, a new name, or a confirmed tag to check again (ADR 0049 §7). */
export type ReviewKind = "suggested" | "unsure" | "conflict" | "unresolved" | "recheck";
export const REVIEW_KINDS: readonly ReviewKind[] = ["suggested", "unsure", "conflict", "unresolved", "recheck"];
/** Where a new name came from: its producer, the sidecar's format, what of it, and the text as written. */
export type NameFrom = NameFromDTO;
/** What waits on a file: a kind of the screen, or a name of its evidence that is ignored. */
export type EntryKind = ReviewKind | "ignored";
/** How much waits of each kind, in all, and on how many files. */
export type ReviewCounts = Omit<ReviewCountDTO, "asOf">;
/** The review counts Go holds, and the library's write sequence they are as of (ADR 0051). */
export interface HeldReviewCounts {
  counts: ReviewCounts;
  asOf: number;
}
/** The files of one kind that share a key: a tag, a set of candidates, or a new name. */
export interface ReviewGroup extends Omit<ReviewGroupDTO, "kind" | "tags" | "series"> {
  kind: ReviewKind;
  /** For a new character a tagger gave, the series its tagger proposes (phase 4). */
  series?: readonly string[] | null;
  /** The tag of a suggestion or an unsure item; the candidates of a conflict; empty for a new name. */
  tags: readonly number[];
}
/** Part of the groups of a kind, the most files first, with how many there are. */
export interface ReviewGroupPage {
  groups: ReviewGroup[];
  total: number;
}
/** One file of a group, with the item that put it there, its confidence, 0 to 1, and the producers behind it. */
export interface ReviewFile extends Omit<ReviewFileDTO, "producers"> {
  producers: readonly string[];
}
/** One piece of evidence: its producer, the sidecar's format, what of it, the text as written, and what it gives; a model's ID and raw score, or the classifier's rule and its examples (phase 4). */
export interface Evidence
  extends
    Omit<EvidenceDTO, "model" | "raw" | "rule" | "positives" | "negatives">,
    Partial<Pick<EvidenceDTO, "model" | "raw" | "rule" | "positives" | "negatives">> {}
/** A tag an item proposes (0 for a new name), with its confidence and evidence. */
export interface Candidate extends Omit<CandidateDTO, "evidence"> {
  evidence: readonly Evidence[];
}
/** One thing waiting on a file, with its candidates and those of its kind that disagreed. */
export interface ReviewEntry extends Omit<ReviewEntryDTO, "kind" | "candidates" | "disagreed" | "series"> {
  kind: EntryKind;
  /** For a new character a tagger gave, the series its tagger proposes (phase 4). */
  series?: readonly string[] | null;
  candidates: readonly Candidate[];
  disagreed: readonly Candidate[];
}
/** Everything waiting on one file; due while the merge has still to read it. */
export interface FileReview {
  file: number;
  entries: readonly ReviewEntry[];
  due: boolean;
}
/** A tag to make of a new name: its key, the name and kind settled on, whether the key is kept as its other name, and a character's series. */
export interface NewTag {
  key: string;
  name: string;
  kind: TagKind;
  keepKey?: boolean;
  series?: readonly number[];
}

const reviewKindOf = (code: string): ReviewKind => REVIEW_KINDS.find((k) => k === code) ?? "suggested";
const countsOf = ({
  suggested,
  unsure,
  conflicts,
  newNames,
  newNamesFromSites,
  recheck,
  total,
  files,
  waiting,
}: ReviewCountDTO): ReviewCounts => ({
  suggested,
  unsure,
  conflicts,
  newNames,
  newNamesFromSites,
  recheck,
  total,
  files,
  waiting,
});
const heldOf = (d: ReviewCountDTO): HeldReviewCounts => ({ counts: countsOf(d), asOf: d.asOf });
const entryKindOf = (code: string): EntryKind => (code === "ignored" ? code : reviewKindOf(code));
const candidateOf = (c: CandidateDTO): Candidate => ({ ...c, evidence: c.evidence ?? [] });
const entryOf = (e: ReviewEntryDTO): ReviewEntry => ({
  ...e,
  kind: entryKindOf(e.kind),
  candidates: (e.candidates ?? []).map(candidateOf),
  disagreed: (e.disagreed ?? []).map(candidateOf),
});

/** How much waits in the review screen: the counts Go holds, at once. */
export const reviewCounts = (): Promise<HeldReviewCounts> => ReviewService.Counts().then(heldOf);
/** The library's write sequence now: what an answer that returns something else is counted by (ADR 0051 §4). */
export const reviewSeq = (): Promise<number> => ReviewService.Seq();
/** Where a group was found from (boards 50 and 60, "Found from"): a source without a model, one tagger by its model's ID, the image model's description or your examples. */
export type FoundFrom =
  "sidecar" | "keyword" | "filename" | "download" | "tagger" | `tagger:${string}` | "description" | "examples";
/** The "found from" of the sources without a model, in the order the picker lists them. */
export const FOUND_FROM: readonly FoundFrom[] = ["filename", "keyword", "sidecar", "download"];
/** The models "Found from" names (board 60): the taggers the merge counts, by model ID, and the image model, "" when none. */
export interface ReviewSources {
  taggers: readonly string[];
  embedder: string;
}
/** The models "Found from" names. */
export const reviewSources = (): Promise<ReviewSources> =>
  ReviewService.Sources().then((s) => ({ taggers: s.taggers ?? [], embedder: s.embedder }));
/** How the groups of one kind are narrowed and ordered (board 50). */
export interface ReviewQuery {
  /** Only new names that came with a site (the tag manager's "Names from sites"). */
  fromSites: boolean;
  find: string;
  /** A kind of tag; "" for every kind. */
  type: TagKind | "";
  /** A site's ID; "" for every site. */
  site: string;
  from: FoundFrom | "";
  /** "name", "type", "score", "files", "site", or "" for the most files first. */
  sort: "" | "name" | "type" | "score" | "files" | "site";
  desc: boolean;
}
/** Every group, the most files first. */
export const ALL_REVIEW: ReviewQuery = {
  fromSites: false,
  find: "",
  type: "",
  site: "",
  from: "",
  sort: "",
  desc: false,
};
/** The groups of one kind that the query keeps, in its order, from offset, at most limit (500 at most). */
export async function reviewGroups(
  kind: ReviewKind,
  offset: number,
  limit: number,
  q: ReviewQuery = ALL_REVIEW,
): Promise<ReviewGroupPage> {
  const page = await ReviewService.Groups(kind, q, offset, limit);
  const groups = (page.groups ?? []).map((g) => ({ ...g, kind: reviewKindOf(g.kind), tags: g.tags ?? [] }));
  return { groups, total: page.total };
}
/** The files of one group, the most confident first. */
export const reviewGroupFiles = (kind: ReviewKind, key: string): Promise<ReviewFile[]> =>
  ReviewService.GroupFiles(kind, key).then((f) => (f ?? []).map((r) => ({ ...r, producers: r.producers ?? [] })));
/** Everything waiting on one file, with its evidence. */
export async function fileReview(file: number): Promise<FileReview> {
  const got = await ReviewService.FileReview(file);
  return { file: got.file, entries: (got.entries ?? []).map(entryOf), due: got.due };
}
// Each answer returns the library's write sequence of its write (ADR 0051 §4).
/** Confirms tags on one file, in one call: "Confirm all" in the viewer, "Confirm N suggested" in review. */
export const confirmFile = (file: number, tags: readonly number[]): Promise<number> =>
  ReviewService.ConfirmFile(file, [...tags]);
/** Confirms a tag on files, in one call. */
export const confirmTag = (files: readonly number[], tag: number): Promise<number> =>
  ReviewService.Confirm([...files], tag);
/** Rejects a tag on files, in one call: it is never suggested on them again. */
export const rejectTag = (files: readonly number[], tag: number): Promise<number> =>
  ReviewService.Reject([...files], tag);
/** Answers a conflict on files: the tag chosen is confirmed and the other candidates rejected; 0 rejects them all. */
export const pickTag = (files: readonly number[], key: string, chosen: number): Promise<number> =>
  ReviewService.Pick([...files], key, chosen);
/** Makes a new name another name of a tag; every file with it then gets the tag suggested. */
export const mapName = (key: string, tag: number): Promise<number> => ReviewService.MapName(key, tag);
/** Makes a tag of each new name, of its kind. */
export const createTags = (names: readonly NewTag[]): Promise<Tag[]> =>
  ReviewService.CreateTags(
    names.map((n) => ({ ...n, keepKey: n.keepKey ?? false, series: [...(n.series ?? [])] })),
  ).then((t) => t ?? []);
/** The last row of "Another name for…" (board 49): makes a tag of the kind and name, and the new name its other name, in one step. */
export const mapToNewTag = (key: string, kind: TagKind, name: string): Promise<Tag> =>
  ReviewService.MapToNewTag(key, kind, name);
/** Answers Check again for a tag on files: kept, or taken off. */
export const recheck = (files: readonly number[], tag: number, keep: boolean): Promise<number> =>
  ReviewService.Recheck([...files], tag, keep);
/** Ignores names: they are not offered again. */
export const notATag = (keys: readonly string[]): Promise<number> => ReviewService.NotATag([...keys]);
/** Takes a name off the ignored names. */
export const stopIgnoring = (key: string): Promise<void> => ReviewService.StopIgnoring(key);
/** A name the merge drops, by key, and whether it came with the app or from the owner. */
export type IgnoredName = IgnoredNameDTO;
/** The ignored names: the owner's, then the built-in ones. */
export const ignoredNames = (): Promise<IgnoredName[]> => ReviewService.Ignored().then((k) => k ?? []);
/** What changed in one recount round of Go's counts (counts.changed, ADR 0051 §4): the small counts with their values, null when unchanged; the large ones named, to be read again. */
export interface CountsChange {
  asOf: number;
  review: HeldReviewCounts | null;
  sites: SiteCount[] | null;
  tagUses: boolean;
  suggested: boolean;
  inView: boolean;
}
/** Calls back with what changed whenever Go's counts change (counts.changed). Returns the function that stops it. */
export const onCountsChanged = (fn: (change: CountsChange) => void): (() => void) =>
  on(CountsChangedEvent, (d) =>
    fn({
      asOf: d.asOf,
      review: d.review ? heldOf(d.review) : null,
      sites: d.sites,
      tagUses: d.tagUses,
      suggested: d.suggested,
      inView: d.inView,
    }),
  );

// ---- renaming and new folders (board 15) ----

/** A rename the owner can fix by typing: the reason is one of these, as the name check gives it. */
export const NAME_PROBLEMS: readonly string[] = [
  "name_empty",
  "name_chars",
  "name_end",
  "name_reserved",
  "name_long",
  "name_taken",
];

/** What is wrong with a name in a folder; no problem when it may be used. current is the name being changed. */
export const checkName = (dir: number, name: string, current: string): Promise<NameCheck> =>
  FileOpsService.CheckName(dir, name, current);
/** Makes a folder; when the name is taken, the first free "name (2)". */
export const newFolder = (parent: number, name: string): Promise<DirNode> => FileOpsService.NewFolder(parent, name);
/** Renames a file without ever replacing another; the row as it now is. */
export const rename = (file: number, name: string): Promise<FileRow> => FileOpsService.Rename(file, name);
/** Renames a folder without ever replacing another; the folder as it now is. */
export const renameDir = (dir: number, name: string): Promise<DirNode> => FileOpsService.RenameDir(dir, name);

// ---- copying and moving (board 23) ----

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
/** Puts text on the clipboard. */
export const copyText = (text: string): Promise<void> => navigator.clipboard.writeText(text);

/** Calls back on every change of a transfer. Returns the function that stops it. */
export const onTransfer = (fn: (transfer: Transfer) => void): (() => void) => on(TransferEvent, fn);

// ---- pins (board 34, ADR 0041) ----

/** One pin of the sidebar: a folder or a file, with the owner's name, icon and tint. */
export type Pin = PinDTO;
/** Every pin in the owner's order, and whether one was ever made. */
export type PinList = PinListDTO;

export const pins = (): Promise<PinList> => PinService.Pins();
export const pinDir = (dir: number, at: number): Promise<Pin> => PinService.PinDir(dir, at);
export const pinFile = (file: number, at: number): Promise<Pin> => PinService.PinFile(file, at);
export const unpin = (pin: number): Promise<void> => PinService.Unpin(pin);
export const renamePin = (pin: number, label: string): Promise<void> => PinService.Rename(pin, label);
export const setPinIcon = (pin: number, icon: string, tint: string): Promise<void> =>
  PinService.SetIcon(pin, icon, tint);
export const movePin = (pin: number, to: number): Promise<void> => PinService.Move(pin, to);
export const lookAgainPin = (pin: number): Promise<Pin> => PinService.LookAgain(pin);
export const pointPinAt = (pin: number, path: string): Promise<Pin> => PinService.PointAt(pin, path);

/** Calls back when the pins changed, in this window or by a rename or move. Returns the function that stops it. */
export const onPinsChanged = (fn: () => void): (() => void) => on(PinsChangedEvent, () => fn());

// ---- search (ADR 0045, board 37) ----

export type { SearchIndex, SentenceState };
/** What the text of a filter searched for: a search at all, words (best match is offered), the scope used, the names the library lacks, and a sentence (ADR 0059, board 73). */
export interface SearchState {
  active: boolean;
  words: boolean;
  /** "folder", "below" or "library"; "" when nothing was searched. */
  scope: string;
  unknownTags: string[];
  unknownBatches: string[];
  unknownKinds: string[];
  sentence: SentenceState;
}
/** No sentence asked for, and none can be. */
const noSentence: SentenceState = { ready: false, asked: false, reason: "", tooLong: false, images: 0, read: 0 };
/** Nothing searched. */
export const notSearched: SearchState = {
  active: false,
  words: false,
  scope: "",
  unknownTags: [],
  unknownBatches: [],
  unknownKinds: [],
  sentence: noSentence,
};
const searchState = (s: SearchStateDTO): SearchState => ({
  active: s.active,
  words: s.words,
  scope: s.scope,
  unknownTags: s.unknownTags ?? [],
  unknownBatches: s.unknownBatches ?? [],
  unknownKinds: s.unknownKinds ?? [],
  sentence: s.sentence,
});
/** Where a row matched the words: the field, as a code; a short excerpt, with text cut before or after it; the words in it by UTF-16 offsets. */
export interface RowMatch extends Omit<RowMatchDTO, "marks"> {
  marks: { start: number; end: number }[];
}
/** Where each of the rows on screen matched the words of the text; a row the words do not match is left out. */
export async function matches(ids: readonly number[], text: string): Promise<RowMatch[]> {
  const got = (await LibraryService.Matches([...ids], text)) ?? [];
  return got.map((m) => ({ ...m, marks: m.marks ?? [] }));
}
/** How many library files there are and how many the search index covers. */
export const searchIndex = (): Promise<SearchIndex> => LibraryService.SearchIndex();
/** Calls back while the search index is filled, and when it is done. Returns the function that stops it. */
export const onSearchIndex = (fn: (index: SearchIndex) => void): (() => void) => on(SearchIndexEvent, fn);

// ---- saved views, favourites and collections (ADR 0046 §1, §2, boards 40 and 41) ----
// Every change is one step of undo; Go sends views.changed or
// collections.changed, and undo.changed, after it.

/** A collection as the sidebar draws it: Favourites has no name, and `builtin` "favourites". */
export type Collection = CollectionDTO;
/** How many files an add put in, and how many were in already. */
export type AddResult = AddResultDTO;
/** The code of the collection the app makes. */
export const FAVOURITES = "favourites";

/** Favourites, then the owner's collections in their order. */
export const collections = (): Promise<Collection[]> => CollectionService.Collections().then((c) => c ?? []);
/** Makes a collection at the end with these files in it. */
export const createCollection = (name: string, files: readonly number[]): Promise<Collection> =>
  CollectionService.Create(name, [...files]);
export const renameCollection = (id: number, name: string): Promise<void> => CollectionService.Rename(id, name);
export const moveCollection = (id: number, to: number): Promise<void> => CollectionService.Move(id, to);
/** Removes a collection, never its files. */
export const deleteCollection = (id: number): Promise<void> => CollectionService.Delete(id);
/** Puts files at the end of a collection; one in it already keeps its place. */
export const addToCollection = (id: number, files: readonly number[]): Promise<AddResult> =>
  CollectionService.Add(id, [...files]);
/** Takes files out of a collection, never off the disk; says how many went. */
export const removeFromCollection = (id: number, files: readonly number[]): Promise<number> =>
  CollectionService.Remove(id, [...files]);
/** Puts files, in the order given, at a position of the collection ("Your order"). */
export const reorderCollection = (id: number, files: readonly number[], to: number): Promise<void> =>
  CollectionService.Reorder(id, [...files], to);
/** A collection's files in the owner's order, missing ones in their place. */
export const collectionFiles = (id: number): Promise<number[]> => CollectionService.Files(id).then((f) => f ?? []);
/** The collections a file is in, by position. */
export const collectionsOf = (file: number): Promise<number[]> => CollectionService.Of(file).then((c) => c ?? []);
/** S: adds the files to favourites, or takes them out when all are in; says whether they are in now. */
export const toggleFavourites = (files: readonly number[]): Promise<boolean> =>
  CollectionService.ToggleFavourites([...files]);
/** Calls back when the collections or what is in them changed. Returns the function that stops it. */
export const onCollectionsChanged = (fn: () => void): (() => void) => on(CollectionsChangedEvent, () => fn());

/** What a saved view keeps: the search line, the scope, the kinds, the order, the view mode and tile size. */
export interface SavedQuery extends Omit<SavedQueryDTO, "kinds" | "order"> {
  kinds: string[];
  /** The keys, "match" among them. */
  order: { key: string; ascending: boolean }[];
}
/** A saved view; `away` says its folder is gone. */
export interface SavedView extends Omit<ViewDTO, "query"> {
  query: SavedQuery;
}
/** A view as it is saved: its folder by the library's row, 0 for the whole library. */
export interface ViewInput {
  name: string;
  query: SavedQuery;
  dir: number;
}
const viewOf = (v: ViewDTO): SavedView => ({
  ...v,
  query: { ...v.query, kinds: v.query.kinds ?? [], order: v.query.order ?? [] },
});
/** The saved views in the owner's order. */
export const savedViews = (): Promise<SavedView[]> => ViewService.Views().then((v) => (v ?? []).map(viewOf));
export const saveView = (v: ViewInput): Promise<SavedView> => ViewService.Save(v).then(viewOf);
/** Writes a view again: "Save changes", or Rename. */
export const updateView = (id: number, v: ViewInput): Promise<void> => ViewService.Update(id, v);
export const moveView = (id: number, to: number): Promise<void> => ViewService.Move(id, to);
export const deleteView = (id: number): Promise<void> => ViewService.Delete(id);
/** Calls back when the saved views changed. Returns the function that stops it. */
export const onViewsChanged = (fn: () => void): (() => void) => on(ViewsChangedEvent, () => fn());

// ---- undo and redo (ADR 0046 §3, board 42) ----

/** One step: an action code, the names and counts its label needs, its state, and why it cannot be undone. */
export interface Step extends Omit<StepDTO, "args"> {
  args: { readonly [name: string]: string | undefined };
}
/** The steps newest first, with the one Ctrl+Z undoes and the one Ctrl+Y does again (id 0 for none). */
export interface UndoHistory extends Omit<UndoHistoryDTO, "steps" | "undo" | "redo"> {
  steps: Step[];
  undo: Step;
  redo: Step;
}
/** A file a file step left as it was, and why. */
export type UndoLeft = UndoLeftDTO;
/** What an undo or a redo did: with `reason` set nothing changed. */
export interface UndoResult extends Omit<UndoResultDTO, "step" | "left"> {
  step: Step;
  left: UndoLeft[];
}
const stepOf = (s: StepDTO): Step => ({ ...s, args: s.args ?? {} });
const resultOf = (r: UndoResultDTO): UndoResult => ({ ...r, step: stepOf(r.step), left: r.left ?? [] });
/** The steps, newest first, at most limit. */
export async function undoHistory(limit: number): Promise<UndoHistory> {
  const h = await UndoService.History(limit);
  return { ...h, steps: (h.steps ?? []).map(stepOf), undo: stepOf(h.undo), redo: stepOf(h.redo) };
}
/** Undoes the newest done step. */
export const undo = (): Promise<UndoResult> => UndoService.Undo().then(resultOf);
/** Does the oldest undone step again. */
export const redo = (): Promise<UndoResult> => UndoService.Redo().then(resultOf);
/** "Undo to here": that step and every done step after it, newest first. */
export const undoTo = (step: number): Promise<UndoResult[]> =>
  UndoService.UndoTo(step).then((r) => (r ?? []).map(resultOf));
/** Calls back when a step was made, undone or done again. Returns the function that stops it. */
export const onUndoChanged = (fn: () => void): (() => void) => on(UndoChangedEvent, () => fn());

// ---- the export and the import (board 43, ADR 0046 §4, §5) ----

export type { Exchange, ExportPlan, ExportRoot, LastExport, RootChoice };
/** What an export holds, and where each of its folders is here (empty when not found). */
export interface ExportHeader extends Omit<ExportHeaderDTO, "roots"> {
  roots: ExportRoot[];
}
/** A file the last import did not match: why, and what it carried. */
export interface UnmatchedFile extends Omit<UnmatchedFileDTO, "collections"> {
  collections: string[];
}

/** What an export of the library, or of one collection (not 0), would hold, and where it goes by default. */
export const exportPlan = (collection: number): Promise<ExportPlan> => ExportService.ExportPlan(collection);
/** Starts the export into the folder under the name; its progress arrives with onExchange. */
export const startExport = (collection: number, folder: string, name: string): Promise<void> =>
  ExportService.Export(collection, folder, name);
/** The last export of the library; an empty path when there is none. */
export const lastExport = (): Promise<LastExport> => ExportService.LastExport();
/** Asks for an export to import with the dialog of the system. Empty means cancelled. */
export const pickExport = (title: string, filter: string): Promise<string> => ExportService.PickExport(title, filter);
/** The export the start-up window chose to fill this new library from, once; empty when there is none. */
export const pendingImport = (): Promise<string> => ExportService.PendingImport();
/** What an export holds, and where its folders are on this computer. */
export async function exportHeader(path: string): Promise<ExportHeader> {
  const h = await ExportService.ReadHeader(path);
  return { ...h, roots: h.roots ?? [] };
}
/** Starts the import of an export, each of its folders where it is here; an empty path leaves one out. */
export const startImport = (path: string, roots: readonly RootChoice[]): Promise<void> =>
  ExportService.Import(path, [...roots]);
/** The export or import that runs or ran last. */
export const exchange = (): Promise<Exchange> => ExportService.Exchange();
/** Stops it: a stopped export leaves no file, a stopped import keeps what it wrote as one step. */
export const stopExchange = (): Promise<void> => ExportService.StopExchange();
/** The files the last import did not match, up to limit. */
export const unmatched = (limit: number): Promise<UnmatchedFile[]> =>
  ExportService.Unmatched(limit).then((u) => (u ?? []).map((f) => ({ ...f, collections: f.collections ?? [] })));
/** Imports the files the last import did not match, again. */
export const lookAgain = (): Promise<void> => ExportService.LookAgain();
/** Writes the list of them where the owner picks; the path, empty when cancelled. */
export const saveUnmatched = (title: string, name: string): Promise<string> => ExportService.SaveUnmatched(title, name);
/** Shows the last export in Explorer. */
export const revealExport = (): Promise<void> => ExportService.RevealExport();
/** Undoes the step, when it is still the one Ctrl+Z undoes; whether it was. */
export async function undoStep(step: number): Promise<boolean> {
  const hist = await UndoService.History(1);
  if (hist.undo.id !== step) return false;
  await UndoService.Undo();
  return true;
}
/** Calls back on every exchange.progress event. Returns the function that stops it. */
export const onExchange = (fn: (now: Exchange) => void): (() => void) => on(ExchangeEvent, fn);

// ---- the models and the GPU pack (boards 9, 17, 45, 46; ADR 0014, 0047) ----

import * as ModelService from "../bindings/reflib/internal/models/service";
import { DescribeProgress as DescribeProgressEvent, ModelsChanged as ModelsChangedEvent } from "../bindings/events";
import type {
  CatalogueCheck,
  CatalogueUpdates,
  DownloadedLicence,
  Features as FeaturesDTO,
  LicenceDTO,
  LicenceText,
  ModelDTO,
  ModelProgress,
  ModelsChanged,
  ModelsFolder,
} from "../bindings/reflib/internal/api/models";

export type {
  CatalogueCheck,
  CatalogueUpdates,
  DownloadedLicence,
  LicenceDTO,
  LicenceText,
  ModelProgress,
  ModelsChanged,
  ModelsFolder,
};
/** Whether the model features can run here, and why not. */
export interface Features extends Omit<FeaturesDTO, "vcMissing"> {
  vcMissing: string[];
}
/** A catalogue entry, or an installed model the catalogue no longer lists, with its state. */
export interface Model extends Omit<ModelDTO, "roles" | "licences" | "active" | "pending"> {
  roles: string[];
  licences: LicenceDTO[];
  /** The roles it holds, and those it is switched to once it has read every file. */
  active: string[];
  pending: string[];
}
/** The model manager's screen: the folder, the features and the catalogue with what is installed. */
export interface ModelsState {
  folder: ModelsFolder;
  features: Features;
  catalogueVersion: number;
  /** Where new models come from: nowhere until the project's repository is published. */
  updates: CatalogueUpdates;
  models: Model[];
}
/** How a move of the models folder or a removal ended: the old files sent to the bin, and those left. */
export interface ModelFilesLeft {
  left: string[];
  trashed: number;
}
/** A move of the models folder: where they are now, and what stayed behind. */
export interface ModelsMove extends ModelFilesLeft {
  path: string;
}

const modelOf = (m: ModelDTO): Model => ({
  ...m,
  roles: m.roles ?? [],
  licences: m.licences ?? [],
  active: m.active ?? [],
  pending: m.pending ?? [],
});

/** The model manager's screen. */
export async function models(): Promise<ModelsState> {
  const st = await ModelService.Models();
  return {
    ...st,
    features: { ...st.features, vcMissing: st.features.vcMissing ?? [] },
    models: (st.models ?? []).map(modelOf),
  };
}
/** The full text of one part of an entry's licences, or where to read it before the download. */
export const licenceText = (id: string, part: string): Promise<LicenceText> => ModelService.LicenceText(id, part);
/** Accepts the entry's licences, by the key shown with them, and starts its download. */
export const downloadModel = (id: string, licenceKey: string): Promise<void> => ModelService.Download(id, licenceKey);
/** Pauses a download, keeping what came. */
export const pauseModel = (id: string): Promise<void> => ModelService.Pause(id);
/** Goes on with a paused download. */
export const resumeModel = (id: string): Promise<void> => ModelService.Resume(id);
/** "Try again" or "Download again". */
export const retryModel = (id: string): Promise<void> => ModelService.Retry(id);
/** Takes a model or the pack out of the app: its files to the recycle bin, or listed when deleting is off. */
export const removeModel = (id: string): Promise<ModelFilesLeft> =>
  ModelService.Remove(id).then((r) => ({ trashed: r.trashed, left: r.left ?? [] }));
/** Puts a ready model in a role; an embedder becomes active once it has read every file. */
export const selectModel = (role: string, id: string): Promise<void> => ModelService.Select(role, id);
/** Gives up a role's switch to its pending model: the active one stays. */
export const cancelSwitch = (role: string): Promise<void> => ModelService.CancelSwitch(role);
/** Makes path the models folder, taking the models along. */
export const moveModelsFolder = (path: string): Promise<ModelsMove> =>
  ModelService.MoveFolder(path).then((r) => ({ path: r.path, trashed: r.trashed, left: r.left ?? [] }));
/** Shows the models folder in Explorer. */
export const revealModelsFolder = (): Promise<void> => ModelService.RevealFolder();
/** "Check for new models": looks for a newer catalogue, off while it has no address; nothing downloads. */
export const checkForModels = (): Promise<CatalogueCheck> => ModelService.CheckForModels();
/** About › Licences' rows of what was downloaded, read from the models folder. */
export const downloadedLicences = (): Promise<DownloadedLicence[]> =>
  ModelService.DownloadedLicences().then((l) => l ?? []);
/** The files whose tags the owner confirmed or rejected, by tag type: what the comparison of taggers needs. */
export const answeredFiles = (): Promise<Record<string, number>> =>
  TagService.AnsweredFiles().then((c) => {
    const out: Record<string, number> = {};
    for (const [type, n] of Object.entries(c ?? {})) if (n !== undefined) out[type] = n;
    return out;
  });
/** Calls back on every models.changed event. Returns the function that stops it. */
export const onModelsChanged = (fn: (e: ModelsChanged) => void): (() => void) => on(ModelsChangedEvent, fn);
/** Calls back with how far each model in a role has read the library (describe.progress). Returns the function that stops it. */
export const onModelProgress = (fn: (models: ModelProgress[]) => void): (() => void) =>
  on(DescribeProgressEvent, (d) => fn(d.models ?? []));

// ---- find similar and the look-alike groups (ADR 0047 §5, §7; boards 25 and 11) ----

/** Where find similar looks: every library folder, the folder it was asked from, or that folder and every one below it. */
export type SimilarScope = "library" | "folder" | "below";
export const SIMILAR_SCOPES: readonly SimilarScope[] = ["library", "folder", "below"];

/** No image similarity model is in use. */
export const REASON_NO_EMBEDDER = "no_embedder";
/** None of the files asked about has been read by the model yet. */
export const REASON_NOT_EMBEDDED = "not_embedded";
/** The group is no longer there: the groups were made again. */
export const REASON_LOOKALIKE_GROUP = "lookalike_group";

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
export async function findSimilar(q: SimilarQuery): Promise<Similar> {
  const res = await LookalikeService.FindSimilar({ files: [...q.files], scope: q.scope, dir: q.dir, limit: 0 });
  return { files: res.files ?? [], similarity: res.similarity ?? [], inScope: res.inScope, read: res.read };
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

/** A page of the groups, how many there are and how many files they hold, and the likeness two files need to be joined (0 to 1). */
export interface LookalikePage {
  groups: LookalikeGroup[];
  total: number;
  files: number;
  tau: number;
}

/** The groups from offset, at most limit of them (100 at most), in an order. */
export async function lookalikeGroups(offset: number, limit: number, order: LookalikeOrder): Promise<LookalikePage> {
  const page = await LookalikeService.LookalikeGroups(offset, limit, order);
  const groups = (page.groups ?? []).map((g) => ({ ...g, others: g.others ?? [] }));
  return { groups, total: page.total, files: page.files, tau: page.tau };
}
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
export const takeOutOfGroup = (id: number, file: number): Promise<void> => LookalikeService.TakeOutOfGroup(id, file);
/** Calls back when the groups were made again. Returns the function that stops it. */
export const onLookalikesChanged = (fn: () => void): (() => void) => on(LookalikesChangedEvent, () => fn());

// ---- phase 4 screens, part 2 (WP11b) ----
// The governor's overrides and its readings (boards 6 and 7), the backlog per model, the photo tagger's
// folder rules and the models on a file (board 48), how tags are scored (board 38), and "Find images for
// this tag" (board 27).

/** Why the models are held, besides the reasons of a pause (api.ReasonGPUBusy, ...). */
export const REASON_GPU_BUSY = "gpu_busy";
export const REASON_SCHEDULE = "schedule";
export const REASON_MANUAL = "manual";
export const REASON_GPU_CHECK = "gpu_check";
export const REASON_GPU_MEMORY = "gpu_memory";
/** A listed program holds them: the reason is this and the program's name. */
export const REASON_PROGRAM = "program:";
/** The owner's overrides (BackgroundState.override). */
export const OVERRIDE_RUN_NOW = "run_now";
export const OVERRIDE_PAUSE = "pause";
/** The longest "Run now" lasts, in minutes. */
export const RUN_NOW_MINUTES = 120;
/** "Pause for an hour", in minutes. */
export const PAUSE_MINUTES = 60;
/** When the models work (Settings.backgroundMode). */
export type BackgroundMode = "auto" | "scheduled" | "manual";
export const BACKGROUND_MODES: readonly BackgroundMode[] = ["auto", "scheduled", "manual"];

/** Lets the models run for up to two hours whatever the card, the list and the hours say. */
export const runNow = (minutes: number = RUN_NOW_MINUTES): Promise<void> => JobService.RunNow(minutes);
/** "Run now" until the run-now limit, with all work also on battery and past a full-screen program until then (ADR 0021). */
export const runNowPastHolds = (): Promise<void> => JobService.RunNowPastHolds();
/** Ends "Run now" and a run past the battery and a full-screen program. */
export const endRunNow = (): Promise<void> => JobService.RunNow(0);
/** Holds all background work for an hour. */
export const pauseFor = (minutes: number = PAUSE_MINUTES): Promise<void> => JobService.PauseFor(minutes);
/** Ends "Pause for an hour". */
export const endPause = (): Promise<void> => JobService.PauseFor(0);

export type { GPUReading, RoleRuleChange, TagScoring };
/** The last reading of the graphics card. */
export const gpuReading = (): Promise<GPUReading> => JobService.GPU();
/** The programs running now, by file name: what "Add a program" offers. */
export const runningPrograms = (): Promise<string[]> => JobService.RunningPrograms().then((p) => p ?? []);

/** How far each model's backlog is: the jobs in each state, and the files done since the app started. */
export interface DescribeProgress {
  rev: number;
  paused: boolean;
  models: readonly ModelProgress[];
}
const describeOf = (d: DescribeProgressDTO): DescribeProgress => ({
  rev: d.rev,
  paused: d.paused,
  models: d.models ?? [],
});
export const describeProgress = (): Promise<DescribeProgress> => JobService.Describe().then(describeOf);
/** Calls back on every describe.progress event. Returns the function that stops it. */
export const onDescribeProgress = (fn: (now: DescribeProgress) => void): (() => void) =>
  on(DescribeProgressEvent, (d) => fn(describeOf(d)));

/** A model's names: its whole name, and its short one for where it says where something came from (board 60). */
export interface ModelName {
  name: string;
  short: string;
}
/** The models of the catalogue and those installed, by ID, with the names the catalogue gives each. */
export async function modelNames(): Promise<Map<string, ModelName>> {
  const state = await ModelService.Models();
  return new Map((state.models ?? []).map((m) => [m.id, { name: m.name, short: m.shortName || m.name }]));
}

/** The photo tagger's role, which reads only photos (board 48). */
export const ROLE_PHOTO = "tagger:image:photo";
/** A folder's rule for a role; "" is as found (the nearest folder above counts). */
export type RoleMode = "always" | "never" | "";
/** A library folder's rule for a role. */
export interface RoleRule extends Omit<RoleRuleDTO, "mode"> {
  mode: RoleMode;
}
const roleModeOf = (code: string): RoleMode => (code === "always" || code === "never" ? code : "");
/** Every folder's rule. */
export const roleRules = (): Promise<RoleRule[]> =>
  RoleService.RoleRules().then((list) => (list ?? []).map((r) => ({ ...r, mode: roleModeOf(r.mode) })));
/** Sets the rule of library folders for a role, one step of undo; what it made due or took off. */
export const setRoleRule = (dirs: readonly number[], role: string, mode: RoleMode): Promise<RoleRuleChange> =>
  RoleService.SetRoleRule([...dirs], role, mode);
/** What a model of a role did with a file. */
export type ModelOnFile = ModelOnFileDTO;
/** Each role's model and what it did with the file: "Taggers on this file". */
export const fileModels = (file: number): Promise<ModelOnFile[]> => RoleService.FileModels(file).then((m) => m ?? []);

/** How every tag is scored by the classifier; no embedder means the column is not shown. */
export interface TagScoringState extends Omit<TagScoringStateDTO, "tags"> {
  tags: readonly TagScoring[];
}
export const tagScoring = (): Promise<TagScoringState> =>
  TagService.Scoring().then((s) => ({ ...s, tags: s.tags ?? [] }));
/** The images found for a tag, best first, and how much of the library has been read for it. */
export interface TagMatches extends Omit<TagMatchesDTO, "files" | "similarity"> {
  files: readonly FileRow[];
  similarity: readonly number[];
}
/** Finds the library's images for a tag, from its rule or else its description; nothing is written. */
export const findImages = (tag: number, limit: number): Promise<TagMatches> =>
  TagService.FindImages(tag, limit).then((m) => ({ ...m, files: m.files ?? [], similarity: m.similarity ?? [] }));

// ---- the Queue's lines (board 6): every kind of background work, the passes that ended ----

import { JobsActivity as JobsActivityEvent } from "../bindings/events";
import type { Activity, JobNow } from "../bindings/reflib/internal/api/models";

export type { Activity, JobNow };

/** The kinds of background work, one line each (api.JobScan, ...). */
export type LineKind =
  | "scan"
  | "thumbnail"
  | "sources"
  | "hash"
  | "describe"
  | "classify"
  | "merge"
  | "census"
  | "lookalike"
  | "search"
  | "cleanup"
  | "check"
  | "prune"
  | "export"
  | "import"
  | "download"
  | "transfer"
  | "compare";
export const LINE_KINDS: readonly LineKind[] = [
  "scan",
  "thumbnail",
  "sources",
  "hash",
  "describe",
  "classify",
  "merge",
  "census",
  "lookalike",
  "search",
  "cleanup",
  "check",
  "prune",
  "export",
  "import",
  "download",
  "transfer",
  "compare",
];
/** A line's state (api.JobWorking, ...). */
export type LineState = "working" | "waiting" | "held" | "paused" | "idle";
export const LINE_STATES: readonly LineState[] = ["working", "waiting", "held", "paused", "idle"];
/** A reason that names the line one waits for: "waits:describe". */
export const WAITS_FOR = "waits:";
/** The reasons a line waits of its own. */
export const WAIT_MORE_TAGS = "more_tags";
export const WAIT_QUIET = "quiet";
export const WAIT_SCHEDULE = "schedule";
export const WAIT_WATCHING = "watching";
/** The library check's reason when it passed. */
export const CHECK_PASSED = "passed";
/** The results of a pass. */
export type ActivityResult = "done" | "stopped" | "failed";
/** How many passes Recent activity keeps. */
export const ACTIVITY_KEPT = 20;
/** The failures of every kind. */
export const ALL_KINDS = "all";

/** The files a job of the kind could not be done for, the latest first: "" the thumbnails, "all" every kind, "describe:<model>" one model. */
export const failuresOf = (kind: string, limit: number): Promise<JobFailure[]> =>
  JobService.Failures(kind, limit).then((f) => f ?? []);
/** Puts every failed job of the kind back in the queue. */
export const retryFailedOf = (kind: string): Promise<void> => JobService.RetryFailed(kind);
/** The passes that ended in this run, newest first. */
export const activity = (limit: number = ACTIVITY_KEPT): Promise<Activity[]> =>
  JobService.Activity(limit).then((a) => a ?? []);
/** Calls back with each pass as it ends (jobs.activity). Returns the function that stops it. */
export const onJobsActivity = (fn: (a: Activity) => void): (() => void) => on(JobsActivityEvent, fn);

// ---- the comparison of the taggers (board 47; ADR 0047 §3) ----

import { CompareProgress as CompareProgressEvent } from "../bindings/events";
import type {
  ComparedTagger,
  ComparisonProgress as ComparisonProgressDTO,
  ComparisonGroup as ComparisonGroupDTO,
  ComparisonRow,
  ComparisonScore,
  TaggerComparison as TaggerComparisonDTO,
} from "../bindings/reflib/internal/api/models";

export type { ComparedTagger, ComparisonRow, ComparisonScore };
/** The comparison's states: none runs, the taggers read, held by the pause rules, or the last one failed. */
export type ComparisonStateName = "idle" | "running" | "held" | "failed";
/** How far a comparison is: the sample, which tagger reads (0 the active one) and how many each has read. */
export interface ComparisonProgress extends Omit<ComparisonProgressDTO, "state"> {
  state: ComparisonStateName;
}
/** A group of sampled files where the two taggers differ, to open as a view (rule 6). */
export interface ComparisonGroup extends Omit<ComparisonGroupDTO, "files" | "tagger" | "what"> {
  what: "found" | "wrong";
  tagger: "active" | "candidate";
  files: readonly number[];
}
/** The last report; at is 0 when there is none. */
export interface TaggerComparison extends Omit<TaggerComparisonDTO, "kinds" | "groups"> {
  kinds: ComparisonRow[];
  groups: ComparisonGroup[];
}

const COMPARISON_STATES: readonly ComparisonStateName[] = ["idle", "running", "held", "failed"];

const comparisonProgressOf = (p: ComparisonProgressDTO): ComparisonProgress => ({
  ...p,
  state: COMPARISON_STATES.find((st) => st === p.state) ?? "idle",
});

const comparisonGroupOf = (g: ComparisonGroupDTO): ComparisonGroup => ({
  ...g,
  what: g.what === "wrong" ? "wrong" : "found",
  tagger: g.tagger === "candidate" ? "candidate" : "active",
  files: g.files ?? [],
});

/** Starts the comparison of the active tagger with an installed, ready one; only when the owner says so. */
export const compareTaggers = (candidate: string): Promise<void> => TagService.CompareTaggers(candidate);
/** Stops the comparison running; the last report stays. */
export const cancelComparison = (): Promise<void> => TagService.CancelComparison();
/** How far the comparison is now. */
export const comparisonState = (): Promise<ComparisonProgress> =>
  TagService.ComparisonState().then(comparisonProgressOf);
/** The last report of the comparison; at is 0 when there is none. */
export const comparisonReport = (): Promise<TaggerComparison> =>
  TagService.ComparisonReport().then((r) => ({
    ...r,
    kinds: r.kinds ?? [],
    groups: (r.groups ?? []).map(comparisonGroupOf),
  }));
/** Calls back with every compare.progress. Returns the function that stops it. */
export const onComparisonProgress = (fn: (p: ComparisonProgress) => void): (() => void) =>
  on(CompareProgressEvent, (p) => fn(comparisonProgressOf(p)));

// ---- the file log (board 56, ADR 0050 §4, §5) ----

import * as FileLogService from "../bindings/reflib/internal/app/filelogservice";
import { FilelogReading as FileLogReadingEvent, FilelogState as FileLogEvent } from "../bindings/events";
import type {
  FileLogEntry,
  FileLogInfo,
  FileLogPage,
  FileLogQuery,
  FileLogReading,
  FileLogState,
  FileLogSummary,
} from "../bindings/reflib/internal/api/models";

export type { FileLogEntry, FileLogInfo, FileLogPage, FileLogQuery, FileLogReading, FileLogState, FileLogSummary };
/** How much of the reading of files the file log writes down: the setting fileLog. */
export type FileLogLevel = "off" | "counted" | "every";
export const FILE_LOG_LEVELS: readonly FileLogLevel[] = ["off", "counted", "every"];
/** The kinds of an entry of the file log: a change, or a read. */
export const FILE_LOG_CHANGE = "change";
export const FILE_LOG_READ = "read";

/** Where the file log is, how large, and how many older files it has. */
export const fileLogInfo = (): Promise<FileLogInfo> => FileLogService.Info();
/** Shows files.jsonl in Explorer, selected; the logs folder before the first line. */
export const revealFileLog = (): Promise<void> => FileLogService.Reveal();
/** A page of the file log's entries the query picks, newest first. */
export const fileLogEntries = (q: FileLogQuery): Promise<FileLogPage> =>
  FileLogService.Entries(q).then((p) => ({
    ...p,
    entries: (p.entries ?? []).map((e) => ({ ...e, paths: e.paths ?? [], counts: e.counts ?? {} })),
  }));
/**
 * The counts per op and per result of the local days from the one that holds
 * from to the one that holds to, both included (Unix ms; the same day twice
 * for one day, 0 for an open end).
 */
export const fileLogSummary = (from: number, to: number): Promise<FileLogSummary> =>
  FileLogService.Summary(from, to).then((s) => ({ ...s, ops: s.ops ?? {}, results: s.results ?? {} }));
/** Calls back when the file log can no longer be written, and when it can again. */
export const onFileLog = (fn: (state: FileLogState) => void): (() => void) => on(FileLogEvent, fn);
/** Shows the file of an entry in Explorer: where it is now, or the folder it was in (board 62). */
export const revealFileLogEntry = (seq: number): Promise<void> => FileLogService.RevealEntry(seq);
/** Calls back after each log file a read of the file log has read. */
export const onFileLogReading = (fn: (reading: FileLogReading) => void): (() => void) => on(FileLogReadingEvent, fn);

// ---- copy files from subfolders (board 55) ----

import { CopyupProgress as CopyUpEvent } from "../bindings/events";
import type { CopyUpPlan, LookProgress } from "../bindings/reflib/internal/api/models";

export type { CopyUpPlan, LookProgress };
/** What is done when a name is taken, chosen ahead. */
export type TakenChoice = "ask" | "keep_both" | "skip";

/** Looks through the folder's subfolders: what would be copied, skipped and asked about. Its progress arrives with onCopyUpLook. */
export const copyUpPlan = (folder: number): Promise<CopyUpPlan> => FileOpsService.CopyUpPlan(folder);
/** Stops the look that runs; its copyUpPlan fails with look_stopped. */
export const stopCopyUpPlan = (): Promise<void> => FileOpsService.StopCopyUpPlan();
/** Copies the plan through the transfer engine; the transfer's ID. */
export const copyUp = (plan: number, taken: TakenChoice): Promise<number> => FileOpsService.CopyUp(plan, taken);
/** Calls back as the look goes on. */
export const onCopyUpLook = (fn: (p: LookProgress) => void): (() => void) => on(CopyUpEvent, fn);

// ---- import from a folder (board 54) ----

import * as FolderImportService from "../bindings/reflib/internal/app/folderimportservice";
import { FolderimportProgress as FolderImportEvent } from "../bindings/events";
import type {
  FolderImport as FolderImportDTO,
  FolderImportLevels as FolderImportLevelsDTO,
  FolderImportOptions,
  FolderImportPlan as FolderImportPlanDTO,
  FolderImportResult as FolderImportResultDTO,
  FolderLevel as FolderLevelDTO,
  FolderName,
  FolderNameAnswer,
  FolderTreeRow,
  PlannedTag,
  SameFile,
} from "../bindings/reflib/internal/api/models";

export type { FolderImportOptions, FolderName, FolderNameAnswer, FolderTreeRow, PlannedTag, SameFile };
/** The names of From's subfolders at one level, and the kind chosen last. */
export interface FolderLevel extends Omit<FolderLevelDTO, "names"> {
  names: string[];
}
export interface FolderImportLevels extends Omit<FolderImportLevelsDTO, "levels"> {
  levels: FolderLevel[];
}
/** What an import would do. */
export interface FolderImportPlan extends Omit<FolderImportPlanDTO, "same" | "tags" | "names" | "tree"> {
  same: SameFile[];
  tags: PlannedTag[];
  names: FolderName[];
  tree: FolderTreeRow[];
}
export interface FolderImportResult extends Omit<FolderImportResultDTO, "newTags"> {
  newTags: string[];
}
/** The import from a folder that runs or ran last. */
export interface FolderImport extends Omit<FolderImportDTO, "plan" | "result"> {
  plan: FolderImportPlan | null;
  result: FolderImportResult | null;
}
export type FolderImportPhase = "looking" | "waiting" | "ready" | "copying" | "done" | "stopped" | "failed";
/** What a subfolder's name becomes. */
export type Becomes = "tag" | "alias" | "new" | "other_kind" | "none" | "chosen" | "not_a_tag";

const levelsOf = (l: FolderImportLevelsDTO): FolderImportLevels => ({
  ...l,
  levels: (l.levels ?? []).map((v) => ({ ...v, names: v.names ?? [] })),
});
const planOf = (p: FolderImportPlanDTO): FolderImportPlan => ({
  ...p,
  same: p.same ?? [],
  tags: p.tags ?? [],
  names: p.names ?? [],
  tree: p.tree ?? [],
});
const folderImportOf = (f: FolderImportDTO): FolderImport => ({
  ...f,
  plan: f.plan ? planOf(f.plan) : null,
  result: f.result ? { ...f.result, newTags: f.result.newTags ?? [] } : null,
});

/** The names of From's subfolders by level, with the kinds chosen last for it. */
export const importLevels = (from: string): Promise<FolderImportLevels> =>
  FolderImportService.Levels(from).then(levelsOf);
/** Checks the choices and starts the look; onFolderImport tells how far it is, and the plan. */
export const planFolderImport = (opts: FolderImportOptions): Promise<void> => FolderImportService.Plan(opts);
/** The import that runs or ran last. */
export const folderImportState = (): Promise<FolderImport> => FolderImportService.State().then(folderImportOf);
/** Stops the look, or the copy: what was copied stays as one step. */
export const stopFolderImport = (): Promise<void> => FolderImportService.Stop();
/** Copies the plan; the transfer's ID, 0 when nothing is copied. */
export const startFolderImport = (
  plan: number,
  importSame: boolean,
  answers: readonly FolderNameAnswer[],
  batchLabel: string,
): Promise<number> => FolderImportService.Start(plan, importSame, [...answers], batchLabel);
/** Puts the import's tags on the files it skipped as already there. */
export const tagSkipped = (): Promise<void> => FolderImportService.TagSkipped();
/** Writes the list of the skipped files where the owner picks; the path, empty when cancelled. */
export const saveSkipped = (title: string, name: string): Promise<string> =>
  FolderImportService.SaveSkipped(title, name);
/** What an import did, kept with its step of undo while the step is in the history (Step.hasResult). */
export const folderImportResult = (step: number): Promise<FolderImportResult> =>
  FolderImportService.Result(step).then((r) => ({ ...r, newTags: r.newTags ?? [] }));
/** Calls back on every folderimport.progress. */
export const onFolderImport = (fn: (now: FolderImport) => void): (() => void) =>
  on(FolderImportEvent, (f) => fn(folderImportOf(f)));

// ---- Settings › Storage (board 70) ----

import * as StorageService from "../bindings/reflib/internal/app/storageservice";
import { StorageMeasured as StorageMeasuredEvent } from "../bindings/events";
import type {
  Storage as StorageDTO,
  StorageDrive as StorageDriveDTO,
  StorageDuplicates,
  StorageFolder as StorageFolderDTO,
  StorageFormat,
  StorageItem,
  StorageTable,
} from "../bindings/reflib/internal/api/models";

export type { StorageDuplicates, StorageFormat, StorageItem, StorageTable };
/** A library folder with its files by extension, largest first. */
export interface StorageFolder extends Omit<StorageFolderDTO, "exts"> {
  exts: StorageFormat[];
}
/** A drive by its root, with what the library keeps on it: "data", "models", "library". */
export interface StorageDrive extends Omit<StorageDriveDTO, "holds"> {
  holds: string[];
}
/** What the library takes on disk, as last measured. */
export interface Storage extends Omit<StorageDTO, "data" | "models" | "tables" | "folders" | "drives"> {
  data: StorageItem[];
  models: StorageItem[];
  tables: StorageTable[];
  folders: StorageFolder[];
  drives: StorageDrive[];
}
const storageOf = (s: StorageDTO): Storage => ({
  ...s,
  data: s.data ?? [],
  models: s.models ?? [],
  tables: s.tables ?? [],
  folders: (s.folders ?? []).map((f) => ({ ...f, exts: f.exts ?? [] })),
  drives: (s.drives ?? []).map((d) => ({ ...d, holds: d.holds ?? [] })),
});
/** The last measurement, made now when there is none; its slow part follows with storage.measured. */
export const storage = (): Promise<Storage> => StorageService.Storage().then(storageOf);
/** Measures again: the quick part at once, the slow part in the background. */
export const measureStorage = (): Promise<Storage> => StorageService.MeasureStorage().then(storageOf);
/** Calls back when a measurement's slow part is there. */
export const onStorageMeasured = (fn: () => void): (() => void) => on(StorageMeasuredEvent, () => fn());

// ---- search with an image from outside the library (ADR 0055, board 72) ----

import * as OutsideService from "../bindings/reflib/internal/app/outsideservice";
import { SimilarOutside as SimilarOutsideEvent } from "../bindings/events";
import type { OutsideImage as OutsideImageDTO, OutsideSaved } from "../bindings/reflib/internal/api/models";

export type { OutsideSaved };
/** How an outside image came: pasted, dropped on the search field or its button, or chosen with the dialog. */
export type OutsideOrigin = "pasted" | "dropped" | "chosen";
/** An image, or several, held in Go's memory to search with, while its tab is open. */
export interface OutsideImage extends Omit<OutsideImageDTO, "files" | "origin"> {
  origin: OutsideOrigin;
  files: number[];
}
/** A drop on the search field: the image held, or the reason nothing was, with its values. */
export interface OutsideDrop {
  image: OutsideImage;
  reason: string;
  values: Record<string, string>;
}
const outsideOf = (img: OutsideImageDTO): OutsideImage => ({
  ...img,
  origin: img.origin === "dropped" || img.origin === "chosen" ? img.origin : "pasted",
  files: img.files ?? [],
});
/** "" when an image can be searched with, else the reason: no_embedder. */
export const outsideReady = (): Promise<string> => OutsideService.OutsideReady();
/** Holds the picture on the clipboard: no_picture when there is none. */
export const pasteImage = (): Promise<OutsideImage> => OutsideService.PasteImage().then(outsideOf);
/** Asks for an image with the system's dialog; its ID is 0 when cancelled. */
export const chooseImage = (title: string, filter: string): Promise<OutsideImage> =>
  OutsideService.ChooseImage(title, filter).then(outsideOf);
/** Has the worker read the image held: its pictures and its vectors; cannot_read when it cannot. */
export const readOutside = (id: number): Promise<OutsideImage> => OutsideService.ReadOutside(id).then(outsideOf);
/** The best 200 files like the image held, in a scope as find similar's. */
export async function findSimilarOutside(q: { id: number; scope: SimilarScope; dir: number }): Promise<Similar> {
  const res = await OutsideService.FindSimilarOutside({ id: q.id, scope: q.scope, dir: q.dir, limit: 0 });
  return { files: res.files ?? [], similarity: res.similarity ?? [], inScope: res.inScope, read: res.read };
}
/** Writes the one image held into a folder the owner picks, a pasted one as name.png; an empty path when cancelled. */
export const saveOutside = (id: number, title: string, name: string): Promise<OutsideSaved> =>
  OutsideService.SaveOutside(id, title, name);
/** Lets the image go: its tab was closed. */
export const forgetOutside = (id: number): Promise<void> => OutsideService.ForgetOutside(id);
/** Calls back on every drop on the search field (similar.outside). */
export const onOutsideDropped = (fn: (d: OutsideDrop) => void): (() => void) =>
  on(SimilarOutsideEvent, (d) => fn({ image: outsideOf(d.image), reason: d.reason, values: cleanValues(d.values) }));
/** A small picture of the image held, the nth of those not in the library. */
export const outsidePictureUrl = (id: number, n: number): string => `/outside/${id}/${n}`;
const cleanValues = (values: { [_ in string]?: string } | null): Record<string, string> => {
  const out: Record<string, string> = {};
  for (const [k, v] of Object.entries(values ?? {})) if (v !== undefined) out[k] = v;
  return out;
};
