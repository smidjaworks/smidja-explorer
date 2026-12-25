// The tabs over a fake API: each folder tab keeps its own folder, history,
// order and selection; the settings have one tab; closing goes back; the tabs
// are stored and come back at the next start, a gone folder as its nearest
// parent.

import { describe, expect, it, vi } from "vitest";
import { only } from "./selection";
import type { Tab } from "./tabs";
import { controlsOf, pathOf } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The app started with the tabs, over a disk nobody has touched; `kept` is the record of an earlier run. */
async function started(kept = "") {
  vi.resetModules();
  const api = vi.mocked(await import("./api"));
  const fake = controlsOf(api);
  fake.reset();
  if (kept) fake.keptTabs(kept);
  const s = await import("./state");
  const set = await import("./settings");
  const tabs = await import("./tabs");
  await import("./tabscreens");
  s.start(tabs.start);
  await vi.waitFor(() => expect(s.location.value).not.toBeNull());
  await vi.waitFor(() => expect(s.busy.value).toBe(false));
  const sorting = await import("./sorting");
  return { api, fake, s, set, tabs, sorting };
}

/** Waits until the open folder is this one and nothing is under way. */
async function at(s: Awaited<ReturnType<typeof started>>["s"], dir: number): Promise<void> {
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(dir));
  await vi.waitFor(() => expect(s.busy.value).toBe(false));
}

describe("the first start", () => {
  it("has one tab, at the start folder", async () => {
    const { s, tabs } = await started();
    expect(s.location.value?.dir.name).toBe("Pictures");
    expect(tabs.tabs.value).toHaveLength(1);
    expect(tabs.activeTab()?.kind).toBe("folder");
  });
});

describe("folder tabs", () => {
  it("open a new tab in the folder that is open, with a history of its own", async () => {
    const { s, tabs } = await started();
    await s.openDir(5);
    tabs.newTab();
    await at(s, 5);
    expect(tabs.tabs.value).toHaveLength(2);
    expect(s.history.value.entries.map((v) => v.dir)).toEqual([5]);
  });

  it("keep their folder, history, order and selection while another is shown", async () => {
    const { s, tabs, sorting } = await started();
    await s.openDir(5);
    sorting.setSort("name");
    await vi.waitFor(() => expect(s.busy.value).toBe(false));
    s.selection.value = only(3);
    const first = tabs.active.value;
    tabs.openFolder(pathOf(7), "Downloads");
    await at(s, 7);
    expect(s.selection.value).not.toEqual(only(3));
    tabs.activate(first);
    await at(s, 5);
    expect(s.history.value.entries.map((v) => v.dir)).toEqual([4, 5]);
    expect(sorting.order.value).toEqual([{ key: "name", ascending: true }]);
    expect(s.selection.value).toEqual(only(3));
  });

  it("read the folder again when shown: a change made while hidden is there", async () => {
    const { fake, s, tabs } = await started();
    const first = tabs.active.value;
    tabs.openFolder(pathOf(7), "Downloads");
    await at(s, 7);
    fake.addFile(4, 999);
    tabs.activate(first);
    await vi.waitFor(() => expect(s.ids.value).toContain(999));
  });

  it("drop the answer meant for a tab that was left", async () => {
    const { fake, s, tabs } = await started();
    const release = fake.hold(5);
    const opening = s.openDir(5);
    tabs.openFolder(pathOf(7), "Downloads");
    await at(s, 7);
    release();
    await opening;
    expect(s.location.value?.dir.id).toBe(7);
  });

  it("go round with step, and closing goes back to the tab shown before", async () => {
    const { s, tabs } = await started();
    const first = tabs.active.value;
    tabs.openFolder(pathOf(7), "Downloads");
    await at(s, 7);
    tabs.openFolder(pathOf(5), "Art");
    await at(s, 5);
    tabs.step(1);
    expect(tabs.active.value).toBe(first);
    await at(s, 4);
    tabs.step(-1);
    await at(s, 5);
    tabs.closeActive();
    expect(tabs.active.value).toBe(first);
    await at(s, 4);
    expect(tabs.tabs.value).toHaveLength(2);
  });

  it("closing the last tab opens a new one at the start folder; the window stays", async () => {
    const { s, tabs } = await started();
    await s.openDir(5);
    tabs.closeActive();
    await at(s, 4);
    expect(tabs.tabs.value).toHaveLength(1);
    expect(s.history.value.entries.map((v) => v.dir)).toEqual([4]);
  });
});

