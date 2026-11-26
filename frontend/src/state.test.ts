// The state of the browser over a fake API: navigation and its history, the
// scroll position kept per visit, the folder states, the view per folder,
// and the folder tree that follows the open folder.

import { afterEach, describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";
import { canGoBack, canGoForward } from "./history";
import { only } from "./selection";
import type { SortBy } from "./api";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** A state that has seen nothing yet, over a disk nobody has touched. */
async function fresh() {
  const { api, fake } = await freshApi();
  const s = await import("./state");
  const tree = await import("./treeState");
  return { fake, api, s, tree };
}

/** The state after the app has started and opened its first folder. */
async function started() {
  const all = await fresh();
  all.s.start();
  await vi.waitFor(() => expect(all.s.location.value?.dir.id).toBe(4));
  return all;
}

afterEach(() => vi.useRealTimers());

describe("starting", () => {
  it("opens the first standard folder and lists its files", async () => {
    const { s } = await started();
    expect(s.location.value?.dir.name).toBe("Pictures");
    expect(s.ids.value).toEqual([103, 102, 101]);
    expect(s.dirs().map((d) => d.name)).toEqual(["Art", "Empty"]);
    expect(s.roots().map((d) => d.name)).toEqual(["Pictures", "Downloads", "C:", "D:"]);
    expect(s.busy.value).toBe(false);
  });

  it("has one entry in the history and nowhere to go back to", async () => {
    const { s } = await started();
    expect(s.history.value.entries).toEqual([{ dir: 4, top: 0 }]);
    expect(canGoBack(s.history.value)).toBe(false);
  });
});

describe("navigation", () => {
  it("adds every folder opened to the history, whichever way it was opened", async () => {
    const { s } = await started();
    await s.openDir(5);
    await s.openPath("C:\\Users\\me\\Downloads");
    expect(s.history.value.entries.map((v) => v.dir)).toEqual([4, 5, 7]);
    expect(s.location.value?.dir.id).toBe(7);
  });

  it("goes back and forward through the history without adding to it", async () => {
    const { s } = await started();
    await s.openDir(5);
    await s.openDir(8);
    s.goBack();
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(5));
    expect([canGoBack(s.history.value), canGoForward(s.history.value)]).toEqual([true, true]);
    s.goBack();
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
    s.goForward();
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(5));
    expect(s.history.value.entries.map((v) => v.dir)).toEqual([4, 5, 8]);
  });

  it("does nothing when there is nowhere to go back or forward to", async () => {
    const { s, api } = await started();
    api.openDir.mockClear();
    s.goBack();
    s.goForward();
    expect(api.openDir).not.toHaveBeenCalled();
  });

  it("forgets what was ahead when a new folder is opened after going back", async () => {
    const { s } = await started();
    await s.openDir(5);
    s.goBack();
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
    await s.openDir(7);
    expect(s.history.value.entries.map((v) => v.dir)).toEqual([4, 7]);
    expect(canGoForward(s.history.value)).toBe(false);
  });

  it("does not add the folder that is already open a second time", async () => {
    const { s } = await started();
    await s.openDir(4);
    expect(s.history.value.entries).toHaveLength(1);
  });

  it("goes up to the parent folder, and nowhere from a drive", async () => {
    const { s, api } = await started();
    s.goUp();
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(3));
    await s.openDir(1);
    api.openDir.mockClear();
    s.goUp();
    expect(api.openDir).not.toHaveBeenCalled();
  });

  it("lets a newer open win over an older one that answers late", async () => {
    const { s, fake } = await started();
    const release = fake.hold(5);
    const slow = s.openDir(5);
    await s.openDir(7);
    release();
    await slow;
    expect(s.location.value?.dir.id).toBe(7);
    expect(s.history.value.entries.map((v) => v.dir)).toEqual([4, 7]);
    expect(s.busy.value).toBe(false);
  });
});

