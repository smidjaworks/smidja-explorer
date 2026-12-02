// Settings › Storage of the fake API (board 70): a measurement whose quick
// part comes at once and whose slow part a test sends, with
// storage.measured, as the Go side does when it is there.

import { vi } from "vitest";
import type { Storage, StorageItem } from "../api";

const item = (kind: string, bytes: number, more: Partial<StorageItem> = {}): StorageItem => ({
  kind,
  name: "",
  where: `${kind}.db`,
  bytes,
  files: 1,
  held: false,
  pending: false,
  spare: 0,
  ...more,
});

/** The quick part: the data folder with thumbs.db still whole, one model, two folders, one drive low on room. */
export function quickStorage(): Storage {
  return {
    measuredMs: 1_764_489_600_000,
    measuring: true,
    dataPath: "C:\\Users\\me\\AppData\\Local\\reflib",
    modelsPath: "D:\\reflib-models",
    data: [
      item("thumbs", 5_000_000_000, { pending: true }),
      item("backups", 4_170_000_000, { files: 3, spare: 2_780_000_000 }),
      item("library", 1_420_000_000, { files: 3 }),
      item("file_log", 38_000_000, { files: 4 }),
      item("set_aside", 0, { files: 0 }),
    ],
    models: [
      item("pack", 1_940_000_000, { name: "gpu-pack-1.32.0", where: "runtime\\gpu-pack-1.32.0" }),
      item("part", 412_000_000, { name: "wd-eva02-large", where: "models\\wd-eva02-large\\*.part" }),
    ],
    tables: [],
    folders: [
      {
        path: "D:\\Refs",
        files: 3,
        bytes: 351_000_000_000,
        exts: [
          { ext: "jpg", files: 1, bytes: 188_000_000_000 },
          { ext: "png", files: 1, bytes: 121_000_000_000 },
          { ext: "psd", files: 1, bytes: 42_000_000_000 },
        ],
      },
      {
        path: "D:\\Inspiration",
        files: 1,
        bytes: 9_600_000_000,
        exts: [{ ext: "mp4", files: 1, bytes: 9_600_000_000 }],
      },
    ],
    drives: [
      { root: "C:\\", free: 61_200_000_000, total: 952_000_000_000, holds: ["data"] },
      { root: "D:\\", free: 1_120_000_000_000, total: 3_730_000_000_000, holds: ["models", "library"] },
    ],
    duplicates: { ready: false, groups: 0, bytes: 0 },
    keptCopy: "",
    keptBytes: 0,
  };
}

/** The slow part put into a measurement: thumbs.db by size, library.db by table, the duplicates. */
export function measuredStorage(s: Storage): Storage {
  return {
    ...s,
    measuring: false,
    data: [
      ...s.data.filter((it) => it.kind !== "thumbs"),
      item("thumbs_large", 2_940_000_000),
      item("thumbs_normal", 1_860_000_000),
      item("thumbs_rest", 200_000_000),
    ],
    tables: [
      { name: "files", bytes: 900_000_000 },
      { name: "search_index", bytes: 400_000_000 },
    ],
    duplicates: { ready: true, groups: 38, bytes: 2_060_000_000 },
  };
}

export function fakeStorage() {
  let now = quickStorage();
  const listeners = new Set<() => void>();
  const spies = {
    storage: vi.fn(async (): Promise<Storage> => now),
    measureStorage: vi.fn(
      async (): Promise<Storage> => (now = { ...quickStorage(), measuredMs: now.measuredMs + 60_000 }),
    ),
    onStorageMeasured: vi.fn((fn: () => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
  };
  return {
    spies,
    /** Puts the slow part in and sends storage.measured. */
    measured: (): void => {
      now = measuredStorage(now);
      listeners.forEach((fn) => fn());
    },
    reset: (): void => {
      now = quickStorage();
      listeners.clear();
    },
  };
}
