// The restore at the next start in the start-up window (board 122, 7):
// the chosen copy is checked first; when it fails, the library is opened as
// it was, or another copy is chosen.

import { fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { LibraryCheck, LibraryCopy, StartupProblem } from "../api";

const madeMs = Date.UTC(2026, 11, 3, 8, 12);
const restoring: LibraryCheck = {
  reason: "restore",
  version: "0.4.0",
  state: "checking",
  path: "D:/RefLibrary/library.db",
  done: 0,
  total: 410 * 1024 * 1024,
  problem: "",
  problemCode: "",
  copyPath: "",
  copyMs: 0,
  copyKind: "",
  restorePath: "D:/RefLibrary/library.db.scheduled-20261203T081200.000Z.bak",
  restoreMs: madeMs,
  restoreKind: "scheduled",
  exportPath: "",
  exportMs: 0,
  canOpen: true,
  logFolder: "",
};
const other: LibraryCopy = { path: "D:/RefLibrary/other.bak", kind: "update", madeMs: madeMs - 86_400_000, bytes: 1 };

const calls = vi.hoisted(() => ({
  problem: vi.fn(async (): Promise<StartupProblem> => ({
    kind: "checking",
    path: "D:/RefLibrary",
    to: "",
    version: "0.4.0",
  })),
  beginCheck: vi.fn(async (): Promise<void> => undefined),
  checkProgress: vi.fn(async (): Promise<LibraryCheck> => {
    throw new Error("set in each test");
  }),
  copies: vi.fn(async (): Promise<LibraryCopy[]> => []),
  restoreFrom: vi.fn(async (_path: string): Promise<void> => undefined),
  keep: vi.fn(async (): Promise<void> => undefined),
  quit: vi.fn(async (): Promise<void> => undefined),
}));

vi.mock("../api", async () => ({
  startupProblem: calls.problem,
  startupBeginCheck: calls.beginCheck,
  startupCheckProgress: calls.checkProgress,
  startupRestoreCopies: calls.copies,
  startupRestoreFrom: calls.restoreFrom,
  startupKeepLibrary: calls.keep,
  startupQuit: calls.quit,
  toApiError: (err: unknown) => ({ code: "internal", message: String(err) }),
  failInto: (await import("../apiError")).failInto,
}));

async function opened(now: LibraryCheck): Promise<void> {
  calls.checkProgress.mockResolvedValue(now);
  const up = await import("../startup");
  up.problem.value = null;
  up.checking.value = null;
  up.copiesOffered.value = null;
  const { Startup } = await import("./Startup");
  render(<Startup />);
}

beforeEach(() => Object.values(calls).forEach((spy) => spy.mockClear()));

describe("the restore in the start-up window", () => {
  it("says which copy is checked before it is used", async () => {
    await opened(restoring);
    await screen.findByText("Restoring the library");
    await screen.findByText(/library\.db\.scheduled-20261203T081200\.000Z\.bak · 410 MB/);
  });

  it("opens the library as it was when the copy failed", async () => {
    await opened({ ...restoring, state: "copy_failed", problem: "database disk image is malformed (11)" });
    await screen.findByText("The copy could not be used");
    fireEvent.click(screen.getByRole("button", { name: "Open the library as it was" }));
    await vi.waitFor(() => expect(calls.keep).toHaveBeenCalled());
  });

  it("says by its code that a sound copy could not be put in place", async () => {
    await opened({ ...restoring, state: "copy_failed", problemCode: "not_placed", problem: "Access is denied." });
    await screen.findByText(/passed its check but could not be put in the library's place/);
    expect(screen.getByText("Access is denied.")).toBeTruthy();
  });

  it("offers the other copies and restores the one chosen", async () => {
    calls.copies.mockResolvedValue([{ ...other, path: restoring.restorePath, kind: "scheduled" }, other]);
    await opened({ ...restoring, state: "copy_failed", problem: "malformed" });
    fireEvent.click(await screen.findByRole("button", { name: "Choose another copy" }));
    fireEvent.click(await screen.findByRole("button", { name: "Restore this copy" }));
    await vi.waitFor(() => expect(calls.restoreFrom).toHaveBeenCalledWith(other.path));
  });
});