describe("the scroll position", () => {
  it("starts a newly opened folder at its top", async () => {
    const { s } = await started();
    s.scrolled(900);
    await s.openDir(5);
    expect(s.startTop.value).toBe(0);
  });

  it("is where it was left when going back, and again when going forward", async () => {
    const { s } = await started();
    s.scrolled(900);
    await s.openDir(5);
    s.scrolled(4200);
    s.goBack();
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
    expect(s.startTop.value).toBe(900);
    s.goForward();
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(5));
    expect(s.startTop.value).toBe(4200);
  });

  it("is kept when the folder is read again", async () => {
    const { s } = await started();
    await s.openDir(5);
    const list = s.generation.value;
    s.scrolled(700);
    s.refresh();
    await vi.waitFor(() => expect(s.generation.value).toBe(list + 1));
    expect(s.startTop.value).toBe(700);
    expect(s.history.value.entries).toHaveLength(2);
  });

  it("goes back to the top when the order changes", async () => {
    const { s } = await started();
    await s.openDir(5);
    s.scrolled(700);
    s.setSort("name");
    await vi.waitFor(() => expect(s.ids.value[0]).toBe(201));
    expect(s.startTop.value).toBe(0);
    expect(s.location.value?.dir.id).toBe(5);
  });
});

describe("a folder that cannot be shown", () => {
  it("is a failure with its reason, and leaves the open folder and the history alone", async () => {
    const { s } = await started();
    await s.openPath("C:\\nope");
    expect(s.failure.value).toMatchObject({ reason: "folder_missing", values: { path: "C:\\nope" } });
    expect(s.problem.value).toBeNull();
    expect(s.location.value?.dir.id).toBe(4);
    expect(s.history.value.entries).toHaveLength(1);
  });

  it("is a failure when Windows refuses it", async () => {
    const { s, fake } = await started();
    fake.broken.set(6, "folder_unreadable");
    await s.openDir(6);
    expect(s.failure.value?.reason).toBe("folder_unreadable");
    expect(s.failure.value?.values?.["path"]).toBe("C:\\Users\\me\\Pictures\\Empty");
  });

  it("clears when a folder opens after it", async () => {
    const { s } = await started();
    await s.openPath("C:\\nope");
    await s.openDir(5);
    expect(s.failure.value).toBeNull();
    expect(s.location.value?.dir.id).toBe(5);
  });

  it("can be tried again", async () => {
    const { s, fake } = await started();
    fake.broken.set(6, "folder_unreadable");
    await s.openDir(6);
    fake.broken.clear();
    s.retry();
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(6));
    expect(s.failure.value).toBeNull();
    expect(s.history.value.entries.map((v) => v.dir)).toEqual([4, 6]);
  });

  it("does not step the history when going back fails", async () => {
    const { s, fake } = await started();
    await s.openDir(5);
    fake.broken.set(4, "folder_missing");
    s.goBack();
    await vi.waitFor(() => expect(s.failure.value?.reason).toBe("folder_missing"));
    expect(s.history.value.at).toBe(1);
    expect(s.location.value?.dir.id).toBe(5);
  });

  it("shows any other error as the problem, not in place of the folder", async () => {
    const { s, fake } = await started();
    fake.broken.set(5, "drives_failed");
    await s.openDir(5);
    expect(s.failure.value).toBeNull();
    expect(s.problem.value?.reason).toBe("drives_failed");
    expect(s.location.value?.dir.id).toBe(4);
  });
});

describe("the loading state", () => {
  it("shows only when a folder takes long to read", async () => {
    const { s, fake } = await started();
    vi.useFakeTimers();
    const release = fake.hold(5);
    const opening = s.openDir(5);
    expect([s.busy.value, s.loading.value]).toEqual([true, false]);
    await vi.advanceTimersByTimeAsync(s.SLOW_MS - 1);
    expect(s.loading.value).toBe(false);
    await vi.advanceTimersByTimeAsync(1);
    expect(s.loading.value).toBe(true);
    release();
    await opening;
    expect([s.busy.value, s.loading.value]).toEqual([false, false]);
  });

  it("never shows for a folder that answers at once", async () => {
    const { s } = await started();
    vi.useFakeTimers();
    await s.openDir(5);
    await vi.advanceTimersByTimeAsync(s.SLOW_MS * 2);
    expect(s.loading.value).toBe(false);
  });
});

