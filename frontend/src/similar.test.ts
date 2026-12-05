// Find similar's state (board 25) over a fake API: a tab of its own from a
// file or several, the scope it looks in, the results with their likeness,
// why nothing could be looked for, the selection among the files found, and
// that its tabs are not kept between runs.

import { describe, expect, it, vi } from "vitest";
import type { Similar, SimilarQuery } from "./api";
import { dupRow } from "./test/fakeDuplicates";
import { rejection } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** What the fake finds: three files, most alike first, all of the scope read. */
const found = (q: SimilarQuery): Similar => ({
  files: [dupRow(901, "a.png"), dupRow(902, "b.png"), dupRow(903, "c.png")],
  similarity: [0.97, 0.9, q.scope === "library" ? 0.5 : 0.4],
  inScope: 10,
  read: 10,
});

/** The app started with the tabs, Pictures (folder 4) open, and the modules of find similar. */
async function started() {
  vi.resetModules();
  const api = vi.mocked(await import("./api"));
  const { controlsOf } = await import("./test/fakeApi");
  const fake = controlsOf(api);
  fake.reset();
  fake.lookalikes.similar = found;
  const s = await import("./state");
  const tabs = await import("./tabs");
  const similar = await import("./similar");
  const act = await import("./actions");
  s.start(tabs.start);
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  await vi.waitFor(() => expect(s.busy.value).toBe(false));
  const problem = await import("./problem");
  return { api, fake, s, tabs, similar, act, problem };
}

/** The search of the tab shown, once it has an answer. */
async function shownSearch(app: Awaited<ReturnType<typeof started>>) {
  const tab = app.tabs.similarShown();
  if (tab === undefined) throw new Error("no find similar tab is shown");
  await vi.waitFor(() => expect(app.similar.searchOf(tab)?.found).not.toBeNull());
  const search = app.similar.searchOf(tab);
  if (!search) throw new Error("the tab has no search");
  return { tab, search };
}

describe("asking", () => {
  it("opens a tab of its own from the selection, in the whole library, the folder kept for the scope", async () => {
    const app = await started();
    const { s, act, tabs, api, similar } = app;
    const { only } = await import("./selection");
    const first = s.ids.value[0] ?? 0;
    s.selection.value = only(s.dirs().length); // the folders come first
    act.findSimilar();
    const { search } = await shownSearch(app);
    expect(tabs.tabs.value).toHaveLength(2);
    expect(api.findSimilar).toHaveBeenCalledWith({ files: [first], scope: "library", dir: 4 });
    await vi.waitFor(() => expect(similar.searchOf(app.tabs.similarShown() ?? 0)?.name).toBe(`file_${first}.png`));
    expect(search.dirName).toBe("Pictures");
    expect(search.found?.files.map((f) => f.id)).toEqual([901, 902, 903]);
  });

  it("asks once for several files: images like these", async () => {
    const app = await started();
    const { s, act, api } = app;
    const sel = await import("./selection");
    const at = s.dirs().length; // the folders come first
    s.selection.value = sel.span(at, at + 2);
    act.findSimilar();
    const { search } = await shownSearch(app);
    expect(search.files).toHaveLength(3);
    expect(search.name).toBe("");
    expect(api.findSimilar).toHaveBeenCalledTimes(1);
  });

  it("does nothing with nothing selected", async () => {
    const { act, tabs, api } = await started();
    act.findSimilar();
    expect(tabs.tabs.value).toHaveLength(1);
    expect(api.findSimilar).not.toHaveBeenCalled();
  });

  it("shows the likeness as a percentage, never below none", async () => {
    const { similar } = await started();
    expect(similar.badgeOf(0.874)).toBe("87%");
    expect(similar.badgeOf(-0.2)).toBe("0%");
  });
});

describe("the scope", () => {
  it("looks again in the folder, or the folder and below it", async () => {
    const app = await started();
    const { tabs, similar, api } = app;
    tabs.openSimilar({ files: [101], name: "x.png", dir: 4, dirName: "Pictures", rows: [] });
    const { tab, search } = await shownSearch(app);
    expect(similar.scopesOf(search)).toEqual(["library", "folder", "below"]);
    await similar.setScope(tab, "below");
    expect(api.findSimilar).toHaveBeenLastCalledWith({ files: [101], scope: "below", dir: 4 });
    expect(similar.searchOf(tab)?.found?.similarity[2]).toBe(0.4);
  });

  it("offers only the library when it was asked from no folder", async () => {
    const app = await started();
    const { tabs, similar, api } = app;
    tabs.openSimilar({ files: [101], name: "x.png", dir: 0, dirName: "", rows: [] });
    const { tab, search } = await shownSearch(app);
    expect(similar.scopesOf(search)).toEqual(["library"]);
    await similar.setScope(tab, "folder");
    expect(api.findSimilar).toHaveBeenCalledTimes(1);
  });

  it("says how many of the scope the model has read", async () => {
    const app = await started();
    app.fake.lookalikes.similar = () => ({ files: [], similarity: [], inScope: 50, read: 20 });
    app.tabs.openSimilar({ files: [101], name: "x.png", dir: 4, dirName: "Pictures", rows: [] });
    const { search } = await shownSearch(app);
    expect(search.found && app.similar.partlyRead(search.found)).toBe(true);
  });
});

