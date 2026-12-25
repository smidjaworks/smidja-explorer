// A stand-in for the api folder in the tests of the state: a small disk in memory,
// answering as the Go side does. A test file mocks "./api" with `fakeApi()`
// and steers it through `controlsOf` of the mocked module.
//
//   1  C:\                      (a drive)
//   2    Users
//   3      me
//   4        Pictures           (a standard folder)   files 101-103
//   5          Art                                    files 201-260
//   8            Poses                                files 401
//   6          Empty
//   7        Downloads          (a standard folder)   files 301
//   9  D:\                      (a drive)

import { vi } from "vitest";
import type {
  CheckProgress,
  ComparisonProgress,
  CountsChange,
  FileLogReading,
  FileLogState,
  FolderImport,
  FolderImportDrop,
  LookProgress,
  ModelProgress,
  ModelsChanged,
  UpdateStatus,
} from "../api";
import type {
  Exchange,
  BackgroundState,
  DescribeProgress,
  DataFolderInfo,
  Diagnostics,
  MetricRow,
  Metrics,
  LibraryHealth,
  Licences,
  MoveTarget,
  Deleted,
  DirNode,
  Exclusions,
  FileDetail,
  FileList,
  FileMetadata,
  FileRow,
  Activity,
  Lane,
  WorkDone,
  JobFailure,
  RetryFile,
  JobStatus,
  FolderOverlap,
  LibraryDir,
  Listing,
  ListingStatus,
  Location,
  MissingFile,
  NameCheck,
  Panel,
  NsfwFolder,
  Removed,
  Roots,
  ScanStatus,
  HeldPicture,
  ItemOrder,
  Settings,
  SortBy,
  SortKey,
  AutoRule,
  AutoRun,
  AutoWould,
  Tag,
  TagPair,
  TagKind,
  TagMedia,
  TagLink,
  TagPictureCut,
  TagSuggestedBy,
  TagCount,
  TagInView,
  MediumInView,
  TagOnFile,
  ThumbCleanup,
  VideoSupport,
  LibraryCopies,
  LibraryCopy,
  FileDragStep,
  WebPictureDrop,
  TrayText,
  Transfer,
  WalkStatus,
  WorkerState,
  PictureFailure,
} from "../api";
import { valid } from "../order";
import { failInto, toApiError } from "../apiError";
import { describeConstants, descriptionsConstants, fakeDescribe, type DescribeData } from "./fakeDescribe";
import { fakeSuggest, type SuggestData } from "./fakeSuggest";
import type { DescriptionDTO } from "../api";
import { fakeCollections, fakeViews } from "./fakeCollections";
import { fakeExchange, metadataConstants, type ExchangeData } from "./fakeExchange";
import { fakeFileWork, type FileWorkData } from "./fakeFileWork";
import { fakeIdentity, matchOf, splitKind, type IdentityData } from "./fakeIdentity";
import { fakeModels, type HeavyState, type ModelsData } from "./fakeModels";
import { rejection } from "./rejection";
import { fakeQueue, PAUSABLE_KINDS, type LimitsData } from "./fakeQueue";
import { fakeNsfw, markedAt, marks } from "./fakeNsfw";
import { fakePins } from "./fakePins";
import { fakeStorage } from "./fakeStorage";
import { fakeCopies } from "./fakeCopies";
import { fakeAssistants } from "./fakeAssistants";
import { fakeExtensions } from "./fakeExtensions";
import { fakeExtensionRuns } from "./fakeExtensionRuns";
import { fakeMarket } from "./fakeMarket";
import { fakeStartup } from "./fakeStartup";
import { fakeWork, type WorkData } from "./fakeWork";
import { fakeUndo, type Answer, type Made } from "./fakeUndo";
import { fakeDuplicates, type DuplicateData } from "./fakeDuplicates";
import { fakeFaces, type FacesData } from "./fakeFaces";
import { fakeLookalikes, type LookalikeData } from "./fakeLookalikes";
import { fakeOutside, type OutsideData } from "./fakeOutside";
import { fakePalette, type PaletteData } from "./fakePalette";
import { fakeFileGroups, type FileGroupData } from "./fakeFileGroups";
import { fakeSequences, type SequenceData } from "./fakeSequences";
import type { OutsideImage } from "../api";
import { fakeReview, type ReviewData } from "./fakeReview";
import { fakeSources, type SourceData } from "./fakeSources";
import { NO_PLACE } from "./metadata";
import { fakeCompare, type CompareData } from "./fakeCompare";
import { fakeSearch, searchStateOf, sentenceFound, sortKeys, wordsOf, type SearchData } from "./fakeSearch";

export { rejection };

interface Folder {
  id: number;
  parent: number;
  name: string;
  files: number[];
}

/** A jobs.progress of the thumbnails as a test sends it; refill is false unless given. */
export type SentJobs = Pick<JobStatus, "pending" | "running" | "failed" | "done" | "paused"> &
  Partial<Omit<JobStatus, "kind">>;

/** A line of the Queue as a test gives it: its kind and what it says; the rest zero. */
export type SentLine = Pick<JobStatus, "kind"> & Partial<JobStatus>;

/** A whole line from what a test gives. */
export const lineOf = (l: SentLine): JobStatus => ({
  model: "",
  role: "",
  state: "idle",
  reason: "",
  done: 0,
  total: 0,
  pending: 0,
  running: 0,
  failed: 0,
  later: 0,
  now: { code: "", path: "", count: 0, model: "" },
  lastMs: 0,
  nextMs: 0,
  sinceMs: 0,
  fromMs: 0,
  paused: false,
  pausable: PAUSABLE_KINDS.includes(l.kind),
  refill: false,
  ...l,
});

/** A pass that ended, as a test gives it. */
export const activityOf = (a: Pick<Activity, "kind"> & Partial<Activity>): Activity => ({
  model: "",
  startMs: 1_764_510_000_000,
  endMs: 1_764_510_060_000,
  result: "done",
  reason: "",
  files: 0,
  failed: 0,
  later: 0,
  made: 0,
  path: "",
  passes: 1,
  ...a,
});

/** What a test steers the fake with. */
export interface Controls {
  /** What is marked NSFW on the fake disk and whether it is shown, as Go holds them. */
  nsfw: typeof marks;
  /** The system's clipboard of files (board 23): what it holds, and whether it takes nothing, as on a system without one. */
  clipboard: { files: number; cut: boolean; own: boolean; broken: boolean };
  /** Puts the slow part of Settings › Storage in and sends storage.measured (board 70). */
  storageMeasured: () => void;
  /** A program tried to connect while assistants are off (board 106). */
  assistantRefused: (client: string, atMs: number) => void;
  /** Puts these extensions in Settings › Extensions' list and sends extensions.changed, with a notice when given. */
  extensions: ReturnType<typeof fakeExtensions>["set"];
  /** Sends extensions.dropped: one extension let go on the window (board 189, 3). */
  extensionDropped: ReturnType<typeof fakeExtensions>["dropped"];
  /** The extensions' commands listed, and extensions.ran sent: a run ended. */
  extensionRuns: ReturnType<typeof fakeExtensionRuns>["controls"];
  /** Sets the marketplace's switch and sources, and what a read of them lists (boards 206, 207). */
  market: ReturnType<typeof fakeMarket>["set"];
  /** What a check for updates finds (board 210). */
  marketUpdates: ReturnType<typeof fakeMarket>["updates"];
  /** Sends extensions.market.download: a package's bytes so far (board 209). */
  marketDownloaded: ReturnType<typeof fakeMarket>["downloaded"];
  /** Sends extensions.market.checked: what the daily check found (board 210). */
  marketChecked: ReturnType<typeof fakeMarket>["checked"];
  /** Sends background.state with the models held, or an override in force (phase 4). */
  heavy: (state: HeavyState) => void;
  /** Sends worker.state ready with these models loaded. */
  loaded: (models: string[]) => void;
  /** The limits of Settings › Background work (board 61), as the fake stores them. */
  limits: LimitsData;
  /** Sends describe.progress to whoever listens. */
  describe: (now: DescribeProgress) => void;
  /** Each file's description, what Describe now asks first, and the model server's block (boards 83, 84). */
  descriptions: DescribeData;
  /** Sends descriptions.changed for these files. */
  descriptionsChanged: (files: number[], all?: boolean) => void;
  /** What "Suggest tags", a tag's check, the whole-library switch and a new name's reading answer (boards 91 to 93). */
  checks: SuggestData;
  /** Sends suggest.progress with these values. */
  checkProgress: (p: Partial<CheckProgress>) => void;
  /** Sends server.changed with the model server's block as it is now. */
  serverChanged: () => void;
  /** Records a step of undo, as a part of the Go side does after a change. */
  made: (m: Made) => void;
  /** The next undo or redo answers this: refused, or done in part. */
  answerUndo: (a: Answer) => void;
  /** Marks a saved view's folder as gone. */
  viewAway: (id: number, why: string) => void;
  /** What fileMetadata answers for a file; a file not in it has none. */
  metadata: Map<number, FileMetadata>;
  /** Folders that cannot be opened or listed, with the reason of the error. */
  broken: Map<number, string>;
  /** Makes the next action on a file or folder fail once with this reason. */
  refuse: (reason: string) => void;
  /** The record of tabs the next boot returns, as if stored by an earlier run. */
  keptTabs: (record: string) => void;
  /** Files the next delete leaves alone, as the Go side does with one that changed on disk. */
  changed: Set<number>;
  /** Makes every open of a folder wait; the returned function lets them go on. */
  hold: (dir: number) => () => void;
  /** The folder the next folder dialog answers with; empty is a cancelled dialog. */
  pick: (path: string) => void;
  /** The overlaps of the library folders with the app's folders the next list answers (board 160). */
  overlaps: (list: FolderOverlap[]) => void;
  /** Sends a dirs.changed event, or with no folders a files.changed reset, to whoever listens. */
  changedOnDisk: (dirs: number[]) => void;
  /** Adds a file to a folder of the fake disk, as a change on disk would. */
  addFile: (dir: number, id: number) => void;
  /** Takes a file off the fake disk, as a change on disk would. */
  removeFile: (id: number) => void;
  /** Sends a library.scan event to whoever listens. */
  scan: (status: ScanStatus) => void;
  /** Sends a jobs.progress event with the thumbnail backlog, to whoever listens. */
  jobs: (rev: number, thumbnails: SentJobs) => void;
  /** Sends jobs.progress with these lines of the Queue (board 6). */
  lines: (rev: number, lines: readonly SentLine[]) => void;
  /** Sends jobs.activity with a pass that ended, and keeps it for Activity(). */
  activity: (a: Activity) => void;
  /** Sends background.state as the governor does: held for a reason, or let go with "". */
  governor: (reason: string) => void;
  /** Sends a worker.state event with this state ("failed", "starting", "ready"). */
  workerState: (state: string) => void;
  /** Sends worker.state ready with model work at rest until untilMs, the next rest nextMs long (board 184). */
  modelsRest: (untilMs: number, nextMs: number) => void;
  /** Sets the files the queue lists as not processed. */
  fail: (rows: JobFailure[]) => void;
  /** Sends a transfer.progress event to whoever listens. */
  transfer: (t: Transfer) => void;
  /** Folders the scanner found a .ignore file in. */
  ignore: (paths: string[]) => void;
  /** What the data folder says next: an old copy a move kept, or how the last move went. */
  dataFolder: (next: Partial<DataFolderInfo>) => void;
  /** Files the library has marked missing; one in `onDisk` is back at its path and is kept by a removal. */
  lost: (files: MissingFile[], onDisk?: number[]) => void;
  /** Library folders that cannot be reached, each with why ("drive" or "folder"), as the Go side marks them. */
  away: Map<number, string>;
  /** Folders the Go side would offer to add to the library (Location.mayAdd). */
  offered: Set<number>;
  /** Files whose thumbnail failed for good, each with the job's code. */
  thumbFailed: Map<number, string>;
  /** Files shown from a stand-in (board 81), each with what the viewer is told of it. */
  standIns: Map<number, FileDetail["standIn"]>;
  /** The files of a format an extension draws: its ID, and why a file has no picture of it ("" for one with). */
  drawn: Map<number, { by: string; undrawn: string }>;
  /** Animated files (board 150), each with how long it plays in ms. */
  animated: Map<number, number>;
  /** The files that are videos: how long each plays, and why one has no picture, "" for one that has. */
  videos: Map<number, { ms: number; undrawn: string }>;
  /** Names of files other than the fixed disk's, as a rename gives them. */
  fileNames: Map<number, string>;
  /** Sends a thumbs.ready event: these files' thumbnails were stored, or all when too many to name. */
  thumbsReady: (files: number[], all?: boolean) => void;
  /** Sends a tags.changed event: these files' tags changed, or all when too many to name. */
  tagsChanged: (files: number[], all?: boolean) => void;
  /** Tells whoever listens that an event was missed, as a gap in its revisions does. */
  missedEvent: () => void;
  /** Sends a listing.progress event: the folder being read (0: not named) has this many files so far. */
  listing: (files: number, dir?: number) => void;
  /** Sends a walk.progress event of the walk of a folder; one that is done ends it. */
  walked: (dir: number, folders: number, files: number, done?: boolean) => void;
  /** Makes a folder a library folder, with everything below it: it offers the expanded view. */
  libraryFolder: (dir: number) => void;
  /** Folders never listed: their tiles have no count. */
  unlisted: Set<number>;
  /** Sends a thumbs.cleanup event, as the Go side does when a run starts or ends. */
  cleanup: (status: Omit<ThumbCleanup, "rev">) => void;
  /** Sends library.copies with these changes, as the Go side does. */
  copies: (status: Partial<LibraryCopies>) => void;
  /** Replaces the copies the list gives. */
  copyList: (list: LibraryCopy[]) => void;
  /** Sends app.request, as the Go side does to ask a question or show the queue. */
  ask: (kind: string) => void;
  /** Sends window.filedrag, as the Go side does for each step of a drag of files from Explorer. */
  drag: (d: FileDragStep) => void;
  /** Go says a picture dragged from a web browser was not saved (board 136). */
  webPicture: (d: WebPictureDrop) => void;
  /** What Boot hands over as asked before the UI listened. */
  askAtBoot: (kinds: string[]) => void;
  /** Marks a pin's folder or file as gone ("folder") or its drive as away ("drive"). */
  pinAway: (pin: number, why: string) => void;
  /** Where rows matched the words, as Matches answers. */
  search: SearchData;
  /** Sends search.index: the library files and how many the index covers. */
  searchIndex: (files: number, indexed: number) => void;
  /** The sites, batches, file sources and identity choices the fake answers with (board 36). */
  sources: SourceData;
  /** Sends sources.changed to whoever listens. */
  sourcesChanged: () => void;
  /** The duplicate groups the fake answers with, and what the recycle bin refuses (board 12). */
  duplicates: DuplicateData;
  /** The groups, files and items the review screen is answered with (board 4). */
  review: ReviewData;
  /** What find similar and the look-alike groups answer (boards 25 and 11). */
  lookalikes: LookalikeData;
  /** The faces of files and of tags, and what find pictures with this face answers (boards 146 and 147). */
  faces: FacesData;
  /** The file groups (board 257), as a test sets them; each file's row has its mark. */
  fileGroups: FileGroupData;
  /** The sequences (board 117), as a test sets them. */
  sequences: SequenceData;
  /** Sends sequences.changed for the files, or for all. */
  sequencesChanged: (files: number[], all?: boolean) => void;
  /** Sends faces.changed: the faces' sets were made again (board 163), saying whether new suggestions wait. */
  facesChanged: (suggested?: boolean) => void;
  /** Sends lookalikes.changed. */
  lookalikesChanged: () => void;
  /** What the search with an outside image answers (board 72). */
  outside: OutsideData;
  /** The colour palettes (boards 78, 79, 80), as a test sets them. */
  palette: PaletteData;
  /** Sends similar.outside: files dropped on the search field, or the reason they were not taken. */
  outsideDropped: (over: Partial<OutsideImage>, reason?: string) => void;
  /** The export and the import: what the calls answer. */
  exchange: ExchangeData;
  /** Sends exchange.progress. */
  exchanged: (x: Exchange) => void;
  /** The file log, copying from subfolders and importing from a folder (boards 54 to 56): what the calls answer. */
  fileWork: FileWorkData;
  /** The files in hand and processed (board 95): what the calls answer. */
  work: WorkData;
  /** Sends work.now with the lanes and the rows that ended, while the Queue watches. */
  sendWork: (lanes: Lane[], ended?: WorkDone[]) => void;
  /** Sends filelog.state. */
  fileLogState: (state: FileLogState) => void;
  /** Sends filelog.reading. */
  fileLogReading: (reading: FileLogReading) => void;
  /** Sends copyup.progress. */
  lookProgress: (p: LookProgress) => void;
  /** Sends folderimport.progress. */
  folderImported: (now: FolderImport) => void;
  /** Sends folderimport.dropped: a folder dropped from Explorer on a library folder (board 90). */
  folderDropped: (drop: FolderImportDrop) => void;
  /** Sends counts.changed with the review counts of what the review holds now, as of the writes so far or of an older one. */
  reviewCount: (asOf?: number) => void;
  /** Sends counts.changed with what is given: the sites, tagUses, suggested, inView. */
  countsChanged: (change: Partial<CountsChange>) => void;
  /** Gives a tag suggestions on so many library files, as Managed counts them (board 38). */
  suggest: (tag: number, count: number) => void;
  /** Tag identity (ADR 0049): the rows of Other names to look at and each tag's relations, as a test sets them. */
  identity: IdentityData;
  /** The models' data: the model manager's screen, licence texts and downloaded licences (boards 9, 17, 45, 46);
   * the card, the programs, the rules, the models on files, the scoring, the images for tags (WP11b). */
  models: ModelsData;
  /** Sends models.changed to whoever listens. */
  modelsChanged: (e: ModelsChanged) => void;
  /** Sends describe.progress with these models to whoever listens. */
  modelProgress: (p: ModelProgress[]) => void;
  /** The comparison of the taggers: its state, its last report, a refusal (board 47). */
  compare: CompareData;
  /** Sends compare.progress. */
  compared: (p: ComparisonProgress) => void;
  /** Back to an untouched disk, with nothing recorded as called. */
  reset: () => void;
}

