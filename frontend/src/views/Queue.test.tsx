// The queue (design board 29) over a fake API: opened from the pill, its
// heading in each state, the worker, and the files that could not be
// processed.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf, pathOf } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const busy = { pending: 30, running: 2, failed: 0, done: 380, paused: false };

/** The strip and the queue, with the tabs, the state and the background work started. */
async function drawn() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  const fake = controlsOf(api);
  fake.reset();
  const s = await import("../state");
  const tabs = await import("../tabs");
  const jobs = await import("../jobs");
  s.start(tabs.start);
  jobs.start();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  const { WindowStrip } = await import("./WindowStrip");
  const { Queue } = await import("./Queue");
  render(
    <>
      <WindowStrip />
      <Queue />
    </>,
  );
  return { api, fake, s, tabs };
}

/** Opens the queue with a click on the pill's words. */
async function openFromPill(fake: Awaited<ReturnType<typeof drawn>>["fake"]): Promise<void> {
  fake.jobs(1, busy);
  fireEvent.click(await screen.findByRole("button", { name: "Thumbnails 380 of 412" }));
  await screen.findByRole("heading", { level: 1 });
}

describe("the queue", () => {
  it("opens in its own tab from the pill's words, and says how far the thumbnails are", async () => {
    const { fake, tabs } = await drawn();
    await openFromPill(fake);
    expect(screen.getByRole("tab", { name: "Queue" })).toBeTruthy();
    expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Making thumbnails");
    expect(screen.getByText("380 of 412")).toBeTruthy();
    expect(screen.getByText("Running")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Thumbnails 380 of 412" }));
    expect(tabs.tabs.value.filter((t) => t.kind === "queue")).toHaveLength(1);
  });

  it("pauses and resumes from its heading", async () => {
    const { api, fake } = await drawn();
    await openFromPill(fake);
    const heading = screen.getByRole("heading", { level: 1 }).parentElement?.parentElement;
    if (!heading) throw new Error("no heading");
    fireEvent.click(within(heading).getByRole("button", { name: "Pause" }));
    expect(api.pauseBackground).toHaveBeenCalled();
    await vi.waitFor(() => expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Paused by you"));
    fireEvent.click(within(heading).getByRole("button", { name: "Resume" }));
    expect(api.resumeBackground).toHaveBeenCalled();
  });

  it("says why the app holds or stops the work, with the way out of a stop", async () => {
    const { api, fake } = await drawn();
    await openFromPill(fake);
    const title = (): string => screen.getByRole("heading", { level: 1 }).textContent ?? "";
    fake.governor("game");
    await vi.waitFor(() => expect(title()).toBe("Paused: a game is running"));
    fake.governor("disk_full");
    await vi.waitFor(() => expect(title()).toBe("Stopped: the data drive is full"));
    expect(screen.getByText(/Free some space on C:/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(api.tryWritesAgain).toHaveBeenCalled();
    fake.workerState("failed");
    await vi.waitFor(() => expect(title()).toBe("Worker not running"));
    fireEvent.click(screen.getByRole("button", { name: "Restart" }));
    expect(api.restartWorker).toHaveBeenCalled();
  });

  it("has nothing to do once the backlog is made", async () => {
    const { fake } = await drawn();
    await openFromPill(fake);
    fake.jobs(2, { pending: 0, running: 0, failed: 0, done: 412, paused: false });
    await vi.waitFor(() => expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Nothing to do"));
    expect(screen.getByText("Every file was processed.")).toBeTruthy();
  });

  it("shows the worker's restarts and priority", async () => {
    const { fake } = await drawn();
    await openFromPill(fake);
    expect(screen.getByText("Ready")).toBeTruthy();
    expect(screen.getByText("0 times")).toBeTruthy();
    expect(screen.getByText("Below normal, so other programs come first")).toBeTruthy();
  });
});

describe("the files that could not be processed", () => {
  const rows = [
    { file: 401, name: "pose.jpg", dir: pathOf(8), dirId: 8, kind: "thumbnail", code: "decode_failed", attempts: 0 },
    { file: 301, name: "scan.tif", dir: pathOf(7), dirId: 7, kind: "thumbnail", code: "timeout", attempts: 3 },
  ];

  it("lists each with its reason in words, and puts them all back with Retry all", async () => {
    const { api, fake } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    expect(await screen.findByText("pose.jpg")).toBeTruthy();
    expect(screen.getByText("The file is damaged")).toBeTruthy();
    expect(screen.getByText("It took too long over this file")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Retry all" }));
    expect(api.retryFailed).toHaveBeenCalled();
    expect(await screen.findByText("Every file was processed.")).toBeTruthy();
  });

  it("opens the log folder", async () => {
    const { api, fake } = await drawn();
    await openFromPill(fake);
    fireEvent.click(screen.getByRole("button", { name: "Open the log folder" }));
    expect(api.showLog).toHaveBeenCalled();
  });

  it("shows a file in its folder on a double-click, in a new tab", async () => {
    const { fake, s, tabs } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    const row = (await screen.findByText("pose.jpg")).closest("tr");
    if (!row) throw new Error("no row");
    fireEvent.dblClick(row);
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(8));
    expect(tabs.activeTab()?.kind).toBe("folder");
    expect(s.selection.value.cursor).toBe(s.ids.value.indexOf(401));
    expect(screen.queryByRole("heading", { level: 1 })).toBeNull();
  });
});