describe("the list of a folder", () => {
  it("drops the selection when the list is replaced", async () => {
    const { s } = await started();
    s.selection.value = only(1);
    await s.openDir(5);
    expect(s.selection.value.ranges).toEqual([]);
    expect(s.selection.value.cursor).toBe(-1);
  });

  it("fetches the rows asked for once, and drops them with the list", async () => {
    const { s, api } = await started();
    s.need([101, 102]);
    s.need([102, 103]);
    await vi.waitFor(() => expect(s.row(103)?.name).toBe("file_103.png"));
    expect(api.rows.mock.calls).toEqual([[[101, 102]], [[103]]]);
    await s.openDir(5);
    expect(s.row(101)).toBeUndefined();
  });

  it("turns the order around when the chosen sort key is chosen again", async () => {
    const { s, api } = await started();
    s.setSort("name");
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(
        4,
        expect.objectContaining({ order: [{ key: "name", ascending: true }] }),
      ),
    );
    s.setSort("name");
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(
        4,
        expect.objectContaining({ order: [{ key: "name", ascending: false }] }),
      ),
    );
    s.setSort("size");
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(
        4,
        expect.objectContaining({ order: [{ key: "size", ascending: false }] }),
      ),
    );
  });
});

describe("the filter of a folder", () => {
  it("narrows the files and the folders by a part of the name, without reading the folder again", async () => {
    const { s, api } = await started();
    const opened = api.openDir.mock.calls.length + api.openPath.mock.calls.length;
    s.setFilterText("102");
    await vi.waitFor(() => expect(s.ids.value).toEqual([102]));
    expect(s.dirs()).toEqual([]);
    expect(api.openDir.mock.calls.length + api.openPath.mock.calls.length).toBe(opened);
    s.setFilterText("ART");
    expect(s.dirs().map((d) => d.name)).toEqual(["Art"]);
    await vi.waitFor(() => expect(s.ids.value).toEqual([]));
  });

  it("waits for the typing to stop before it asks", async () => {
    const { s, api } = await started();
    const asked = api.filesIn.mock.calls.length;
    s.setFilterText("1");
    s.setFilterText("10");
    s.setFilterText("103");
    await vi.waitFor(() => expect(s.ids.value).toEqual([103]));
    expect(api.filesIn.mock.calls.length).toBe(asked + 1);
  });

  it("narrows by kind", async () => {
    const { s } = await started();
    s.setFilterKind("other");
    await vi.waitFor(() => expect(s.ids.value).toEqual([]));
    expect(s.dirs().length).toBe(2);
    await s.openDir(7);
    expect(s.ids.value).toEqual([301]);
    s.setFilterKind("image");
    await vi.waitFor(() => expect(s.ids.value).toEqual([]));
  });

  it("drops the name when another folder is opened, and gives each folder the kind picked in it", async () => {
    const { s, api } = await started();
    s.setFilterKind("media");
    s.setFilterText("102");
    await vi.waitFor(() => expect(s.ids.value).toEqual([102]));
    expect(api.setShows).toHaveBeenLastCalledWith(4, "media");
    await s.openDir(5);
    expect(s.filter.value).toEqual({ text: "", kind: "all", tags: [], site: "", batch: 0 });
    expect(s.ids.value.length).toBe(60);
    await s.openDir(4);
    expect(s.filter.value).toEqual({ text: "", kind: "media", tags: [], site: "", batch: 0 });
    expect(s.ids.value.length).toBe(3);
    s.setFilterKind("all");
    expect(api.setShows).toHaveBeenLastCalledWith(4, "");
  });

  it("shows only the files with the tags chosen, and drops them when another folder is opened", async () => {
    const { s, api } = await started();
    await api.addNewTag([102, 103], "dusk");
    await api.addNewTag([103], "pose");
    s.toggleTagFilter(1);
    await vi.waitFor(() => expect(s.ids.value).toEqual([103, 102]));
    s.toggleTagFilter(2);
    await vi.waitFor(() => expect(s.ids.value).toEqual([103]));
    s.toggleTagFilter(1);
    await vi.waitFor(() => expect(s.ids.value).toEqual([103]));
    expect(s.filter.value.tags).toEqual([2]);
    await s.openDir(5);
    expect(s.filter.value.tags).toEqual([]);
    expect(s.ids.value.length).toBe(60);
  });

  it("lists a site or a batch across the library, without subfolders, and drops it when another folder is opened", async () => {
    const { s, api, fake } = await started();
    fake.libraryFolder(4);
    await s.openDir(4);
    s.toggleBatchFilter(7);
    await vi.waitFor(() => expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ batch: 7 })));
    expect(s.dirs()).toEqual([]);
    s.toggleSiteFilter("-");
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ batch: 0, site: "-" })),
    );
    s.showBatch(7);
    expect(s.filter.value.site).toBe("");
    expect(s.filter.value.batch).toBe(7);
    s.toggleBatchFilter(7);
    expect(s.filter.value.batch).toBe(0);
    await s.openDir(5);
    expect(s.filter.value.site).toBe("");
    expect(s.dirs().map((d) => d.name)).toEqual(["Poses"]);
  });

  it("keeps the name through a refresh, and shows everything when cleared", async () => {
    const { s } = await started();
    s.setFilterText("102");
    await vi.waitFor(() => expect(s.ids.value).toEqual([102]));
    s.refresh();
    await vi.waitFor(() => expect(s.busy.value).toBe(false));
    expect(s.ids.value).toEqual([102]);
    s.clearFilter();
    await vi.waitFor(() => expect(s.ids.value.length).toBe(3));
    expect(s.dirs().length).toBe(2);
  });
});