describe("the settings' tab", () => {
  it("is one tab: opening the settings again goes to it, and closing it goes back", async () => {
    const { s, set, tabs } = await started();
    tabs.openSettings();
    expect(set.open.value).toBe(true);
    tabs.activate(tabs.tabs.value[0]?.id ?? 0);
    expect(set.open.value).toBe(false);
    tabs.openSettings();
    expect(tabs.tabs.value.filter((t) => t.kind === "settings")).toHaveLength(1);
    tabs.closeSettings();
    expect(set.open.value).toBe(false);
    expect(tabs.tabs.value).toHaveLength(1);
    await at(s, 4);
  });

  it("opens at a section, or a sub-page of one: Models and Compare the taggers live in it (board 98)", async () => {
    const { set, tabs } = await started();
    tabs.openCompare();
    expect([set.section.value, set.subpage.value]).toEqual(["models", "compare"]);
    tabs.openModels();
    expect([set.section.value, set.subpage.value]).toEqual(["models", null]);
    expect(tabs.tabs.value.filter((t) => t.kind === "settings")).toHaveLength(1);
    expect(tabs.activeTab()?.kind).toBe("settings");
  });
});

describe("a tool over the browser", () => {
  it("is any tab but a folder's, and the settings", async () => {
    const { tabs } = await started();
    expect(tabs.toolShown()).toBe(false);
    tabs.openQueue();
    expect(tabs.toolShown()).toBe(true);
    tabs.activate(tabs.tabs.value[0]?.id ?? 0);
    expect(tabs.toolShown()).toBe(false);
    tabs.openSettings();
    expect(tabs.toolShown()).toBe(true);
  });
});

describe("an extension's tab (board 197)", () => {
  it("is one tab a place and aim, titled with the place, and comes back in the next run", async () => {
    const { api, tabs } = await started();
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const on = { extension: "source-lookup", place: "map", aim: "Ref/1" };
    tabs.openExtensionTab(on, "Map");
    tabs.openExtensionTab(on, "Map");
    tabs.openExtensionTab({ ...on, aim: "" }, "Map");
    const mine = tabs.tabs.value.filter((t) => t.kind === "extension");
    expect(mine).toHaveLength(2);
    expect(tabs.extensionTabOf(mine[0] ?? { kind: "folder", path: "", name: "" })).toEqual(on);
    expect(tabs.extensionTabShown()).toBe(mine[1]?.id);
    const keptPaths = (): string[][] =>
      api.saveTabs.mock.calls.map(([text]) =>
        (tabs.parse(text)?.tabs ?? []).filter((t) => t.kind === "extension").map((t) => t.path),
      );
    await vi.advanceTimersByTimeAsync(tabs.SAVE_MS);
    await vi.waitFor(() => expect(keptPaths()).toContainEqual(mine.map((t) => t.path)));
  });

  it("is closed when its extension is removed, pinned too", async () => {
    const { tabs } = await started();
    tabs.openExtensionTab({ extension: "source-lookup", place: "map", aim: "" }, "Map");
    const id = tabs.extensionTabShown() ?? 0;
    tabs.setPinned(id, true);
    tabs.close(id);
    expect(tabs.tabs.value.some((t) => t.id === id)).toBe(true);
    tabs.drop(id);
    expect(tabs.tabs.value.some((t) => t.id === id)).toBe(false);
    expect(tabs.extensionTabShown()).toBeUndefined();
  });
});

