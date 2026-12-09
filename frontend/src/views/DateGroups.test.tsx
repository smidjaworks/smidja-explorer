// The date groups of board 30, over a fake API: Pictures is open (the
// folders Art and Empty, then the files 103, 102 and 101, newest first),
// with 103 and 102 added today and 101 in 2020.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { FileList, Listing } from "../api";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";
import { chooseIn, isChecked, menuLine, openMenu } from "../test/toolbar";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const today = Date.now();
const longAgo = new Date(2020, 5, 1).getTime();

/** The app with the dates above in place of the fake's, while the first key is a date. */
async function started() {
  const { api, s } = await startedApp(async (a) => {
    const fake = vi.mocked(a).filesIn.getMockImplementation();
    vi.mocked(a).filesIn.mockImplementation(async (dir: number, listing: Listing): Promise<FileList> => {
      const got = (await fake?.(dir, listing)) ?? { ids: [], times: [], search: a.notSearched, fit: [], fitBy: [] };
      const times = got.times.length ? got.ids.map((id) => (id === 101 ? longAgo : today)) : [];
      return { ids: got.ids, times, search: got.search, fit: got.fit, fitBy: got.fitBy };
    });
  });
  const { Folder } = await import("./Folder");
  const { Toolbar } = await import("./Toolbar");
  const view = render(
    <>
      <Toolbar />
      <Folder />
    </>,
  );
  await screen.findByRole("button", { name: /^Today/ });
  return { api, s, view };
}

const header = (name: RegExp): HTMLElement => screen.getByRole("button", { name });

describe("date groups", () => {
  it("head each group with its name and count, the folders above them, and no Files heading", async () => {
    const { view } = await started();
    expect(header(/^Today/).textContent).toBe("Today2");
    expect(header(/^2020/).textContent).toBe("20201");
    expect(screen.queryByText("Files")).toBeNull();
    expect(screen.getByText("Folders")).toBeTruthy();
    expect(view.container.querySelectorAll(".ap-vgrid__heading--sticky")).toHaveLength(2);
  });

  it("keep their dates when files leave the folder", async () => {
    const { s } = await started();
    const old = await import("../grouping");
    const before = s.ids.value;
    const gone = before.find((id) => id !== 101) ?? 0;
    s.removed([gone]);
    expect(s.ids.value).toEqual(before.filter((id) => id !== gone));
    expect(s.times.value).toHaveLength(s.ids.value.length);
    const groups = old.groups.value ?? [];
    expect(groups.map((g) => g.files)).toEqual([s.ids.value.filter((id) => id !== 101), [101]]);
    await vi.waitFor(() => expect(header(/^Today/).textContent).toBe("Today1"));
    expect(header(/^2020/).textContent).toBe("20201");
  });

  it("select a group's files on a click on its header, and add them with Ctrl", async () => {
    const { s } = await started();
    fireEvent.click(header(/^2020/));
    expect(s.selection.value.ranges).toEqual([{ from: 4, to: 4 }]);
    fireEvent.click(header(/^Today/), { ctrlKey: true });
    expect(s.selection.value.ranges).toEqual([{ from: 2, to: 4 }]);
    fireEvent.click(header(/^Today/));
    expect(s.selection.value.ranges).toEqual([{ from: 2, to: 3 }]);
  });

  it("move the cursor to the first file of the next and the previous group with Ctrl+Down and Ctrl+Up", async () => {
    const { s } = await started();
    const { run } = await import("../actions");
    run("groupNext");
    expect(s.selection.value.cursor).toBe(2); // from no file: the first group
    run("groupNext");
    expect(s.selection.value.cursor).toBe(4);
    run("groupNext");
    expect(s.selection.value.cursor).toBe(4); // no group after the last
    run("groupPrevious");
    expect(s.selection.value.cursor).toBe(2);
    expect(s.selection.value.ranges).toEqual([]); // the cursor moves; nothing is selected
  });

  it("keep Ctrl+Up and Ctrl+Down in the grid for the groups; Ctrl and Right moves the cursor, Ctrl+Space selects (board 113)", async () => {
    const { s, view } = await started();
    const grid = view.container.querySelector<HTMLElement>(".ap-vgrid");
    if (!grid) throw new Error("no grid");
    fireEvent.keyDown(grid, { key: "ArrowDown", ctrlKey: true });
    expect(s.selection.value.cursor).toBe(2); // the first group's first file
    fireEvent.keyDown(grid, { key: "ArrowRight", ctrlKey: true });
    expect(s.selection.value.cursor).toBe(3);
    expect(s.selection.value.ranges).toEqual([]);
    fireEvent.keyDown(grid, { key: " ", ctrlKey: true });
    expect(s.selection.value.ranges).toEqual([{ from: 3, to: 3 }]);
    fireEvent.keyDown(grid, { key: " ", ctrlKey: true });
    expect(s.selection.value.ranges).toEqual([]);
  });

  it("go with a sort by name, and the switch of View options is muted with them", async () => {
    await started();
    const sorting = await import("../sorting");
    const groupsLine = async (): Promise<HTMLElement> => menuLine(await openMenu("View options"), "Group by date");
    expect(await groupsLine()).toHaveProperty("disabled", false);
    fireEvent.keyDown(screen.getByRole("menu"), { key: "Escape" });
    sorting.setSort("name");
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: /^Today/ })).toBeNull());
    expect(await groupsLine()).toHaveProperty("disabled", true);
    expect(screen.getByText("Files")).toBeTruthy();
  });

  it("go when the switch is turned off, which is stored for every folder", async () => {
    const { api } = await started();
    expect(await isChecked("View options", "Group by date")).toBe(true);
    await chooseIn("View options", "Group by date");
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: /^Today/ })).toBeNull());
    expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ dateGroups: false }));
    expect(await isChecked("View options", "Group by date")).toBe(false);
  });

  it("stand as rows between the files in the details view", async () => {
    await started();
    const viewmode = await import("../viewmode");
    viewmode.setView("details");
    const table = await screen.findByRole("grid");
    await vi.waitFor(() => expect(within(table).getAllByRole("row").length).toBeGreaterThan(2));
    const today = within(table).getByRole("button", { name: /^Today/ });
    expect(today.closest("[role=row]")?.classList.contains("group-row")).toBe(true);
  });
});
