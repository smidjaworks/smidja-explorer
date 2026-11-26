// The tag manager's state (board 32) over a fake API.

import { describe, expect, it, vi } from "vitest";
import type { Tag } from "./api";
import { freshApi } from "./test/app";
import { controlsOf } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const tag = (id: number, name: string, type: string, count: number, aliases: string[] = []): Tag => ({
  id,
  name,
  type,
  parent: 0,
  count,
  suggested: 0,
  aliases,
  description: "",
});

/** The tag found, or the test fails. */
function known(found: Tag | undefined): Tag {
  if (!found) throw new Error("no such tag");
  return found;
}

/** Fresh modules with "rim light" on two files, "rim lite" on one and "tmp" on none. */
async function started() {
  const { api } = await freshApi();
  const tm = await import("./tagmanager");
  const rim = await api.addNewTag([201, 202], "rim light");
  const lite = await api.addNewTag([203], "rim lite");
  const tmp = await api.addNewTag([], "tmp");
  await tm.load();
  return { api, tm, rim, lite, tmp };
}

describe("what the table lists", () => {
  const list = [
    tag(1, "rim light", "general", 212, ["rimlight"]),
    tag(2, "Asuka", "character", 9),
    tag(3, "Eva", "series", 0, ["evangelion"]),
  ];

  it("counts every tag, each kind and the tags on no file", async () => {
    const tm = await import("./tagmanager");
    expect(tm.counts(list)).toMatchObject({ all: 3, empty: 1, general: 1, character: 1, series: 1, artist: 0 });
  });

  it("lists a kind, the tags on no file, and finds a tag by another name", async () => {
    const tm = await import("./tagmanager");
    expect(tm.listed(list, "character", "").map((t) => t.id)).toEqual([2]);
    expect(tm.listed(list, "empty", "").map((t) => t.id)).toEqual([3]);
    expect(tm.listed(list, "all", "EVANG").map((t) => t.id)).toEqual([3]);
    expect(tm.listed(list, "all", " rim ").map((t) => t.id)).toEqual([1]);
    expect(tm.listed(list, "general", "eva")).toEqual([]);
  });
});

describe("changes to a tag", () => {
  it("offers the merge when a rename takes a name the kind has", async () => {
    const { api, tm, rim, lite } = await started();
    tm.openOn(lite.id);
    expect(await tm.rename(" Rim  Light ")).toBe(false);
    expect(tm.nameTaken.value?.id).toBe(rim.id);
    expect(await tm.rename("rim lighting")).toBe(true);
    expect(tm.nameTaken.value).toBeNull();
    expect(tm.current()?.name).toBe("rim lighting");
    expect(api.renameTag).toHaveBeenLastCalledWith(lite.id, "rim lighting");
  });

  it("does the same for a change of kind, and gives a character a series", async () => {
    const { api, tm, rim, lite } = await started();
    tm.choose(rim.id);
    expect(await tm.setKind("character")).toBe(true);
    tm.choose(lite.id);
    await tm.rename("rim light");
    expect(tm.nameTaken.value).toBeNull(); // taken in another kind only
    expect(await tm.setKind("character")).toBe(false);
    expect(tm.nameTaken.value?.id).toBe(rim.id);
    expect(await tm.setKind("series")).toBe(true);
    tm.choose(rim.id);
    expect(await tm.setSeries(lite.id)).toBe(true);
    expect(tm.current()?.parent).toBe(lite.id);
    expect(api.setTagSeries).toHaveBeenCalledWith(rim.id, lite.id);
  });

  it("adds and removes another name, and shows a refused one", async () => {
    const { tm, rim, lite } = await started();
    tm.choose(rim.id);
    expect(await tm.addAlias("#Rim_Lighting")).toBe(true);
    expect(tm.current()?.aliases).toEqual(["rim lighting"]);
    tm.choose(lite.id);
    expect(await tm.addAlias("rim lighting")).toBe(false);
    expect(tm.aliasProblem.value?.reason).toBe("alias_taken");
    tm.choose(rim.id);
    expect(tm.aliasProblem.value).toBeNull();
    expect(await tm.removeAlias("rim lighting")).toBe(true);
    expect(tm.current()?.aliases).toEqual([]);
  });
});