describe("the view of a folder", () => {
  it("is the grid at first", async () => {
    const { s } = await started();
    expect(s.view.value).toBe("grid");
  });

  it("is kept by the folder it was chosen for, and taken by folders not seen yet", async () => {
    const { s } = await started();
    s.setView("details");
    await s.openDir(5);
    expect(s.view.value).toBe("details");
    s.setView("list");
    await s.openDir(4);
    expect(s.view.value).toBe("details");
    await s.openDir(5);
    expect(s.view.value).toBe("list");
    await s.openDir(7);
    expect(s.view.value).toBe("list");
  });

  it("starts at the top when the view changes", async () => {
    const { s } = await started();
    s.scrolled(600);
    await s.openDir(5);
    s.goBack();
    await vi.waitFor(() => expect(s.startTop.value).toBe(600));
    s.setView("list");
    expect(s.startTop.value).toBe(0);
  });
});

describe("the folder tree", () => {
  it("knows the subfolders of the open folder without asking again", async () => {
    const { tree, api } = await started();
    expect(tree.children.value.get(4)?.map((d) => d.name)).toEqual(["Art", "Empty"]);
    expect(api.children).not.toHaveBeenCalled();
    expect([...tree.expanded.value]).toEqual([]);
  });

  it("opens the nodes on the way to the open folder, from the root nearest above it", async () => {
    const { s, tree, api } = await started();
    await s.openDir(8);
    // Poses is below Art, below Pictures: Pictures is the root, the drive stays closed.
    expect([...tree.expanded.value].sort()).toEqual([4, 5]);
    await vi.waitFor(() => expect(tree.children.value.get(5)?.map((d) => d.name)).toEqual(["Poses"]));
    expect(api.children.mock.calls).toEqual([[5]]);
  });

  it("opens from the drive down when no standard folder is above the folder", async () => {
    const { s, tree } = await started();
    await s.openDir(3);
    expect([...tree.expanded.value].sort()).toEqual([1, 2]);
    await vi.waitFor(() => expect(tree.children.value.get(1)?.map((d) => d.name)).toEqual(["Users"]));
  });

  it("reads a node's subfolders when it is opened, and keeps them when it is closed", async () => {
    const { tree, api } = await started();
    tree.toggle(1);
    expect(tree.expanded.value.has(1)).toBe(true);
    await vi.waitFor(() => expect(tree.children.value.get(1)?.map((d) => d.name)).toEqual(["Users"]));
    tree.toggle(1);
    expect(tree.expanded.value.has(1)).toBe(false);
    expect(tree.children.value.has(1)).toBe(true);
    expect(api.children).toHaveBeenCalledTimes(1);
  });

  it("marks a node whose subfolders cannot be read, without raising a problem", async () => {
    const { s, tree, fake } = await started();
    fake.broken.set(9, "folder_unreadable");
    tree.toggle(9);
    await vi.waitFor(() => expect(tree.unreadable.value.has(9)).toBe(true));
    expect(s.problem.value).toBeNull();
    expect(s.failure.value).toBeNull();
  });
});

