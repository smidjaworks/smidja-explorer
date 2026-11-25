// The start-up window as the board "Start-up" draws it, over a mocked
// start-up service: the folder is away, try again, choose another, and the
// question before a new library.

import { fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { MoveProgress, StartupChoice, StartupProblem } from "../api";

const calls = vi.hoisted(() => ({
  tryAgain: vi.fn(async (): Promise<boolean> => false),
  choose: vi.fn(async (_title: string): Promise<StartupChoice> => ({ path: "", hasLibrary: false })),
  startNew: vi.fn(async (_path: string): Promise<void> => undefined),
  quit: vi.fn(async (): Promise<void> => undefined),
  problem: vi.fn(async (): Promise<StartupProblem> => ({ kind: "unreachable", path: "E:\\RefLibrary", to: "" })),
  beginMove: vi.fn(async (): Promise<void> => undefined),
  moveProgress: vi.fn(async (): Promise<MoveProgress> => ({
    file: "library.db",
    checking: true,
    done: 2048,
    total: 2048,
  })),
}));

vi.mock("../api", () => ({
  startupProblem: calls.problem,
  startupBeginMove: calls.beginMove,
  startupMoveProgress: calls.moveProgress,
  startupTryAgain: calls.tryAgain,
  startupChoose: calls.choose,
  startupStartNew: calls.startNew,
  startupQuit: calls.quit,
  toApiError: (err: unknown) => ({ code: "internal", message: String(err) }),
}));

/** The window, drawn afresh with nothing asked yet. */
async function opened() {
  const up = await import("../startup");
  up.problem.value = null;
  up.asking.value = null;
  up.stillAway.value = false;
  const { Startup } = await import("./Startup");
  render(<Startup />);
  await screen.findByText("E:\\RefLibrary");
  return up;
}

beforeEach(() => Object.values(calls).forEach((spy) => spy.mockClear()));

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

  it("moves the data folder once, and shows how far it is", async () => {
    calls.problem.mockResolvedValueOnce({ kind: "moving", path: "C:\\Old", to: "D:\\RefData" });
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
});
