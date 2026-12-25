// The export and the import of the fake API (board 43): the calls are spies
// over what a test sets; exchange.progress is sent by the test, as Go would.

import { vi } from "vitest";
import type {
  Exchange,
  ExportHeader,
  ExportPlan,
  LastExport,
  MetadataChoices,
  MetadataPlan,
  MetadataScope,
  RootChoice,
  UndoResult,
  UnmatchedFile,
} from "../api";
import * as metaApi from "../api/metadatafiles";

/** What the fake answers, set by a test. */
export interface ExchangeData {
  plan: ExportPlan;
  last: LastExport;
  /** The header each path reads as; a path not in it is refused as not an export. */
  headers: Map<string, ExportHeader>;
  /** Paths of exports of a newer version. */
  newer: Set<string>;
  unmatched: UnmatchedFile[];
  /** What the system's dialog for an export answers. */
  picked: string;
  pending: string;
  /** The step Ctrl+Z would undo. */
  undoable: number;
  /** What undoing it does other than undoing it whole: refused, or in part. */
  undone: Partial<UndoResult>;
  /** What writing metadata files would meet (board 118), for any scope. */
  metaPlan: MetadataPlan;
}

/** What a rejected call throws: an error whose cause is the Go side's APIError. */
function refusal(reason: string, values: Record<string, string>): Error {
  return new Error(`fake ${reason}`, { cause: { code: "invalid", reason, message: `fake ${reason}`, values } });
}

/** An import's step undone whole, but for what `over` says. */
const undoneOf = (id: number, over: Partial<UndoResult>): UndoResult => ({
  step: {
    id,
    action: "import",
    args: {},
    files: 3,
    state: "undone",
    undoable: true,
    reason: "",
    createdMs: 0,
    undoneMs: 0,
    hasResult: false,
  },
  state: "undone",
  reason: "",
  done: 3,
  gone: 0,
  left: [],
  transfer: 0,
  ...over,
});

const freshData = (): ExchangeData => ({
  plan: {
    files: 1200,
    allFiles: 1500,
    bytes: 360_000,
    folder: "C:\\Users\\me\\Documents",
    name: "reflib-export-2026-11-30.jsonl",
    collection: "",
    builtin: "",
  },
  last: { path: "", atMs: 0 },
  headers: new Map(),
  newer: new Set(),
  unmatched: [],
  picked: "",
  pending: "",
  undoable: 0,
  undone: {},
  metaPlan: {
    pictures: 5,
    folder: "D:\\Refs\\Armor",
    folders: 1,
    sequenceName: "",
    sequences: 1,
    sidecars: { new: 4, ours: 1, theirs: 0, cannot: 0 },
    sequenceFiles: { new: 1, ours: 0, theirs: 0, cannot: 0 },
    xmp: { new: 4, ours: 0, theirs: 1, cannot: 0 },
    deleteAllowed: true,
  },
});

/** A report of a job, with what is not given at its start. */
export const exchangeOf = (x: Partial<Exchange>): Exchange => ({
  rev: 1,
  id: 1,
  kind: "export",
  state: "writing",
  path: "",
  done: 0,
  total: 0,
  hashed: 0,
  toHash: 0,
  held: "",
  startedMs: 0,
  export: null,
  import: null,
  metadata: null,
  failure: null,
  ...x,
});

export function fakeExchange() {
  const data = freshData();
  const listeners = new Set<(x: Exchange) => void>();
  const header = async (path: string): Promise<ExportHeader> => {
    if (data.newer.has(path)) throw refusal("export_newer", { path, version: "2", supported: "1" });
    const h = data.headers.get(path);
    if (!h) throw refusal("not_export", { path });
    return h;
  };
  const spies = {
    exportPlan: vi.fn(async (_collection: number): Promise<ExportPlan> => data.plan),
    startExport: vi.fn(async (_collection: number, folder: string, _name: string): Promise<void> => {
      if (folder.startsWith("D:\\Refs")) throw refusal("export_in_library", { path: folder });
    }),
    lastExport: vi.fn(async (): Promise<LastExport> => data.last),
    pickExport: vi.fn(async (_title: string, _filter: string): Promise<string> => data.picked),
    pendingImport: vi.fn(async (): Promise<string> => {
      const p = data.pending;
      data.pending = "";
      return p;
    }),
    exportHeader: vi.fn(header),
    startImport: vi.fn(async (_path: string, _roots: readonly RootChoice[]): Promise<void> => undefined),
    exchange: vi.fn(async (): Promise<Exchange> => exchangeOf({ id: 0, rev: 0, state: "" })),
    stopExchange: vi.fn(async (): Promise<void> => undefined),
    unmatched: vi.fn(async (limit: number): Promise<UnmatchedFile[]> => data.unmatched.slice(0, limit)),
    lookAgain: vi.fn(async (): Promise<void> => undefined),
    saveUnmatched: vi.fn(async (_title: string, _name: string): Promise<string> => "C:\\list.txt"),
    revealExport: vi.fn(async (): Promise<void> => undefined),
    undoStep: vi.fn(async (step: number): Promise<UndoResult | null> =>
      step === data.undoable ? undoneOf(step, data.undone) : null,
    ),
    metadataPlan: vi.fn(async (_scope: MetadataScope): Promise<MetadataPlan> => data.metaPlan),
    writeMetadata: vi.fn(async (_scope: MetadataScope, _choices: MetadataChoices): Promise<void> => undefined),
    onExchange: vi.fn((fn: (x: Exchange) => void): (() => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
  };
  return {
    spies,
    data,
    send: (x: Exchange): void => listeners.forEach((fn) => fn(x)),
    reset: (): void => {
      Object.assign(data, freshData());
      listeners.clear();
    },
  };
}

/** The pure helpers of api/metadatafiles.ts, as they are. */
export const metadataConstants = {
  filesScope: metaApi.filesScope,
  dirScope: metaApi.dirScope,
  sequenceScope: metaApi.sequenceScope,
  metadataReasonOf: metaApi.metadataReasonOf,
  METADATA_REASONS: metaApi.METADATA_REASONS,
};
