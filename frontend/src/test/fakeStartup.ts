// The start-up window's service in the fake API: the problem Go found, the
// move, the update, the check of library.db and the restore of a copy, each
// with the answer a test of the window starts from. A test changes an answer
// with vi.mocked(api.startupX).mockResolvedValue(...).

import { vi } from "vitest";
import type { LibraryCheck, LibraryCopy, MoveProgress, StartupChoice, StartupProblem, UpdateProgress } from "../api";

/** The data folder away at E:\RefLibrary, the problem the window is drawn for unless a test says another. */
export const awayProblem = (): StartupProblem => ({ kind: "unreachable", path: "E:\\RefLibrary", to: "", version: "" });

/** A check of library.db: the update to 0.4.0 checking it, unless changed. */
export const libraryCheckOf = (c: Partial<LibraryCheck> = {}): LibraryCheck => ({
  reason: "updated",
  version: "0.4.0",
  state: "checking",
  path: "D:\\RefLibrary\\library.db",
  done: 0,
  total: 0,
  problem: "",
  problemCode: "",
  copyPath: "",
  copyMs: 0,
  copyKind: "",
  restorePath: "",
  restoreMs: 0,
  restoreKind: "",
  exportPath: "",
  exportMs: 0,
  canOpen: true,
  logFolder: "",
  ...c,
});

/** The update of library.db: the first of two steps, under way. */
export const updateProgressOf = (u: Partial<UpdateProgress> = {}): UpdateProgress => ({
  file: "library.db",
  done: 0,
  total: 2,
  failed: false,
  detail: "",
  reason: "",
  logFolder: "",
  ...u,
});

/** The start-up service: every call answers at once; reset puts back these answers. */
export function fakeStartup() {
  const spies = {
    startupProblem: vi.fn(async (): Promise<StartupProblem> => awayProblem()),
    startupTryAgain: vi.fn(async (): Promise<boolean> => false),
    startupChoose: vi.fn(async (_title: string): Promise<StartupChoice> => ({ path: "", hasLibrary: false })),
    startupStartNew: vi.fn(async (_path: string): Promise<void> => undefined),
    startupQuit: vi.fn(async (): Promise<void> => undefined),
    startupBeginMove: vi.fn(async (): Promise<void> => undefined),
    startupMoveProgress: vi.fn(async (): Promise<MoveProgress> => ({
      file: "library.db",
      checking: true,
      done: 2048,
      total: 2048,
    })),
    startupBeginUpdate: vi.fn(async (): Promise<void> => undefined),
    startupUpdateProgress: vi.fn(async (): Promise<UpdateProgress> => updateProgressOf()),
    startupBeginCheck: vi.fn(async (): Promise<void> => undefined),
    startupCheckProgress: vi.fn(async (): Promise<LibraryCheck> => libraryCheckOf()),
    startupUseCopy: vi.fn(async (): Promise<void> => undefined),
    startupStartFresh: vi.fn(async (): Promise<void> => undefined),
    startupOpenAnyway: vi.fn(async (): Promise<void> => undefined),
    startupShowLog: vi.fn(async (): Promise<void> => undefined),
    startupRestoreCopies: vi.fn(async (): Promise<LibraryCopy[]> => []),
    startupRestoreFrom: vi.fn(async (_path: string): Promise<void> => undefined),
    startupKeepLibrary: vi.fn(async (): Promise<void> => undefined),
  };
  const reset = (): void => Object.values(spies).forEach((spy) => spy.mockReset());
  return { spies, reset };
}