describe("between runs", () => {
  it("stores every tab's folder a moment after a change", async () => {
    const { api, s, tabs } = await started();
    vi.useFakeTimers({ shouldAdvanceTime: true });
    tabs.openFolder(pathOf(7), "Downloads");
    await at(s, 7);
    // An earlier test's tabs may still save meanwhile: look for this one's record.
    const mine = JSON.stringify({ active: 1, paths: [pathOf(4), pathOf(7)] });
    const saved = (): string[] =>
      api.saveTabs.mock.calls.map(([text]) => {
        const kept = tabs.parse(text);
        return JSON.stringify({ active: kept?.active, paths: kept?.tabs.map((t) => t.path) });
      });
    await vi.advanceTimersByTimeAsync(tabs.SAVE_MS);
    await vi.waitFor(() => expect(saved()).toContain(mine));
  });

  it("opens the tabs of the last run, the shown one first and the others when shown", async () => {
    const record = JSON.stringify({
      active: 1,
      tabs: [
        { kind: "folder", path: pathOf(5), name: "Art" },
        { kind: "folder", path: pathOf(7), name: "Downloads" },
        { kind: "settings", path: "", name: "" },
        { kind: "queue", path: "", name: "" },
        { kind: "duplicates", path: "", name: "" },
      ],
    });
    const { api, s, tabs } = await started(record);
    await at(s, 7);
    expect(tabs.tabs.value.map((t) => t.kind)).toEqual(["folder", "folder", "settings", "queue", "duplicates"]);
    expect(api.openPath).not.toHaveBeenCalledWith(pathOf(5));
    tabs.activate(tabs.tabs.value[0]?.id ?? 0);
    await at(s, 5);
  });

  it("keeps the Batches tab with its sort and filters (board 52)", async () => {
    const list = JSON.stringify({ site: "pixiv", when: "year", sort: "files", ascending: false });
    const record = JSON.stringify({
      active: 0,
      tabs: [
        { kind: "folder", path: pathOf(4), name: "Pictures" },
        { kind: "batches", path: "", name: "", list },
      ],
    });
    const { s, tabs } = await started(record);
    await at(s, 4);
    const bl = await import("./batchlist");
    expect(bl.query.value).toMatchObject({ site: "pixiv", when: "year", sort: "files" });
    expect(tabs.parse(tabs.record())?.tabs[1]).toEqual({ kind: "batches", path: "", name: "", list: bl.kept() });
  });

  it("opens the nearest folder above one that is gone", async () => {
    const gone = `${pathOf(5)}\\Gone\\Deeper`;
    const record = JSON.stringify({
      active: 0,
      tabs: [{ kind: "folder", path: gone, name: "Deeper" }],
    });
    const { s } = await started(record);
    await at(s, 5);
  });

  it("starts with one tab when the record does not read", async () => {
    const { s, tabs } = await started("{not json");
    await at(s, 4);
    expect(tabs.tabs.value).toHaveLength(1);
    expect(tabs.parse(JSON.stringify({ active: 0, tabs: [{ kind: "folder", path: "" }] }))).toBeNull();
  });

  it("reads the Models and Compare tabs of an older run as the one settings' tab", async () => {
    const { tabs } = await started();
    const tool = (kind: string) => ({ kind, path: "", name: "" });
    const old = {
      active: 2,
      tabs: [{ kind: "folder", path: "D:\\Refs", name: "Refs" }, tool("models"), tool("compare")],
    };
    expect(tabs.parse(JSON.stringify(old))).toEqual({
      active: 1,
      tabs: [{ kind: "folder", path: "D:\\Refs", name: "Refs" }, tool("settings")],
    });
  });
});

/** Three folder tabs (Pictures, Downloads, Art) and the queue's, Art shown; their ids in order. */
async function fourTabs() {
  const all = await started();
  const { s, tabs } = all;
  await tabs.openFolder(pathOf(7), "Downloads");
  await at(s, 7);
  await tabs.openFolder(pathOf(5), "Art");
  await at(s, 5);
  const art = tabs.active.value;
  tabs.openQueue();
  await tabs.activate(art);
  await at(s, 5);
  const [pictures = 0, downloads = 0, , queue = 0] = tabs.tabs.value.map((t) => t.id);
  return { ...all, pictures, downloads, art, queue };
}

/** A folder tab with an id, pinned or not. */
function tab(id: number, pinned = false): Tab {
  const plain: Tab = { id, kind: "folder", path: "p", name: "n", state: null };
  return pinned ? { ...plain, pinned } : plain;
}