const CONTROLS = "fakeControls";

const range = (from: number, count: number): number[] => Array.from({ length: count }, (_, i) => from + i);

const folders: readonly Folder[] = [
  { id: 1, parent: 0, name: "C:", files: [] },
  { id: 2, parent: 1, name: "Users", files: [] },
  { id: 3, parent: 2, name: "me", files: [] },
  { id: 4, parent: 3, name: "Pictures", files: range(101, 3) },
  { id: 5, parent: 4, name: "Art", files: range(201, 60) },
  { id: 6, parent: 4, name: "Empty", files: [] },
  { id: 7, parent: 3, name: "Downloads", files: [301] },
  { id: 8, parent: 5, name: "Poses", files: [401] },
  { id: 9, parent: 0, name: "D:", files: [] },
];

/** Folders made by NewFolder, and names given by a rename, over the fixed disk. */
const made: Folder[] = [];
const fileNames = new Map<number, string>();
/** The file groups, which the rows' marks are read from. */
const fileGroups: FileGroupData = { groups: [], renames: [], kept: [] };

/** The mark of the group a file is in. */
function groupMark(id: number): FileRow["group"] {
  const g = fileGroups.groups.find((x) => x.files.some((f) => f.id === id));
  return g ? { lead: g.lead, files: g.files.length } : null;
}
const dirNames = new Map<number, string>();
let nextFolder = 100;

/** Files a test added to a folder, as a change on disk would. */
const added = new Map<number, number[]>();
/** Files a test took off the disk. */
const gone = new Set<number>();
/** Folders that cannot be reached, files whose thumbnail failed, folders offered to the library: see Controls. */
const away = new Map<number, string>();
const offered = new Set<number>();
const thumbFailed = new Map<number, string>();
const standIns = new Map<number, FileDetail["standIn"]>();
const drawn = new Map<number, { by: string; undrawn: string }>();
const animated = new Map<number, number>();
const videos = new Map<number, { ms: number; undrawn: string }>();
/** Folders a test made library folders. */
const libraryRoots = new Set<number>();
/** Folders a test left unlisted. */
const unlisted = new Set<number>();

const allFolders = (): Folder[] => [...folders, ...made];

/** A folder with the name it has now. */
function folder(id: number): Folder {
  const f = allFolders().find((x) => x.id === id);
  if (!f) throw rejection("not_found", "folder_unknown");
  return { ...f, name: dirNames.get(id) ?? f.name };
}

export function pathOf(id: number): string {
  const f = folder(id);
  if (f.parent === 0) return `${f.name}\\`;
  const above = pathOf(f.parent);
  return above.endsWith("\\") ? above + f.name : `${above}\\${f.name}`;
}

/** A folder is in the library when it or a folder above it was made a library folder. */
function inLibrary(id: number): boolean {
  if (libraryRoots.has(id)) return true;
  const parent = folder(id).parent;
  return parent !== 0 && inLibrary(parent);
}

/** The files on the fake disk directly in a folder, those hidden as NSFW too. */
const allFilesOf = (dir: number): number[] =>
  [...folder(dir).files, ...(added.get(dir) ?? [])].filter((id) => !gone.has(id));

const parentOf = (dir: number): number => folder(dir).parent;

/** The files of a folder the window is given: none that is marked NSFW while such files are hidden. */
const filesOf = (dir: number): number[] =>
  marks.shown ? allFilesOf(dir) : allFilesOf(dir).filter((id) => fileRow(id).nsfw === "");

/** The folder a file is in; 0 for a file that is not on the fake disk. */
const dirOf = (id: number): number => allFolders().find((f) => allFilesOf(f.id).includes(id))?.id ?? 0;

/** A marked folder as the Go side names it. */
const nsfwFolder = (id: number): NsfwFolder => ({ id, name: folder(id).name, path: pathOf(id) });

/** Why a file is NSFW (FileRow.nsfw): its own mark, the folder it lies in, or nothing. */
function nsfwOf(id: number): string {
  if (marks.files.has(id)) return "own";
  return marks.dirs.size > 0 && markedAt(dirOf(id), parentOf) !== 0 ? "folder" : "";
}

/** The folder a file of the fake disk is in, with the file's path and name. */
function fileAt(id: number): { dir: number; path: string; name: string } {
  const dir = dirOf(id);
  if (dir === 0) throw rejection("not_found", "file_unknown");
  const name = fileRow(id).name;
  const folderPath = pathOf(dir);
  return { dir, path: folderPath.endsWith("\\") ? folderPath + name : `${folderPath}\\${name}`, name };
}

/** Whether a folder lies somewhere below another. */
const within = (id: number, above: number): boolean => {
  const parent = parentOf(id);
  return parent !== 0 && (parent === above || within(parent, above));
};

/** A folder and every folder below it. */
const subtree = (dir: number): number[] => [dir, ...kids(dir).flatMap((k) => subtree(k.id))];

function node(id: number): DirNode {
  const f = folder(id);
  const marked = markedAt(id, parentOf);
  return {
    id,
    parent: f.parent,
    name: f.name,
    path: pathOf(id),
    hasChildren: allFolders().some((x) => x.parent === id),
    canBeLibrary: true,
    excluded: false,
    library: inLibrary(id),
    denied: false,
    modifiedMs: 0,
    unreachable: away.get(id) ?? "",
    files: 0,
    counted: false,
    nsfw: marks.dirs.has(id),
    nsfwBy: marked === 0 ? null : nsfwFolder(marked),
  };
}

const kids = (id: number): DirNode[] =>
  allFolders()
    .filter((x) => x.parent === id && (marks.shown || !marks.dirs.has(x.id)))
    .map((x) => node(x.id));

/** The subfolders as tiles, as Location.dirs has them: counted once listed. */
const tiles = (id: number): DirNode[] =>
  kids(id).map((k) => (unlisted.has(k.id) ? k : { ...k, files: filesOf(k.id).length, counted: true }));

function crumbs(id: number): DirNode[] {
  const f = folder(id);
  return f.parent === 0 ? [node(id)] : [...crumbs(f.parent), node(id)];
}

/** What a file of `videos` has that an image has not. */
function videoOf(id: number): Partial<FileRow> {
  const film = videos.get(id);
  if (!film) return {};
  const read = film.ms > 0 ? { width: 640, height: 360, videoMs: film.ms } : {};
  return {
    name: `film_${id}.mp4`,
    kind: "video",
    thumbV: film.undrawn === "no_tool" ? "" : "v1",
    undrawn: film.undrawn,
    ...read,
  };
}

/** File 301 is a text file; every other one is an image. */
export function fileRow(id: number): FileRow {
  const text = id === 301;
  return {
    id,
    name: fileNames.get(id) ?? (text ? `file_${id}.txt` : `file_${id}.png`),
    kind: text ? "text" : "image",
    size: id * 1024,
    width: 0,
    height: 0,
    createdMs: 1_700_000_000_000 + id,
    modifiedMs: 1_700_000_000_000 + id,
    thumbV: "",
    thumbFailed: thumbFailed.get(id) ?? "",
    missing: false,
    hasSource: false,
    review: 0,
    previewed: false,
    standIn: standIns.get(id)?.source ?? "",
    drawnBy: drawn.get(id)?.by ?? "",
    undrawn: drawn.get(id)?.undrawn ?? "",
    animMs: animated.get(id) ?? 0,
    videoMs: 0,
    tags: [],
    suggested: [],
    turn: 0,
    sequence: null,
    dir: 1,
    group: groupMark(id),
    nsfw: nsfwOf(id),
    ...videoOf(id),
  };
}