describe("changes on disk", () => {
  it("reads the open folder again, and the selection follows its file", async () => {
    const { fake, api, s } = await started();
    s.selection.value = only(3); // file 102, after the two subfolders and file 103
    const visits = s.history.value;
    fake.addFile(4, 104);
    s.changedOnDisk([4]);
    await vi.waitFor(() => expect(s.ids.value).toEqual([104, 103, 102, 101]));
    expect(s.selection.value.ranges).toEqual([{ from: 4, to: 4 }]);
    expect(s.selection.value.cursor).toBe(4);
    expect(s.history.value).toBe(visits);
    expect(s.busy.value).toBe(false);
    expect(api.openDir).toHaveBeenLastCalledWith(4);
  });

  it("keeps the rows of files still there, and lets those of files that left go", async () => {
    const { fake, s } = await started();
    s.need([103, 102, 101]);
    await vi.waitFor(() => expect(s.row(101)).toBeDefined());
    fake.removeFile(101);
    s.changedOnDisk([4]);
    await vi.waitFor(() => expect(s.ids.value).toEqual([103, 102]));
    expect(s.row(103)).toBeDefined(); // held until it is fetched again, so nothing blinks
    expect(s.row(101)).toBeUndefined();
  });

  it("leaves the open folder alone when another folder changed", async () => {
    const { api, s } = await started();
    const before = api.openDir.mock.calls.length;
    s.changedOnDisk([7]);
    await new Promise((r) => setTimeout(r, 20));
    expect(api.openDir.mock.calls.length).toBe(before);
  });

  it("reads the open folder again when too much changed to name it", async () => {
    const { fake, s } = await started();
    fake.addFile(4, 104);
    s.reloadAfterDisk();
    await vi.waitFor(() => expect(s.ids.value).toHaveLength(4));
  });

  it("gives way to a navigation under way", async () => {
    const { fake, s } = await started();
    const release = fake.hold(5);
    const going = s.openDir(5);
    fake.addFile(4, 104);
    s.changedOnDisk([4]);
    release();
    await going;
    await new Promise((r) => setTimeout(r, 20));
    expect(s.location.value?.dir.id).toBe(5);
  });
});

describe("the order of a folder", () => {
  const kindThenName: SortBy[] = [
    { key: "kind", ascending: true },
    { key: "name", ascending: true },
  ];

  it("is stored with the folder and comes back when the folder is opened again", async () => {
    const { s, api } = await started();
    s.pickOrder(kindThenName);
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ order: kindThenName })),
    );
    expect(api.setOrder).toHaveBeenLastCalledWith(4, kindThenName);
    expect(s.ownOrder.value).toBe(true);
    await s.openDir(5);
    expect(s.order.value).toEqual([{ key: "created", ascending: false }]);
    expect(s.ownOrder.value).toBe(false);
    s.goBack();
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
    await vi.waitFor(() => expect(s.order.value).toEqual(kindThenName));
    expect(s.ownOrder.value).toBe(true);
  });

  it("adds a key after the others with thenSort, and goes back to the default", async () => {
    const { s, api } = await started();
    s.setSort("name");
    s.thenSort("size");
    expect(s.order.value).toEqual([
      { key: "name", ascending: true },
      { key: "size", ascending: false },
    ]);
    s.useDefaultOrder();
    expect(s.order.value).toEqual([{ key: "created", ascending: false }]);
    expect(s.ownOrder.value).toBe(false);
    expect(api.setOrder).toHaveBeenLastCalledWith(4, []);
  });

  it("follows a new default order, unless it has its own", async () => {
    const { s } = await started();
    const boot = s.info.value;
    if (!boot) throw new Error("not booted");
    s.info.value = { ...boot, settings: { ...boot.settings, defaultOrder: [{ key: "size", ascending: true }] } };
    s.followDefault();
    expect(s.order.value).toEqual([{ key: "size", ascending: true }]);
    s.setSort("name");
    s.info.value = { ...boot, settings: { ...boot.settings, defaultOrder: [{ key: "ext", ascending: true }] } };
    s.followDefault();
    expect(s.order.value).toEqual([{ key: "name", ascending: true }]);
  });
});
