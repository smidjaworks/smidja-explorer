// The copies of the library in the fake API (board 122): the status Go
// keeps, a list of copies, and the restore at the next start, each sent
// with library.copies as the Go side does.

import { vi } from "vitest";
import type { CopySettings, LibraryCopies, LibraryCopy } from "../api";

const DAY = 86_400_000;
const MB = 1 << 20;
const AT = Date.UTC(2026, 11, 4, 8, 12);

/** A copy of a kind, made days before the fourth of December. */
export const copyOf = (kind: string, daysBefore: number, mb = 412): LibraryCopy => ({
  path: `D:/data/library.db.${kind}-${daysBefore}.bak`,
  kind,
  madeMs: AT - daysBefore * DAY,
  bytes: mb * MB,
});

const none: LibraryCopy = { path: "", kind: "", madeMs: 0, bytes: 0 };

/** The status before any copy was made: every day, 7 kept. */
export const noCopies = (): LibraryCopies => ({
  rev: 0,
  every: "day",
  keep: 7,
  folder: "",
  beside: "D:/data",
  away: false,
  running: false,
  done: 0,
  total: 0,
  paused: false,
  last: none,
  count: 0,
  bytes: 0,
  elsewhere: 0,
  failed: "",
  failedMs: 0,
  problem: "",
  pending: none,
});

/** The copies: Copy now makes one at once; a restore is kept until cancelled. */
export function fakeCopies() {
  const all = new Set<(s: LibraryCopies) => void>();
  let status = noCopies();
  let list: LibraryCopy[] = [copyOf("scheduled", 0), copyOf("scheduled", 1), copyOf("update", 2, 409)];
  const send = (next: Partial<LibraryCopies>): void => {
    status = { ...status, ...next, rev: status.rev + 1 };
    all.forEach((fn) => fn(status));
  };
  const spies = {
    libraryCopies: vi.fn(async (): Promise<LibraryCopies> => status),
    setLibraryCopies: vi.fn(async (s: CopySettings): Promise<void> => send(s)),
    setCopiesFolder: vi.fn(async (path: string): Promise<void> =>
      send({ folder: path, away: false, count: 0, bytes: 0, elsewhere: status.elsewhere + status.count }),
    ),
    copyLibraryNow: vi.fn(async (): Promise<void> => {
      const made = copyOf("scheduled", 0);
      send({ last: made, count: status.count + 1, bytes: status.bytes + made.bytes, failed: "" });
    }),
    copyList: vi.fn(async (): Promise<LibraryCopy[]> => list),
    restoreAtNextStart: vi.fn(async (path: string, _restart: boolean): Promise<void> =>
      send({ pending: list.find((c) => c.path === path) ?? none }),
    ),
    cancelRestore: vi.fn(async (): Promise<void> => send({ pending: none })),
    onLibraryCopies: vi.fn((fn: (s: LibraryCopies) => void): (() => void) => {
      all.add(fn);
      return () => all.delete(fn);
    }),
  };
  const reset = (): void => {
    status = noCopies();
    list = [copyOf("scheduled", 0), copyOf("scheduled", 1), copyOf("update", 2, 409)];
    all.clear();
  };
  return { spies, send, reset, setList: (next: LibraryCopy[]) => (list = next) };
}
