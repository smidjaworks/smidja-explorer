// The Batches tab as it is drawn (board 52), over a fake API: "All batches"
// under the latest 8 in the sidebar opens it; month groups by date, a flat
// list by files; a double click opens a batch in the tab the list came from, Ctrl
// Enter in a new tab; a find that matches nothing says so.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { rejection } from "../test/fakeApi";
import { batchOf } from "../test/fakeSources";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const DAY = 24 * 3600 * 1000;
const NEWEST = new Date(2026, 11, 1, 7, 12).getTime();

/** Twenty batches a day apart from 1 Dec 2026 back, Pictures (4) a library folder; the sidebar and the tab drawn. */
async function started() {
  const app = await startedApp(async () => {
    const controls = (await import("../test/fakeApi")).controlsOf(await import("../api"));
    controls.libraryFolder(4);
    controls.sources.batches = Array.from({ length: 20 }, (_, i) =>
      batchOf({ id: i + 1, startMs: NEWEST - i * DAY, files: i + 1, label: i === 2 ? "Armor references" : "" }),
    );
  });
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  const sources = await import("../sources");
  await sources.load();
  const { Sidebar } = await import("./Sidebar");
  const { Batches } = await import("./Batches");
  render(
    <>
      <Sidebar />
      <Batches />
    </>,
  );
  return { ...app, tabs };
}

/** Opens the tab from "All batches" and waits for its rows. */
async function open(): Promise<HTMLElement> {
  const side = within(await screen.findByRole("region", { name: "Batches" }));
  fireEvent.click(side.getByRole("button", { name: /All batches/ }));
  return screen.findByRole("grid", { name: "Batches" });
}

describe("the batches in the sidebar", () => {
  it("are the latest 8, then All batches with the total", async () => {
    await started();
    const side = within(await screen.findByRole("region", { name: "Batches" }));
    const rows = side.getAllByRole("button").filter((b) => b.classList.contains("ap-row"));
    expect(rows).toHaveLength(9);
    expect(rows[8]?.textContent).toBe("All batches20");
  });
});

describe("the Batches tab", () => {
  it("opens from All batches, which is current while it is shown, grouped by month", async () => {
    const { tabs } = await started();
    const table = await open();
    expect(tabs.activeTab()?.kind).toBe("batches");
    expect(screen.getByRole("button", { name: /All batches/ }).getAttribute("aria-current")).toBe("page");
    expect(within(table).getByText("December 2026")).toBeTruthy();
    expect(within(table).getByText("November 2026")).toBeTruthy();
    expect(screen.getByText("20 batches in the library folders")).toBeTruthy();
  });

  it("is a flat list sorted by anything but the date", async () => {
    await started();
    const table = await open();
    fireEvent.click(within(table).getByRole("button", { name: "Files" }));
    // A new order starts the list again at the top: a new table.
    await vi.waitFor(() => expect(screen.queryByText("December 2026")).toBeNull());
    const files = within(screen.getByRole("grid", { name: "Batches" })).getAllByRole("columnheader")[2];
    expect(files?.getAttribute("aria-sort")).toBe("descending");
    expect(files?.className).toContain("is-end");
  });

  it("chooses a batch on a click and opens it in the tab it came from on a double click, staying open behind it", async () => {
    const { tabs } = await started();
    const filtering = await import("../filtering");
    const from = tabs.active.value;
    const table = await open();
    const row = within(table).getByText("Armor references").closest<HTMLElement>("[role='row']");
    if (!row) throw new Error("no row");
    fireEvent.click(row);
    expect(row.getAttribute("aria-selected")).toBe("true");
    expect(filtering.filter.value.batch).not.toBe(3);
    fireEvent.dblClick(row);
    await vi.waitFor(() => expect(filtering.filter.value.batch).toBe(3));
    expect(tabs.active.value).toBe(from);
    expect(tabs.tabs.value.map((t) => t.kind)).toContain("batches");
  });

  it("leaves Enter on a button to the button", async () => {
    await started();
    await open();
    const filtering = await import("../filtering");
    const files = within(screen.getByRole("grid", { name: "Batches" })).getByRole("button", { name: "Files" });
    fireEvent.keyDown(window, { key: "ArrowDown" });
    const untouched = fireEvent.keyDown(files, { key: "Enter" });
    expect(untouched).toBe(true);
    expect(filtering.filter.value.batch).toBe(0);
  });

  it("opens the chosen batch in a new tab with Ctrl Enter", async () => {
    const { tabs } = await started();
    const filtering = await import("../filtering");
    await open();
    const before = tabs.tabs.value.length;
    fireEvent.keyDown(window, { key: "ArrowDown" });
    fireEvent.keyDown(window, { key: "Enter", ctrlKey: true });
    await vi.waitFor(() => expect(filtering.filter.value.batch).toBe(2));
    expect(tabs.tabs.value).toHaveLength(before + 1);
    expect(tabs.activeTab()?.kind).toBe("folder");
  });

  it("filters by When from its picker, a chip in the find that takes it off", async () => {
    const { api } = await started();
    await open();
    fireEvent.click(screen.getByRole("button", { name: "When All" }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "This month" }));
    await vi.waitFor(() =>
      expect(api.batchSummary).toHaveBeenLastCalledWith(expect.objectContaining({ when: "month" })),
    );
    expect(screen.queryByRole("menu")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Show the batches of any time" }));
    await vi.waitFor(() => expect(api.batchSummary).toHaveBeenLastCalledWith(expect.objectContaining({ when: "all" })));
  });

  it("says when the find matches nothing, and clears it", async () => {
    await started();
    await open();
    fireEvent.input(screen.getByRole("textbox", { name: "Find a label, a folder or a site" }), {
      target: { value: "zzz" },
    });
    const none = await screen.findByText('No batch matches "zzz"');
    // The keys stay at the panel's foot: what stands in for the list is in the part that fills it.
    expect(none.closest(".batches__body")?.nextElementSibling).toBe(
      document.querySelector(".batches__panel > .ap-keys"),
    );
    fireEvent.click(screen.getByRole("button", { name: "Clear the find" }));
    await screen.findByRole("grid", { name: "Batches" });
  });
});

