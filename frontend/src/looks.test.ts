// The look-only viewer over a tool tab's own list (board 57), over a fake
// API: a picture opened from Images for a tag or from Descriptions is shown
// over that tab, and closing the viewer (Back, Escape) is back on the tab
// as it was, never on a folder's tab.

import { describe, expect, it, vi } from "vitest";
import type { DescriptionRow } from "./api";
import { controlsOf, fileRow } from "./test/fakeApi";
import { matchesOf } from "./test/fakeModels";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The app started with its tabs, over a disk nobody has touched. */
async function started() {
  vi.resetModules();
  const api = vi.mocked(await import("./api"));
  const fake = controlsOf(api);
  fake.reset();
  const s = await import("./state");
  const tabs = await import("./tabs");
  s.start(tabs.start);
  await vi.waitFor(() => expect(s.location.value).not.toBeNull());
  await vi.waitFor(() => expect(s.busy.value).toBe(false));
  return { api, fake, s, tabs, v: await import("./viewer"), looks: await import("./looks") };
}

/** A described picture's row. */
const described = (file: number): DescriptionRow => ({
  file,
  name: `img${file}.png`,
  dirPath: "D:\\Refs",
  text: `picture ${file}`,
  cutStart: false,
  cutEnd: false,
  marks: [],
  model: "qwen",
  current: true,
  edited: false,
  madeMs: 0,
  state: "described",
  reason: "",
  score: 0,
});

describe("a picture opened from Images for a tag", () => {
  /** The tab of a tag with three images found, the first ticked. */
  async function found() {
    const ctx = await started();
    const tag = await ctx.api.addNewTag([], "rim light");
    ctx.fake.models.matches.set(tag.id, matchesOf([201, 202, 203].map(fileRow), [0.9, 0.8, 0.7]));
    const tm = await import("./tagmatch");
    ctx.tabs.findImagesFor(tag.id);
    await vi.waitFor(() => expect(tm.found.value?.files).toHaveLength(3));
    tm.toggle(201);
    return { ...ctx, tm };
  }

  it("is shown look only over the tab, walking the images found under the tag's name", async () => {
    const { looks, tabs, v } = await found();
    const open = tabs.tabs.value.length;
    looks.lookInTagMatch(202, "rim light");
    expect(v.looking()).toBe(true);
    expect(v.list.value.from).toBe("tagmatch");
    expect(v.list.value.name).toBe("rim light");
    expect(v.ids()).toEqual([201, 202, 203]);
    expect(v.file()).toBe(202);
    expect(tabs.tabs.value).toHaveLength(open); // no tab of the file's folder
    expect(tabs.tagMatchShown()).toBe(true);
  });

  it("closes back on the tab, the cursor on the file ended on and the ticks as they were", async () => {
    const { looks, tabs, tm, v } = await found();
    const open = tabs.tabs.value.length;
    looks.lookInTagMatch(202, "rim light");
    v.step(1);
    v.run("back"); // Escape
    expect(v.isOpen()).toBe(false);
    expect(tabs.tagMatchShown()).toBe(true);
    expect(tabs.tabs.value).toHaveLength(open);
    expect(tm.cursorRow()?.id).toBe(203);
    expect(tm.pickedFiles()).toEqual([201]);
    expect(tm.found.value?.files.map((f) => f.id)).toEqual([201, 202, 203]);
  });
});

describe("a picture opened from Reading in Descriptions", () => {
  /** The tab over three described pictures. */
  async function listed() {
    const ctx = await started();
    ctx.fake.descriptions.rows = [11, 12, 13].map(described);
    const dv = await import("./descriptionsview");
    await import("./descriptionstab");
    ctx.tabs.openDescriptions();
    await vi.waitFor(() => expect(dv.rows.value.size).toBe(3));
    const rd = await import("./descriptionsreading");
    return { ...ctx, dv, rd };
  }

  it("is shown look only over the tab, walking the list's order", async () => {
    const { looks, tabs, v } = await listed();
    const open = tabs.tabs.value.length;
    looks.lookInDescriptions(12);
    expect(v.looking()).toBe(true);
    expect(v.list.value.from).toBe("descriptions");
    expect(v.ids()).toEqual([11, 12, 13]);
    expect(tabs.tabs.value).toHaveLength(open);
    expect(tabs.descriptionsShown()).toBe(true);
  });

  it("closes back in Reading at the picture ended on", async () => {
    const { dv, looks, rd, tabs, v } = await listed();
    await rd.openAt(0);
    looks.lookInDescriptions(11);
    v.step(1);
    v.step(1);
    v.run("back");
    expect(v.isOpen()).toBe(false);
    expect(tabs.descriptionsShown()).toBe(true);
    expect(rd.reading.value).toBe(true);
    expect(dv.chosenRow()?.file).toBe(13);
  });

  it("keeps the picked rows, whatever picture the viewer closes on", async () => {
    const { dv, looks, rd, v } = await listed();
    dv.flip(1);
    const picked = dv.pickedFiles();
    await rd.openAt(0);
    looks.lookInDescriptions(11);
    v.step(1);
    v.close();
    expect(dv.chosenRow()?.file).toBe(12);
    expect(dv.pickedFiles()).toEqual(picked);
  });
});
