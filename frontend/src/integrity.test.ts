// The health of library.db while the app runs: the toasts after a start
// that dealt with a damaged file, the full check and its progress, and the
// pure readings of the last check (board 44).

import { beforeEach, describe, expect, it, vi } from "vitest";
import type { LibraryCheck, LibraryHealth } from "./api";

const healthy: LibraryHealth = {
  damaged: false,
  problem: "",
  checkedMs: 0,
  checkKind: "",
  checkOk: false,
  running: false,
  done: 0,
  total: 0,
  restoredMs: 0,
  restoreDroppedMs: 0,
  thumbsRemade: false,
  vectorsRemade: false,
};

const calls = vi.hoisted(() => ({
  health: vi.fn(async (): Promise<LibraryHealth> => {
    throw new Error("set in each test");
  }),
  check: vi.fn(async (): Promise<void> => undefined),
}));

vi.mock("./api", async () => ({
  libraryHealth: calls.health,
  checkLibrary: calls.check,
  toApiError: (err: unknown) => ({ code: "internal", message: String(err) }),
  failInto: (await import("./apiError")).failInto,
}));

beforeEach(() => Object.values(calls).forEach((spy) => spy.mockReset()));

describe("the health of the library", () => {
  it("says once that the start used the copy, or made the thumbnails again", async () => {
    const integrity = await import("./integrity");
    const notice = await import("./notice");
    calls.health.mockResolvedValue({ ...healthy, restoredMs: 1000 });
    await integrity.announce();
    expect(notice.notice.value).toEqual({ kind: "restored", atMs: 1000 });
    calls.health.mockResolvedValue({ ...healthy, restoreDroppedMs: 2000 });
    await integrity.announce();
    expect(notice.notice.value).toEqual({ kind: "restoreDropped", atMs: 2000 });
    calls.health.mockResolvedValue({ ...healthy, thumbsRemade: true });
    await integrity.announce();
    expect(notice.notice.value).toEqual({ kind: "thumbsRemade" });
    calls.health.mockResolvedValue({ ...healthy, vectorsRemade: true });
    await integrity.announce();
    expect(notice.notice.value).toEqual({ kind: "vectorsRemade" });
  });

  it("starts the full check and follows it until it ends", async () => {
    vi.useFakeTimers();
    const integrity = await import("./integrity");
    calls.health.mockResolvedValue({ ...healthy, running: true, done: 1, total: 4 });
    await integrity.checkNow();
    expect(calls.check).toHaveBeenCalledTimes(1);
    expect(integrity.share(integrity.health.value ?? healthy)).toBe(0.25);
    calls.health.mockResolvedValue({ ...healthy, checkedMs: 5, checkKind: "full", checkOk: true });
    await vi.advanceTimersByTimeAsync(integrity.CHECK_POLL_MS);
    expect(integrity.health.value?.running).toBe(false);
    const asked = calls.health.mock.calls.length;
    await vi.advanceTimersByTimeAsync(integrity.CHECK_POLL_MS * 3);
    expect(calls.health.mock.calls.length).toBe(asked);
    vi.useRealTimers();
  });

  it("says why the check could not start", async () => {
    const integrity = await import("./integrity");
    calls.check.mockRejectedValueOnce(new Error("not now"));
    await integrity.checkNow();
    expect(integrity.failed.value?.message).toMatch(/not now/);
  });

  it("reads the last check", async () => {
    const { lastCheck } = await import("./integrity");
    expect(lastCheck(healthy)).toEqual({ kind: "never" });
    expect(lastCheck({ ...healthy, checkedMs: 9, checkKind: "quick", checkOk: true })).toEqual({
      kind: "ok",
      check: "quick",
      atMs: 9,
    });
    expect(lastCheck({ ...healthy, checkedMs: 9, checkKind: "full", checkOk: true, damaged: true }).kind).toBe(
      "damaged",
    );
  });
});

describe("the choices for a damaged file", () => {
  const damaged: LibraryCheck = {
    reason: "unclean",
    version: "0.1.0",
    state: "damaged",
    path: "C:\\Data\\library.db",
    done: 0,
    total: 10,
    problem: "page 3",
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
  };

  it("puts the copy first when there is one, else a new library", async () => {
    const { choicesFor } = await import("./startup");
    expect(choicesFor(damaged)).toEqual({ first: "fresh", fromExport: false, canOpen: true });
    expect(choicesFor({ ...damaged, copyPath: "x.bak", exportPath: "e.jsonl", canOpen: false })).toEqual({
      first: "copy",
      fromExport: true,
      canOpen: false,
    });
  });

  it("measures the check and names the file", async () => {
    const { checkPercent } = await import("./startup");
    expect(checkPercent(null)).toBe(0);
    expect(checkPercent({ ...damaged, state: "checking", done: 5 })).toBe(50);
    expect(checkPercent({ ...damaged, state: "checking", done: 50 })).toBe(100);
    expect(checkPercent({ ...damaged, state: "passed" })).toBe(100);
  });
});