describe("a row's small pictures (board 57)", () => {
  /** The tab with batch 1 showing four pictures of its six files, and the viewer drawn. */
  async function withPictures() {
    const app = await startedApp(async () => {
      const controls = (await import("../test/fakeApi")).controlsOf(await import("../api"));
      controls.libraryFolder(4);
      controls.sources.batches = [batchOf({ id: 1, startMs: NEWEST, files: 6, pictures: [201, 202, 203, 204] })];
      controls.sources.batchFiles.set(1, [201, 202, 203, 204, 205, 206]);
    });
    await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
    const tabs = await import("../tabs");
    tabs.start(app.boot.info.value);
    const { Batches } = await import("./Batches");
    const { Viewer } = await import("./Viewer");
    render(
      <>
        <Batches />
        <Viewer />
      </>,
    );
    tabs.openBatches();
    const v = await import("../viewer");
    await screen.findByRole("grid", { name: "Batches" });
    await vi.waitFor(() => expect(document.querySelectorAll(".batches__pictures img")).toHaveLength(4));
    return { ...app, tabs, v };
  }

  it("draws the batch's first four pictures at the end of its row", async () => {
    await withPictures();
    const names = [...document.querySelectorAll(".batches__pictures img")].map((i) => i.getAttribute("alt"));
    expect(names).toEqual(["file_201.png", "file_202.png", "file_203.png", "file_204.png"]);
  });

  it("opens the look-only viewer over the batch's files on a double-click, and a click on a picture opens no batch", async () => {
    const { tabs, v } = await withPictures();
    const tiles = document.querySelectorAll(".batches__pictures .ap-tile");
    const second = tiles[1];
    if (!second) throw new Error("no second picture");
    fireEvent.click(second);
    expect(tabs.batchesShown()).toBe(true);
    fireEvent.dblClick(second);
    await screen.findByText("Look only");
    expect(v.ids()).toEqual([201, 202, 203, 204, 205, 206]);
    expect(v.file()).toBe(202);
    expect(screen.getByRole("button", { name: "Batches" })).toBeTruthy();
    await vi.waitFor(() => {
      fireEvent.keyDown(window, { key: "Escape" }); // once the viewer listens to the keys
      expect(v.isOpen()).toBe(false);
    });
    expect(tabs.batchesShown()).toBe(true);
  });
});

describe("a read of the batches that failed", () => {
  it("shows in the tab with Try again, which reads again (board 75)", async () => {
    const { api } = await started();
    vi.mocked(api.batchSummary).mockRejectedValueOnce(rejection("internal", ""));
    fireEvent.click(
      within(await screen.findByRole("region", { name: "Batches" })).getByRole("button", { name: /All batches/ }),
    );
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("The batches could not be read.");
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await screen.findByRole("grid", { name: "Batches" });
    expect(screen.queryByRole("alert")).toBeNull();
  });
});
