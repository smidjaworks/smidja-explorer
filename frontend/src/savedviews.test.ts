import { describe, expect, it, vi } from "vitest";
import type { SavedView } from "./api";
import * as flt from "./filter";
import * as views from "./savedviews";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const view = (over: Partial<SavedView["query"]>, dir = 0): SavedView => ({
  id: 7,
  name: "Backlit armour",
  query: { text: "", scope: "library", kinds: [], order: [], view: "grid", size: "240", ...over },
  dir,
  path: "",
  away: "",
});

/** The app started on Pictures (folder 4), made a library folder, with the views read. */
async function started() {
  const app = await startedApp(async () => undefined);
  app.fake.libraryFolder(4);
  app.s.refresh();
  await vi.waitFor(() => expect(app.s.location.value?.dir.library).toBe(true));
  const v = await import("./savedviews");
  v.listen();
  await vi.waitFor(() => expect(app.api.savedViews).toHaveBeenCalled());
  return { ...app, v };
}

describe("what a view keeps (board 40)", () => {
  it("keeps the line as typed with tags by name, the site, then the chips and the text", () => {
    const f: flt.Filter = {
      ...flt.none,
      tags: [3],
      site: "pixiv",
      terms: [{ key: "tag", value: "sketch", negated: true }],
      text: "armor* backlit",
    };
    expect(views.lineOf(f, (id) => (id === 3 ? "armor" : undefined))).toBe(
      "tag:armor site:pixiv -tag:sketch armor* backlit",
    );
  });

  it("opens the line as chips and text again", () => {
    expect(views.splitLine('tag:armor -tag:"rim light" armor* backlit')).toEqual({
      terms: [
        { key: "tag", value: "armor", negated: false },
        { key: "tag", value: "rim light", negated: true },
      ],
      text: "armor* backlit",
    });
  });

  it("opens with its kinds, scope and Best match, and keeps the view mode and tile size it was saved with", () => {
    const f = views.filterOf(
      view({ text: "backlit", kinds: ["image"], scope: "below", order: [{ key: "match", ascending: false }] }),
    );
    expect(f).toMatchObject({ kind: "image", text: "backlit", scope: "below", bestMatch: true, savedView: 7 });
    expect(
      views.orderOf(
        view({
          order: [
            { key: "match", ascending: false },
            { key: "created", ascending: false },
          ],
        }),
      ),
    ).toEqual([{ key: "created", ascending: false }]);
    expect(views.modeOf("details")).toBe("details");
    expect(views.modeOf("tiles")).toBe("grid");
    expect(views.sizeOf("240")).toBe(240);
    expect(views.sizeOf("999")).toBeUndefined();
  });

  it("differs from the search on screen by its line, scope or sort, not the view mode", () => {
    const saved = view({ text: "armor", order: [{ key: "name", ascending: true }] }).query;
    expect(views.differs(saved, { ...saved, view: "list" })).toBe(false);
    expect(views.differs(saved, { ...saved, text: "armor " })).toBe(false);
    expect(views.differs(saved, { ...saved, text: "armour" })).toBe(true);
    expect(views.differs(saved, { ...saved, scope: "folder" })).toBe(true);
    expect(views.differs(saved, { ...saved, order: [{ key: "name", ascending: false }] })).toBe(true);
  });
});

describe("saving and opening", () => {
  it("saves the search on screen, refuses a name another view has, and the tab is the view after", async () => {
    const { v, api } = await started();
    const filtering = await import("./filtering");
    filtering.setFilterText("backlit");
    await vi.waitFor(() => expect(filtering.filter.value.text).toBe("backlit"));
    expect(v.canSave()).toBe(true);
    v.askSave();
    v.typeName("Backlit armour");
    await v.save();
    expect(v.saving.value).toBeNull();
    expect(api.saveView).toHaveBeenCalledWith(
      expect.objectContaining({ name: "Backlit armour", query: expect.objectContaining({ text: "backlit" }) }),
    );
    await vi.waitFor(() => expect(v.list.value.map((x) => x.name)).toEqual(["Backlit armour"]));
    expect(v.shown()?.name).toBe("Backlit armour");
    expect(v.changed()).toBe(false);
    v.askSave();
    v.typeName("backlit ARMOUR");
    await v.save();
    expect(v.saving.value?.refused).toBe("A view called backlit ARMOUR exists");
  });

  it("shows Save changes once the search differs, and saves them into the view", async () => {
    const { v, api } = await started();
    const filtering = await import("./filtering");
    filtering.setFilterText("backlit");
    await vi.waitFor(() => expect(filtering.filter.value.text).toBe("backlit"));
    v.askSave();
    v.typeName("Lit");
    await v.save();
    await vi.waitFor(() => expect(v.shown()).toBeDefined());
    filtering.setFilterText("rim");
    await vi.waitFor(() => expect(v.changed()).toBe(true));
    await v.saveChanges();
    expect(api.updateView).toHaveBeenCalledWith(v.shown()?.id, expect.objectContaining({ name: "Lit" }));
    await vi.waitFor(() => expect(v.changed()).toBe(false));
  });

  it("opens a view in the tab: its folder, line, sort and view mode", async () => {
    const { v, api } = await started();
    const viewmode = await import("./viewmode");
    const sorting = await import("./sorting");
    const filtering = await import("./filtering");
    await api.saveView({
      name: "Pictures by name",
      query: {
        text: "file",
        scope: "folder",
        kinds: [],
        order: [{ key: "name", ascending: false }],
        view: "list",
        size: "120",
      },
      dir: 4,
    });
    await v.load();
    const saved = v.list.value[0];
    if (!saved) throw new Error("no view");
    await v.open(saved);
    expect(filtering.filter.value).toMatchObject({ text: "file", scope: "folder", savedView: saved.id });
    expect(sorting.order.value).toEqual([{ key: "name", ascending: false }]);
    expect(viewmode.view.value).toBe("list");
  });

  it("renames, moves and deletes without asking; a view whose folder is gone searches the whole library instead", async () => {
    const { v, api, fake } = await started();
    for (const name of ["A", "B"]) {
      await api.saveView({ name, query: view({}).query, dir: 4 });
    }
    await v.load();
    const [a, b] = v.list.value;
    v.renaming.value = a?.id ?? 0;
    await v.rename(a?.id ?? 0, " Aye ");
    await v.rename(a?.id ?? 0, "Aye again"); // the field's focusout after Enter
    await v.moveBy(b?.id ?? 0, -1);
    await vi.waitFor(() => expect(v.list.value.map((x) => x.name)).toEqual(["B", "Aye"]));
    fake.viewAway(a?.id ?? 0, "folder");
    await v.load();
    await v.wholeLibrary(a?.id ?? 0);
    expect(api.updateView).toHaveBeenLastCalledWith(
      a?.id,
      expect.objectContaining({ dir: 0, query: expect.objectContaining({ scope: "library" }) }),
    );
    await v.remove(b?.id ?? 0);
    await vi.waitFor(() => expect(v.list.value.map((x) => x.name)).toEqual(["Aye"]));
  });

  it("counts each view, again after tags change at most once a minute", async () => {
    const { v, api } = await started();
    await api.saveView({ name: "All", query: view({}).query, dir: 0 });
    await v.load();
    await vi.waitFor(() => expect(v.counts.value.size).toBe(1));
    const counted = vi.mocked(api.filesIn).mock.calls.length;
    v.tagsChanged();
    expect(vi.mocked(api.filesIn).mock.calls.length).toBe(counted); // read a moment ago
  });
});
