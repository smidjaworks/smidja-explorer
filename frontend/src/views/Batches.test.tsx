// The Batches tab as it is drawn (board 52), over a fake API: "All batches"
// under the latest 8 in the sidebar opens it; month groups by date, a flat
// list by files; a click opens a batch in the tab the list came from, Ctrl
// Enter in a new tab; a find that matches nothing says so.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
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
  await vi.waitFor(() => expect(app.s.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  tabs.start(app.s.info.value);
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
  return screen.findByRole("table", { name: "Batches" });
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
    await vi.waitFor(() => expect(within(table).queryByText("December 2026")).toBeNull());
    expect(within(table).getAllByRole("columnheader")[2]?.getAttribute("aria-sort")).toBe("descending");
  });

  it("opens a batch in the tab it came from on a click, and stays open behind it", async () => {
    const { s, tabs } = await started();
    const from = tabs.active.value;
    const table = await open();
    fireEvent.click(within(table).getByLabelText("Armor references"));
    await vi.waitFor(() => expect(s.filter.value.batch).toBe(3));
    expect(tabs.active.value).toBe(from);
    expect(tabs.tabs.value.map((t) => t.kind)).toContain("batches");
  });

  it("opens the chosen batch in a new tab with Ctrl Enter", async () => {
    const { s, tabs } = await started();
    await open();
    const before = tabs.tabs.value.length;
    fireEvent.keyDown(window, { key: "ArrowDown" });
    fireEvent.keyDown(window, { key: "Enter", ctrlKey: true });
    await vi.waitFor(() => expect(s.filter.value.batch).toBe(2));
    expect(tabs.tabs.value).toHaveLength(before + 1);
    expect(tabs.activeTab()?.kind).toBe("folder");
  });

  it("filters by When from its picker, a chip in the find that takes it off", async () => {
    const { api } = await started();
    await open();
    fireEvent.click(screen.getByRole("button", { name: "When All" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "This month" }));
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
    expect(await screen.findByText('No batch matches "zzz"')).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Clear the find" }));
    await screen.findByRole("table", { name: "Batches" });
  });
});
