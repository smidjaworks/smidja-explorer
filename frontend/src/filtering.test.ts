// The filter of the open folder over a fake API: the typed name, the kind,
// the tags, a site or a batch, and what another folder keeps of them.

import { beforeEach, describe, expect, it, vi } from "vitest";
import { none } from "./filter";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the filter of a folder", () => {
  // The clock runs on its own, and a test moves it past the wait for the typing to stop.
  beforeEach(() => void vi.useFakeTimers({ shouldAdvanceTime: true }));

  it("narrows the files and the folders by a part of the name, without reading the folder again", async () => {
    const { s, api, filtering } = await startedApp();
    const opened = api.openDir.mock.calls.length + api.openPath.mock.calls.length;
    filtering.setFilterText("102");
    await vi.advanceTimersByTimeAsync(filtering.FILTER_MS);
    await vi.waitFor(() => expect(s.ids.value).toEqual([102]));
    expect(s.dirs()).toEqual([]);
    expect(api.openDir.mock.calls.length + api.openPath.mock.calls.length).toBe(opened);
    filtering.setFilterText("ART");
    expect(s.dirs().map((d) => d.name)).toEqual(["Art"]);
    await vi.advanceTimersByTimeAsync(filtering.FILTER_MS);
    await vi.waitFor(() => expect(s.ids.value).toEqual([]));
  });

  it("waits for the typing to stop before it asks", async () => {
    const { s, api, filtering } = await startedApp();
    const asked = api.filesIn.mock.calls.length;
    filtering.setFilterText("1");
    filtering.setFilterText("10");
    filtering.setFilterText("103");
    await vi.advanceTimersByTimeAsync(filtering.FILTER_MS);
    await vi.waitFor(() => expect(s.ids.value).toEqual([103]));
    expect(api.filesIn.mock.calls.length).toBe(asked + 1);
  });

  it("narrows by kind", async () => {
    const { s, filtering } = await startedApp();
    filtering.setFilterKind("other");
    await vi.waitFor(() => expect(s.ids.value).toEqual([]));
    expect(s.dirs().length).toBe(2);
    await s.openDir(7);
    expect(s.ids.value).toEqual([301]);
    filtering.setFilterKind("image");
    await vi.waitFor(() => expect(s.ids.value).toEqual([]));
  });

  it("drops the name when another folder is opened, and gives each folder the kind picked in it", async () => {
    const { s, api, filtering } = await startedApp();
    filtering.setFilterKind("media");
    filtering.setFilterText("102");
    await vi.advanceTimersByTimeAsync(filtering.FILTER_MS);
    await vi.waitFor(() => expect(s.ids.value).toEqual([102]));
    expect(api.setShows).toHaveBeenLastCalledWith(4, "media");
    await s.openDir(5);
    expect(filtering.filter.value).toEqual({ ...none, kind: "all" });
    expect(s.ids.value.length).toBe(60);
    await s.openDir(4);
    expect(filtering.filter.value).toEqual({ ...none, kind: "media" });
    expect(s.ids.value.length).toBe(3);
    filtering.setFilterKind("all");
    expect(api.setShows).toHaveBeenLastCalledWith(4, "");
  });

  it("shows only the files with the tags chosen, and drops them when another folder is opened", async () => {
    const { s, api, filtering } = await startedApp();
    await api.addNewTag([102, 103], "dusk");
    await api.addNewTag([103], "pose");
    filtering.toggleTagFilter(1);
    await vi.waitFor(() => expect(s.ids.value).toEqual([103, 102]));
    filtering.toggleTagFilter(2);
    await vi.waitFor(() => expect(s.ids.value).toEqual([103]));
    filtering.toggleTagFilter(1);
    await vi.waitFor(() => expect(s.ids.value).toEqual([103]));
    expect(filtering.filter.value.tags).toEqual([2]);
    await s.openDir(5);
    expect(filtering.filter.value.tags).toEqual([]);
    expect(s.ids.value.length).toBe(60);
  });

  it("lists a site or a batch across the library, without subfolders, and drops it when another folder is opened", async () => {
    const { s, api, fake, filtering } = await startedApp();
    fake.libraryFolder(4);
    await s.openDir(4);
    filtering.toggleBatchFilter(7);
    await vi.waitFor(() => expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ batch: 7 })));
    expect(s.dirs()).toEqual([]);
    filtering.toggleSiteFilter("-");
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ batch: 0, site: "-" })),
    );
    filtering.showBatch(7);
    expect(filtering.filter.value.site).toBe("");
    expect(filtering.filter.value.batch).toBe(7);
    filtering.toggleBatchFilter(7);
    expect(filtering.filter.value.batch).toBe(0);
    await s.openDir(5);
    expect(filtering.filter.value.site).toBe("");
    expect(s.dirs().map((d) => d.name)).toEqual(["Poses"]);
  });

  it("keeps the name through a refresh, and shows everything when cleared", async () => {
    const { s, filtering } = await startedApp();
    filtering.setFilterText("102");
    await vi.advanceTimersByTimeAsync(filtering.FILTER_MS);
    await vi.waitFor(() => expect(s.ids.value).toEqual([102]));
    s.refresh();
    await vi.waitFor(() => expect(s.busy.value).toBe(false));
    expect(s.ids.value).toEqual([102]);
    filtering.clearFilter();
    await vi.waitFor(() => expect(s.ids.value.length).toBe(3));
    expect(s.dirs().length).toBe(2);
  });
});
