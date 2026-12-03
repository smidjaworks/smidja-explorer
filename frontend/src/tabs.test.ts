// The tabs over a fake API: each folder tab keeps its own folder, history,
// order and selection; the settings have one tab; closing goes back; the tabs
// are stored and come back at the next start, a gone folder as its nearest
// parent.

import { afterEach, describe, expect, it, vi } from "vitest";
import { only } from "./selection";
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
  s.start(tabs.start);
  await vi.waitFor(() => expect(s.location.value).not.toBeNull());
  await vi.waitFor(() => expect(s.busy.value).toBe(false));
  return { api, fake, s, set, tabs };
}

/** Waits until the open folder is this one and nothing is under way. */
async function at(s: Awaited<ReturnType<typeof started>>["s"], dir: number): Promise<void> {
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(dir));
  await vi.waitFor(() => expect(s.busy.value).toBe(false));
}

afterEach(() => vi.useRealTimers());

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
    const { s, tabs } = await started();
    await s.openDir(5);
    s.setSort("name");
    await vi.waitFor(() => expect(s.busy.value).toBe(false));
    s.selection.value = only(3);
    const first = tabs.active.value;
    tabs.openFolder(pathOf(7), "Downloads");
    await at(s, 7);
    expect(s.selection.value).not.toEqual(only(3));
    tabs.activate(first);
    await at(s, 5);
    expect(s.history.value.entries.map((v) => v.dir)).toEqual([4, 5]);
    expect(s.order.value).toEqual([{ key: "name", ascending: true }]);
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

describe("between runs", () => {
  it("stores every tab's folder a moment after a change", async () => {
    const { api, s, tabs } = await started();
    tabs.openFolder(pathOf(7), "Downloads");
    await at(s, 7);
    // An earlier test's tabs may still save meanwhile: look for this one's record.
    const mine = JSON.stringify({ active: 1, paths: [pathOf(4), pathOf(7)] });
    const saved = (): string[] =>
      api.saveTabs.mock.calls.map(([text]) => {
        const kept = tabs.parse(text);
        return JSON.stringify({ active: kept?.active, paths: kept?.tabs.map((t) => t.path) });
      });
    await vi.waitFor(() => expect(saved()).toContain(mine), { timeout: tabs.SAVE_MS * 4 });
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

describe("parentPath", () => {
  it("goes up one folder, and stops at the top of a drive", async () => {
    const { s } = await started();
    expect(s.parentPath("C:\\Users\\me")).toBe("C:\\Users");
    expect(s.parentPath("C:\\Users")).toBe("C:\\");
    expect(s.parentPath("C:\\")).toBe("C:\\");
  });
});

describe("a file opened from a tool", () => {
  it("opens the full viewer over its folder", async () => {
    const { tabs } = await started();
    await tabs.showFile(401);
    const v = await import("./viewer");
    expect(tabs.activeTab()?.path).toBe(pathOf(8));
    expect(v.file()).toBe(401);
    expect(v.looking()).toBe(false);
  });

  it("opens a file its folder's kind filter leaves out alone, look only", async () => {
    const { api, s, tabs } = await started();
    await api.setShows(7, "image"); // file 301 is a text file
    await tabs.showFile(301);
    const v = await import("./viewer");
    expect(tabs.activeTab()?.path).toBe(pathOf(7));
    expect(s.ids.value).not.toContain(301);
    expect(v.file()).toBe(301);
    expect(v.looking()).toBe(true);
    expect(v.ids()).toEqual([301]);
  });
});