describe("the pure parts of pinning and closing", () => {
  it("count the pinned tabs, put them first in their order, and find where a new tab goes", async () => {
    const { tabs } = await started();
    const list = [tab(1), tab(2, true), tab(3), tab(4, true)];
    expect(tabs.pinnedCount(list)).toBe(2);
    expect(tabs.pinnedFirst(list).map((t) => t.id)).toEqual([2, 4, 1, 3]);
    const sorted = tabs.pinnedFirst(list);
    expect(tabs.placeForNew(sorted, 2)).toBe(2); // after a pinned tab: past the pinned ones
    expect(tabs.placeForNew(sorted, 1)).toBe(3);
    expect(tabs.placeForNew(sorted, 99)).toBe(4);
  });

  it("pin a tab to the end of the pinned ones and unpin it to the first place after them", async () => {
    const { tabs } = await started();
    const list = [tab(1, true), tab(2), tab(3), tab(4)];
    const pinned = tabs.withPinned(list, 4, true);
    expect(pinned.map((t) => [t.id, t.pinned === true])).toEqual([
      [1, true],
      [4, true],
      [2, false],
      [3, false],
    ]);
    expect(tabs.withPinned(pinned, 1, false).map((t) => t.id)).toEqual([4, 1, 2, 3]);
    expect(tabs.withPinned(list, 1, true)).toBe(list);
    expect(tabs.withPinned(list, 99, true)).toBe(list);
  });

  it("name the tabs a side closes, never a pinned one", async () => {
    const { tabs } = await started();
    const list = [tab(1, true), tab(2), tab(3), tab(4), tab(5)];
    expect(tabs.closedBy(list, 3, "left")).toEqual([2]);
    expect(tabs.closedBy(list, 3, "right")).toEqual([4, 5]);
    expect(tabs.closedBy(list, 3, "others")).toEqual([2, 4, 5]);
    expect(tabs.closedBy(list, 2, "left")).toEqual([]);
    expect(tabs.closedBy(list, 5, "right")).toEqual([]);
    expect(tabs.closedBy(list, 99, "others")).toEqual([]);
  });
});

describe("a pinned tab", () => {
  it("moves to the left end, and back behind the pinned ones when unpinned", async () => {
    const { tabs, pictures, downloads, art, queue } = await fourTabs();
    tabs.setPinned(art, true);
    tabs.setPinned(queue, true);
    expect(tabs.tabs.value.map((t) => t.id)).toEqual([art, queue, pictures, downloads]);
    expect(tabs.isPinned(art)).toBe(true);
    expect(tabs.active.value).toBe(art);
    tabs.setPinned(art, false);
    expect(tabs.tabs.value.map((t) => t.id)).toEqual([queue, art, pictures, downloads]);
    expect(tabs.isPinned(art)).toBe(false);
  });

  it("is not closed by Ctrl+W or a close of it, until it is unpinned", async () => {
    const { tabs, art } = await fourTabs();
    tabs.setPinned(art, true);
    tabs.closeActive();
    tabs.close(art);
    expect(tabs.tabs.value).toHaveLength(4);
    expect(tabs.active.value).toBe(art);
    tabs.setPinned(art, false);
    tabs.closeActive();
    expect(tabs.tabs.value.map((t) => t.id)).not.toContain(art);
  });

  it("puts a new tab opened from it after the pinned ones", async () => {
    const { s, tabs, art, queue } = await fourTabs();
    tabs.setPinned(art, true);
    tabs.setPinned(queue, true);
    tabs.newTab();
    await at(s, 5);
    expect(tabs.tabs.value.findIndex((t) => t.id === tabs.active.value)).toBe(2);
  });

  it("of a tool stays at the tool's own Escape, which shows the tab shown before it", async () => {
    const { s, tabs, art, queue } = await fourTabs();
    tabs.setPinned(queue, true);
    tabs.openQueue();
    expect(tabs.queueShown()).toBe(true);
    tabs.closeQueue();
    await at(s, 5);
    expect(tabs.active.value).toBe(art);
    expect(tabs.tabs.value.map((t) => t.id)).toContain(queue);
    tabs.setPinned(queue, false);
    tabs.openQueue();
    tabs.closeQueue();
    expect(tabs.tabs.value.map((t) => t.id)).not.toContain(queue);
  });

  it("is stored and comes back pinned, at the left", async () => {
    const { tabs, pictures, downloads, art, queue } = await fourTabs();
    tabs.setPinned(downloads, true);
    const kept = tabs.parse(tabs.record());
    expect(kept?.tabs.map((t) => [t.path, t.pinned])).toEqual([
      [pathOf(7), true],
      [pathOf(4), undefined],
      [pathOf(5), undefined],
      ["", undefined],
    ]);
    expect(kept?.active).toBe(2);
    expect([pictures, art, queue]).not.toContain(downloads);
    const again = await started(tabs.record());
    expect(again.tabs.tabs.value.map((t) => t.pinned === true)).toEqual([true, false, false, false]);
  });

  it("is read first from a record that has it later, the shown tab still the one shown", async () => {
    const { tabs } = await started();
    const kept = tabs.parse(
      JSON.stringify({
        active: 0,
        tabs: [
          { kind: "folder", path: pathOf(5), name: "Art" },
          { kind: "queue", path: "", name: "", pinned: true },
          { kind: "folder", path: pathOf(7), name: "Downloads", pinned: "yes" },
        ],
      }),
    );
    expect(kept?.tabs.map((t) => t.kind)).toEqual(["queue", "folder", "folder"]);
    expect(kept?.tabs.map((t) => t.pinned)).toEqual([true, undefined, undefined]);
    expect(kept?.active).toBe(1);
  });
});

