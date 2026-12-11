// The file log, copying files from subfolders and importing from a folder
// in the fake API (boards 54 to 56): the calls are spies over what a test
// sets; the events are sent by the test, as Go would.

import { vi } from "vitest";
import type {
  CopyUpPlan,
  FileLogEntry,
  FileLogInfo,
  FileLogPage,
  FileLogQuery,
  FileLogReading,
  FileLogState,
  FileLogSummary,
  FolderImport,
  FolderImportDrop,
  FolderImportLevels,
  FolderImportOptions,
  FolderImportPlan,
  FolderImportResult,
  FolderNameAnswer,
  LookProgress,
  TakenChoice,
} from "../api";

/** What the fake answers, set by a test. */
export interface FileWorkData {
  fileLog: FileLogInfo;
  /** The file log's entries, newest first (board 62). */
  entries: FileLogEntry[];
  copyUp: CopyUpPlan;
  levels: FolderImportLevels;
  /** A reason Plan refuses with; "" for none. */
  planRefusal: string;
  /** The results kept with steps of undo, by step (board 63). */
  results: Record<number, FolderImportResult>;
}

/** What a rejected call throws: an error whose cause is the Go side's APIError. */
function refusal(reason: string): Error {
  return new Error(`fake ${reason}`, { cause: { code: "invalid", reason, message: `fake ${reason}` } });
}

const freshData = (): FileWorkData => ({
  fileLog: {
    path: "C:\\Users\\me\\AppData\\Local\\reflib\\logs\\files.jsonl",
    exists: true,
    size: 2_516_582, // 2.4 MB
    older: 3,
    maxBytes: 104_857_600, // 100 MB
    writable: true,
  },
  entries: [],
  copyUp: {
    id: 1,
    folder: 7,
    name: "Shenhe",
    found: 12,
    subfolders: 3,
    copy: 10,
    bytes: 20_000,
    same: 2,
    taken: 4,
    leftOut: 1,
  },
  levels: { from: "", levels: [], byNames: false },
  planRefusal: "",
  results: {},
});

/** A plan of an import, with what a test does not name filled in. */
export const importPlanOf = (p: Partial<FolderImportPlan>): FolderImportPlan => ({
  id: 1,
  from: "E:\\Downloads\\gallery-dl",
  into: "D:\\Refs\\Artists",
  dest: "D:\\Refs\\Artists\\gallery-dl",
  library: "D:\\Refs",
  fromName: "gallery-dl",
  intoName: "Artists",
  files: 10,
  folders: 3,
  bytes: 10_000,
  same: [],
  sameBytes: 0,
  sameTagged: 0,
  twins: 0,
  twinsBytes: 0,
  free: 1_000_000,
  newFolders: 3,
  newFoldersAll: 3,
  askSame: false,
  tags: [],
  names: [],
  tree: [],
  ...p,
});

/** An import as Go reports it. */
export const folderImportOf = (f: Partial<FolderImport>): FolderImport => ({
  rev: 1,
  id: 1,
  phase: "looking",
  from: "E:\\Downloads\\gallery-dl",
  fromName: "gallery-dl",
  intoName: "Artists",
  library: "D:\\Refs",
  done: 0,
  total: 0,
  hashed: 0,
  toHash: 0,
  plan: null,
  transfer: 0,
  result: null,
  failure: null,
  ...f,
});

/** What an import did, with what a test does not name filled in. */
export const importResultOf = (r: Partial<FolderImportResult>): FolderImportResult => ({
  copied: 9,
  skipped: 0,
  tags: 0,
  forAll: 0,
  fromNames: 0,
  newTags: [],
  dest: 0,
  destPath: "D:\\Refs\\Artists\\gallery-dl",
  from: "E:\\Downloads\\gallery-dl",
  library: "D:\\Refs",
  taggedSkipped: false,
  ...r,
});

/** An entry of the file log, with what a test does not name filled in: a copy done. */
export const fileLogEntryOf = (e: Partial<FileLogEntry>): FileLogEntry => ({
  seq: 1,
  kind: "change",
  startMs: new Date(2026, 11, 1, 14, 22, 7).getTime(),
  endMs: 0,
  op: "copy",
  root: 0,
  path: "",
  paths: [],
  from: "E:\\Downloads\\armor_031.psd",
  to: "D:\\Refs\\Armor\\armor_031.psd",
  size: 0,
  by: "job.import",
  action: "a1-1",
  job: "import",
  step: 0,
  counts: {},
  bytes: 0,
  result: "ok",
  err: "",
  tookMs: 12,
  running: false,
  was: 0,
  seen: "",
  ...e,
});

/** Whether a list a query gives picks a value: an empty or missing list picks every one. */
const anyOf = (list: string[] | null, v: string): boolean => !list || list.length === 0 || list.includes(v);