const NEWEST: readonly SortBy[] = [{ key: "created", ascending: false }];

/** What a file sorts by under a key: the fake's files differ only in their ID, name and kind. */
function sortValue(id: number, key: SortKey): string | number {
  const r = fileRow(id);
  if (key === "name") return r.name;
  if (key === "kind") return r.kind;
  if (key === "ext") return r.name.slice(r.name.lastIndexOf(".") + 1);
  return id; // added, changed and size all grow with the ID
}

function compareBy(order: readonly SortBy[], a: number, b: number): number {
  for (const { key, ascending } of order) {
    const x = sortValue(a, key);
    const y = sortValue(b, key);
    if (x !== y) return (x < y ? -1 : 1) * (ascending ? 1 : -1);
  }
  const last = order[order.length - 1];
  return (a - b) * (last?.ascending === false ? -1 : 1);
}

/** The files a listing names: a collection's in its order, else the folder's (and those below it). */
async function filesIn(
  dir: number,
  { order, text, kinds, recursive, scope, collection }: Listing,
  inCollection: (id: number) => readonly number[] | undefined,
): Promise<number[]> {
  const words = wordsOf(text);
  const wanted = (r: FileRow): boolean =>
    words.every((w) => r.name.includes(w)) && (kinds.length === 0 || kinds.includes(r.kind));
  const below = recursive || scope === "below" || scope === "library";
  const listed =
    collection !== 0 ? [...(inCollection(collection) ?? [])] : (below ? subtree(dir) : [dir]).flatMap(filesOf);
  const files = listed.filter((id) => wanted(fileRow(id)));
  if (order[0]?.key === "position") return files; // "Your order": as the collection keeps them
  const keys = sortKeys(order);
  const by: readonly SortBy[] = keys.length > 0 ? keys : NEWEST;
  return files.sort((a, b) => compareBy(by, a, b));
}

/** The date of each file under the first key when it is a date, as the Go side sends them; none otherwise. */
function datesOf(ids: readonly number[], first: SortKey | "match" | "position"): number[] {
  if (first === "created") return ids.map((id) => fileRow(id).createdMs);
  return first === "modified" ? ids.map((id) => fileRow(id).modifiedMs) : [];
}

const worker: WorkerState = {
  rev: 1,
  state: "ready",
  restarts: 0,
  stop: "",
  lowered: true,
  runtime: "",
  models: [],
  disabled: [],
  runtimeUntilMs: 0,
  runtimeNextMs: 0,
};

/** An action on a file or folder, shared by the parts: it fails once after `refuse`. */
interface Refusals {
  act: () => Promise<void>;
  refuse: (reason: string) => void;
  reset: () => void;
}

function refusals(): Refusals {
  let refused = "";
  return {
    act: async () => {
      const reason = refused;
      refused = "";
      if (reason) throw rejection("file_system", reason, { detail: "refused" });
    },
    refuse: (reason) => (refused = reason),
    reset: () => (refused = ""),
  };
}

/** A set of listeners and the way to add one, as the api folder's events are. */
function listeners<A extends unknown[]>() {
  const all = new Set<(...args: A) => void>();
  return {
    on: (fn: (...args: A) => void): (() => void) => {
      all.add(fn);
      return () => all.delete(fn);
    },
    send: (...args: A): void => all.forEach((fn) => fn(...args)),
    reset: (): void => all.clear(),
  };
}

/** The folders: opening them, their order, the rows of their files; `hold` and `broken` steer them. */
function fakeFolders({ act }: Refusals) {
  const broken = new Map<number, string>();
  const waiting = new Map<number, Promise<void>>();
  const orders = new Map<number, SortBy[]>(); // the order the owner picked in a folder
  const shows = new Map<number, string>(); // the kind filter picked in a folder
  const listings = listeners<[ListingStatus]>();
  let listingRev = 0;
  const walks = listeners<[WalkStatus]>();
  let walkRev = 0;
  const walked = (dir: number, folders: number, files: number, done = false): void =>
    walks.send({ rev: ++walkRev, dir, folders, files, done });
  const check = (id: number): void => {
    const reason = broken.get(id);
    if (reason !== undefined) throw rejection("file_system", reason, { path: pathOf(id) });
    if (!marks.shown && markedAt(id, parentOf) !== 0) throw rejection("denied", "nsfw_hidden");
  };
  const open = async (id: number): Promise<Location> => {
    await waiting.get(id);
    check(id);
    const kind = shows.get(id) ?? "";
    return {
      dir: node(id),
      crumbs: crumbs(id),
      dirs: tiles(id),
      order: orders.get(id) ?? [],
      shows: kind,
      mayAdd: offered.has(id),
    };
  };
  const spies = {
    openDir: vi.fn(open),
    // As the Go side: the folder as stored, without waiting for its listing.
    stored: vi.fn(async (id: number): Promise<Location> => {
      check(id);
      return {
        dir: node(id),
        crumbs: crumbs(id),
        dirs: tiles(id),
        order: orders.get(id) ?? [],
        shows: shows.get(id) ?? "",
        mayAdd: offered.has(id),
      };
    }),
    openPath: vi.fn(async (path: string): Promise<Location> => {
      const found = folders.find((f) => pathOf(f.id).toLowerCase() === path.toLowerCase());
      if (!found) throw rejection("not_found", "folder_missing", { path });
      return open(found.id);
    }),
    setOrder: vi.fn(async (dir: number, order: readonly SortBy[]): Promise<void> => {
      await act();
      if (order.length === 0) orders.delete(dir);
      else orders.set(dir, [...order]);
    }),
    setShows: vi.fn(async (dir: number, kind: string): Promise<void> => {
      await act();
      if (kind === "") shows.delete(dir);
      else shows.set(dir, kind);
    }),
    children: vi.fn(async (dir: number): Promise<DirNode[]> => {
      check(dir);
      return kids(dir);
    }),
    reveal: vi.fn((_id: number): Promise<void> => act()),
    revealDir: vi.fn((_dir: number): Promise<void> => act()),
    openExternal: vi.fn((_id: number): Promise<void> => act()),
    pictureFailure: vi.fn(async (_id: number): Promise<PictureFailure> => {
      await act();
      return "unknown";
    }),
    copyPaths: vi.fn((_files: number[], _dirs: number[]): Promise<void> => act()),
    onListing: vi.fn(listings.on),
    walk: vi.fn((_dir: number): Promise<void> => act()),
    // As the Go side: the walk ends, with what it found so far, a moment after the stop.
    stopWalk: vi.fn(async (dir: number): Promise<void> => {
      await act();
      setTimeout(() => walked(dir, 0, 0, true), 0);
    }),
    onWalk: vi.fn(walks.on),
  };
  const listing = (files: number, dir = 0): void =>
    listings.send({ rev: ++listingRev, path: dir === 0 ? "" : pathOf(dir), dir, files });
  const hold = (dir: number): (() => void) => {
    let release: () => void = () => undefined;
    waiting.set(dir, new Promise<void>((done) => (release = done)));
    return () => {
      waiting.delete(dir);
      release();
    };
  };
  const reset = (): void => {
    broken.clear();
    waiting.clear();
    orders.clear();
    added.clear();
    gone.clear();
    away.clear();
    offered.clear();
    thumbFailed.clear();
    standIns.clear();
    drawn.clear();
    animated.clear();
    videos.clear();
    listings.reset();
    walks.reset();
    libraryRoots.clear();
    unlisted.clear();
  };
  return { spies, broken, hold, listing, walked, reset };
}

/** The tags in memory: the vocabulary, which files carry each tag, and what is read from them. */
function tagStore() {
  const vocabulary = new Map<number, Tag>();
  const carried = new Map<number, Set<number>>();
  const suggested = new Map<number, number>(); // the library files a tag is only suggested on
  const notSame = new Set<string>(); // pairs answered "Not the same", "a:b" with a < b
  const uses = (id: number): number => carried.get(id)?.size ?? 0;
  const idsOn = (id: number): number[] => [...carried.entries()].filter(([, on]) => on.has(id)).map(([tag]) => tag);
  return {
    vocabulary,
    carried,
    suggested,
    notSame,
    uses,
    idsOn,
    known: (id: number): Tag => {
      const tag = vocabulary.get(id);
      if (!tag) throw rejection("not_found", "tag_unknown");
      return tag;
    },
    generalNamed: (name: string): Tag | undefined =>
      [...vocabulary.values()].find((t) => t.type === "general" && t.name.toLowerCase() === name.toLowerCase()),
    counts: async (files: readonly number[]): Promise<TagCount[]> =>
      [...carried.entries()]
        .map(([tag, on]) => ({ tag, count: files.filter((f) => on.has(f)).length }))
        .filter((c) => c.count > 0)
        .sort((a, b) => b.count - a.count || a.tag - b.tag),
    /** The tags on a file, as the viewer's panel lists them. */
    on: (id: number): TagOnFile[] =>
      idsOn(id)
        .map((tag) => vocabulary.get(tag))
        .filter((t): t is Tag => t !== undefined)
        .map((t) => ({ tag: t.id, name: t.name, type: t.type, state: "confirmed", score: 1, producers: ["manual"] }))
        .sort((a, b) => a.name.localeCompare(b.name)),
    /** Whether a file carries every tag a listing asks for: the fake has no suggestions, so a tag suggested too is one carried. */
    carriesAll: (id: number, listing: Listing): boolean =>
      [...listing.allTags, ...(listing.suggestedTags ?? [])].every((tag) => carried.get(tag)?.has(id) === true),
    reset: (): void => {
      vocabulary.clear();
      carried.clear();
      suggested.clear();
      notSame.clear();
    },
  };
}

const newTag = (id: number, name: string): Tag => ({
  id,
  name,
  type: "general",
  series: [],
  characters: 0,
  otherNames: [],
  count: 0,
  suggested: 0,
  aliases: [],
  description: "",
  media: "any",
  byFace: false,
  foundByFace: 0,
  builtin: "",
  links: [],
});

/** Tags by hand, over the tag store. */
function fakeTags({ act }: Refusals) {
  const store = tagStore();
  const { vocabulary, carried, uses, known } = store;
  const add = async (files: readonly number[], tag: number): Promise<void> => {
    await act();
    known(tag);
    const on = carried.get(tag) ?? new Set<number>();
    files.forEach((f) => on.add(f));
    carried.set(tag, on);
  };
  const spies = {
    tags: vi.fn(async (): Promise<Tag[]> =>
      [...vocabulary.values()].map((t) => ({ ...t, count: uses(t.id) })).sort((a, b) => b.count - a.count),
    ),
    tagCounts: vi.fn(store.counts),
    addTag: vi.fn(add),
    addTags: vi.fn(async (files: readonly number[], tags: readonly number[]): Promise<void> => {
      tags.forEach(known);
      for (const tag of tags) await add(files, tag);
    }),
    addNewTag: vi.fn(async (files: readonly number[], text: string): Promise<Tag> => {
      const { kind, name: clean } = splitKind(text);
      if (clean === "") throw rejection("invalid", "tag_name_empty");
      const hit = vocabulary.get(matchOf([...vocabulary.values()], text));
      const tag = hit ?? { ...newTag(vocabulary.size + 1, clean), type: kind || "general" };
      vocabulary.set(tag.id, tag);
      await add(files, tag.id);
      return { ...tag, count: uses(tag.id) };
    }),
    takeOffTag: vi.fn(async (files: readonly number[], tag: number): Promise<void> => {
      await act();
      known(tag);
      files.forEach((f) => carried.get(tag)?.delete(f));
    }),
    /** The medium in place of the files' other media, as Go settles it. */
    setMedium: vi.fn(async (files: readonly number[], tag: number): Promise<void> => {
      await act();
      if (known(tag).type !== "medium") throw rejection("invalid", "tag_not_medium");
      for (const [id, on] of carried) if (vocabulary.get(id)?.type === "medium") files.forEach((f) => on.delete(f));
      await add(files, tag);
    }),
    tagsInView: vi.fn(async (dir: number, listing: Listing): Promise<TagInView[]> =>
      (await store.counts(await filesIn(dir, { ...listing, allTags: [], suggestedTags: [] }, () => undefined))).map(
        (c) => ({ ...c, kind: vocabulary.get(c.tag)?.type ?? "general", suggested: 0 }),
      ),
    ),
    /** Every group of the medium filter at 0; a test gives counts with mockResolvedValue. */
    mediaInView: vi.fn(async (_dir: number, _listing: Listing): Promise<MediumInView[]> =>
      ["photo", "art", "ai", "screenshot", "video"].map((key) => ({ key, count: 0, tags: [] })),
    ),
    setTagDescription: vi.fn(async (tag: number, text: string): Promise<void> => {
      await act();
      vocabulary.set(tag, { ...known(tag), description: text.trim() });
    }),
  };
  const identity = fakeIdentity(store, act, (name) => newTag(nextTagId(store), name));
  return {
    spies: {
      ...spies,
      ...fakeTagManager(store, act, identity.otherNames),
      ...fakeTagPairs(store, act),
      ...identity.spies,
    },
    suggest: (tag: number, count: number) => store.suggested.set(tag, count),
    identity: identity.data,
    idsOn: store.idsOn,
    on: store.on,
    carriesAll: store.carriesAll,
    /** The files a tag is on. */
    filesOf: (tag: number): number[] => [...(store.carried.get(tag) ?? [])],
    /** A tag of the vocabulary has this name, as tag: looks it up. */
    knows: (name: string): boolean => [...vocabulary.values()].some((t) => normalAlias(t.name) === normalAlias(name)),
    reset: (): void => {
      store.reset();
      identity.reset();
    },
  };
}

