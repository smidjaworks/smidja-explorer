// The sites, batches, file sources and identity choices of the fake API
// (board 36), kept in memory as a test sets them; sources.changed is sent
// after a label, as the Go side does.

import { vi } from "vitest";
import type { Batch, BatchPage, FileSource, IdentityChoice, SiteCount } from "../api";

/** What the fake answers, set by a test. */
export interface SourceData {
  sites: SiteCount[];
  batches: Batch[];
  /** The source of a file; one not in it was not read yet. */
  files: Map<number, FileSource>;
  choices: IdentityChoice[];
}

/** A batch as the Go side sends it, with what a test does not give. */
export const batchOf = (b: Partial<Batch> & Pick<Batch, "id">): Batch => ({
  site: "",
  siteName: "",
  dirId: 5,
  dir: "C:\\Users\\me\\Pictures\\Art",
  place: "Pictures\\Art",
  label: "",
  startMs: new Date(2026, 10, 26, 14, 2).getTime(),
  endMs: new Date(2026, 10, 26, 14, 12).getTime(),
  files: 1,
  ...b,
});

const empty = (): SourceData => ({ sites: [], batches: [], files: new Map(), choices: [] });

const notRead: FileSource = {
  read: false,
  site: "",
  siteName: "",
  confidence: 0,
  sources: [],
  hostUrl: "",
  referrerUrl: "",
  found: [],
  batch: null,
};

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