/** Whether q picks e, as Go's reader does. */
function picks(q: FileLogQuery, e: FileLogEntry): boolean {
  const paths = [e.path, e.from, e.to, ...(e.paths ?? [])].map((p) => p.toLowerCase());
  return (
    (q.before === 0 || e.seq < q.before) &&
    (q.kind === "" || e.kind === q.kind) &&
    anyOf(q.op, e.op) &&
    anyOf(q.result, e.result) &&
    anyOf(q.by, e.by) &&
    (q.step === 0 || e.step === q.step) &&
    (q.from === 0 || e.startMs >= q.from) &&
    (q.to === 0 || e.startMs < q.to) &&
    (q.path === "" || paths.some((p) => p.includes(q.path.toLowerCase())))
  );
}

/** A page of the entries q picks. */
function pageOf(all: readonly FileLogEntry[], q: FileLogQuery): FileLogPage {
  const picked = all.filter((e) => picks(q, e));
  const limit = q.limit || 200;
  const entries = picked.slice(0, limit);
  return { entries, next: picked.length > limit ? (entries[entries.length - 1]?.seq ?? 0) : 0 };
}

/** The counts of the days from the one of from to the one of to (0 leaves an end open). */
function summaryOf(all: readonly FileLogEntry[], from: number, to: number): FileLogSummary {
  const start = from === 0 ? 0 : new Date(from).setHours(0, 0, 0, 0);
  const endDay = new Date(to);
  endDay.setHours(0, 0, 0, 0);
  endDay.setDate(endDay.getDate() + 1);
  const end = to === 0 ? 0 : endDay.getTime();
  const ops: Record<string, number> = {};
  const results: Record<string, number> = {};
  const outside: Record<string, number> = {};
  for (const e of all.filter((x) => (start === 0 || x.startMs >= start) && (end === 0 || x.startMs < end))) {
    if (e.kind === "outside") {
      outside[e.op] = (outside[e.op] ?? 0) + 1;
      continue;
    }
    ops[e.op] = (ops[e.op] ?? 0) + 1;
    if (e.result) results[e.result] = (results[e.result] ?? 0) + 1;
  }
  return { from: start, to: end, ops, results, outside };
}

function listenersOf<T>() {
  const all = new Set<(x: T) => void>();
  return {
    on: (fn: (x: T) => void): (() => void) => {
      all.add(fn);
      return () => all.delete(fn);
    },
    send: (x: T): void => all.forEach((fn) => fn(x)),
    clear: (): void => all.clear(),
  };
}

export function fakeFileWork() {
  const data = freshData();
  const logs = listenersOf<FileLogState>();
  const readings = listenersOf<FileLogReading>();
  const looks = listenersOf<LookProgress>();
  const imports = listenersOf<FolderImport>();
  const drops = listenersOf<FolderImportDrop>();
  const spies = {
    fileLogInfo: vi.fn(async (): Promise<FileLogInfo> => data.fileLog),
    revealFileLog: vi.fn(async (): Promise<void> => undefined),
    onFileLog: vi.fn(logs.on),
    fileLogEntries: vi.fn(async (q: FileLogQuery): Promise<FileLogPage> => pageOf(data.entries, q)),
    fileLogSummary: vi.fn(async (from: number, to: number): Promise<FileLogSummary> =>
      summaryOf(data.entries, from, to),
    ),
    revealFileLogEntry: vi.fn(async (_seq: number): Promise<void> => undefined),
    fileLogEntryFile: vi.fn(async (_seq: number): Promise<number> => 0),
    onFileLogReading: vi.fn(readings.on),
    copyUpPlan: vi.fn(async (_folder: number): Promise<CopyUpPlan> => data.copyUp),
    stopCopyUpPlan: vi.fn(async (): Promise<void> => undefined),
    copyUp: vi.fn(async (_plan: number, _taken: TakenChoice): Promise<number> => 41),
    onCopyUpLook: vi.fn(looks.on),
    importLevels: vi.fn(async (from: string): Promise<FolderImportLevels> => ({ ...data.levels, from })),
    planFolderImport: vi.fn(async (_opts: FolderImportOptions): Promise<void> => {
      if (data.planRefusal) throw refusal(data.planRefusal);
    }),
    folderImportState: vi.fn(async (): Promise<FolderImport> => folderImportOf({ id: 0, rev: 0, phase: "" })),
    stopFolderImport: vi.fn(async (): Promise<void> => undefined),
    startFolderImport: vi.fn(
      async (
        _plan: number,
        _same: boolean,
        _tagSame: boolean,
        _answers: readonly FolderNameAnswer[],
        _label: string,
      ): Promise<number> => 42,
    ),
    tagSkipped: vi.fn(async (): Promise<void> => undefined),
    folderImportResult: vi.fn(async (step: number): Promise<FolderImportResult> => {
      const r = data.results[step];
      if (!r) throw refusal("step_unknown");
      return r;
    }),
    saveSkipped: vi.fn(async (_title: string, _name: string): Promise<string> => "C:\\list.txt"),
    onFolderImport: vi.fn(imports.on),
    onFolderImportDropped: vi.fn(drops.on),
  };
  return {
    spies,
    data,
    fileLogState: logs.send,
    fileLogReading: readings.send,
    lookProgress: looks.send,
    folderImported: imports.send,
    folderDropped: drops.send,
    reset: (): void => {
      Object.assign(data, freshData());
      logs.clear();
      readings.clear();
      looks.clear();
      imports.clear();
      drops.clear();
    },
  };
}