/** The ID a new tag gets: one past the highest. */
const nextTagId = (store: TagStore): number => Math.max(0, ...store.vocabulary.keys()) + 1;

/** An alias as the Go side stores it: lower case, no leading #, spaces for _, one space between words. */
const normalAlias = (text: string): string =>
  text.trim().replace(/^#/, "").replace(/_/g, " ").trim().replace(/\s+/g, " ").toLowerCase();

type TagStore = ReturnType<typeof tagStore>;

/** The refusal of a name another tag of the kind has, naming that tag. */
function nameTaken(store: TagStore, id: number, type: string, name: string): void {
  const other = [...store.vocabulary.values()].find(
    (t) => t.id !== id && t.type === type && t.name.toLowerCase() === name.toLowerCase(),
  );
  if (other)
    throw rejection("invalid", "tag_name_taken", { tag: String(other.id), name: other.name, kind: other.type });
}

/** The tag an alias belongs to. */
const aliasOwner = (store: TagStore, text: string): Tag | undefined =>
  [...store.vocabulary.values()].find((t) => (t.aliases ?? []).includes(text));

/** "New tag" (board 49): the prefix read, refused when the kind has the name or it is another tag's other name. */
function fakeCreateTag(store: TagStore, act: () => Promise<void>) {
  return vi.fn(async (kind: TagKind, text: string): Promise<Tag> => {
    await act();
    const { kind: prefix, name } = splitKind(text);
    if (name === "") throw rejection("invalid", "tag_name_empty");
    const type: TagKind = prefix || kind;
    nameTaken(store, 0, type, name);
    const owner = aliasOwner(store, normalAlias(name));
    if (owner)
      throw rejection("invalid", "tag_name_is_alias", {
        alias: normalAlias(name),
        tag: String(owner.id),
        name: owner.name,
        kind: owner.type,
      });
    const tag = { ...newTag(nextTagId(store), name), type };
    store.vocabulary.set(tag.id, tag);
    return tag;
  });
}

/** The system's dialog cancelled: nothing held. */
const NOT_HELD: HeldPicture = { id: 0, file: 0, name: "", width: 0, height: 0 };
let pictures = 0; // a tag's picture set, for its version

/** Renaming, kinds, series and aliases, as the tag manager changes them. */
function fakeTagEdits(store: TagStore, act: () => Promise<void>) {
  const { vocabulary, known } = store;
  return {
    createTag: fakeCreateTag(store, act),
    renameTagKeeping: vi.fn(async (tag: number, name: string): Promise<void> => {
      await act();
      const clean = name.trim().replace(/\s+/g, " ");
      if (clean === "") throw rejection("invalid", "tag_name_empty");
      const was = known(tag);
      nameTaken(store, tag, was.type, clean);
      vocabulary.set(tag, { ...was, name: clean, aliases: [...(was.aliases ?? []), normalAlias(was.name)].sort() });
    }),
    renameTag: vi.fn(async (tag: number, name: string): Promise<void> => {
      await act();
      const clean = name.trim().replace(/\s+/g, " ");
      if (clean === "") throw rejection("invalid", "tag_name_empty");
      const was = known(tag);
      nameTaken(store, tag, was.type, clean);
      vocabulary.set(tag, { ...was, name: clean });
    }),
    setTagMedia: vi.fn(async (tag: number, media: TagMedia): Promise<void> => {
      await act();
      vocabulary.set(tag, { ...known(tag), media });
    }),
    /** Go's check of the switch: on for a person only. */
    setTagByFace: vi.fn(async (tag: number, on: boolean): Promise<void> => {
      await act();
      const was = known(tag);
      if (on && was.type !== "person") throw rejection("invalid", "tag_face_not_person", { name: was.name });
      vocabulary.set(tag, { ...was, byFace: on });
    }),
    /** Go's check of a tag's links: http or https only, ten at most. */
    setTagLinks: vi.fn(async (tag: number, links: readonly TagLink[]): Promise<void> => {
      await act();
      const web = (u: string): boolean => /^https?:\/\/[^/\s]+/.test(u.trim());
      if (links.length > 10 || links.some((l) => !web(l.url))) throw rejection("invalid", "tag_link_refused");
      vocabulary.set(tag, { ...known(tag), links: links.map((l) => ({ url: l.url.trim(), title: l.title.trim() })) });
    }),
    /** Go's step: the cut is of the file named, its version another each time. */
    setTagPicture: vi.fn(async (tag: number, cut: TagPictureCut): Promise<void> => {
      await act();
      const picture = { version: `v${++pictures}`, file: cut.file, gone: false, box: cut.box };
      vocabulary.set(tag, { ...known(tag), picture });
    }),
    clearTagPicture: vi.fn(async (tag: number): Promise<void> => {
      await act();
      vocabulary.set(tag, { ...known(tag), picture: null });
    }),
    chooseTagPicture: vi.fn(async (): Promise<HeldPicture> => NOT_HELD),
    holdTagPicture: vi.fn(async (): Promise<HeldPicture> => NOT_HELD),
    heldPictureUrl: vi.fn((id: number): string => `/heldpicture/${id}`),
    imagesWithTag: vi.fn(async (tag: number): Promise<number[]> => [...(store.carried.get(tag) ?? [])]),
    imagesFound: vi.fn(async (): Promise<number[]> => []),
    /** No rule, and nothing it would tag; a test gives its own with mockResolvedValue. */
    autoRules: vi.fn(async (): Promise<AutoRule[]> => []),
    autoWould: vi.fn(async (_tag: number, _percent: number, _sure: boolean, _limit: number): Promise<AutoWould> => ({
      counts: Array.from({ length: 50 }, () => 0),
      files: [],
      scores: [],
    })),
    setAutoRule: vi.fn(async (_rule: AutoRule): Promise<void> => act()),
    autoRuns: vi.fn(async (_tag: number): Promise<AutoRun[]> => []),
    takeBackAutoRun: vi.fn(async (_tag: number, _atMs: number): Promise<void> => act()),
    /** No text model: a describing kind is matched by its name and other names only. */
    howSuggested: vi.fn(async (tag: number): Promise<TagSuggestedBy> => {
      await act();
      const t = known(tag);
      const describes = ["medium", "subject", "general", "meta"].includes(t.type);
      return { describes, model: "", read: false, phrases: describes ? [t.name, ...(t.aliases ?? [])] : [] };
    }),
    setTagKind: vi.fn(async (tag: number, kind: TagKind): Promise<void> => {
      await act();
      const was = known(tag);
      nameTaken(store, tag, kind, was.name);
      vocabulary.set(tag, { ...was, type: kind, series: kind === "character" ? was.series : [] });
    }),
    setTagSeries: vi.fn(async (tag: number, series: readonly number[]): Promise<void> => {
      await act();
      const was = known(tag);
      if (was.type !== "character") throw rejection("invalid", "tag_not_character");
      const other = series.map(known).find((s) => s.type !== "series");
      if (other) throw rejection("invalid", "tag_not_series", { name: other.name });
      vocabulary.set(tag, { ...was, series: [...new Set(series)].sort((a, b) => a - b) });
    }),
    addTagAlias: vi.fn(async (tag: number, alias: string, _anyway = false): Promise<void> => {
      await act();
      const text = normalAlias(alias);
      if (text === "") throw rejection("invalid", "alias_empty");
      const was = known(tag);
      const owner = aliasOwner(store, text);
      if (owner && owner.id !== tag)
        throw rejection("invalid", "alias_taken", { alias: text, tag: String(owner.id), name: owner.name });
      if (!owner) vocabulary.set(tag, { ...was, aliases: [...(was.aliases ?? []), text].sort() });
    }),
    removeTagAlias: vi.fn(async (tag: number, alias: string): Promise<void> => {
      await act();
      const was = known(tag);
      const text = normalAlias(alias);
      vocabulary.set(tag, { ...was, aliases: (was.aliases ?? []).filter((a) => a !== text) });
    }),
  };
}

/** A name as the fake compares tags: lower case, without spaces, _ and -. */
const squashed = (name: string): string => name.toLowerCase().replace(/[\s_-]/g, "");

/** Forgets the pairs answered "Not the same" of a tag, as Go does on a delete or a merge. */
function forgetPairs(store: TagStore, tag: number): void {
  for (const key of [...store.notSame]) if (key.split(":").map(Number).includes(tag)) store.notSame.delete(key);
}

/** The possible duplicates, as Go finds them but the one-edit rule: names alike once squashed, the same name in two kinds, a name another tag's alias. */
function fakeTagPairs(store: TagStore, act: () => Promise<void>) {
  const pairsOf = (): TagPair[] => {
    const list = [...store.vocabulary.values()].sort((a, b) => a.id - b.id);
    const out: TagPair[] = [];
    for (const [i, a] of list.entries()) {
      for (const b of list.slice(i + 1)) {
        if (store.notSame.has(`${a.id}:${b.id}`)) continue;
        const across = a.type !== b.type;
        if (!across && (b.aliases ?? []).includes(normalAlias(a.name))) out.push({ a: a.id, b: b.id, reason: "alias" });
        else if (!across && (a.aliases ?? []).includes(normalAlias(b.name)))
          out.push({ a: b.id, b: a.id, reason: "alias" });
        else if (squashed(a.name) === squashed(b.name)) {
          const kind = across && normalAlias(a.name) === normalAlias(b.name);
          out.push({ a: a.id, b: b.id, reason: kind ? "kind" : "alike", ...(across ? { across } : {}) });
        }
      }
    }
    const order = ["alike", "kind", "alias"];
    return out.sort((x, y) => order.indexOf(x.reason) - order.indexOf(y.reason));
  };
  return {
    tagDuplicates: vi.fn(async (): Promise<TagPair[]> => pairsOf()),
    notDuplicates: vi.fn(async (a: number, b: number): Promise<void> => {
      await act();
      store.known(a);
      store.known(b);
      store.notSame.add(a < b ? `${a}:${b}` : `${b}:${a}`);
    }),
  };
}

/** Merging and deleting, as the tag manager does them. */
function fakeTagManager(store: TagStore, act: () => Promise<void>, otherNames: (t: Tag) => Tag["otherNames"]) {
  const { vocabulary, carried, uses, known } = store;
  const drop = (tag: number): void => {
    vocabulary.delete(tag);
    carried.delete(tag);
    forgetPairs(store, tag);
  };
  /** Folds a tag into another: its files, its names, its description when the other has none. */
  const fold = (from: number, into: number): void => {
    const src = known(from);
    const dst = known(into);
    const on = new Set([...(carried.get(into) ?? []), ...(carried.get(from) ?? [])]);
    carried.set(into, on);
    const names = [...(dst.aliases ?? []), ...(src.aliases ?? []), normalAlias(src.name)].filter(
      (a) => a !== normalAlias(dst.name),
    );
    vocabulary.set(into, {
      ...dst,
      aliases: [...new Set(names)].sort(),
      description: dst.description || src.description,
    });
    drop(from);
    forgetPairs(store, into);
  };
  return {
    ...fakeTagEdits(store, act),
    managedTags: vi.fn(async (): Promise<Tag[]> =>
      [...vocabulary.values()]
        .map((t) => ({ ...t, count: uses(t.id), suggested: store.suggested.get(t.id) ?? 0, otherNames: otherNames(t) }))
        .sort((a, b) => b.count - a.count),
    ),
    mergeTags: vi.fn(async (from: number, into: number): Promise<void> => {
      await act();
      if (from === into) throw rejection("invalid", "tag_merge_self");
      fold(from, into);
    }),
    mergeManyTags: vi.fn(async (from: readonly number[], into: number, name: string): Promise<void> => {
      await act();
      const kept = known(into);
      const other = from.map(known).find((t) => t.type !== kept.type);
      if (other) throw rejection("invalid", "tag_merge_kind", { name: other.name, intoName: kept.name });
      if (name !== "")
        nameTaken(
          { ...store, vocabulary: new Map([...vocabulary].filter(([id]) => !from.includes(id))) },
          into,
          kept.type,
          name,
        );
      for (const id of from) fold(id, into);
      if (name === "" || name === kept.name) return;
      const now = known(into);
      vocabulary.set(into, {
        ...now,
        name,
        aliases: [...new Set([...(now.aliases ?? []), normalAlias(kept.name)])].sort(),
      });
    }),
    deleteTag: vi.fn(async (tag: number): Promise<void> => {
      await act();
      known(tag);
      drop(tag);
    }),
    deleteEmptyTags: vi.fn(async (tags: readonly number[]): Promise<number> => {
      await act();
      const empty = [...vocabulary.keys()].filter(
        (id) => tags.includes(id) && uses(id) === 0 && !store.suggested.get(id),
      );
      empty.forEach(drop);
      return empty.length;
    }),
  };
}

/** The settings, the tabs kept in them, and deleting, which they allow. */
/** Phase 4's rules of the models' work (board 7). */
type BackgroundRuleKey = "pauseGpu" | "backgroundMode" | "backgroundFrom" | "backgroundTo" | "backgroundPrograms";

/** The rules a save stores: those it carries, the rest as they were. */
function backgroundRulesOf(
  next: Partial<Pick<Settings, BackgroundRuleKey>>,
  was: Partial<Pick<Settings, BackgroundRuleKey>>,
): Partial<Pick<Settings, BackgroundRuleKey>> {
  const out = { ...was };
  if (next.pauseGpu !== undefined) out.pauseGpu = next.pauseGpu;
  if (next.backgroundMode !== undefined) out.backgroundMode = next.backgroundMode;
  if (next.backgroundFrom !== undefined) out.backgroundFrom = next.backgroundFrom;
  if (next.backgroundTo !== undefined) out.backgroundTo = next.backgroundTo;
  if (next.backgroundPrograms !== undefined) out.backgroundPrograms = next.backgroundPrograms;
  return out;
}

function fakeSettings({ act }: Refusals) {
  let allowDelete = false; // off on a new disk, as in the app
  let tabs = "";
  let defaultOrder: SortBy[] = [...NEWEST];
  let showHidden = false;
  let showAppFiles = false;
  let dateGroups: boolean | undefined; // on, the app's default, until a test stores it
  let playAnimations: boolean | undefined; // on, the app's default, until a test stores it
  let playVideos: boolean | undefined; // on, the app's default, until a test stores it
  let thumbs: Pick<Settings, "thumbSize" | "thumbQuality"> | null = null; // the app's defaults until a test stores others
  let thumbCleanup = ""; // every week, the default, until a test stores another
  let closeAction = ""; // keep running in the tray, the default, until a test stores another
  let autostart = false; // off until the owner turns it on, as in the app
  let atBoot: string[] = [];
  let gpuRules: Partial<Pick<Settings, BackgroundRuleKey>> = {}; // phase 4's rules, once a test has stored them
  let tagShown: Partial<Pick<Settings, "tagDisplay" | "sidebarTags" | "sidebarTagsOut" | "sidebarTagsFill">> | null =
    null; // which tags show where, once a test has stored it
  let tileSize = 0; // the size of the tiles, once a test has stored one
  let gridSpacing = ""; // the spacing of the grids, once a test has stored one
  let descriptionsView = ""; // how the Descriptions tab lists, once a test has stored it
  let recentColours: string[] = []; // the colours searched by, newest first (board 78)
  let itemOrders: Record<string, ItemOrder> = {}; // the rows' orders (board 123), once a test has stored one
  const changed = new Set<number>(); // files changed on disk since they were listed: skipped
  // The tabs and the switch for hidden files come only once a test has stored them, so the other settings compare as before.
  const settings = (): Pick<Settings, "allowDelete"> &
    Partial<
      Pick<
        Settings,
        | "tabs"
        | "defaultOrder"
        | "showHidden"
        | "showAppFiles"
        | "showNsfw"
        | "thumbSize"
        | "thumbQuality"
        | "thumbCleanup"
        | "dateGroups"
        | "playAnimations"
        | "playVideos"
        | "closeAction"
        | "startWithWindows"
        | "tagDisplay"
        | "sidebarTags"
        | "sidebarTagsOut"
        | "sidebarTagsFill"
        | "tileSize"
        | "gridSpacing"
        | "descriptionsView"
        | "recentColours"
        | "itemOrders"
        | BackgroundRuleKey
      >
    > => ({
    allowDelete,
    ...(tabs ? { tabs } : {}),
    ...(dateGroups === undefined ? {} : { dateGroups }),
    ...(playAnimations === undefined ? {} : { playAnimations }),
    ...(playVideos === undefined ? {} : { playVideos }),
    ...(thumbCleanup ? { thumbCleanup } : {}),
    ...(showHidden ? { showHidden } : {}),
    ...(showAppFiles ? { showAppFiles } : {}),
    ...(marks.shown ? {} : { showNsfw: false }),
    ...(thumbs ?? {}),
    ...(closeAction ? { closeAction } : {}),
    ...(autostart ? { startWithWindows: true } : {}),
    ...gpuRules,
    ...(tagShown ?? {}),
    ...(tileSize ? { tileSize } : {}),
    ...(gridSpacing ? { gridSpacing } : {}),
    ...(descriptionsView ? { descriptionsView } : {}),
    ...(recentColours.length > 0 ? { recentColours } : {}),
    ...(Object.keys(itemOrders).length > 0 ? { itemOrders } : {}),
    defaultOrder,
  });
  const spies = {
    boot: vi.fn(async () => ({
      appVersion: "0.0.0",
      dataDrive: "C:",
      worker,
      settings: settings(),
      ...(atBoot.length > 0 ? { requests: atBoot } : {}),
    })),
    saveSettings: vi.fn(
      async (
        next: Partial<
          Pick<
            Settings,
            | "allowDelete"
            | "defaultOrder"
            | "showHidden"
            | "showAppFiles"
            | "showNsfw"
            | "thumbSize"
            | "thumbQuality"
            | "thumbCleanup"
            | "dateGroups"
            | "playAnimations"
            | "playVideos"
            | "closeAction"
            | "tagDisplay"
            | "sidebarTagsFill"
            | BackgroundRuleKey
          >
        >,
      ): Promise<void> => {
        await act();
        gpuRules = backgroundRulesOf(next, gpuRules);
        if (next.allowDelete !== undefined) allowDelete = next.allowDelete;
        if (next.thumbCleanup) thumbCleanup = next.thumbCleanup;
        if (next.thumbSize && next.thumbQuality)
          thumbs = { thumbSize: next.thumbSize, thumbQuality: next.thumbQuality };
        if (next.defaultOrder) defaultOrder = valid(next.defaultOrder);
        if (next.showHidden !== undefined) showHidden = next.showHidden;
        if (next.showAppFiles !== undefined) showAppFiles = next.showAppFiles;
        if (next.showNsfw !== undefined) marks.shown = next.showNsfw;
        if (next.dateGroups !== undefined) dateGroups = next.dateGroups;
        if (next.playAnimations !== undefined) playAnimations = next.playAnimations;
        if (next.playVideos !== undefined) playVideos = next.playVideos;
        if (next.closeAction) closeAction = next.closeAction;
        if (next.tagDisplay) tagShown = { ...tagShown, tagDisplay: next.tagDisplay };
        if (next.sidebarTagsFill) tagShown = { ...tagShown, sidebarTagsFill: next.sidebarTagsFill };
      },
    ),
    saveSidebarTags: vi.fn(async (tags: readonly number[]): Promise<void> => {
      await act();
      tagShown = { ...tagShown, sidebarTags: [...new Set(tags)] };
    }),
    saveSidebarTagsOut: vi.fn(async (tags: readonly number[]): Promise<void> => {
      await act();
      tagShown = { ...tagShown, sidebarTagsOut: [...new Set(tags)] };
    }),
    saveItemOrder: vi.fn(async (list: string, order: ItemOrder): Promise<void> => {
      await act();
      const { [list]: _was, ...others } = itemOrders;
      itemOrders = order.sort === "" && (order.keys ?? []).length === 0 ? others : { ...others, [list]: order };
    }),
    saveTileSize: vi.fn(async (px: number): Promise<void> => {
      await act();
      tileSize = px;
    }),
    saveGridSpacing: vi.fn(async (spacing: string): Promise<void> => {
      await act();
      gridSpacing = spacing;
    }),
    saveDescriptionsView: vi.fn(async (view: string): Promise<void> => {
      await act();
      descriptionsView = view;
    }),
    saveRecentColour: vi.fn(async (hex: string): Promise<string[]> => {
      await act();
      recentColours = [hex, ...recentColours.filter((h) => h !== hex)].slice(0, 8);
      return recentColours;
    }),
    setStartWithWindows: vi.fn(async (on: boolean): Promise<void> => {
      await act();
      autostart = on;
    }),
    saveTabs: vi.fn(async (next: string): Promise<void> => {
      tabs = next;
    }),
    savePanel: vi.fn(async (_panel: Panel): Promise<void> => act()),
    deleteFiles: vi.fn(async (ids: number[]): Promise<Deleted> => {
      if (!allowDelete) throw rejection("denied", "delete_off");
      await act();
      const recycled = ids.filter((id) => !changed.has(id));
      return { recycled, skipped: ids.length - recycled.length };
    }),
  };
  const reset = (): void => {
    allowDelete = false;
    tabs = "";
    defaultOrder = [...NEWEST];
    showHidden = false;
    showAppFiles = false;
    dateGroups = undefined;
    playAnimations = undefined;
    playVideos = undefined;
    thumbs = null;
    thumbCleanup = "";
    closeAction = "";
    autostart = false;
    atBoot = [];
    gpuRules = {};
    tagShown = null;
    recentColours = [];
    itemOrders = {};
    changed.clear();
  };
  let modeBefore: string | undefined;
  /** The models' one pause (board 135): the mode "manual", and the one before it back. */
  const pauseModels = (on: boolean): string => {
    if (on) modeBefore = gpuRules.backgroundMode;
    const backgroundMode = on ? "manual" : (modeBefore ?? "auto");
    gpuRules = { ...gpuRules, backgroundMode };
    return backgroundMode;
  };
  const askAtBoot = (kinds: string[]): void => {
    atBoot = kinds;
  };
  return { spies, changed, keptTabs: (record: string) => (tabs = record), askAtBoot, pauseModels, reset };
}

/** The clean-up of the thumbnails: a run asked for starts and ends at once, removing nothing. */
function fakeCleanup() {
  const sent = listeners<[ThumbCleanup]>();
  let status: ThumbCleanup = { rev: 0, running: false, lastMs: 0, files: 0, bytes: 0 };
  const send = (next: Omit<ThumbCleanup, "rev">): void => {
    status = { ...next, rev: status.rev + 1 };
    sent.send(status);
  };
  const spies = {
    thumbCleanup: vi.fn(async (): Promise<ThumbCleanup> => status),
    cleanUpThumbs: vi.fn(async (): Promise<void> => {
      send({ ...status, running: true });
      send({ running: false, lastMs: Date.UTC(2026, 10, 25, 12), files: 0, bytes: 0 });
    }),
    onThumbCleanup: vi.fn(sent.on),
    videoSupport: vi.fn(async (): Promise<VideoSupport> => ({ rev: 0, source: "none", version: "" })),
    onVideoSupport: vi.fn(() => () => undefined),
  };
  const reset = (): void => {
    status = { rev: 0, running: false, lastMs: 0, files: 0, bytes: 0 };
    sent.reset();
  };
  return { spies, send, reset };
}

/** The tray, closing the window and quitting (board 33): what Go asks, and the answers. */
function fakeTray() {
  const requests = listeners<[string]>();
  const drags = listeners<[FileDragStep]>();
  const webPictures = listeners<[WebPictureDrop]>();
  const spies = {
    setTray: vi.fn(async (_text: TrayText): Promise<void> => undefined),
    languageInfo: vi.fn(async () => ({ chosen: "system", windows: "en-GB" })),
    setLanguageChoice: vi.fn(async (_chosen: string): Promise<void> => undefined),
    answerClose: vi.fn(async (_keep: boolean, _dontAsk: boolean): Promise<void> => undefined),
    quit: vi.fn(async (): Promise<void> => undefined),
    quitNow: vi.fn(async (): Promise<void> => undefined),
    setUnsaved: vi.fn(async (_unsaved: boolean): Promise<void> => undefined),
    leaveNow: vi.fn(async (): Promise<void> => undefined),
    queueSeen: vi.fn(async (): Promise<void> => undefined),
    onAppRequest: vi.fn(requests.on),
    onFileDrag: vi.fn(drags.on),
    onWebPicture: vi.fn(webPictures.on),
    fileDragTaken: vi.fn(async (_taken: boolean): Promise<void> => undefined),
    dropFilesAt: vi.fn((_paths: readonly string[], _x: number, _y: number): void => undefined),
    endFileDrag: vi.fn((): void => undefined),
  };
  const reset = (): void => {
    requests.reset();
    drags.reset();
    webPictures.reset();
  };
  return { spies, ask: requests.send, drag: drags.send, webPicture: webPictures.send, reset };
}

/** The library folders. A path that starts with two backslashes is refused as a network drive. */
function fakeLibrary({ act }: Refusals) {
  let library: LibraryDir[] = [];
  let picked = "";
  const scans = listeners<[ScanStatus]>();
  let lost: MissingFile[] = [];
  let chosen: string[] = [];
  let ignored: string[] = [];
  let names: string[] = [];
  let onDisk = new Set<number>();
  let data: Partial<DataFolderInfo> = {};
  let overlapping: FolderOverlap[] = [];
  const spies = {
    folderOverlaps: vi.fn(async (): Promise<FolderOverlap[]> => [...overlapping]),
    missing: vi.fn(async (): Promise<MissingFile[]> => [...lost]),
    missingCount: vi.fn(async (): Promise<number> => lost.length),
    removeMissing: vi.fn(async (ids: number[]): Promise<Removed> => {
      await act();
      const removed = ids.filter((id) => lost.some((f) => f.id === id) && !onDisk.has(id));
      lost = lost.filter((f) => !removed.includes(f.id));
      return { removed, back: ids.filter((id) => onDisk.has(id)).length };
    }),
    rescan: vi.fn(async (): Promise<void> => {
      await act();
      library = library.map((d) => ({ ...d, state: "waiting" })); // every library folder is queued
    }),
    dataFolder: vi.fn(async (): Promise<DataFolderInfo> => ({
      path: "C:\\Users\\me\\AppData\\Local\\reflib",
      bytes: 2048,
      keptCopy: "",
      keptBytes: 0,
      moved: false,
      moveFailed: "",
      ...data,
    })),
    openDataFolder: vi.fn(async (): Promise<void> => {
      await act();
    }),
    chooseDataFolder: vi.fn(async (_title: string): Promise<MoveTarget> => {
      await act();
      return { path: picked, bytes: picked ? 2048 : 0 };
    }),
    moveDataFolder: vi.fn(async (_path: string): Promise<void> => {
      await act();
    }),
    openKeptCopy: vi.fn(async (): Promise<void> => {
      await act();
    }),
    hideKeptCopy: vi.fn(async (): Promise<void> => {
      await act();
      data = { ...data, keptCopy: "", keptBytes: 0 };
    }),
    exclusions: vi.fn(async (): Promise<Exclusions> => ({
      dirs: [...chosen.map((path) => ({ path, why: "setting" })), ...ignored.map((path) => ({ path, why: "ignore" }))],
      patterns: [...names],
    })),
    excludeDir: vi.fn(async (path: string): Promise<void> => {
      await act();
      if (!library.some((d) => path.toLowerCase().startsWith(d.path.toLowerCase() + "\\"))) {
        throw rejection("invalid", "not_in_library", { path });
      }
      chosen = [...chosen, path];
    }),
    includeDir: vi.fn(async (path: string): Promise<void> => {
      await act();
      chosen = chosen.filter((d) => d !== path);
    }),
    setExcludePatterns: vi.fn(async (next: string[]): Promise<void> => {
      await act();
      const bad = next.find((n) => /[\\/]/.test(n));
      if (bad !== undefined) throw rejection("invalid", "pattern_has_path", { pattern: bad });
      names = [...next];
    }),
    showIgnoreFile: vi.fn(async (_path: string): Promise<void> => {
      await act();
    }),
    libraryDirs: vi.fn(async (): Promise<LibraryDir[]> => library),
    pickFolder: vi.fn(async (_title: string): Promise<string> => picked),
    addLibraryDir: vi.fn(async (path: string): Promise<void> => {
      if (path.startsWith("\\\\")) throw rejection("invalid", "network_drive", { path });
      const found = folders.find((f) => pathOf(f.id).toLowerCase() === path.toLowerCase());
      if (!found) throw rejection("not_found", "folder_missing", { path });
      if (library.some((d) => d.id === found.id)) return;
      offered.delete(found.id);
      const dir: LibraryDir = {
        id: found.id,
        path: pathOf(found.id),
        files: found.files.length,
        state: "waiting",
        scanned: 0,
      };
      library = [...library, dir];
    }),
    libraryFileCount: vi.fn(async (path: string): Promise<number> => {
      await act();
      return folders.find((f) => pathOf(f.id).toLowerCase() === path.toLowerCase())?.files.length ?? 0;
    }),
    removeLibraryDir: vi.fn(async (path: string): Promise<void> => {
      await act();
      library = library.filter((d) => d.path.toLowerCase() !== path.toLowerCase());
    }),
    onLibraryScan: vi.fn(scans.on),
    roots: vi.fn(async (): Promise<Roots> => ({
      library: library.map((d) => ({ ...node(d.id), library: true })),
      known: [node(4), node(7)],
      drives: [node(1), node(9)],
    })),
  };
  const scan = (status: ScanStatus): void => {
    library = library.map((d) => (d.path === status.path ? { ...d, state: status.state, scanned: status.files } : d));
    scans.send(status);
  };
  const reset = (): void => {
    library = [];
    picked = "";
    lost = [];
    onDisk = new Set();
    scans.reset();
    chosen = [];
    ignored = [];
    names = [];
    data = {};
    overlapping = [];
  };
  const markLost = (files: MissingFile[], back: number[] = []): void => {
    lost = files;
    onDisk = new Set(back);
  };
  const ignore = (paths: string[]): void => {
    ignored = paths;
  };
  const dataFolder = (next: Partial<DataFolderInfo>): void => {
    data = next;
  };
  const overlaps = (list: FolderOverlap[]): void => {
    overlapping = list;
  };
  return { spies, scan, lost: markLost, ignore, dataFolder, overlaps, pick: (path: string) => (picked = path), reset };
}

/** What the Go side tells without being asked: changes on disk, the jobs, the background work, the window. */
function fakeEvents() {
  const dirs = listeners<[number[]]>();
  const resets = listeners<[]>();
  const jobs = listeners<[number, JobStatus[]]>();
  const background = listeners<[BackgroundState]>();
  const idleBackground: BackgroundState = {
    rev: 0,
    light: "run",
    heavy: "run",
    reason: "",
    untilMs: 0,
    heavyReason: "",
    override: "",
    overrideHolds: false,
    overriddenReason: "",
    pausedKinds: [],
  };
  let last = idleBackground;
  /** Sends background.state, kept as the last one sent. */
  const sendBackground = (state: BackgroundState): void => {
    last = state;
    background.send(state);
  };
  /** Sends background.state with these fields changed, the rest as last sent; a run past the holds says the one it overrides, as Go does. */
  const patchBackground = (patch: Partial<BackgroundState>): void => {
    rev++;
    const past = [last.reason, last.heavyReason].find((r) => r === "game" || r === "battery") ?? "";
    const overridden =
      patch.overrideHolds === true && patch.overriddenReason === undefined ? { overriddenReason: past } : {};
    sendBackground({ ...last, ...patch, ...overridden, rev });
  };
  const workers = listeners<[WorkerState]>();
  const thumbs = listeners<[number[], boolean]>();
  const tagChanges = listeners<[number[], boolean]>();
  const missed = listeners<[]>();
  const passes = listeners<[Activity]>();
  let ended: Activity[] = [];
  let failed: JobFailure[] = [];
  /** The failures set aside by Don't try these again. */
  let aside: JobFailure[] = [];
  let rev = 0;
  let workerRev = 1;
  const workerState = (state: string): void => {
    workerRev++;
    workers.send({
      rev: workerRev,
      state,
      restarts: 0,
      stop: "",
      lowered: true,
      runtime: "",
      models: [],
      disabled: [],
      runtimeUntilMs: 0,
      runtimeNextMs: 0,
    });
  };
  /** Sends worker.state ready with model work at rest until untilMs (board 184). */
  const modelsRest = (untilMs: number, nextMs: number): void => {
    workerRev++;
    workers.send({
      rev: workerRev,
      state: "ready",
      restarts: 3,
      stop: "exited",
      lowered: true,
      runtime: "failed",
      models: [],
      disabled: [],
      runtimeUntilMs: untilMs,
      runtimeNextMs: nextMs,
    });
  };
  /** Sends background.state as the Go side does after a pause or a resume. */
  const pauseAll = async (on: boolean): Promise<void> => {
    rev++;
    const state: BackgroundState = on
      ? {
          rev,
          light: "paused",
          heavy: "paused",
          reason: "user_pause",
          untilMs: 0,
          heavyReason: "",
          override: "",
          overrideHolds: false,
          overriddenReason: "",
          pausedKinds: [],
        }
      : {
          rev,
          light: "run",
          heavy: "run",
          reason: "",
          untilMs: 0,
          heavyReason: "",
          override: "",
          overrideHolds: false,
          overriddenReason: "",
          pausedKinds: [],
        };
    sendBackground(state);
  };
  /** Sends background.state as the governor does when it holds the work, or lets it go. */
  const governor = (reason: string): void => {
    rev++;
    const light = reason === "" ? "run" : "paused";
    sendBackground({
      rev,
      light,
      heavy: light,
      reason,
      untilMs: 0,
      heavyReason: "",
      override: "",
      overrideHolds: false,
      overriddenReason: "",
      pausedKinds: [],
    });
  };
  /** Sends background.state with the models held, or an override and the hold it runs past, as phase 4's governor does. */
  const heavy = (h: HeavyState): void => {
    rev++;
    sendBackground({ rev, reason: "", overrideHolds: false, overriddenReason: "", pausedKinds: [], ...h });
  };
  const spies = {
    onDirsChanged: vi.fn(dirs.on),
    onFilesReset: vi.fn(resets.on),
    onWorkerState: vi.fn(workers.on),
    onThumbsReady: vi.fn(thumbs.on),
    onTagsChanged: vi.fn(tagChanges.on),
    onMissedEvent: vi.fn(missed.on),
    /** Writes again, and they work: the stop is let go as the Go side does. */
    tryWritesAgain: vi.fn(async () => governor("")),
    /** Starts the worker again, which says so. */
    restartWorker: vi.fn(async () => workerState("starting")),
    /** The files that could not be processed; Retry all empties the list. */
    failures: vi.fn(async (): Promise<JobFailure[]> => failed.filter((f) => f.kind === "thumbnail")),
    /** The failed files of a kind: "all" every kind. */
    failuresOf: vi.fn(async (kind: string): Promise<JobFailure[]> =>
      failed.filter((f) => kind === "all" || f.kind === (kind === "" ? "thumbnail" : kind)),
    ),
    retryFailedOf: vi.fn(async (kind: string) => {
      failed = failed.filter((f) => !(kind === "all" || f.kind === (kind === "" ? "thumbnail" : kind)));
    }),
    /** Don't try these again: the permanent failures of the kind leave the list and are counted apart. */
    setAsideFailed: vi.fn(async (kind: string): Promise<number> => {
      const of = (f: JobFailure): boolean =>
        (kind === "all" || f.kind === (kind === "" ? "thumbnail" : kind)) &&
        ["decode_failed", "unsupported", "no_preview"].includes(f.code);
      const gone = failed.filter(of);
      aside = [...aside, ...gone];
      failed = failed.filter((f) => !of(f));
      return gone.length;
    }),
    setAsideCount: vi.fn(async (): Promise<number> => aside.length),
    retrySetAside: vi.fn(async (): Promise<number> => {
      const n = aside.length;
      aside = [];
      return n;
    }),
    /** The failures picked leave the list (board 108). */
    retryFiles: vi.fn(async (files: readonly RetryFile[]) => {
      failed = failed.filter((f) => !files.some((r) => r.file === f.file && r.kind === f.kind));
    }),
    activity: vi.fn(async (): Promise<Activity[]> => [...ended]),
    onJobsActivity: vi.fn(passes.on),
    showLog: vi.fn(async () => undefined),
    diagnostics: vi.fn(async (): Promise<Diagnostics> => diagnosticsOf()),
    metrics: vi.fn(async (): Promise<Metrics> => metricsOf()),
    /** library.db as a start with nothing to say leaves it: checked a minute ago, whole. */
    libraryHealth: vi.fn(async (): Promise<LibraryHealth> => ({
      damaged: false,
      problem: "",
      checkedMs: 1_764_489_600_000,
      checkKind: "quick",
      checkOk: true,
      running: false,
      done: 0,
      total: 0,
      restoredMs: 0,
      restoreDroppedMs: 0,
      thumbsRemade: false,
      vectorsRemade: false,
    })),
    checkLibrary: vi.fn(async () => undefined),
    licences: vi.fn(async (): Promise<Licences> => ({
      parts: [
        { name: "smidja explorer", version: "0.1.0", licence: "MIT", part: "app", url: "", text: "mit" },
        { name: "preact", version: "11.2.0", licence: "MIT", part: "npm", url: "", text: "mit" },
        { name: "libvips", version: "8.18.7", licence: "LGPL-2.1-or-later", part: "worker", url: "", text: "lgpl" },
      ],
      texts: { mit: "MIT License. Permission is hereby granted", lgpl: "GNU LESSER GENERAL PUBLIC LICENSE" },
    })),
    jobStatus: vi.fn(async (): Promise<JobStatus[]> => []),
    background: vi.fn(async (): Promise<BackgroundState> => ({
      rev: 0,
      light: "run",
      heavy: "run",
      reason: "",
      untilMs: 0,
      heavyReason: "",
      override: "",
      overrideHolds: false,
      overriddenReason: "",
      pausedKinds: [],
    })),
    pauseBackground: vi.fn(() => pauseAll(true)),
    resumeBackground: vi.fn(() => pauseAll(false)),
    onJobsProgress: vi.fn(jobs.on),
    onBackground: vi.fn(background.on),
    minimiseWindow: vi.fn(async () => undefined),
    toggleMaximiseWindow: vi.fn(async () => undefined),
    closeWindow: vi.fn(async () => undefined),
    isWindowMaximised: vi.fn(async () => false),
    fullScreen: vi.fn(async () => undefined),
    leaveFullScreen: vi.fn(async () => undefined),
  };
  const changedOnDisk = (changed: number[]): void => {
    if (changed.length === 0) resets.send();
    else dirs.send(changed);
  };
  const sendJobs = (at: number, thumbnails: SentJobs): void =>
    jobs.send(at, [lineOf({ kind: "thumbnail", ...thumbnails })]);
  const sendLines = (at: number, lines: readonly SentLine[]): void => jobs.send(at, lines.map(lineOf));
  const sendActivity = (a: Activity): void => {
    ended = [a, ...ended].slice(0, 20);
    passes.send(a);
  };
  const reset = (): void => {
    [dirs, resets, jobs, background, workers, thumbs, tagChanges, missed, passes].forEach((l) => l.reset());
    ended = [];
    rev = 0;
    last = idleBackground;
    workerRev = 1;
    failed = [];
  };
  const fail = (rows: JobFailure[]): void => {
    failed = rows;
  };
  const thumbsReady = (files: number[], all = false): void => thumbs.send(files, all);
  const tagsChanged = (files: number[], all = false): void => tagChanges.send(files, all);
  const missedEvent = (): void => missed.send();
  /** Sends worker.state ready with these models loaded. */
  const loaded = (models: string[]): void => {
    workerRev++;
    workers.send({
      rev: workerRev,
      state: "ready",
      restarts: 0,
      stop: "",
      lowered: true,
      runtime: "cuda",
      models,
      disabled: [],
      runtimeUntilMs: 0,
      runtimeNextMs: 0,
    });
  };
  return {
    spies,
    changedOnDisk,
    sendJobs,
    sendLines,
    sendActivity,
    governor,
    heavy,
    patchBackground,
    loaded,
    workerState,
    modelsRest,
    fail,
    reset,
    thumbsReady,
    tagsChanged,
    missedEvent,
  };
}

/** The rows and the details of files, with their tags and notes. */
function fakeFiles(
  { act }: Refusals,
  tags: ReturnType<typeof fakeTags>,
  inCollection: (id: number) => readonly number[] | undefined,
  searchData: SearchData,
  describeOf: (id: number) => DescriptionDTO,
) {
  const notes = new Map<number, string>();
  const turns = new Map<number, number>();
  const metadata = new Map<number, FileMetadata>();
  const rowWithTags = (id: number): FileRow => ({ ...fileRow(id), tags: tags.idsOn(id), turn: turns.get(id) ?? 0 });
  const spies = {
    filesIn: vi.fn(async (dir: number, listing: Listing): Promise<FileList> => {
      const search = searchStateOf(listing, tags.knows, searchData);
      const nothing = search.unknownTags.length > 0 || search.sentence.reason !== "";
      const found = nothing ? [] : await filesIn(dir, listing, inCollection);
      const carried = found.filter((id) => tags.carriesAll(id, listing));
      const { ids, fit, fitBy } = search.sentence.asked
        ? sentenceFound(carried, listing, searchData)
        : { ids: carried, fit: [], fitBy: [] };
      const first = listing.order[0]?.key ?? "created";
      return { ids, times: datesOf(ids, first), search, fit, fitBy };
    }),
    rows: vi.fn(async (ids: number[]): Promise<FileRow[]> => ids.map(rowWithTags)),
    /** The files a tag is on, newest (the highest ID) first; the fake has no suggestions. */
    tagFiles: vi.fn(async (tag: number, suggested: boolean): Promise<number[]> =>
      suggested ? [] : tags.filesOf(tag).sort((a, b) => b - a),
    ),
    folderFiles: vi.fn(async (dir: number): Promise<number[]> => subtree(dir).flatMap(filesOf)),
    detail: vi.fn(async (id: number): Promise<FileDetail> => ({
      row: rowWithTags(id),
      path: fileAt(id).path,
      note: notes.get(id) ?? "",
      md5: "",
      originUrl: "",
      sources: [],
      tags: tags.on(id),
      batch: 0,
      standIn: standIns.get(id) ?? { source: "", width: 0, height: 0, adapter: "" },
      description: describeOf(id),
      sent: [],
      nsfwBy: node(dirOf(id)).nsfwBy,
    })),
    setVisible: vi.fn((_ids: readonly number[]): Promise<void> => Promise.resolve()),
    setNote: vi.fn(async (id: number, note: string): Promise<void> => {
      await act();
      notes.set(id, note);
    }),
    setTurn: vi.fn(async (id: number, turn: number): Promise<void> => {
      await act();
      turns.set(id, turn);
    }),
    fileMetadata: vi.fn(
      async (id: number): Promise<FileMetadata> =>
        metadata.get(id) ?? { state: "none", parts: [], keywords: [], other: [], place: NO_PLACE, photo: false },
    ),
  };
  return {
    spies,
    metadata,
    reset: () => {
      notes.clear();
      turns.clear();
      metadata.clear();
    },
  };
}

const NOT_IN_NAMES = '<>:"/\\|?*';
const RESERVED = /^(con|prn|aux|nul|com[1-9]|lpt[1-9])(\.|$)/i;

/** Windows' rules, as Go checks them. */
function nameProblem(name: string): NameCheck | null {
  const chars = [...new Set(Array.from(name).filter((c) => NOT_IN_NAMES.includes(c)))].join("");
  if (name.trim() === "") return { problem: "name_empty", chars: "" };
  if (chars) return { problem: "name_chars", chars };
  if (/[. ]$/.test(name)) return { problem: "name_end", chars: "" };
  if (RESERVED.test(name)) return { problem: "name_reserved", chars: "" };
  return null;
}

/** The names in a folder: its files' and its folders'. */
function namesIn(dir: number): string[] {
  const files = [...folder(dir).files, ...(added.get(dir) ?? [])].filter((id) => !gone.has(id));
  return [...files.map((id) => fileRow(id).name), ...kids(dir).map((d) => d.name)];
}

function check(dir: number, name: string, current: string): NameCheck {
  const found = nameProblem(name);
  if (found) return found;
  const taken =
    name.toLowerCase() !== current.toLowerCase() && namesIn(dir).some((n) => n.toLowerCase() === name.toLowerCase());
  return { problem: taken ? "name_taken" : "", chars: "" };
}

/** Throws as Go does when a name is refused. */
function refuseName(dir: number, name: string, current: string): void {
  const found = check(dir, name, current);
  if (found.problem) throw rejection("invalid", found.problem, { name: current, chars: found.chars });
}

/** Renaming and new folders; `refuse` makes the next one fail as the disk would. */
function fakeRenames({ act }: Refusals, tags: ReturnType<typeof fakeTags>) {
  /** A refusal of the disk names the file, as Go's does. */
  const actOn = async (name: string): Promise<void> => {
    try {
      await act();
    } catch (err) {
      const reason = toApiError(err).reason ?? "rename_failed";
      throw rejection("file_system", reason, { name, detail: "refused" });
    }
  };
  const spies = {
    checkName: vi.fn(async (dir: number, name: string, current: string): Promise<NameCheck> =>
      check(dir, name, current),
    ),
    rename: vi.fn(async (id: number, name: string): Promise<{ row: FileRow; kept: readonly string[] }> => {
      refuseName(dirOf(id), name, fileRow(id).name);
      await actOn(fileRow(id).name);
      fileNames.set(id, name);
      return { row: { ...fileRow(id), tags: tags.idsOn(id) }, kept: fileGroups.kept };
    }),
    renameDir: vi.fn(async (id: number, name: string): Promise<DirNode> => {
      const f = folder(id);
      if (f.parent === 0) throw rejection("invalid", "drive_name");
      refuseName(f.parent, name, f.name);
      await actOn(f.name);
      dirNames.set(id, name);
      return node(id);
    }),
    newFolder: vi.fn(async (parent: number, name: string): Promise<DirNode> => {
      await act();
      const taken = new Set(namesIn(parent).map((n) => n.toLowerCase()));
      let free = name;
      for (let n = 2; taken.has(free.toLowerCase()); n++) free = `${name} (${n})`;
      made.push({ id: ++nextFolder, parent, name: free, files: [] });
      return node(nextFolder);
    }),
  };
  const reset = (): void => {
    made.length = 0;
    fileNames.clear();
    fileGroups.groups = [];
    fileGroups.renames = [];
    fileGroups.kept = [];
    dirNames.clear();
    nextFolder = 100;
  };
  return { spies, reset };
}

/** The diagnostics as Go reports them: a running app with one worker failure, and what a test names. */
export function diagnosticsOf(d: Partial<Diagnostics> = {}): Diagnostics {
  return {
    app: {
      version: "0.1.0",
      builtMs: Date.UTC(2026, 10, 20),
      databaseFormat: 7,
      windows: "11",
      windowsBuild: 26200,
      webView: "131.0.2903.70",
      startedMs: Date.now() - (3 * 60 + 14) * 60_000,
    },
    worker: { state: "ready", version: "0.1.0", protocol: 1, restarts: 0, formats: ["jpeg", "png"], stop: "" },
    data: {
      path: "C:\\Users\\me\\AppData\\Local\\reflib",
      files: [
        { name: "library.db", bytes: 412 * 1024 * 1024 },
        { name: "thumbs.db", bytes: 1.8 * 1024 * 1024 * 1024 },
      ],
      freeBytes: 212 * 1024 * 1024 * 1024,
      copyMs: 0,
    },
    library: { folders: 2, connected: 2, files: 154246, missing: 340, jobsWaiting: 116252, jobsFailed: 3 },
    problems: [
      { atMs: Date.now() - 60_000, kind: "thumbnail", code: "unsupported", subject: "C:\\Art\\scan_0412.psd" },
      { atMs: Date.now() - 120_000, kind: "scan", code: "missing", subject: "E:\\backup" },
    ],
    metrics: metricsOf(),
    ...d,
  };
}

/** A row of the metrics, with what a test does not name filled in. */
export function metricRowOf(r: Partial<MetricRow> & Pick<MetricRow, "name">): MetricRow {
  return { count: 0, p50Ms: 0, p95Ms: 0, maxMs: 0, lastMs: 0, slow: 0, files: 0, series: [], ...r };
}

/** What Go measured: nothing yet but the runtime's figures, or what a test names (board 218). */
export function metricsOf(m: Partial<Metrics> = {}): Metrics {
  const since = Date.UTC(2026, 11, 11, 8, 10);
  return {
    sinceMs: since,
    readMs: since + 5 * 3_600_000,
    everyMs: 300_000,
    steps: 0,
    slowMs: 250,
    worker: [],
    stores: [],
    jobs: [],
    thumbs: metricRowOf({ name: "" }),
    runtime: [
      { name: "heap_bytes", now: 240 * 1024 * 1024, most: 252 * 1024 * 1024, series: [] },
      { name: "goroutines", now: 64, most: 212, series: [] },
    ],
    ...m,
  };
}

/** A transfer as Go reports it, with what a test does not name filled in. */
export function transferOf(t: Partial<Transfer> & Pick<Transfer, "id" | "phase">): Transfer {
  return {
    rev: 1,
    op: "copy",
    kind: "",
    renamed: 0,
    held: "",
    dest: 5,
    destName: "Art",
    files: 0,
    filesDone: 0,
    bytes: 0,
    bytesDone: 0,
    done: 0,
    skipped: 0,
    clash: null,
    clashesLeft: 0,
    mayReplace: false,
    failed: [],
    startedMs: Date.now(),
    undoing: false,
    nsfw: { began: 0, ceased: 0, stay: 0 },
    ...t,
  };
}

/** Copying and moving: the calls are recorded; the events come from the test. */
function fakeTransfers({ act }: Refusals) {
  const changes = listeners<[Transfer]>();
  let next = 0;
  const start = async (): Promise<number> => {
    await act();
    return ++next;
  };
  const spies = {
    copyTo: vi.fn(async (_files: readonly number[], _dirs: readonly number[], _dest: number) => start()),
    moveTo: vi.fn(async (_files: readonly number[], _dirs: readonly number[], _dest: number) => start()),
    transfers: vi.fn(async (): Promise<Transfer[]> => []),
    answerClash: vi.fn(async (_id: number, _clash: number, _choice: string, _all: boolean): Promise<void> => act()),
    cancelTransfer: vi.fn(async (_id: number): Promise<void> => act()),
    retryTransfer: vi.fn(async (_id: number) => start()),
    copyText: vi.fn(async (_text: string): Promise<void> => act()),
    onTransfer: vi.fn(changes.on),
    clipFiles: vi.fn(async (files: readonly number[], dirs: readonly number[], cut: boolean): Promise<void> => {
      await act();
      if (clipboard.broken) throw rejection("internal", "copy_failed");
      Object.assign(clipboard, { files: files.length + dirs.length, cut, own: true });
    }),
    clipboardFiles: vi.fn(async () => ({ files: clipboard.files, cut: clipboard.cut, own: clipboard.own })),
    pasteFiles: vi.fn(async (_dest: number): Promise<number> => {
      if (clipboard.files === 0) throw rejection("invalid", "no_clip_files");
      if (clipboard.cut) Object.assign(clipboard, { files: 0, cut: false, own: false });
      return start();
    }),
  };
  const clipboard = { files: 0, cut: false, own: false, broken: false };
  const reset = (): void => {
    next = 0;
    Object.assign(clipboard, { files: 0, cut: false, own: false, broken: false });
    changes.reset(); // the modules of an earlier test stop listening
  };
  return { spies, send: changes.send, reset, clipboard };
}

/** The helpers of the api folder that call nothing: the fake hands them on as they are. */
const PURE: ReadonlySet<string> = new Set(["roleOf", "textOf"]);

/**
 * The constants of the api folder, from the folder itself: every export of it that is not a function, and the
 * helpers that call nothing. The fake declares none of its own, so a code or a list changed there is changed here.
 */
async function realConstants(): Promise<Record<string, unknown>> {
  const real = await vi.importActual<Record<string, unknown>>("../api");
  return Object.fromEntries(
    Object.entries(real).filter(([name, value]) => typeof value !== "function" || PURE.has(name)),
  );
}

/** The functions that stand in for those of the api folder, each a spy, over a disk of their own; its constants are the real ones. */
export async function fakeApi() {
  const refused = refusals();
  const dirs = fakeFolders(refused);
  const tags = fakeTags(refused);
  const undo = fakeUndo();
  const hooks = { act: refused.act, reject: rejection, made: undo.made, missing: (f: number) => fileRow(f).missing };
  const collections = fakeCollections(hooks);
  const views = fakeViews(hooks);
  const search = fakeSearch();
  const describing = fakeDescribe((reason, values) => rejection("invalid", reason, values));
  const suggesting = fakeSuggest((reason) => rejection("invalid", reason));
  const files = fakeFiles(refused, tags, collections.filesOf, search.data, describing.of);
  const settings = fakeSettings(refused);
  const library = fakeLibrary(refused);
  const events = fakeEvents();
  const renames = fakeRenames(refused, tags);
  const moves = fakeTransfers(refused);
  const cleanup = fakeCleanup();
  const copies = fakeCopies();
  const tray = fakeTray();
  const nsfw = fakeNsfw({
    parentOf,
    dirOf,
    below: (dir) =>
      [
        dir,
        ...allFolders()
          .filter((f) => within(f.id, dir))
          .map((f) => f.id),
      ].flatMap(allFilesOf),
    describe: nsfwFolder,
    dirAt: (path) => allFolders().find((f) => pathOf(f.id).toLowerCase() === path.toLowerCase())?.id,
    act: refused.act,
  });
  const pins = fakePins({ dir: node, file: fileAt, act: refused.act, reject: rejection });
  const sources = fakeSources(refused.act, rejection);
  const duplicates = fakeDuplicates(refused.act);
  const lookalikes = fakeLookalikes(hooks);
  const faces = fakeFaces(refused.act);
  const outside = fakeOutside(refused.act, rejection);
  const palettes = fakePalette();
  const groups = fakeFileGroups(fileGroups, { act: refused.act, made: undo.made });
  const sequences = fakeSequences({ act: refused.act, reject: rejection, made: undo.made, row: fileRow });
  const review = fakeReview(refused.act);
  const exchange = fakeExchange();
  const fileWork = fakeFileWork();
  const modelParts = fakeModels(refused.act, rejection, events.heavy);
  const compareParts = fakeCompare(refused.act, rejection);
  const queueParts = fakeQueue(rejection, events.patchBackground, settings.pauseModels);
  const storageParts = fakeStorage();
  const assistantParts = fakeAssistants();
  const extensionParts = fakeExtensions();
  const runParts = fakeExtensionRuns();
  const marketParts = fakeMarket(extensionParts.install);
  const workParts = fakeWork();
  const startupParts = fakeStartup();
  const updates = fakeUpdates();
  const parts = [
    startupParts,
    describing,
    suggesting,
    storageParts,
    assistantParts,
    extensionParts,
    runParts,
    marketParts,
    workParts,
    queueParts,
    modelParts,
    compareParts,
    refused,
    dirs,
    tags,
    files,
    settings,
    library,
    events,
    renames,
    moves,
    cleanup,
    copies,
    tray,
    nsfw,
    pins,
    sources,
    duplicates,
    lookalikes,
    faces,
    outside,
    palettes,
    sequences,
    search,
    review,
    undo,
    collections,
    views,
    exchange,
    fileWork,
  ];
  const spies = {
    ...dirs.spies,
    ...tags.spies,
    ...files.spies,
    ...settings.spies,
    ...library.spies,
    ...events.spies,
    ...renames.spies,
    ...moves.spies,
    ...cleanup.spies,
    ...copies.spies,
    ...tray.spies,
    ...nsfw.spies,
    ...pins.spies,
    ...sources.spies,
    ...duplicates.spies,
    ...lookalikes.spies,
    ...faces.spies,
    ...outside.spies,
    ...palettes.spies,
    ...sequences.spies,
    ...groups,
    ...describing.spies,
    ...suggesting.spies,
    ...search.spies,
    ...review.spies,
    ...undo.spies,
    ...collections.spies,
    ...views.spies,
    ...exchange.spies,
    ...fileWork.spies,
    ...modelParts.spies,
    ...compareParts.spies,
    ...queueParts.spies,
    ...storageParts.spies,
    ...assistantParts.spies,
    ...extensionParts.spies,
    ...runParts.spies,
    ...marketParts.spies,
    ...workParts.spies,
    ...startupParts.spies,
  };
  const controls: Controls = {
    nsfw: marks,
    clipboard: moves.clipboard,
    broken: dirs.broken,
    metadata: files.metadata,
    changed: settings.changed,
    refuse: refused.refuse,
    keptTabs: settings.keptTabs,
    pick: library.pick,
    overlaps: library.overlaps,
    changedOnDisk: events.changedOnDisk,
    addFile: (dir, id) => added.set(dir, [...(added.get(dir) ?? []), id]),
    removeFile: (id) => gone.add(id),
    jobs: events.sendJobs,
    lines: events.sendLines,
    activity: events.sendActivity,
    governor: events.governor,
    workerState: events.workerState,
    modelsRest: events.modelsRest,
    fail: events.fail,
    scan: library.scan,
    lost: library.lost,
    ignore: library.ignore,
    dataFolder: library.dataFolder,
    hold: dirs.hold,
    away,
    offered,
    thumbFailed,
    standIns,
    drawn,
    animated,
    videos,
    fileNames,
    listing: dirs.listing,
    walked: dirs.walked,
    thumbsReady: events.thumbsReady,
    tagsChanged: events.tagsChanged,
    missedEvent: events.missedEvent,
    transfer: moves.send,
    cleanup: cleanup.send,
    copies: copies.send,
    copyList: copies.setList,
    ask: tray.ask,
    drag: tray.drag,
    webPicture: tray.webPicture,
    askAtBoot: settings.askAtBoot,
    libraryFolder: (dir) => libraryRoots.add(dir),
    pinAway: pins.pinAway,
    sources: sources.data,
    sourcesChanged: sources.changed,
    duplicates: duplicates.data,
    lookalikes: lookalikes.data,
    faces: faces.data,
    facesChanged: faces.changed,
    lookalikesChanged: lookalikes.changed,
    sequences: sequences.data,
    fileGroups,
    sequencesChanged: sequences.send,
    outside: outside.data,
    palette: palettes.data,
    outsideDropped: outside.dropped,
    search: search.data,
    searchIndex: search.send,
    review: review.data,
    reviewCount: review.send,
    countsChanged: review.emit,
    exchange: exchange.data,
    exchanged: exchange.send,
    fileWork: fileWork.data,
    fileLogState: fileWork.fileLogState,
    fileLogReading: fileWork.fileLogReading,
    lookProgress: fileWork.lookProgress,
    folderImported: fileWork.folderImported,
    folderDropped: fileWork.folderDropped,
    suggest: tags.suggest,
    identity: tags.identity,
    unlisted,
    made: undo.made,
    answerUndo: undo.answerNext,
    viewAway: views.away,
    heavy: events.heavy,
    loaded: events.loaded,
    describe: modelParts.sendDescribe,
    models: modelParts.data,
    modelsChanged: modelParts.changed,
    modelProgress: modelParts.progress,
    compare: compareParts.data,
    limits: queueParts.data,
    compared: compareParts.send,
    storageMeasured: storageParts.measured,
    assistantRefused: assistantParts.refusedAttempt,
    extensions: extensionParts.set,
    extensionDropped: extensionParts.dropped,
    extensionRuns: runParts.controls,
    market: marketParts.set,
    marketUpdates: marketParts.updates,
    marketDownloaded: marketParts.downloaded,
    marketChecked: marketParts.checked,
    work: workParts.data,
    sendWork: workParts.sendWork,
    descriptions: describing.data,
    descriptionsChanged: describing.changed,
    checks: suggesting.data,
    checkProgress: suggesting.send,
    serverChanged: describing.serverChanged,
    reset: () => {
      parts.forEach((part) => part.reset());
      // Back to the fake's own answers: mockClear would leave one a test set answering in the tests after it.
      // Named as what is called of them: over the union of every call's own type the check of this one line takes seconds.
      const all: { mockReset(): unknown }[] = [...Object.values(spies), ...Object.values(updates)];
      all.forEach((spy) => spy.mockReset());
    },
  };
  return {
    ...(await realConstants()),
    ...spies,
    ...describeConstants,
    ...descriptionsConstants,
    ...metadataConstants,
    ...updates,
    toApiError,
    failInto,
    [CONTROLS]: controls,
  };
}

function isControls(value: unknown): value is Controls {
  return typeof value === "object" && value !== null && "broken" in value && "hold" in value && "reset" in value;
}

/** The controls of the fake behind a mocked "./api" module. */
export function controlsOf(mocked: object): Controls {
  const controls: unknown = Reflect.get(mocked, CONTROLS);
  if (!isControls(controls)) throw new Error("this module is not the fake API");
  return controls;
}

/** The app's updates as a build without an address reports them: off, nothing found. */
export function updateStatusOf(s: Partial<UpdateStatus> = {}): UpdateStatus {
  return {
    rev: 0,
    on: false,
    portable: false,
    version: "0.1.0",
    every: "ask",
    checking: false,
    checkedMs: 0,
    failed: "",
    waitMs: 0,
    found: null,
    skipped: "",
    download: { state: "", done: 0, total: 0, failed: "", drive: "", need: 0, expected: "", got: "" },
    atQuit: false,
    holds: [],
    outcome: { state: "", reason: "", from: "", to: "", notes: "" },
    ...s,
  };
}

/** The calls of the updates: each answers at once and changes nothing. */
function fakeUpdates() {
  const none = vi.fn(async () => undefined);
  return {
    updateStatus: vi.fn(async (): Promise<UpdateStatus> => updateStatusOf()),
    checkForUpdates: vi.fn(async (): Promise<UpdateStatus> => updateStatusOf()),
    setUpdateEvery: none,
    downloadUpdate: none,
    pauseUpdate: none,
    resumeUpdate: none,
    stopUpdate: none,
    installUpdate: none,
    installUpdateAtQuit: none,
    skipUpdate: none,
    unskipUpdate: none,
    openReleasePage: none,
    updateSeen: none,
    onUpdatesChanged: vi.fn(() => () => undefined),
  };
}
