// The check of library.db in the start-up window as board 44 draws it, over
// a mocked start-up service: checking, then the update, or the choices for
// a damaged file with a copy and without one.

import { fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { LibraryCheck, StartupProblem, UpdateProgress } from "../api";

const checking: LibraryCheck = {
  reason: "updated",
  version: "0.4.0",
  state: "checking",
  path: "D:\\RefLibrary\\library.db",
  done: 180 * 1024 * 1024,
  total: 412 * 1024 * 1024,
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
  logFolder: "D:\\RefLibrary\\logs",
};

const copyMs = Date.UTC(2026, 10, 26, 21, 14);
const damaged: LibraryCheck = {
  ...checking,
  state: "damaged",
  problem: "Tree 41 page 18832 cell 3: invalid page number 991021",
  copyPath: "D:\\RefLibrary\\library.db.before-migration-20261126T211400.000Z.bak",
  copyMs,
};

const calls = vi.hoisted(() => ({
  problem: vi.fn(async (): Promise<StartupProblem> => ({
    kind: "checking",
    path: "D:\\RefLibrary",
    to: "",
    version: "0.4.0",
  })),
  beginCheck: vi.fn(async (): Promise<void> => undefined),
  checkProgress: vi.fn(async (): Promise<LibraryCheck> => {
    throw new Error("set in each test");
  }),
  beginUpdate: vi.fn(async (): Promise<void> => undefined),
  updateProgress: vi.fn(async (): Promise<UpdateProgress> => ({
    file: "library.db",
    done: 0,
    total: 1,
    failed: false,
    detail: "",
    reason: "",
    logFolder: "",
  })),
  useCopy: vi.fn(async (): Promise<void> => undefined),
  startFresh: vi.fn(async (): Promise<void> => undefined),
  openAnyway: vi.fn(async (): Promise<void> => undefined),
  showLog: vi.fn(async (): Promise<void> => undefined),
  quit: vi.fn(async (): Promise<void> => undefined),
}));

vi.mock("../api", async () => ({
  startupProblem: calls.problem,
  startupBeginCheck: calls.beginCheck,
  startupCheckProgress: calls.checkProgress,
  startupBeginUpdate: calls.beginUpdate,
  startupUpdateProgress: calls.updateProgress,
  startupUseCopy: calls.useCopy,
  startupStartFresh: calls.startFresh,
  startupOpenAnyway: calls.openAnyway,
  startupShowLog: calls.showLog,
  startupQuit: calls.quit,
  toApiError: (err: unknown) => ({ code: "internal", message: String(err) }),
  failInto: (await import("../apiError")).failInto,
}));

/** The window, drawn afresh, with the check answering now. */
async function opened(now: LibraryCheck) {
  calls.checkProgress.mockResolvedValue(now);
  const up = await import("../startup");
  up.problem.value = null;
  up.checking.value = null;
  up.updating.value = null;
  up.failed.value = null;
  const { Startup } = await import("./Startup");
  render(<Startup />);
  return up;
}

beforeEach(() => Object.values(calls).forEach((spy) => spy.mockClear()));

describe("the check of the library in the start-up window", () => {
  it("checks once, says why and how far, and offers nothing", async () => {
    await opened(checking);
    await screen.findByText("Checking the library");
    await screen.findByText(
      "The app was updated to version 0.4.0, so it checks library.db before opening it. Nothing is changed.",
    );
    await screen.findByText(/library\.db · 180 MB of 412 MB/);
    expect(calls.beginCheck).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("says when the app did not end properly", async () => {
    await opened({ ...checking, reason: "unclean", done: 0 });
    await screen.findByText(/The app did not end properly last time/);
    await screen.findByText(/library\.db · 412 MB/);
  });

  it("hands over to the update once the check passed", async () => {
    await opened({ ...checking, state: "updating" });
    await screen.findByText("Updating the library");
  });

  it("names the file and the problem, offers the copy first, and every other choice", async () => {
    await opened(damaged);
    await screen.findByText("The library file is damaged");
    expect(screen.getByText("D:\\RefLibrary\\library.db")).toBeTruthy();
    expect(screen.getByText("Tree 41 page 18832 cell 3: invalid page number 991021")).toBeTruthy();
    expect(screen.getByText(/it passed its check\. Changes made since then are not in it/)).toBeTruthy();
    expect(screen.getByText("An empty library; the damaged file stays in the data folder")).toBeTruthy();

    const useCopy = screen.getByRole("button", { name: /^Use the copy from/ });
    await vi.waitFor(() => expect(document.activeElement).toBe(useCopy));
    fireEvent.click(useCopy);
    await vi.waitFor(() => expect(calls.useCopy).toHaveBeenCalled());
    fireEvent.click(screen.getByRole("button", { name: "Start a new library" }));
    await vi.waitFor(() => expect(calls.startFresh).toHaveBeenCalled());
    fireEvent.click(screen.getByRole("button", { name: "Open it anyway" }));
    await vi.waitFor(() => expect(calls.openAnyway).toHaveBeenCalled());
    fireEvent.click(screen.getByRole("button", { name: "Open the log folder" }));
    await vi.waitFor(() => expect(calls.showLog).toHaveBeenCalled());
    fireEvent.click(screen.getByRole("button", { name: "Quit" }));
    await vi.waitFor(() => expect(calls.quit).toHaveBeenCalled());
  });

  it("with no copy and no export, starts a new library first", async () => {
    await opened({ ...damaged, copyPath: "", copyMs: 0 });
    await screen.findByText("The library file is damaged");
    expect(screen.getByText(/There is no copy from before an update, and no export\./)).toBeTruthy();
    expect(screen.queryByRole("button", { name: /^Use the copy/ })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Start a new library" }));
    await vi.waitFor(() => expect(calls.startFresh).toHaveBeenCalled());
  });

  it("with an export, offers to fill the new library from it", async () => {
    const exportMs = Date.UTC(2026, 10, 12);
    await opened({ ...damaged, copyPath: "", copyMs: 0, exportPath: "D:\\Backups\\export.jsonl", exportMs });
    await screen.findByRole("button", { name: "Start a new library from an export" });
    expect(screen.getByText(/Last export: .* · D:\\Backups\\export\.jsonl/)).toBeTruthy();
  });

  it("does not offer to open it anyway when an update is due", async () => {
    await opened({ ...damaged, canOpen: false });
    await screen.findByText("The library file is damaged");
    expect(screen.queryByRole("button", { name: "Open it anyway" })).toBeNull();
    expect(screen.getByText(/a damaged file is never updated/)).toBeTruthy();
  });

  it("says why a choice failed", async () => {
    calls.useCopy.mockRejectedValueOnce(new Error("the copy is gone"));
    await opened(damaged);
    fireEvent.click(await screen.findByRole("button", { name: /^Use the copy from/ }));
    await screen.findByText(/^Something went wrong./); // a JS error has no reason: its code says it
  });
});
