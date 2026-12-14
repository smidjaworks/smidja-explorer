// The restore at the next start in the start-up window (board 122, 7):
// the chosen copy is checked first; when it fails, the library is opened as
// it was, or another copy is chosen.

import { fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import type { LibraryCheck, LibraryCopy } from "../api";
import { libraryCheckOf } from "../test/fakeStartup";

const madeMs = Date.UTC(2026, 11, 3, 8, 12);
const restoring = libraryCheckOf({
  reason: "restore",
  path: "D:/RefLibrary/library.db",
  total: 410 * 1024 * 1024,
  restorePath: "D:/RefLibrary/library.db.scheduled-20261203T081200.000Z.bak",
  restoreMs: madeMs,
  restoreKind: "scheduled",
});
const other: LibraryCopy = { path: "D:/RefLibrary/other.bak", kind: "update", madeMs: madeMs - 86_400_000, bytes: 1 };

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const calls = {
  problem: vi.mocked(api.startupProblem),
  checkProgress: vi.mocked(api.startupCheckProgress),
  copies: vi.mocked(api.startupRestoreCopies),
  restoreFrom: vi.mocked(api.startupRestoreFrom),
  keep: vi.mocked(api.startupKeepLibrary),
};

/** The window, drawn afresh, with the check of the copy answering now. */
async function opened(now: LibraryCheck): Promise<void> {
  calls.checkProgress.mockResolvedValue(now);
  const up = await import("../startup");
  up.problem.value = null;
  up.checking.value = null;
  up.copiesOffered.value = null;
  const { Startup } = await import("./Startup");
  render(<Startup />);
}

beforeEach(() =>
  calls.problem.mockResolvedValue({ kind: "checking", path: "D:/RefLibrary", to: "", version: "0.4.0" }),
);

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
