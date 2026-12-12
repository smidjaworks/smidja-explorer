// The queue (design board 6) over a fake API: opened from the pill, its
// heading in each state, the worker, and the files that could not be
// processed.

import { act, fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { activityOf, controlsOf, pathOf } from "../test/fakeApi";
import { fakeLayout } from "../test/layout";
import { rejection } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const busy = { pending: 30, running: 2, failed: 0, done: 380, total: 412, paused: false, state: "working" };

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
  (await import("../queuelines")).start();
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
    expect(screen.getByText("Thumbnails and embedded metadata")).toBeTruthy();
    expect(screen.getByText("380 of 412")).toBeTruthy();
    expect(screen.getByText("Working")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Thumbnails 380 of 412" }));
    expect(tabs.tabs.value.filter((t) => t.kind === "queue")).toHaveLength(1);
  });

  it("shows only what needs you while ticked, and says when nothing does (board 137)", async () => {
    const { fake } = await drawn();
    await openFromPill(fake);
    const only = screen.getByRole("checkbox", { name: "Only what needs you" });
    fireEvent.click(only);
    expect(await screen.findByText("Nothing needs you")).toBeTruthy();
    expect(screen.queryByText("Thumbnails and embedded metadata")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Show all of it" }));
    expect(screen.getByText("Thumbnails and embedded metadata")).toBeTruthy();
  });

  /** The sections under the kinds of work, as the page draws them and as the list at the left names them. */
  const order = (): { page: (string | undefined)[]; list: (string | null)[] } => ({
    page: [...document.querySelectorAll<HTMLElement>(".queue__body [data-section]")].map((s) => s.dataset["section"]),
    list: [...document.querySelectorAll(".queue__sections-group:last-child .ap-row__label")].map((r) => r.textContent),
  });

  it("puts what ended, what was processed and the worker at the left, the failed files at the right, read last, the list in the same order (board 95)", async () => {
    const { fake } = await drawn();
    await openFromPill(fake);
    expect(order()).toEqual({
      page: ["activity", "processed", "worker", "failed"],
      list: ["Recent activity", "Processed files", "Image engine and model server", "Could not be processed"],
    });
    expect(document.querySelector(".queue__body")?.lastElementChild?.getAttribute("data-section")).toBe("failed");
  });

  it("stacks the columns on a narrow page with the failed files first, in the list too", async () => {
    const layout = fakeLayout({ width: 900, height: 800 });
    try {
      const { fake } = await drawn();
      await openFromPill(fake);
      await vi.waitFor(() => expect(order().page).toEqual(["failed", "activity", "processed", "worker"]));
      await vi.waitFor(() => expect(order().list[0]).toBe("Could not be processed"));
      act(() => layout.resize({ width: 1400, height: 800 }));
      await vi.waitFor(() => expect(order().page).toEqual(["activity", "processed", "worker", "failed"]));
      await vi.waitFor(() => expect(order().list.at(-1)).toBe("Could not be processed"));
    } finally {
      layout.restore();
    }
  });

  it("leaves no empty left column with Only what needs you, and the worker there once it failed (board 137)", async () => {
    const { fake } = await drawn();
    await openFromPill(fake);
    fake.lines(2, [{ kind: "thumbnail", state: "working", failed: 2 }]);
    fireEvent.click(screen.getByRole("checkbox", { name: "Only what needs you" }));
    await vi.waitFor(() => expect(order().page).toEqual(["failed"]));
    expect(document.querySelector(".queue__side")).toBeNull();
    fake.workerState("failed");
    await vi.waitFor(() => expect(order().page).toEqual(["worker", "failed"]));
  });

  it("pauses and resumes from its heading", async () => {
    const { api, fake } = await drawn();
    await openFromPill(fake);
    const heading = screen.getByRole("heading", { level: 1 }).closest<HTMLElement>(".queue__heading");
    if (!heading) throw new Error("no heading");
    fireEvent.click(within(heading).getByRole("button", { name: "Pause background work" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Pause until I resume" }));
    expect(api.pauseBackground).toHaveBeenCalled();
    await vi.waitFor(() =>
      expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Paused until you resume"),
    );
    fireEvent.click(within(heading).getByRole("button", { name: "Resume all" }));
    expect(api.resumeBackground).toHaveBeenCalled();
  });

  it("says why the app holds or stops the work, with the way out of a stop", async () => {
    const { api, fake } = await drawn();
    await openFromPill(fake);
    const title = (): string => screen.getByRole("heading", { level: 1 }).textContent ?? "";
    fake.governor("game");
    await vi.waitFor(() => expect(title()).toBe("Held: a full-screen program is in front"));
    fake.governor("disk_full");
    await vi.waitFor(() => expect(title()).toBe("Stopped: the data drive is full"));
    expect(screen.getByText(/Free some space on C:/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(api.tryWritesAgain).toHaveBeenCalled();
    fake.workerState("failed");
    await vi.waitFor(() => expect(title()).toBe("Stopped: the image engine crashed too often"));
    fireEvent.click(screen.getByRole("button", { name: "Restart" }));
    expect(api.restartWorker).toHaveBeenCalled();
  });

  it("has nothing to do once the backlog is made", async () => {
    const { fake } = await drawn();
    await openFromPill(fake);
    fake.jobs(2, { pending: 0, running: 0, failed: 0, done: 412, paused: false });
    await vi.waitFor(() =>
      expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Everything is up to date"),
    );
    expect(screen.getByText("Every file was processed.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Pause background work" })).toBeTruthy(); // Pause, also while idle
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
    { file: 401, name: "pose.jpg", dirPath: pathOf(8), dir: 8, kind: "thumbnail", code: "decode_failed", attempts: 0 },
    { file: 301, name: "scan.tif", dirPath: pathOf(7), dir: 7, kind: "thumbnail", code: "timeout", attempts: 3 },
  ];

  it("lists each with its reason in words, and puts them all back with Try these 2 again", async () => {
    const { api, fake } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    expect(await screen.findByText("pose.jpg")).toBeTruthy();
    expect(screen.getByText("The file is damaged")).toBeTruthy();
    expect(screen.getByText("It took too long over this file")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Try these 2 again" }));
    expect(api.retryFailedOf).toHaveBeenCalledWith("all");
    expect(await screen.findByText("Every file was processed.")).toBeTruthy();
  });

  it("sets aside the files that cannot work with Don't try these again, and puts them back (UX I2)", async () => {
    const { api, fake } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    await screen.findByText("pose.jpg");
    fireEvent.click(screen.getByRole("button", { name: "Don't try these again" }));
    expect(api.setAsideFailed).toHaveBeenCalledWith("all");
    await vi.waitFor(() => expect(screen.queryByText("pose.jpg")).toBeNull());
    expect(screen.getByText("scan.tif")).toBeTruthy(); // a timeout may work another time
    expect(screen.queryByRole("button", { name: "Don't try these again" })).toBeNull();
    expect(await screen.findByText(/1 file set aside, not tried again\./)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Try them again" }));
    expect(api.retrySetAside).toHaveBeenCalled();
    await vi.waitFor(() => expect(screen.queryByText(/set aside/)).toBeNull());
  });

  it("says a file without an embedded preview in its own words, not as an unsupported format (board 81)", async () => {
    const { fake } = await drawn();
    fake.fail([
      { file: 402, name: "bare.nef", dirPath: pathOf(8), dir: 8, kind: "thumbnail", code: "no_preview", attempts: 0 },
    ]);
    await openFromPill(fake);
    expect(await screen.findByText("bare.nef")).toBeTruthy();
    expect(screen.getByText("No embedded preview")).toBeTruthy();
    expect(screen.queryByText("This format is not supported")).toBeNull();
  });

  it("heads the list with its count, Retry all and the log folder as on board 68", async () => {
    const { fake } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    await screen.findByText("pose.jpg");
    const heading = screen.getByRole("heading", { level: 2, name: "Could not be processed" });
    expect(heading.parentElement?.querySelector(".ap-heading__count")?.textContent).toBe("2");
    expect(screen.getByRole("button", { name: "Try these 2 again" }).className).toContain("ap-btn--quiet");
    expect(screen.getByRole("button", { name: "Open the log folder" }).className).toContain("ap-btn--plain");
  });

  it("opens the log folder", async () => {
    const { api, fake } = await drawn();
    await openFromPill(fake);
    fireEvent.click(screen.getByRole("button", { name: "Open the log folder" }));
    expect(api.showLog).toHaveBeenCalled();
  });

  it("opens a file in the viewer on a double-click, in a new tab on its folder (board 108, D5)", async () => {
    const { fake, s, tabs } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    const row = (await screen.findByText("pose.jpg")).closest<HTMLElement>("[role=row]");
    if (!row) throw new Error("no row");
    fireEvent.dblClick(row);
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(8));
    expect(tabs.activeTab()?.kind).toBe("folder");
    expect((await import("../viewer")).file()).toBe(401);
  });

  it("shows a file in its folder from its row's menu, with Try again there too (D6)", async () => {
    const { api, fake, s, tabs } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    const row = (await screen.findByText("pose.jpg")).closest<HTMLElement>("[role=row]");
    if (!row) throw new Error("no row");
    fireEvent.contextMenu(row);
    expect(screen.getByRole("menuitem", { name: "Try again" })).toBeTruthy();
    fireEvent.click(screen.getByRole("menuitem", { name: "Show in its folder" }));
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(8));
    expect(tabs.activeTab()?.kind).toBe("folder");
    expect(s.selection.value.cursor).toBe(s.ids.value.indexOf(401));
    expect(api.retryFiles).not.toHaveBeenCalled();
  });

  it("picks several with Ctrl and a click, tries them again from the bar, and picks none with Escape (board 108)", async () => {
    const { api, fake } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    const grid = await screen.findByRole("grid", { name: "Could not be processed" });
    const rowOf = async (name: string): Promise<HTMLElement> => {
      const row = (await within(grid).findByText(name)).closest<HTMLElement>("[role=row]");
      if (!row) throw new Error("no row");
      return row;
    };
    fireEvent.click(await rowOf("pose.jpg"));
    expect(screen.queryByRole("toolbar", { name: "The failed files selected" })).toBeNull();
    fireEvent.click(await rowOf("scan.tif"), { ctrlKey: true });
    const bar = screen.getByRole("toolbar", { name: "The failed files selected" });
    expect(within(bar).getByText("2 of 2 selected")).toBeTruthy();
    fireEvent.keyDown(await rowOf("scan.tif"), { key: "Escape" });
    expect(screen.queryByRole("toolbar", { name: "The failed files selected" })).toBeNull();
    fireEvent.click(await rowOf("pose.jpg"), { ctrlKey: true });
    fireEvent.click(await rowOf("scan.tif"), { ctrlKey: true });
    fireEvent.click(within(screen.getByRole("toolbar")).getByRole("button", { name: "Try these 2 again" }));
    await vi.waitFor(() => expect(api.retryFiles).toHaveBeenCalledTimes(1));
    expect(api.retryFiles.mock.calls[0]?.[0]).toEqual(
      expect.arrayContaining([
        { file: 401, kind: "thumbnail" },
        { file: 301, kind: "thumbnail" },
      ]),
    );
    expect(await screen.findByText("Every file was processed.")).toBeTruthy();
  });

  it("unpicks with Escape wherever the focus is in the tab, and the next Escape closes it (board 113, D7)", async () => {
    const { fake, tabs } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    const grid = await screen.findByRole("grid", { name: "Could not be processed" });
    const rowOf = async (name: string): Promise<HTMLElement> => {
      const row = (await within(grid).findByText(name)).closest<HTMLElement>("[role=row]");
      if (!row) throw new Error("no row");
      return row;
    };
    fireEvent.click(await rowOf("pose.jpg"), { ctrlKey: true });
    fireEvent.click(await rowOf("scan.tif"), { ctrlKey: true });
    screen.getByRole("toolbar", { name: "The failed files selected" });
    fireEvent.keyDown(window, { key: "Escape" });
    expect(screen.queryByRole("toolbar", { name: "The failed files selected" })).toBeNull();
    expect(tabs.queueShown()).toBe(true);
    fireEvent.keyDown(window, { key: "Escape" });
    expect(tabs.queueShown()).toBe(false);
  });

  it("acts on every picked row from the menu of a picked row (board 108)", async () => {
    const { fake } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    const grid = await screen.findByRole("grid", { name: "Could not be processed" });
    const pose = (await within(grid).findByText("pose.jpg")).closest<HTMLElement>("[role=row]");
    const scan = within(grid).getByText("scan.tif").closest<HTMLElement>("[role=row]");
    if (!pose || !scan) throw new Error("no row");
    fireEvent.click(pose);
    fireEvent.click(scan, { shiftKey: true });
    fireEvent.contextMenu(scan);
    expect(screen.getByRole("menuitem", { name: /^Open 2/ })).toBeTruthy();
    expect(screen.getByRole("menuitem", { name: "Show in the browser" })).toBeTruthy();
    expect(screen.getByRole("menuitem", { name: /^Copy paths/ })).toBeTruthy();
    expect(screen.getByRole("menuitem", { name: "Try these 2 again" })).toBeTruthy();
  });

  it("lists them in a grid, the most tries first, and sorts by a press on a header both ways", async () => {
    const { api, fake } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    await screen.findByText("pose.jpg");
    const grid = screen.getByRole("grid", { name: "Could not be processed" });
    const names = (): string[] =>
      within(grid)
        .getAllByRole("row")
        .slice(1)
        .map((r) => within(r).getAllByRole("gridcell")[0]?.textContent ?? "");
    expect(names()).toEqual(["scan.tif", "pose.jpg"]);
    const tries = within(grid).getByRole("columnheader", { name: "Tries" });
    expect(tries.getAttribute("aria-sort")).toBe("descending");
    fireEvent.click(within(grid).getByRole("button", { name: "File" }));
    expect(names()).toEqual(["pose.jpg", "scan.tif"]);
    expect(within(grid).getByRole("columnheader", { name: "File" }).getAttribute("aria-sort")).toBe("ascending");
    await vi.waitFor(() =>
      expect(api.saveList).toHaveBeenLastCalledWith("queue.failures", { sort: "file", desc: false, filters: {} }),
    );
    fireEvent.click(within(grid).getByRole("button", { name: "File" }));
    expect(names()).toEqual(["scan.tif", "pose.jpg"]);
  });

  it("shows a file in its folder on Enter on its row", async () => {
    const { fake, s } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    const row = (await screen.findByText("pose.jpg")).closest<HTMLElement>("[role=row]");
    if (!row) throw new Error("no row");
    fireEvent.keyDown(row, { key: "Enter" });
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(8));
  });
});

describe("every line of background work (board 6)", () => {
  const upkeep = [
    { kind: "search", lastMs: 1 },
    { kind: "cleanup", lastMs: 1 },
    { kind: "check", lastMs: 1, reason: "passed" },
    { kind: "prune", lastMs: 1 },
  ];
  const rows = [
    { file: 401, name: "pose.jpg", dirPath: pathOf(8), dir: 8, kind: "thumbnail", code: "decode_failed", attempts: 0 },
    { file: 302, name: "sheet.png", dirPath: pathOf(7), dir: 7, kind: "sources", code: "timeout", attempts: 1 },
  ];

  it("folds Upkeep while it is up to date and opens it on a press or by itself, and says Started elsewhere has nothing running (boards 94, 110)", async () => {
    const { fake } = await drawn();
    await openFromPill(fake);
    fake.lines(2, [{ kind: "thumbnail", state: "working", done: 1, total: 2 }, ...upkeep]);
    expect(await screen.findByText("Light work, on its own schedule")).toBeTruthy();
    expect(screen.getByText("Nothing running now")).toBeTruthy();
    expect(screen.queryByText("Search index")).toBeNull();
    const kinds = within(screen.getByRole("region", { name: "Background work" }));
    fireEvent.click(kinds.getByRole("button", { name: /^Upkeep/ }));
    expect(await screen.findByText("Search index")).toBeTruthy();
    fireEvent.click(kinds.getByRole("button", { name: /^Upkeep/ }));
    await vi.waitFor(() => expect(screen.queryByText("Search index")).toBeNull());
    fake.lines(3, [
      { kind: "thumbnail", state: "working", done: 1, total: 2 },
      ...upkeep.slice(1),
      { kind: "search", state: "working" },
    ]);
    expect(await screen.findByText("Keeps up with new descriptions and tags")).toBeTruthy();
    expect(screen.getByText("Search index")).toBeTruthy();
  });

  it("opens the failures of one line from its N failed, with the choice of line above the list", async () => {
    const { api, fake } = await drawn();
    fake.fail(rows);
    await openFromPill(fake);
    fake.lines(2, [
      { kind: "thumbnail", state: "working", done: 1, total: 2, failed: 1 },
      { kind: "sources", failed: 1 },
    ]);
    expect(await screen.findByText("sheet.png")).toBeTruthy(); // All shows both
    const panel = screen.getByRole("region", { name: "Background work" });
    const sources = within(panel).getByText("Download sources and sidecar files").parentElement;
    if (!sources) throw new Error("no line");
    fireEvent.click(within(sources).getByRole("button", { name: "1 failed" }));
    await vi.waitFor(() => expect(screen.queryByText("pose.jpg")).toBeNull());
    expect(api.failuresOf).toHaveBeenLastCalledWith("sources", expect.any(Number));
    const choice = screen.getByRole("radiogroup", { name: "Which step's failures" });
    expect(
      within(choice).getByRole("radio", { name: "Download sources and sidecar files 1" }).getAttribute("aria-checked"),
    ).toBe("true");
    fireEvent.click(screen.getByRole("button", { name: "Try 1 file again" }));
    expect(api.retryFailedOf).toHaveBeenCalledWith("sources");
  });

  it("names the work started elsewhere in the heading while the rest is up to date", async () => {
    const { fake } = await drawn();
    await openFromPill(fake);
    fake.jobs(2, { pending: 0, running: 0, failed: 0, done: 412, paused: false });
    fake.lines(3, [
      { kind: "thumbnail", done: 412 },
      { kind: "compare", state: "working", done: 10, total: 40 },
    ]);
    await vi.waitFor(() =>
      expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Working: Comparison of the taggers"),
    );
    expect(screen.getByRole("button", { name: "Open" })).toBeTruthy();
    fake.lines(4, [
      { kind: "thumbnail", done: 412 },
      { kind: "compare", state: "held", reason: "gpu_busy", done: 10, total: 40 },
    ]);
    await vi.waitFor(() => expect(screen.getByRole("heading", { level: 1 }).textContent).not.toMatch(/^Working/));
    const title = screen.getByRole("heading", { level: 1 }).textContent ?? "";
    expect(title).toMatch(/^Held/);
    expect(
      screen.getByText("Comparison of the taggers goes on when the hold ends. Everything else is up to date."),
    ).toBeTruthy();
  });

  it("lists the passes that ended in this run", async () => {
    const { fake } = await drawn();
    await openFromPill(fake);
    expect(screen.getByText("Nothing has finished since the app started.")).toBeTruthy();
    const table = screen.getByRole("table", { name: "Recent activity" });
    expect(
      within(table)
        .getAllByRole("columnheader")
        .map((c) => c.textContent),
    ).toEqual(["Ended", "Work", "What happened"]);
    expect(within(table).queryByRole("button")).toBeNull();
    fake.activity(activityOf({ kind: "lookalike", made: 4 }));
    expect(await screen.findByText("Made again: 4 groups")).toBeTruthy();
    fake.activity(activityOf({ kind: "thumbnail", files: 12, failed: 2 }));
    expect((await screen.findByText("12 files; 2 failed")).className).toBe("ap-lrow__cell--danger");
    fake.activity(activityOf({ kind: "check", result: "stopped", reason: "" }));
    expect((await screen.findByText("Stopped")).className).toBe("ap-lrow__cell--warn");
    expect(screen.getByText("Made again: 4 groups").hasAttribute("class")).toBe(false);
    fake.activity(activityOf({ kind: "check" }));
    expect((await screen.findByText("Passed")).className).toBe("ap-lrow__cell--ok");
    expect(screen.getByText("Look-alike groups")).toBeTruthy();
  });
});

describe("a read of the failed files that failed", () => {
  it("shows in place of their table with Try again, which reads again (board 75)", async () => {
    const { api, fake } = await drawn();
    api.failuresOf.mockRejectedValueOnce(rejection("internal", ""));
    await openFromPill(fake);
    expect((await screen.findByRole("alert")).textContent).toContain("The list of failed files could not be read.");
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByText("Every file was processed.")).toBeTruthy();
    expect(screen.queryByRole("alert")).toBeNull();
  });
});