describe("closing the tabs beside one", () => {
  it("closes those to the right, those to the left, or the others, and keeps the shown tab", async () => {
    const { tabs, pictures, downloads, art, queue } = await fourTabs();
    expect(tabs.closesAny(pictures, "left")).toBe(false);
    expect(tabs.closesAny(queue, "right")).toBe(false);
    tabs.closeSide(art, "right");
    expect(tabs.tabs.value.map((t) => t.id)).toEqual([pictures, downloads, art]);
    tabs.closeSide(downloads, "left");
    expect(tabs.tabs.value.map((t) => t.id)).toEqual([downloads, art]);
    expect(tabs.active.value).toBe(art);
    tabs.closeSide(art, "others");
    expect(tabs.tabs.value.map((t) => t.id)).toEqual([art]);
    expect(tabs.closesAny(art, "others")).toBe(false);
  });

  it("shows the tab the command was asked on when the shown one closes", async () => {
    const { s, tabs, pictures, downloads } = await fourTabs();
    tabs.closeSide(downloads, "right");
    await at(s, 7);
    expect(tabs.active.value).toBe(downloads);
    expect(tabs.tabs.value.map((t) => t.id)).toEqual([pictures, downloads]);
  });

  it("leaves the pinned tabs, and has nothing to do when only they are there", async () => {
    const { tabs, pictures, downloads, art, queue } = await fourTabs();
    tabs.setPinned(queue, true);
    tabs.setPinned(pictures, true);
    tabs.closeSide(art, "others");
    expect(tabs.tabs.value.map((t) => t.id)).toEqual([queue, pictures, art]);
    expect(tabs.tabs.value.map((t) => t.id)).not.toContain(downloads);
    expect(tabs.closesAny(art, "left")).toBe(false);
    tabs.closeSide(art, "left");
    expect(tabs.tabs.value).toHaveLength(3);
  });
});

describe("parentPath", () => {
  it("goes up one folder, and stops at the top of a drive", async () => {
    const { s } = await started();
    expect(s.parentPath("C:\\Users\\me")).toBe("C:\\Users");
    expect(s.parentPath("C:\\Users")).toBe("C:\\");
    expect(s.parentPath("C:\\")).toBe("C:\\");
  });
});

