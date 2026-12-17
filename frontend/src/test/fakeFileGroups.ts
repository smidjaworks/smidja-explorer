// The file groups of the fake API (ADR 0083, board 257): the groups a test
// sets, made and ended as Go does it, each change a step of undo.

import { vi } from "vitest";
import type { FileGroup, NewName } from "../api";

/** What the fake holds, set by a test. */
export interface FileGroupData {
  groups: FileGroup[];
  /** What a rename renames too. */
  renames: NewName[];
  /** The names of those that keep theirs. */
  kept: string[];
}

export interface FileGroupHooks {
  /** Refuses the next change when a test asked for it. */
  act: () => Promise<void>;
  /** A step of undo was made. */
  made: (step: { action: string; files: number }) => void;
}

/** The file groups of the fake: the reads and the changes. */
export function fakeFileGroups(data: FileGroupData, { act, made }: FileGroupHooks) {
  return {
    groupOfFile: vi.fn(async (file: number): Promise<FileGroup | null> => {
      await Promise.resolve();
      return data.groups.find((g) => g.files.some((f) => f.id === file)) ?? null;
    }),
    groupFiles: vi.fn(async (_lead: number, files: readonly number[]): Promise<void> => {
      await act();
      made({ action: "group.make", files: files.length });
    }),
    ungroupFiles: vi.fn(async (files: readonly number[]): Promise<void> => {
      await act();
      data.groups = data.groups.filter((g) => !files.includes(g.lead));
      made({ action: "group.end", files: files.length });
    }),
    countWithGroups: vi.fn(async (files: readonly number[]): Promise<number> => {
      await Promise.resolve();
      const along = data.groups.filter((g) => files.includes(g.lead)).flatMap((g) => g.files.map((f) => f.id));
      return new Set([...files, ...along]).size;
    }),
    renamedWith: vi.fn(async (): Promise<NewName[]> => {
      await Promise.resolve();
      return data.renames;
    }),
  };
}
