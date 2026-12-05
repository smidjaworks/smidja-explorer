// The sites and batches of the library (board 36) over a fake API: the
// latest 8 with the total (board 52), the names, and where they apply.

import { describe, expect, it, onTestFinished, vi } from "vitest";
import { freshApi } from "./test/app";
import type { Location } from "./api";
import { batchOf } from "./test/fakeSources";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function fresh(count: number) {
  const { api, fake } = await freshApi();
  fake.sources.batches = Array.from({ length: count }, (_, i) => batchOf({ id: i + 1 }));
  const src = await import("./sources");
  return { api, fake, src };
}

describe("the batches", () => {
  it("lists the latest 8 and counts them all, never reading more", async () => {
    const { api, src } = await fresh(6200);
    await src.load();
    expect(src.batches.value).toHaveLength(src.LATEST);
    expect(src.LATEST).toBe(8);
    expect(src.total.value).toBe(6200);
    expect(api.batches).toHaveBeenCalledTimes(1);
    expect(api.batches).toHaveBeenLastCalledWith(0, src.LATEST);
  });

  it("names a batch by its label, else its start and its site", async () => {
    const { src } = await fresh(0);
    const b = batchOf({ id: 1, siteName: "Pixiv" });
    expect(src.batchName({ ...b, label: "Armor" })).toBe("Armor");
    expect(src.batchName(b)).toMatch(/^Nov 26, 2:02\sPM · Pixiv$/);
    expect(src.batchName({ ...b, siteName: "" })).toMatch(/^Nov 26, 2:02\sPM$/);
    expect(src.batchTitle(b)).toContain(" · Pixiv · Pictures\\Art");
    expect(src.batchWhere({ ...b, siteName: "" })).toBe("Pictures\\Art");
  });

  it("keeps a label being typed apart from the batch until it is saved", async () => {
    const { api, src } = await fresh(2);
    await src.load();
    const b = src.batches.value[0];
    if (!b) throw new Error("no batch");
    src.editLabel(b, "  Armor ");
    expect(src.draftOf(b)).toBe("  Armor ");
    expect(src.batches.value[0]?.label).toBe("");
    await src.saveLabel(b);
    expect(api.setBatchLabel).toHaveBeenCalledWith(1, "  Armor ");
    expect(src.batches.value[0]?.label).toBe("Armor");
    expect(src.draft.value).toBeNull();
  });
});

describe("the sites", () => {
  it("call the files with no site Not known, and a site not listed by its ID", async () => {
    const { fake, src } = await fresh(0);
    fake.sources.sites = [{ site: "pixiv", name: "Pixiv", files: 2 }];
    await src.load();
    expect(src.siteNamed("pixiv")).toBe("Pixiv");
    expect(src.siteNamed("-")).toBe("Not known");
    expect(src.siteNamed("newsite")).toBe("newsite");
  });

  it("leave the filter when a refresh finds the open folder out of the library", async () => {
    const { api, fake, src } = await fresh(0);
    fake.libraryFolder(4);
    const s = await import("./state");
    const filtering = await import("./filtering");
    await s.openDir(8);
    filtering.toggleSiteFilter("pixiv");
    await vi.waitFor(() => expect(api.filesIn).toHaveBeenLastCalledWith(8, expect.objectContaining({ site: "pixiv" })));
    const real = api.openDir.getMockImplementation();
    if (!real) throw new Error("no fake");
    onTestFinished(() => void api.openDir.mockImplementation(real));
    const excluded = async (id: number): Promise<Location> => {
      const loc = await real(id);
      return { ...loc, dir: { ...loc.dir, excluded: true } };
    };
    api.openDir.mockImplementation((id) => Object.assign(excluded(id), { cancel: () => undefined }));
    s.refresh();
    await vi.waitFor(() => expect(filtering.filter.value.site).toBe(""));
    await vi.waitFor(() => expect(api.filesIn).toHaveBeenLastCalledWith(8, expect.objectContaining({ site: "" })));
    expect(src.applies()).toBe(false);
  });

  it("apply only while the open folder is in the library", async () => {
    const { fake, src } = await fresh(0);
    const s = await import("./state");
    await s.openDir(5);
    expect(src.applies()).toBe(false);
    fake.libraryFolder(4);
    await s.openDir(8);
    expect(src.applies()).toBe(true);
  });
});

describe("the batches, as they change", () => {
  it("keep the heading of a batch not listed while another one not listed is opened", async () => {
    const { src } = await fresh(20);
    await src.load();
    await import("./state");
    const filtering = await import("./filtering");
    const [a, b] = [batchOf({ id: 15 }), batchOf({ id: 16 })];
    src.open(a);
    expect(src.shown.value?.id).toBe(15);
    src.open(b); // as from another tab
    filtering.showBatch(15); // back to the first tab's filter
    expect(src.shown.value?.id).toBe(15);
  });

  it("keep text typed after Enter while the label is being saved", async () => {
    const { src } = await fresh(2);
    await src.load();
    const b = src.batches.value[0];
    if (!b) throw new Error("no batch");
    src.editLabel(b, "Armor");
    const saving = src.saveLabel(b);
    src.editLabel(b, "Armor references");
    await saving;
    expect(src.draft.value?.text).toBe("Armor references");
  });

  it("name a batch's folder by its place in its library folder", async () => {
    const { src } = await fresh(0);
    const b = batchOf({ id: 1, siteName: "Pixiv", place: "Refs\\Armor" });
    expect(src.batchTitle(b)).toMatch(/ · Pixiv · Refs\\Armor$/);
    expect(src.batchWhere(b)).toBe("Pixiv · Refs\\Armor");
  });
});

describe("sources.changed", () => {
  it("lists a view across the library again, and drops a batch that is gone", async () => {
    const { api, fake, src } = await fresh(20);
    fake.libraryFolder(4);
    const s = await import("./state");
    const filtering = await import("./filtering");
    await s.openDir(8);
    await src.load();
    filtering.toggleSiteFilter("pixiv");
    await vi.waitFor(() => expect(api.filesIn).toHaveBeenLastCalledWith(8, expect.objectContaining({ site: "pixiv" })));
    const before = api.filesIn.mock.calls.length;
    await src.changed();
    await vi.waitFor(() => expect(api.filesIn.mock.calls.length).toBeGreaterThan(before));

    const gone = fake.sources.batches[15];
    if (!gone) throw new Error("no batch");
    src.open(gone);
    await vi.waitFor(() => expect(filtering.filter.value.batch).toBe(gone.id));
    fake.sources.batches = fake.sources.batches.filter((b) => b.id !== gone.id);
    await src.changed();
    await vi.waitFor(() => expect(filtering.filter.value.batch).toBe(0));
  });

  it("reads a batch shown but not listed again", async () => {
    const { fake, src } = await fresh(20);
    await src.load();
    const far = fake.sources.batches[15];
    if (!far) throw new Error("no batch");
    src.open(far);
    fake.sources.batches = fake.sources.batches.map((b) => (b.id === far.id ? { ...b, files: 99 } : b));
    await src.changed();
    expect(src.shown.value?.files).toBe(99);
  });
});
