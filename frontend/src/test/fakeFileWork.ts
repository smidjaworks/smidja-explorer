// The file log, copying files from subfolders and importing from a folder
// in the fake API (boards 54 to 56): the calls are spies over what a test
// sets; the events are sent by the test, as Go would.

import { vi } from "vitest";
import type {
  CopyUpPlan,
  FileLogInfo,
  FileLogState,
  FolderImport,
  FolderImportLevels,
  FolderImportOptions,
  FolderImportPlan,
  FolderNameAnswer,
  LookProgress,
  TakenChoice,
} from "../api";

/** What the fake answers, set by a test. */
export interface FileWorkData {
  fileLog: FileLogInfo;
  copyUp: CopyUpPlan;
  levels: FolderImportLevels;
  /** A reason Plan refuses with; "" for none. */
  planRefusal: string;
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
  const looks = listenersOf<LookProgress>();
  const imports = listenersOf<FolderImport>();
  const spies = {
    fileLogInfo: vi.fn(async (): Promise<FileLogInfo> => data.fileLog),
    revealFileLog: vi.fn(async (): Promise<void> => undefined),
    onFileLog: vi.fn(logs.on),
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
      async (_plan: number, _same: boolean, _answers: readonly FolderNameAnswer[], _label: string): Promise<number> =>
        42,
    ),
    tagSkipped: vi.fn(async (): Promise<void> => undefined),
    saveSkipped: vi.fn(async (_title: string, _name: string): Promise<string> => "C:\\list.txt"),
    onFolderImport: vi.fn(imports.on),
  };
  return {
    spies,
    data,
    fileLogState: logs.send,
    lookProgress: looks.send,
    folderImported: imports.send,
    reset: (): void => {
      Object.assign(data, freshData());
      logs.clear();
      looks.clear();
      imports.clear();
    },
  };
}
