// The check of library.db in the start-up window as board 44 draws it, over
// a mocked start-up service: checking, then the update, or the choices for
// a damaged file with a copy and without one.

import { cleanup, fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import type { LibraryCheck } from "../api";
import { libraryCheckOf } from "../test/fakeStartup";

const checking = libraryCheckOf({
  done: 180 * 1024 * 1024,
  total: 412 * 1024 * 1024,
  logFolder: "D:\\RefLibrary\\logs",
});

const copyMs = Date.UTC(2026, 10, 26, 21, 14);
const damaged: LibraryCheck = {
  ...checking,
  state: "damaged",
  problem: "Tree 41 page 18832 cell 3: invalid page number 991021",
  copyPath: "D:\\RefLibrary\\library.db.before-migration-20261126T211400.000Z.bak",
  copyMs,
};

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const calls = {
  problem: vi.mocked(api.startupProblem),
  beginCheck: vi.mocked(api.startupBeginCheck),
  checkProgress: vi.mocked(api.startupCheckProgress),
  useCopy: vi.mocked(api.startupUseCopy),
  startFresh: vi.mocked(api.startupStartFresh),
  openAnyway: vi.mocked(api.startupOpenAnyway),
  showLog: vi.mocked(api.startupShowLog),
  quit: vi.mocked(api.startupQuit),
};

/** The window, drawn afresh, with the check answering now. */
async function opened(now: LibraryCheck) {
  calls.checkProgress.mockResolvedValue(now);
  const up = await import("../startup");
  up.problem.value = null;
  up.checking.value = null;
  up.updating.value = null;
  up.failed.value = null;
  up.choosing.value = false;
  const { Startup } = await import("./Startup");
  render(<Startup />);
  return up;
}

beforeEach(() =>
  calls.problem.mockResolvedValue({ kind: "checking", path: "D:\\RefLibrary", to: "", version: "0.4.0" }),
);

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
    fireEvent.click(screen.getByRole("button", { name: "Open the log folder" }));
    await vi.waitFor(() => expect(calls.showLog).toHaveBeenCalled());
    fireEvent.click(screen.getByRole("button", { name: "Quit" }));
    await vi.waitFor(() => expect(calls.quit).toHaveBeenCalled());
  });

  it("starts a new library or opens the file anyway when that is chosen", async () => {
    await opened(damaged);
    fireEvent.click(await screen.findByRole("button", { name: "Start a new library" }));
    await vi.waitFor(() => expect(calls.startFresh).toHaveBeenCalled());
    cleanup();
    await opened(damaged);
    fireEvent.click(await screen.findByRole("button", { name: "Open it anyway" }));
    await vi.waitFor(() => expect(calls.openAnyway).toHaveBeenCalled());
  });

  it("takes one choice, and offers no other while it is carried out or once it worked", async () => {
    calls.useCopy.mockClear();
    calls.startFresh.mockClear();
    let done: () => void = () => undefined;
    calls.useCopy.mockImplementationOnce(() => new Promise<void>((resolve) => (done = resolve)));
    const up = await opened(damaged);
    const useCopy = await screen.findByRole("button", { name: /^Use the copy from/ });
    fireEvent.click(useCopy);
    await vi.waitFor(() => expect(useCopy.getAttribute("aria-busy")).toBe("true"));
    fireEvent.click(useCopy);
    fireEvent.click(screen.getByRole("button", { name: "Start a new library" }));
    done();
    await Promise.resolve();
    expect(up.choosing.value).toBe(true);
    expect(calls.useCopy).toHaveBeenCalledTimes(1);
    expect(calls.startFresh).not.toHaveBeenCalled();
  });

  it("with no copy and no export, starts a new library first", async () => {
    await opened({ ...damaged, copyPath: "", copyMs: 0 });
    await screen.findByText("The library file is damaged");
    expect(screen.getByText(/There is no copy to go back to, and no export\./)).toBeTruthy();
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
    calls.useCopy.mockClear();
    fireEvent.click(screen.getByRole("button", { name: /^Use the copy from/ })); // it can be pressed again
    await vi.waitFor(() => expect(calls.useCopy).toHaveBeenCalledTimes(1));
  });
});
