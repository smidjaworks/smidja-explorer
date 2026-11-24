// A stand-in for api.ts in the tests of the state: a small disk in memory,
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
  BackgroundState,
  Deleted,
  DirNode,
  FileDetail,
  FileRow,
  JobStatus,
  LibraryDir,
  Listing,
  Location,
  Roots,
  ScanStatus,
  Settings,
  SortBy,
  Tag,
  TagCount,
  TagOnFile,
  SortKey,
  WorkerState,
} from "../api";
import { valid } from "../order";
import { toApiError, type ApiError } from "../apiError";

interface Folder {
  id: number;
  parent: number;
  name: string;
  files: number[];
}

/** What a test steers the fake with. */
export interface Controls {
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
  /** Sends a dirs.changed event, or with no folders a files.changed reset, to whoever listens. */
  changedOnDisk: (dirs: number[]) => void;
  /** Adds a file to a folder of the fake disk, as a change on disk would. */
  addFile: (dir: number, id: number) => void;
  /** Takes a file off the fake disk, as a change on disk would. */
  removeFile: (id: number) => void;
  /** Sends a library.scan event to whoever listens. */
  scan: (status: ScanStatus) => void;
  /** Sends a jobs.progress event with the thumbnail backlog, to whoever listens. */
  jobs: (rev: number, thumbnails: Omit<JobStatus, "kind" | "perMin">) => void;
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

/** What a rejected call throws: an error whose cause is the Go side's APIError. */
export function rejection(code: string, reason: string, values?: Record<string, string>): Error {
  const cause: ApiError = { code, reason, message: `fake ${reason}`, ...(values ? { values } : {}) };
  return new Error(cause.message, { cause });
}

/** Files a test added to a folder, as a change on disk would. */
const added = new Map<number, number[]>();
/** Files a test took off the disk. */
const gone = new Set<number>();

function folder(id: number): Folder {
  const f = folders.find((x) => x.id === id);
  if (!f) throw rejection("not_found", "folder_unknown");
  return f;
}

export function pathOf(id: number): string {
  const f = folder(id);
  if (f.parent === 0) return `${f.name}\\`;
  const above = pathOf(f.parent);
  return above.endsWith("\\") ? above + f.name : `${above}\\${f.name}`;
}

function node(id: number): DirNode {
  const f = folder(id);
  return {
    id,
    parent: f.parent,
    name: f.name,
    path: pathOf(id),
    hasChildren: folders.some((x) => x.parent === id),
    canBeLibrary: true,
    excluded: false,
    library: false,
    denied: false,
    modifiedMs: 0,
  };
}

const kids = (id: number): DirNode[] => folders.filter((x) => x.parent === id).map((x) => node(x.id));

function crumbs(id: number): DirNode[] {
  const f = folder(id);
  return f.parent === 0 ? [node(id)] : [...crumbs(f.parent), node(id)];
}

/** File 301 is a text file; every other one is an image. */
function fileRow(id: number): FileRow {
  const text = id === 301;
  return {
    id,
    name: text ? `file_${id}.txt` : `file_${id}.png`,
    kind: text ? "text" : "image",
    size: id * 1024,
    width: 0,
    height: 0,
    createdMs: 1_700_000_000_000 + id,
    modifiedMs: 1_700_000_000_000 + id,
    lastSeen: 0,
    thumbV: "",
    missing: false,
    hasSource: false,
    review: 0,
    previewed: false,
    tags: [],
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

async function filesIn(dir: number, { order, text, kinds }: Listing): Promise<number[]> {
  const wanted = (r: FileRow): boolean =>
    r.name.includes(text.toLowerCase()) && (kinds.length === 0 || kinds.includes(r.kind));
  const files = [...folder(dir).files, ...(added.get(dir) ?? [])].filter((id) => !gone.has(id) && wanted(fileRow(id)));
  const by: readonly SortBy[] = order.length > 0 ? order : NEWEST;
  return files.sort((a, b) => compareBy(by, a, b));
}

const worker: WorkerState = { rev: 1, state: "ready", restarts: 0, message: "" };

/** The functions that stand in for those of api.ts, each a spy, over a disk of their own. */
export function fakeApi() {
  const broken = new Map<number, string>();
  const waiting = new Map<number, Promise<void>>();
  let refused = "";

  const check = (id: number): void => {
    const reason = broken.get(id);
    if (reason !== undefined) throw rejection("file_system", reason, { path: pathOf(id) });
  };
  // The order the owner picked in a folder, as the Go side stores it.
  const orders = new Map<number, SortBy[]>();
  const open = async (id: number): Promise<Location> => {
    await waiting.get(id);
    check(id);
    return { dir: node(id), crumbs: crumbs(id), dirs: kids(id), order: orders.get(id) ?? [] };
  };
  const setOrder = async (dir: number, order: readonly SortBy[]): Promise<void> => {
    await act();
    if (order.length === 0) orders.delete(dir);
    else orders.set(dir, [...order]);
  };
  const openPath = async (path: string): Promise<Location> => {
    const found = folders.find((f) => pathOf(f.id).toLowerCase() === path.toLowerCase());
    if (!found) throw rejection("not_found", "folder_missing", { path });
    return open(found.id);
  };
  const children = async (dir: number): Promise<DirNode[]> => {
    check(dir);
    return kids(dir);
  };
  /** An action on a file or folder: it fails once after `refuse`. */
  const act = async (): Promise<void> => {
    const reason = refused;
    refused = "";
    if (reason) throw rejection("file_system", reason, { detail: "refused" });
  };

  const notes = new Map<number, string>();
  // Tags by hand: the vocabulary, and which files carry each tag.
  const vocabulary = new Map<number, Tag>();
  const carried = new Map<number, Set<number>>();
  const tagUses = (id: number): number => carried.get(id)?.size ?? 0;
  const tagList = async (): Promise<Tag[]> =>
    [...vocabulary.values()].map((t) => ({ ...t, count: tagUses(t.id) })).sort((a, b) => b.count - a.count);
  const knownTag = (id: number): void => {
    if (!vocabulary.has(id)) throw rejection("not_found", "tag_unknown");
  };
  const addTag = async (files: readonly number[], tag: number): Promise<void> => {
    await act();
    knownTag(tag);
    const on = carried.get(tag) ?? new Set<number>();
    files.forEach((f) => on.add(f));
    carried.set(tag, on);
  };
  const addNewTag = async (files: readonly number[], name: string): Promise<Tag> => {
    const clean = name.trim().replace(/\s+/g, " ");
    if (clean === "") throw rejection("invalid", "tag_name_empty");
    const found = [...vocabulary.values()].find(
      (t) => t.type === "general" && t.name.toLowerCase() === clean.toLowerCase(),
    );
    const tag: Tag = found ?? {
      id: vocabulary.size + 1,
      name: clean,
      type: "general",
      parent: 0,
      count: 0,
      aliases: [],
      description: "",
    };
    vocabulary.set(tag.id, tag);
    await addTag(files, tag.id);
    return { ...tag, count: tagUses(tag.id) };
  };
  const takeOffTag = async (files: readonly number[], tag: number): Promise<void> => {
    await act();
    knownTag(tag);
    files.forEach((f) => carried.get(tag)?.delete(f));
  };
  const tagCounts = async (files: readonly number[]): Promise<TagCount[]> =>
    [...carried.entries()]
      .map(([tag, on]) => ({ tag, count: files.filter((f) => on.has(f)).length }))
      .filter((c) => c.count > 0)
      .sort((a, b) => b.count - a.count || a.tag - b.tag);
  const tagsOn = (id: number): TagOnFile[] =>
    [...carried.entries()]
      .filter(([, on]) => on.has(id))
      .map(([tag]) => vocabulary.get(tag))
      .filter((t): t is Tag => t !== undefined)
      .map((t) => ({ tagId: t.id, name: t.name, type: t.type, state: "confirmed", score: 1, producers: ["manual"] }))
      .sort((a, b) => a.name.localeCompare(b.name));
  const tagIdsOf = (id: number): number[] => [...carried.entries()].filter(([, on]) => on.has(id)).map(([tag]) => tag);
  const rowWithTags = (id: number): FileRow => ({ ...fileRow(id), tags: tagIdsOf(id) });
  /** The files of a listing that carry every tag it asks for. */
  const filesTagged = async (dir: number, listing: Listing): Promise<number[]> =>
    (await filesIn(dir, listing)).filter((id) => listing.allTags.every((tag) => carried.get(tag)?.has(id) === true));
  const tagsInView = async (dir: number, listing: Listing): Promise<TagCount[]> =>
    tagCounts(await filesIn(dir, { ...listing, allTags: [] }));
  const setTagDescription = async (tag: number, text: string): Promise<void> => {
    await act();
    const known = vocabulary.get(tag);
    if (!known) throw rejection("not_found", "tag_unknown");
    vocabulary.set(tag, { ...known, description: text.trim() });
  };
  const detail = async (id: number): Promise<FileDetail> => ({
    row: rowWithTags(id),
    path: `${id}`,
    note: notes.get(id) ?? "",
    md5: "",
    originUrl: "",
    sources: [],
    tags: tagsOn(id),
    caption: "",
    batch: 0,
  });
  const setNote = async (id: number, note: string): Promise<void> => {
    await act();
    notes.set(id, note);
  };

  // Deleting is off on a new disk, as in the app. The fake refuses like the Go side.
  let allowDelete = false;
  const changed = new Set<number>();
  let tabs = "";
  let defaultOrder: SortBy[] = [{ key: "created", ascending: false }];
  // The tabs come only once a test has stored some, so the other settings compare as before.
  const settings = (): Pick<Settings, "allowDelete"> & Partial<Pick<Settings, "tabs" | "defaultOrder">> => ({
    allowDelete,
    ...(tabs ? { tabs } : {}),
    defaultOrder,
  });
  const saveSettings = async (
    next: Pick<Settings, "allowDelete"> & Partial<Pick<Settings, "defaultOrder">>,
  ): Promise<void> => {
    await act();
    allowDelete = next.allowDelete;
    if (next.defaultOrder) defaultOrder = valid(next.defaultOrder);
  };
  const deleteFiles = async (ids: number[]): Promise<Deleted> => {
    if (!allowDelete) throw rejection("denied", "delete_off");
    await act();
    const recycled = ids.filter((id) => !changed.has(id));
    return { recycled, skipped: ids.length - recycled.length };
  };

  // The library folders. A path that starts with two backslashes is refused as a network drive.
  let library: LibraryDir[] = [];
  let picked = "";
  const listeners = new Set<(status: ScanStatus) => void>();
  const dirListeners = new Set<(dirs: number[]) => void>();
  const resetListeners = new Set<() => void>();
  const jobListeners = new Set<(rev: number, jobs: JobStatus[]) => void>();
  const backgroundListeners = new Set<(state: BackgroundState) => void>();
  let backgroundRev = 0;
  /** Sends background.state as the Go side does after a pause or a resume. */
  const pauseAll = async (on: boolean): Promise<void> => {
    backgroundRev++;
    const state: BackgroundState = on
      ? { rev: backgroundRev, light: "paused", heavy: "paused", reason: "user_pause", untilMs: 0 }
      : { rev: backgroundRev, light: "run", heavy: "run", reason: "", untilMs: 0 };
    backgroundListeners.forEach((fn) => fn(state));
  };
  const addLibraryDir = async (path: string): Promise<void> => {
    if (path.startsWith("\\\\")) throw rejection("invalid", "network_drive", { path });
    const found = folders.find((f) => pathOf(f.id).toLowerCase() === path.toLowerCase());
    if (!found) throw rejection("not_found", "folder_missing", { path });
    if (library.some((d) => d.id === found.id)) return;
    library = [
      ...library,
      { id: found.id, path: pathOf(found.id), files: found.files.length, state: "waiting", scanned: 0 },
    ];
  };
  const removeLibraryDir = async (path: string): Promise<void> => {
    await act();
    library = library.filter((d) => d.path.toLowerCase() !== path.toLowerCase());
  };
  const onLibraryScan = (fn: (status: ScanStatus) => void): (() => void) => {
    listeners.add(fn);
    return () => listeners.delete(fn);
  };
  const roots = async (): Promise<Roots> => ({
    library: library.map((d) => ({ ...node(d.id), library: true })),
    known: [node(4), node(7)],
    drives: [node(1), node(9)],
  });

  const spies = {
    libraryDirs: vi.fn(async (): Promise<LibraryDir[]> => library),
    pickFolder: vi.fn(async (_title: string): Promise<string> => picked),
    addLibraryDir: vi.fn(addLibraryDir),
    removeLibraryDir: vi.fn(removeLibraryDir),
    onLibraryScan: vi.fn(onLibraryScan),
    onDirsChanged: vi.fn((fn: (dirs: number[]) => void): (() => void) => {
      dirListeners.add(fn);
      return () => dirListeners.delete(fn);
    }),
    onFilesReset: vi.fn((fn: () => void): (() => void) => {
      resetListeners.add(fn);
      return () => resetListeners.delete(fn);
    }),
    boot: vi.fn(async () => ({ appVersion: "0.0.0", worker, settings: settings() })),
    saveSettings: vi.fn(saveSettings),
    saveTabs: vi.fn(async (next: string): Promise<void> => {
      tabs = next;
    }),
    deleteFiles: vi.fn(deleteFiles),
    onWorkerState: vi.fn((): (() => void) => () => undefined),
    jobStatus: vi.fn(async (): Promise<JobStatus[]> => []),
    background: vi.fn(async (): Promise<BackgroundState> => ({
      rev: 0,
      light: "run",
      heavy: "run",
      reason: "",
      untilMs: 0,
    })),
    minimiseWindow: vi.fn(async () => undefined),
    toggleMaximiseWindow: vi.fn(async () => undefined),
    closeWindow: vi.fn(async () => undefined),
    pauseBackground: vi.fn(() => pauseAll(true)),
    resumeBackground: vi.fn(() => pauseAll(false)),
    onJobsProgress: vi.fn((fn: (rev: number, jobs: JobStatus[]) => void): (() => void) => {
      jobListeners.add(fn);
      return () => jobListeners.delete(fn);
    }),
    onBackground: vi.fn((fn: (state: BackgroundState) => void): (() => void) => {
      backgroundListeners.add(fn);
      return () => backgroundListeners.delete(fn);
    }),
    roots: vi.fn(roots),
    openPath: vi.fn(openPath),
    openDir: vi.fn(open),
    setOrder: vi.fn(setOrder),
    children: vi.fn(children),
    filesIn: vi.fn(filesTagged),
    rows: vi.fn(async (ids: number[]): Promise<FileRow[]> => ids.map(rowWithTags)),
    reveal: vi.fn((_id: number): Promise<void> => act()),
    revealDir: vi.fn((_dir: number): Promise<void> => act()),
    openExternal: vi.fn((_id: number): Promise<void> => act()),
    copyPaths: vi.fn((_files: number[], _dirs: number[]): Promise<void> => act()),
    detail: vi.fn(detail),
    setNote: vi.fn(setNote),
    tags: vi.fn(tagList),
    tagCounts: vi.fn(tagCounts),
    addTag: vi.fn(addTag),
    addNewTag: vi.fn(addNewTag),
    takeOffTag: vi.fn(takeOffTag),
    tagsInView: vi.fn(tagsInView),
    setTagDescription: vi.fn(setTagDescription),
  };
  const controls: Controls = {
    broken,
    changed,
    refuse: (reason) => (refused = reason),
    keptTabs: (record) => (tabs = record),
    pick: (path) => (picked = path),
    changedOnDisk: (dirs) => {
      if (dirs.length === 0) resetListeners.forEach((fn) => fn());
      else dirListeners.forEach((fn) => fn(dirs));
    },
    addFile: (dir, id) => {
      const list = added.get(dir) ?? [];
      added.set(dir, [...list, id]);
    },
    removeFile: (id) => gone.add(id),
    jobs: (rev, thumbnails) => {
      const jobs: JobStatus[] = [{ kind: "thumbnail", perMin: 0, ...thumbnails }];
      jobListeners.forEach((fn) => fn(rev, jobs));
    },
    scan: (status) => {
      library = library.map((d) => (d.path === status.path ? { ...d, state: status.state, scanned: status.files } : d));
      listeners.forEach((fn) => fn(status));
    },
    hold: (dir) => {
      let release: () => void = () => undefined;
      waiting.set(dir, new Promise<void>((done) => (release = done)));
      return () => {
        waiting.delete(dir);
        release();
      };
    },
    reset: () => {
      broken.clear();
      waiting.clear();
      notes.clear();
      vocabulary.clear();
      carried.clear();
      changed.clear();
      allowDelete = false;
      tabs = "";
      defaultOrder = [{ key: "created", ascending: false }];
      orders.clear();
      library = [];
      picked = "";
      listeners.clear();
      dirListeners.clear();
      resetListeners.clear();
      jobListeners.clear();
      backgroundListeners.clear();
      backgroundRev = 0;
      added.clear();
      gone.clear();
      refused = "";
      Object.values(spies).forEach((spy) => spy.mockClear());
    },
  };
  return { ...spies, REASON_USER_PAUSE: "user_pause", toApiError, [CONTROLS]: controls };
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
