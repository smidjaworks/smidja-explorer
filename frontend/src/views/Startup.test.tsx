// The start-up window as the board "Start-up" draws it, over a mocked
// start-up service: the folder is away, try again, choose another, and the
// question before a new library.

import { act, fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import * as api from "../api";
import { updateProgressOf } from "../test/fakeStartup";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const calls = {
  tryAgain: vi.mocked(api.startupTryAgain),
  choose: vi.mocked(api.startupChoose),
  startNew: vi.mocked(api.startupStartNew),
  quit: vi.mocked(api.startupQuit),
  problem: vi.mocked(api.startupProblem),
  beginMove: vi.mocked(api.startupBeginMove),
  beginUpdate: vi.mocked(api.startupBeginUpdate),
  updateProgress: vi.mocked(api.startupUpdateProgress),
};

/** The window, drawn afresh with nothing asked yet. */
async function opened() {
  const up = await import("../startup");
  up.problem.value = null;
  up.asking.value = null;
  up.stillAway.value = false;
  up.choosing.value = false;
  const { Startup } = await import("./Startup");
  render(<Startup />);
  await screen.findByText("E:\\RefLibrary");
  return up;
}

describe("the start-up window", () => {
  it("tells the page apart from the app", async () => {
    const up = await import("../startup");
    expect(up.isStartup("?startup")).toBe(true);
    expect(up.isStartup("")).toBe(false);
  });

  it("names the folder, says when it is still away, and quits", async () => {
    await opened();
    expect(screen.getByText("The data folder cannot be reached")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await screen.findByText("It is still not there.");
    fireEvent.click(screen.getByRole("button", { name: "Quit" }));
    expect(calls.quit).toHaveBeenCalled();
  });

  it("says why a try again failed instead of leaving it unheard", async () => {
    calls.tryAgain.mockRejectedValueOnce(new Error("no answer"));
    const up = await opened();
    up.failed.value = null;
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await screen.findByText(/^Something went wrong./); // a JS error has no reason: its code says it
  });

  it("asks before it starts a new library in a folder without one", async () => {
    calls.choose.mockResolvedValueOnce({ path: "D:\\NewData", hasLibrary: false });
    await opened();
    fireEvent.click(screen.getByRole("button", { name: "Choose another data folder" }));
    await screen.findByText("Start a new library in this folder?");
    expect(screen.getByText("D:\\NewData")).toBeTruthy();
    expect(calls.startNew).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: "Back" }));
    await screen.findByText("The data folder cannot be reached");
    calls.choose.mockResolvedValueOnce({ path: "D:\\NewData", hasLibrary: false });
    fireEvent.click(screen.getByRole("button", { name: "Choose another data folder" }));
    await screen.findByText("Start a new library in this folder?");
    fireEvent.click(screen.getByRole("button", { name: "Start a new library" }));
    await vi.waitFor(() => expect(calls.startNew).toHaveBeenCalledWith("D:\\NewData"));
  });

  it("says in the question why the new library could not be made, and lets it go with Back", async () => {
    calls.choose.mockResolvedValueOnce({ path: "D:\\NewData", hasLibrary: false });
    calls.startNew.mockRejectedValueOnce(
      Object.assign(new Error("refused"), {
        cause: {
          code: "file_system",
          reason: "new_library_failed",
          message: "Could not make a new library in the folder",
          values: { detail: "access is denied" },
        },
      }),
    );
    await opened();
    fireEvent.click(screen.getByRole("button", { name: "Choose another data folder" }));
    fireEvent.click(await screen.findByRole("button", { name: "Start a new library" }));
    await screen.findByText("A new library could not be made in this folder: access is denied");
    expect(screen.getByText("Start a new library in this folder?")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Back" }));
    await screen.findByText("The data folder cannot be reached");
    expect(screen.queryByText(/could not be made/)).toBeNull();
  });

  it("moves the data folder once, and shows how far it is", async () => {
    calls.problem.mockResolvedValueOnce({ kind: "moving", path: "C:\\Old", to: "D:\\RefData", version: "" });
    const up = await import("../startup");
    up.problem.value = null;
    up.asking.value = null;
    up.moving.value = null;
    const { Startup } = await import("./Startup");
    render(<Startup />);
    await screen.findByText("Moving the data folder");
    expect(screen.getByText(/Copying to D:\\RefData\. The old folder is kept as it is\./)).toBeTruthy();
    await screen.findByText("Checking library.db");
    expect(calls.beginMove).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("names a database from a newer app, changes nothing, and can only quit", async () => {
    calls.problem.mockResolvedValueOnce({ kind: "newer", path: "D:\\Ref\\library.db", to: "", version: "0.1.0" });
    const { Startup } = await import("./Startup");
    render(<Startup />);
    await screen.findByText("This library was made by a newer version");
    expect(screen.getByText("D:\\Ref\\library.db")).toBeTruthy();
    expect(screen.getByText(/This is version 0\.1\.0\. Nothing was changed\./)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Choose another data folder" }));
    await vi.waitFor(() => expect(calls.choose).toHaveBeenCalled());
    fireEvent.click(screen.getByRole("button", { name: "Quit" }));
    await vi.waitFor(() => expect(calls.quit).toHaveBeenCalled());
  });

  it("updates the databases once and shows how far, then says why it failed and where the log is", async () => {
    calls.problem.mockResolvedValueOnce({ kind: "updating", path: "C:\\Data", to: "", version: "" });
    const up = await import("../startup");
    up.updating.value = null;
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const { Startup } = await import("./Startup");
    render(<Startup />);
    await screen.findByText("Updating the library");
    await screen.findByText("Step 1 of 2");
    expect(calls.beginUpdate).toHaveBeenCalledTimes(1);
    calls.updateProgress.mockResolvedValue(
      updateProgressOf({
        failed: true,
        detail: "no such column: hidden",
        reason: "copy_back",
        logFolder: "C:\\Data\\logs",
      }),
    );
    await act(async () => {
      await vi.advanceTimersByTimeAsync(up.MOVE_POLL_MS);
    });
    await screen.findByText("The database could not be updated");
    expect(screen.getByText(/so the copy saved before the update was put back/)).toBeTruthy();
    expect(screen.getByText("no such column: hidden")).toBeTruthy();
    expect(screen.getByText("C:\\Data\\logs")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Quit" }));
    await vi.waitFor(() => expect(calls.quit).toHaveBeenCalled());
  });

  it("says when an update stopped before it changed the file", async () => {
    calls.problem.mockResolvedValueOnce({ kind: "updating", path: "C:\\Data", to: "", version: "" });
    calls.updateProgress.mockResolvedValue(
      updateProgressOf({ failed: true, detail: "disk full", reason: "unchanged" }),
    );
    const up = await import("../startup");
    up.updating.value = null;
    const { Startup } = await import("./Startup");
    render(<Startup />);
    await screen.findByText(/before it changed anything, so the file is as it was/, undefined, { timeout: 2000 });
  });

  it("says by its code when the copy saved before a failed update could not be put back", async () => {
    calls.problem.mockResolvedValueOnce({ kind: "updating", path: "C:\\Data", to: "", version: "" });
    calls.updateProgress.mockResolvedValue(
      updateProgressOf({
        file: "thumbs.db",
        total: 1,
        failed: true,
        detail: "disk I/O error",
        reason: "copy_not_back",
        logFolder: "C:\\Data\\logs",
      }),
    );
    const up = await import("../startup");
    up.updating.value = null;
    const { Startup } = await import("./Startup");
    render(<Startup />);
    await screen.findByText(/the copy saved before the update could not be put back/, undefined, { timeout: 2000 });
    expect(screen.getByText("disk I/O error")).toBeTruthy();
  });
});