describe("what fails", () => {
  it("keeps the reason without the model, and shows no problem", async () => {
    const app = await started();
    app.fake.lookalikes.similarFails = rejection("unavailable", "no_embedder");
    app.tabs.openSimilar({ files: [101], name: "x.png", dir: 4, dirName: "Pictures", rows: [] });
    const tab = app.tabs.similarShown() ?? 0;
    await vi.waitFor(() => expect(app.similar.searchOf(tab)?.failed).toBe("no_embedder"));
    expect(app.similar.searchOf(tab)?.found).toBeNull();
    expect(app.problem.problem.value).toBeNull();
  });

  it("keeps any other failure in the tab, for Try again, and not as the window's problem", async () => {
    const app = await started();
    app.fake.lookalikes.similarFails = rejection("internal", "disk_gone");
    app.tabs.openSimilar({ files: [101], name: "x.png", dir: 4, dirName: "Pictures", rows: [] });
    const tab = app.tabs.similarShown() ?? 0;
    await vi.waitFor(() => expect(app.similar.searchOf(tab)?.failure?.reason).toBe("disk_gone"));
    expect(app.similar.searchOf(tab)?.failed).toBe("");
    expect(app.problem.problem.value).toBeNull();
    app.fake.lookalikes.similarFails = null;
    await app.similar.look(tab);
    expect(app.similar.searchOf(tab)?.failure).toBeNull();
  });
});

describe("the files found", () => {
  it("selects with a click, adds with Ctrl, selects all, and asks again from them", async () => {
    const app = await started();
    const { tabs, similar } = app;
    tabs.openSimilar({ files: [101], name: "x.png", dir: 4, dirName: "Pictures", rows: [] });
    const { tab } = await shownSearch(app);
    similar.click(tab, 0, { ctrlKey: false, shiftKey: false });
    similar.click(tab, 2, { ctrlKey: true, shiftKey: false });
    expect(similar.selectedFiles(tab).map((f) => f.id)).toEqual([901, 903]);
    expect(similar.askedFrom(tab, similar.targets(tab))).toMatchObject({ files: [901, 903], name: "", dir: 4 });
    similar.selectAll(tab);
    expect(similar.selectedFiles(tab)).toHaveLength(3);
    expect(similar.clearSelection(tab)).toBe(true);
    expect(similar.clearSelection(tab)).toBe(false);
  });

  it("opens a right click's menu on the file, selecting it first", async () => {
    const app = await started();
    const { tabs, similar } = app;
    tabs.openSimilar({ files: [101], name: "x.png", dir: 4, dirName: "Pictures", rows: [] });
    const { tab } = await shownSearch(app);
    similar.openMenu(tab, 1, { x: 5, y: 6 });
    expect(similar.menu.value).toEqual({ at: { x: 5, y: 6 } });
    expect(similar.targets(tab).map((f) => f.id)).toEqual([902]);
  });
});

describe("its tab", () => {
  it("is forgotten when it closes, and not kept for the next run", async () => {
    const app = await started();
    const { tabs, similar } = app;
    tabs.openSimilar({ files: [101], name: "x.png", dir: 4, dirName: "Pictures", rows: [] });
    const { tab } = await shownSearch(app);
    expect(JSON.parse(tabs.record())).toEqual({ active: 0, tabs: [expect.objectContaining({ kind: "folder" })] });
    tabs.close(tab);
    expect(similar.searchOf(tab)).toBeUndefined();
    expect(tabs.tabs.value).toHaveLength(1);
  });

  it("shows a look-alike group's files as they are, without looking", async () => {
    const app = await started();
    app.tabs.openGroupView([dupRow(11, "a.png"), dupRow(12, "b.png")]);
    const { search } = await shownSearch(app);
    expect(search.group).toBe(true);
    expect(search.found?.files.map((f) => f.id)).toEqual([11, 12]);
    expect(app.api.findSimilar).not.toHaveBeenCalled();
  });
});
