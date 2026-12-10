// The sites, batches, file sources and identity choices of the fake API
// (board 36), kept in memory as a test sets them; sources.changed is sent
// after a label, as the Go side does.

import { vi } from "vitest";
import type {
  Batch,
  BatchListQuery,
  BatchMonth,
  BatchPage,
  BatchSummary,
  FileSource,
  IdentityChoice,
  SiteCount,
} from "../api";

/** What the fake answers, set by a test. */
export interface SourceData {
  sites: SiteCount[];
  batches: Batch[];
  /** The source of a file; one not in it was not read yet. */
  files: Map<number, FileSource>;
  choices: IdentityChoice[];
  /** The files of each batch, oldest first. */
  batchFiles: Map<number, number[]>;
}

/** A batch as the Go side sends it, with what a test does not give. */
export const batchOf = (b: Partial<Batch> & Pick<Batch, "id">): Batch => ({
  site: "",
  siteName: "",
  dir: 5,
  dirPath: "C:\\Users\\me\\Pictures\\Art",
  place: "Pictures\\Art",
  label: "",
  startMs: new Date(2026, 10, 26, 14, 2).getTime(),
  endMs: new Date(2026, 10, 26, 14, 12).getTime(),
  files: 1,
  pictures: [],
  ...b,
});

const empty = (): SourceData => ({ sites: [], batches: [], files: new Map(), choices: [], batchFiles: new Map() });

const notRead: FileSource = {
  read: false,
  site: "",
  siteName: "",
  confidence: 0,
  sources: [],
  hostUrl: "",
  referrerUrl: "",
  found: [],
  foundBy: [],
  batch: null,
};

/** The batches a query picks, as Go picks them: the find in the label, the folder of one with no label, or the site's name. */
function picked(all: readonly Batch[], q: BatchListQuery): Batch[] {
  const find = q.find.trim().toLowerCase();
  const found = (b: Batch): boolean =>
    find === "" ||
    b.label.toLowerCase().includes(find) ||
    b.siteName.toLowerCase().includes(find) ||
    (b.label === "" && b.dirPath.toLowerCase().includes(find));
  const site = (b: Batch): boolean => q.site === "" || (q.site === "-" ? b.site === "" : b.site === q.site);
  return all.filter((b) => found(b) && site(b));
}

/** The batches in a query's order: by date or by files, the rest by date. */
function sorted(list: Batch[], q: BatchListQuery): Batch[] {
  const key = (b: Batch): number => (q.sort === "files" ? b.files : b.startMs);
  const way = q.ascending ? 1 : -1;
  return list.sort((a, b) => way * (key(a) - key(b) || a.startMs - b.startMs || a.id - b.id));
}

/** The months of a list by date, in its order. */
function monthsOf(list: readonly Batch[]): BatchMonth[] {
  const out: BatchMonth[] = [];
  for (const b of list) {
    const d = new Date(b.startMs);
    const start = new Date(d.getFullYear(), d.getMonth(), 1).getTime();
    const last = out[out.length - 1];
    if (last?.startMs === start) last.batches++;
    else out.push({ startMs: start, batches: 1 });
  }
  return out;
}

/** What the fake rejects with: an API error with this code and reason. */
type Reject = (code: string, reason: string) => Error;

export function fakeSources(act: () => Promise<void>, reject: Reject) {
  const data = empty();
  const listeners = new Set<() => void>();
  const changed = (): void => listeners.forEach((fn) => fn());
  const spies = {
    sites: vi.fn(async (): Promise<SiteCount[]> => [...data.sites]),
    batches: vi.fn(async (offset: number, limit: number): Promise<BatchPage> => ({
      batches: data.batches.slice(offset, offset + limit),
      total: data.batches.length,
    })),
    batchSummary: vi.fn(async (q: BatchListQuery): Promise<BatchSummary> => {
      const list = sorted(picked(data.batches, q), q);
      return {
        total: list.length,
        all: data.batches.length,
        sites: [],
        months: q.sort === "date" ? monthsOf(list) : [],
      };
    }),
    batchList: vi.fn(async (q: BatchListQuery, offset: number, limit: number): Promise<Batch[]> =>
      sorted(picked(data.batches, q), q).slice(offset, offset + limit),
    ),
    batchFiles: vi.fn(async (id: number): Promise<number[]> => [...(data.batchFiles.get(id) ?? [])]),
    batch: vi.fn(async (id: number): Promise<Batch> => {
      const found = data.batches.find((b) => b.id === id);
      if (!found) throw reject("not_found", "batch_unknown");
      return found;
    }),
    openURL: vi.fn(async (_url: string): Promise<void> => {
      await act();
    }),
    setBatchLabel: vi.fn(async (id: number, label: string): Promise<void> => {
      await act();
      data.batches = data.batches.map((b) => (b.id === id ? { ...b, label: label.trim() } : b));
      changed();
    }),
    fileSource: vi.fn(async (id: number): Promise<FileSource> => data.files.get(id) ?? notRead),
    identityChoices: vi.fn(async (): Promise<IdentityChoice[]> => [...data.choices]),
    resolveIdentityChoice: vi.fn(async (file: number, _chosen: number): Promise<void> => {
      await act();
      data.choices = data.choices.filter((c) => c.file.id !== file);
    }),
    onSourcesChanged: vi.fn((fn: () => void): (() => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
  };
  const reset = (): void => {
    Object.assign(data, empty());
    listeners.clear();
  };
  return { spies, data, reset, changed };
}