describe("the screens", () => {
  it("are registered for every kind of tab that has one, once tabscreens.ts is loaded", async () => {
    vi.resetModules();
    const fresh = await import("./tabs");
    expect(fresh.SCREEN_KINDS.filter(fresh.screened)).toEqual([]);
    await import("./tabscreens");
    expect(fresh.SCREEN_KINDS.filter((kind) => !fresh.screened(kind))).toEqual([]);
  });

  it("are told when their tab comes on screen and when another does, and what they are opened on", async () => {
    vi.resetModules();
    const fresh = await import("./tabs");
    const said: string[] = [];
    fresh.screen("review", {
      shown: () => said.push("review shown"),
      hidden: () => said.push("review hidden"),
      aim: (on) => said.push(`review on ${JSON.stringify(on)}`),
    });
    fresh.screen("filelog", {
      shown: () => said.push("log shown"),
      again: () => said.push("log again"),
      aim: (step) => said.push(`log on ${step}`),
    });
    fresh.over({ close: () => said.push("viewer closed"), kept: () => undefined, restore: () => undefined });
    fresh.reviewTag(7);
    expect(said).toEqual(['review on {"tag":7}', "viewer closed", "review shown"]);
    said.length = 0;
    fresh.openFileLog(3);
    expect(said).toEqual(["log on 3", "viewer closed", "review hidden", "log shown"]);
    said.length = 0;
    fresh.openFileLog(4);
    expect(said).toEqual(["log on 4", "log again"]);
  });

  it("are told when a tab of theirs is closed, by its close or with the others", async () => {
    vi.resetModules();
    const fresh = await import("./tabs");
    const said: string[] = [];
    fresh.screen("duplicates", { closed: () => said.push("duplicates closed") });
    fresh.screen("lookalikes", { closed: () => said.push("lookalikes closed") });
    fresh.screen("batches", { closed: () => said.push("batches closed") });
    fresh.openDuplicates();
    fresh.closeDuplicates();
    expect(said).toEqual(["duplicates closed"]);
    said.length = 0;
    fresh.openLookalikes();
    fresh.openBatches();
    const batches = fresh.activeTab()?.id ?? 0;
    fresh.openDuplicates();
    fresh.closeSide(batches, "others");
    expect(said.sort()).toEqual(["duplicates closed", "lookalikes closed"]);
    expect(fresh.activeTab()?.kind).toBe("batches");
  });

  it("do nothing while no screen is loaded: the tab still opens", async () => {
    vi.resetModules();
    const fresh = await import("./tabs");
    fresh.openTags(3);
    expect(fresh.activeTab()?.kind).toBe("tags");
  });
});

describe("a file opened from a tool", () => {
  it("opens the full viewer over its folder", async () => {
    const { tabs } = await started();
    const v = await import("./viewer");
    await v.showFile(401);
    expect(tabs.activeTab()?.path).toBe(pathOf(8));
    expect(v.file()).toBe(401);
    expect(v.looking()).toBe(false);
  });

  it("opens a file its folder's kind filter leaves out alone, look only", async () => {
    const { api, s, tabs } = await started();
    await api.setShows(7, "image"); // file 301 is a text file
    const v = await import("./viewer");
    await v.showFile(301);
    expect(tabs.activeTab()?.path).toBe(pathOf(7));
    expect(s.ids.value).not.toContain(301);
    expect(v.file()).toBe(301);
    expect(v.looking()).toBe(true);
    expect(v.ids()).toEqual([301]);
  });
});

describe("a folder opened to do something in it", () => {
  it("leaves the tab chosen meanwhile alone", async () => {
    const { fake, s, tabs } = await started();
    const { filter } = await import("./filtering");
    const release = fake.hold(5);
    const asked = tabs.openSearchIn(pathOf(5), (f) => ({ ...f, text: "coat" }));
    void tabs.openFolder(pathOf(7), "Downloads");
    await at(s, 7);
    release();
    await asked;
    expect(filter.value.text).toBe("");
    expect(s.location.value?.dir.id).toBe(7);
  });

  it("says whether the folder came on screen", async () => {
    const { fake, tabs } = await started();
    expect(await tabs.openFolder(pathOf(5), "Art")).toBe(true);
    fake.broken.set(7, "access_denied");
    expect(await tabs.openFolder(pathOf(7), "Downloads")).toBe(false);
  });
});
