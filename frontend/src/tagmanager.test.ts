// The tag manager's state (board 32) over a fake API.

import { describe, expect, it, vi } from "vitest";
import type { Tag } from "./api";
import { freshApi } from "./test/app";
import { controlsOf } from "./test/fakeApi";
import { rejection } from "./test/rejection";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const tag = (id: number, name: string, type: string, count: number, aliases: string[] = []): Tag => ({
  id,
  name,
  type,
  series: [],
  characters: 0,
  otherNames: [],
  count,
  suggested: 0,
  aliases,
  description: "",
  media: "any",
  byFace: false,
  foundByFace: 0,
  builtin: "",
  links: [],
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

  it("keeps the tags on as many files as the Files filter says, sorted by a heading, ties by name (board 50)", async () => {
    const tm = await import("./tagmanager");
    const ids = (files: Parameters<typeof tm.listed>[3], sort: Parameters<typeof tm.listed>[4]): number[] =>
      tm.listed(list, "all", "", files, sort).map((t) => t.id);
    const none = { key: "", dir: "ascending" } as const;
    expect(ids("few", none)).toEqual([2]);
    expect(ids("many", none)).toEqual([1]);
    expect(ids("none", none)).toEqual([3]);
    expect(ids("some", none)).toEqual([]);
    expect(ids("", { key: "files", dir: "descending" })).toEqual([1, 2, 3]);
    expect(ids("", { key: "name", dir: "ascending" })).toEqual([2, 3, 1]);
    expect(ids("", { key: "suggested", dir: "descending" })).toEqual([2, 3, 1]);
  });

  it("makes “On no file” and the Files filter one, and a kind at the left and the Kind filter one", async () => {
    const tm = await import("./tagmanager");
    tm.setFiles("none");
    expect(tm.shown.value).toBe("empty");
    tm.show("character");
    expect(tm.list.filters.value).toEqual({ kind: "character", files: "", rule: "" });
    tm.setFiles("many");
    expect(tm.shown.value).toBe("character");
    tm.show("empty");
    expect(tm.filesFilter()).toBe("none");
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
    expect(await tm.addSeries(lite.id)).toBe(true);
    expect(await tm.addSeries(lite.id)).toBe(false);
    expect(tm.current()?.series).toEqual([lite.id]);
    expect(api.setTagSeries).toHaveBeenCalledWith(rim.id, [lite.id]);
    expect(await tm.removeSeries(lite.id)).toBe(true);
    expect(api.setTagSeries).toHaveBeenLastCalledWith(rim.id, []);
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

describe("a refusal once another tag is chosen", () => {
  /** The problem the window shows. */
  const said = async (): Promise<string | undefined> => (await import("./problem")).problem.value?.reason;

  it("that comes late is the window's, and never offers the other tag's merge", async () => {
    const { api, tm, rim, lite, tmp } = await started();
    tm.choose(lite.id);
    let refuse: () => void = () => undefined;
    const taken = rejection("invalid", "tag_name_taken", { tag: String(rim.id), name: "rim light" });
    api.renameTag.mockImplementationOnce(() => new Promise((_yes, no) => (refuse = () => no(taken))));
    const renaming = tm.rename("rim light");
    tm.choose(tmp.id);
    refuse();
    expect(await renaming).toBe(false);
    expect(tm.nameTaken.value).toBeNull();
    expect(await said()).toBe("tag_name_taken");
  });

  it("that came before the other was chosen is said as the name typed goes, a kind's is not", async () => {
    const { tm, rim, lite, tmp } = await started();
    tm.choose(lite.id);
    await tm.rename("rim light");
    expect(tm.nameTaken.value?.id).toBe(rim.id);
    expect(await said()).toBeUndefined();
    tm.choose(tmp.id);
    expect(tm.nameTaken.value).toBeNull();
    expect(await said()).toBe("tag_name_taken");
    (await import("./problem")).problem.value = null;
    tm.choose(lite.id);
    await tm.setKind("artist");
    await tm.rename("rim light");
    expect(await tm.setKind("general")).toBe(false);
    expect(tm.nameTaken.value?.id).toBe(rim.id);
    tm.choose(tmp.id);
    expect(await said()).toBeUndefined();
  });

  it("of an other name or a link is not the other tag's either", async () => {
    const { api, tm, lite, tmp } = await started();
    tm.choose(lite.id);
    let refuse: () => void = () => undefined;
    const taken = rejection("invalid", "alias_taken");
    api.addTagAlias.mockImplementationOnce(() => new Promise((_yes, no) => (refuse = () => no(taken))));
    const adding = tm.addAlias("glow");
    tm.choose(tmp.id);
    refuse();
    expect(await adding).toBe(false);
    expect(tm.aliasProblem.value).toBeNull();
    expect(await said()).toBe("alias_taken");
    api.setTagLinks.mockRejectedValueOnce(rejection("invalid", "tag_link_refused"));
    await tm.setLinks([]);
    expect(tm.linkProblem.value).not.toBeNull();
    tm.choose(lite.id);
    expect(tm.linkProblem.value).toBeNull();
  });
});

describe("merging and deleting", () => {
  it("merges at once, without asking (ADR 0046 §9), and chooses the tag merged into", async () => {
    const { api, tm, rim, lite } = await started();
    tm.choose(lite.id);
    expect(await tm.merge(lite)).toBe(false); // into itself: nothing to do
    expect(api.mergeTags).not.toHaveBeenCalled();
    expect(await tm.merge(known(tm.tagById(rim.id)))).toBe(true);
    expect(api.mergeTags).toHaveBeenCalledWith(lite.id, rim.id);
    expect(tm.chosen.value).toBe(rim.id);
    expect(tm.current()).toMatchObject({ count: 3, aliases: ["rim lite"] });
  });

  it("deletes a tag, and every tag on no file, at once", async () => {
    const { api, tm, rim, tmp } = await started();
    tm.choose(rim.id);
    expect(await tm.remove(known(tm.tagById(rim.id)))).toBe(true);
    expect(tm.chosen.value).toBe(0);
    expect(await tm.removeEmpty([])).toBe(false);
    expect(await tm.removeEmpty([known(tm.tagById(tmp.id))])).toBe(true);
    expect(api.deleteEmptyTags).toHaveBeenCalledTimes(1);
    expect(api.deleteEmptyTags).toHaveBeenCalledWith([tmp.id]);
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
    expect(await tm.merge(rim, lite.id)).toBe(true);
    expect(api.mergeTags).toHaveBeenCalledWith(lite.id, rim.id);
    expect(tm.chosen.value).toBe(rim.id);
  });

  it("deletes the tags on no file but one only suggested", async () => {
    const { api, tm, tmp } = await started();
    const rin = await api.addNewTag([], "kagamine rin");
    controlsOf(api).suggest(rin.id, 11);
    await tm.load();
    expect(tm.tagById(rin.id)?.suggested).toBe(11);
    expect(await tm.removeEmpty(tm.tags.value)).toBe(true);
    expect(tm.tagById(tmp.id)).toBeUndefined();
    expect(tm.tagById(rin.id)?.name).toBe("kagamine rin");
  });
});
