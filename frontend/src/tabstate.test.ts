// A tab's part of the state over a fake API: what a tab that is left keeps,
// and what comes back when it is shown again.

import { describe, expect, it, vi } from "vitest";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("a tab's state", () => {
  it("is nothing open in the default order for a new tab", async () => {
    const { tabstate, sorting } = await startedApp();
    const blank = tabstate.blank();
    expect(blank.location).toBeNull();
    expect(blank.ids).toEqual([]);
    expect(blank.order).toEqual(sorting.defaultOrder());
    expect(blank.ownOrder).toBe(false);
    expect(blank.resume).toBeNull();
  });

  it("keeps the folder, its filter, its order and its place, and puts them back", async () => {
    const { s, tabstate, sorting, filtering, viewmode } = await startedApp();
    sorting.setSort("name");
    filtering.setFilterKind("image");
    await vi.waitFor(() => expect(s.busy.value).toBe(false));
    viewmode.scrolled(240);
    const kept = tabstate.save();
    expect(kept.location?.dir.id).toBe(4);
    expect(kept.top).toBe(240);

    tabstate.load(tabstate.blank());
    expect(s.location.value).toBeNull();
    expect(s.ids.value).toEqual([]);
    expect(filtering.filter.value.kind).toBe("all");
    expect(sorting.ownOrder.value).toBe(false);
    expect(viewmode.startTop.value).toBe(0);

    tabstate.load(kept);
    expect(s.location.value?.dir.id).toBe(4);
    expect(s.ids.value).toEqual(kept.ids);
    expect(filtering.filter.value.kind).toBe("image");
    expect(sorting.order.value).toEqual([{ key: "name", ascending: true }]);
    expect(sorting.ownOrder.value).toBe(true);
    expect(viewmode.startTop.value).toBe(240);
    expect(viewmode.scrolledTo()).toBe(240);
  });

  it("lets go of the rows and of the window's problem when another tab comes", async () => {
    const { tabstate, rows, problem } = await startedApp();
    rows.need([101]);
    await vi.waitFor(() => expect(rows.row(101)).toBeDefined());
    problem.complain(new Error("left behind"));
    const before = rows.generation.value;
    tabstate.load(tabstate.blank());
    expect(rows.row(101)).toBeUndefined();
    expect(problem.problem.value).toBeNull();
    expect(rows.generation.value).toBe(before + 1);
  });

  it("reads the folder again when the tab comes back: it may have changed while hidden", async () => {
    const { s, api, fake, tabstate } = await startedApp();
    const kept = tabstate.save();
    tabstate.load(tabstate.blank());
    fake.addFile(4, 150);
    api.openDir.mockClear();
    tabstate.load(kept);
    await vi.waitFor(() => expect(s.ids.value).toContain(150));
    expect(api.openDir).toHaveBeenCalledWith(4);
  });
});