describe("merging and deleting", () => {
  it("merges only once asked, and chooses the tag merged into", async () => {
    const { api, tm, rim, lite } = await started();
    tm.choose(lite.id);
    tm.askMerge(lite); // into itself: nothing to ask
    expect(tm.mergeInto.value).toBeNull();
    tm.askMerge(known(tm.tagById(rim.id)));
    expect(tm.asking()).toBe(true);
    tm.cancel();
    expect(api.mergeTags).not.toHaveBeenCalled();
    tm.askMerge(known(tm.tagById(rim.id)));
    expect(await tm.confirmMerge()).toBe(true);
    expect(api.mergeTags).toHaveBeenCalledWith(lite.id, rim.id);
    expect(tm.chosen.value).toBe(rim.id);
    expect(tm.current()).toMatchObject({ count: 3, aliases: ["rim lite"] });
  });

  it("deletes a tag, and every tag on no file, once asked", async () => {
    const { api, tm, rim, tmp } = await started();
    tm.choose(rim.id);
    tm.askDelete(known(tm.tagById(rim.id)));
    expect(await tm.confirmDelete()).toBe(true);
    expect(tm.chosen.value).toBe(0);
    tm.askDelete("empty");
    expect(await tm.confirmDelete()).toBe(true);
    expect(api.deleteEmptyTags).toHaveBeenCalledTimes(1);
    expect(tm.tagById(tmp.id)).toBeUndefined();
    expect(tm.tags.value.map((t) => t.name)).toEqual(["rim lite"]);
  });
});

describe("reading the list", () => {
  it("keeps the newest list when an older read answers after it", async () => {
    const { api, tm, rim } = await started();
    const before = await api.managedTags();
    let answer: () => void = () => undefined;
    vi.mocked(api.managedTags).mockImplementationOnce(() => new Promise((yes) => (answer = () => yes(before))));
    const older = tm.load();
    await api.renameTag(rim.id, "rim glow");
    await tm.load();
    answer();
    await older;
    expect(tm.tagById(rim.id)?.name).toBe("rim glow");
  });

  it("lets a question go when a tag it is about is gone, so the keys are not held by a dialog not drawn", async () => {
    const { api, tm, rim, lite, tmp } = await started();
    tm.choose(rim.id);
    tm.askMerge(known(tm.tagById(lite.id)));
    await api.deleteTag(rim.id);
    await tm.load();
    expect(tm.mergeInto.value).toBeNull();
    tm.askDelete(known(tm.tagById(tmp.id)));
    await api.deleteTag(tmp.id);
    await tm.load();
    expect(tm.deleting.value).toBeNull();
    expect(tm.asking()).toBe(false);
  });
});

describe("the second half (board 38)", () => {
  it("counts a tag only suggested as on a file, so On no file spares it", async () => {
    const tm = await import("./tagmanager");
    const rin = { ...tag(1, "kagamine rin", "character", 0), suggested: 11 };
    const tmp = tag(2, "tmp", "general", 0);
    expect(tm.counts([rin, tmp]).empty).toBe(1);
    expect(tm.listed([rin, tmp], "empty", "").map((t) => t.id)).toEqual([2]);
    expect(tm.listed([rin, tmp], "dupes", "")).toEqual([]);
  });

  it("merges one tag of a pair into the other, whichever tag is chosen", async () => {
    const { api, tm, rim, lite, tmp } = await started();
    tm.choose(tmp.id);
    tm.askMerge(rim, lite.id);
    expect(tm.mergeSource()?.name).toBe("rim lite");
    expect(await tm.confirmMerge()).toBe(true);
    expect(api.mergeTags).toHaveBeenCalledWith(lite.id, rim.id);
    expect(tm.chosen.value).toBe(rim.id);
  });

  it("deletes the tags on no file but one only suggested", async () => {
    const { api, tm, tmp } = await started();
    const rin = await api.addNewTag([], "kagamine rin");
    controlsOf(api).suggest(rin.id, 11);
    await tm.load();
    expect(tm.tagById(rin.id)?.suggested).toBe(11);
    tm.askDelete("empty");
    expect(await tm.confirmDelete()).toBe(true);
    expect(tm.tagById(tmp.id)).toBeUndefined();
    expect(tm.tagById(rin.id)?.name).toBe("kagamine rin");
  });
});
