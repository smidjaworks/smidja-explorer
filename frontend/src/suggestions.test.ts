// The suggestions in the viewer's panel (board 39) over a fake API, with Art
// open: the files 260 down to 201. What waits on file 260 is set per test.

import { describe, expect, it, vi } from "vitest";
import type { Candidate, EntryKind, ReviewEntry } from "./api";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** An entry as Go sends it: a tag of a kind, from a sidecar, as sure as given. */
function entry(kind: EntryKind, key: string, tags: readonly number[], score = 0.9, more: Partial<ReviewEntry> = {}) {
  const candidates: Candidate[] = tags.map((tag) => ({
    tag,
    score,
    evidence: [{ producer: "sidecar", format: "txt", from: "tag", text: `t${tag}`, score }],
  }));
  return { kind, key, item: 0, type: "general", name: "", score, candidates, disagreed: [], ...more };
}

const miku = entry("suggested", ",10,", [10], 0.9, { type: "character" });
const hair = entry("suggested", ",11,", [11], 0.8);
const twin = entry("unsure", ",12,", [12], 0.5);
const artist = entry("conflict", ",20,21,", [20, 21], 0.8, { type: "artist" });
const newName = entry("unresolved", "x", [0], 0.85, { type: "artist", name: "x" });
const ignored = entry("ignored", "highres", [0], 0, { name: "highres" });

/** Art open, in the library or not, with these entries on file 260, and the viewer on it. */
async function shown(entries: readonly ReviewEntry[], library = true, due = false) {
  const { api, fake } = await freshApi();
  if (library) fake.libraryFolder(5);
  fake.review.onFile.set(260, { file: 260, entries, due });
  const s = await import("./state");
  const v = await import("./viewer");
  const sugg = await import("./suggestions");
  const meta = await import("./metadata");
  await s.openDir(5);
  v.open(260);
  if (library) await vi.waitFor(() => expect(sugg.shown.value?.file).toBe(260));
  return { api, fake, s, v, sugg, meta };
}

describe("the parts", () => {
  it("sorts what waits into the panel's parts and says how the tags part stands", async () => {
    const sugg = await import("./suggestions");
    const parts = sugg.partsOf([ignored, twin, miku, artist, newName, hair]);
    expect(parts.suggested).toEqual([miku, hair]);
    expect(parts.unsure).toEqual([twin]);
    expect(parts.conflicts).toEqual([artist]);
    expect(parts.names).toEqual([newName]);
    expect(parts.ignored).toEqual([ignored]);
    expect(sugg.standing(false, null)).toBe("outside");
    expect(sugg.standing(true, null)).toBe("reading");
    expect(sugg.standing(true, { file: 1, entries: [ignored], due: false })).toBe("none");
    expect(sugg.standing(true, { file: 1, entries: [], due: true })).toBe("due");
    expect(sugg.standing(true, { file: 1, entries: [miku], due: true })).toBe("waiting");
    expect(sugg.standing(true, { file: 1, entries: [], due: true }, true)).toBe("none"); // marked again by an answer
  });

  it("confirms all suggestions but no Not sure item, and finds the first item in the review screen's order", async () => {
    const sugg = await import("./suggestions");
    expect(sugg.confirmable([miku, twin, hair, artist])).toEqual([10, 11]);
    expect(sugg.firstItem([newName, artist, twin, ignored])).toBe(twin);
    const general = entry("suggested", ",30,", [30]);
    expect(sugg.firstItem([general, miku])).toBe(miku); // a character comes before a general tag
    expect(sugg.firstItem([ignored])).toBeUndefined();
  });
});

describe("reading", () => {
  it("reads what waits on a library file when it is shown, and again when its tags change or the counts do", async () => {
    const { api, sugg } = await shown([miku]);
    expect(api.fileReview).toHaveBeenCalledTimes(1);
    sugg.tagsChanged([999], false);
    expect(api.fileReview).toHaveBeenCalledTimes(1);
    sugg.tagsChanged([260], false);
    sugg.countsChanged();
    expect(api.fileReview).toHaveBeenCalledTimes(3);
  });

  it("reads nothing for a file outside the library, and stands outside", async () => {
    const { api, sugg } = await shown([miku], false);
    expect(sugg.standingNow()).toBe("outside");
    sugg.tagsChanged([], true);
    await sugg.confirmAll();
    expect(api.fileReview).not.toHaveBeenCalled();
    expect(api.confirmFile).not.toHaveBeenCalled();
  });

  it("says not read yet while the merge has still to read the file", async () => {
    const { sugg } = await shown([], true, true);
    expect(sugg.standingNow()).toBe("due");
  });

  it("forgets the file when the viewer closes", async () => {
    const { sugg, v } = await shown([miku]);
    v.close();
    expect(sugg.shown.value).toBeNull();
  });
});

describe("answers", () => {
  it("confirms and rejects one tag on the file, then reads it and its tags again", async () => {
    const { api, sugg } = await shown([miku, hair]);
    const details = api.detail.mock.calls.length;
    await sugg.confirm(10);
    expect(api.confirmTag).toHaveBeenCalledWith([260], 10);
    expect(sugg.shown.value?.entries).toEqual([hair]);
    expect(api.detail.mock.calls.length).toBe(details + 1);
    await sugg.reject(11);
    expect(api.rejectTag).toHaveBeenCalledWith([260], 11);
    expect(sugg.shown.value?.entries).toEqual([]);
  });

  it("confirms all suggested in one call, leaving Not sure items out; A in the viewer does the same", async () => {
    const { api, sugg, v } = await shown([miku, twin, hair]);
    v.run("confirmAll");
    await vi.waitFor(() => expect(api.confirmFile).toHaveBeenCalledTimes(1));
    expect(api.confirmFile).toHaveBeenCalledWith(260, [10, 11]);
    expect(api.confirmTag).not.toHaveBeenCalled();
    await vi.waitFor(() => expect(sugg.shown.value?.entries).toEqual([twin]));
    await sugg.confirmAll(); // nothing suggested is left
    expect(api.confirmFile).toHaveBeenCalledTimes(1);
  });

  it("answers a conflict with a candidate or Neither, and a new name in place", async () => {
    const { api, sugg } = await shown([artist, newName]);
    await sugg.pick(",20,21,", 20);
    expect(api.pickTag).toHaveBeenCalledWith([260], ",20,21,", 20);
    await sugg.createTag(newName);
    expect(api.createTags).toHaveBeenCalledWith([{ key: "x", name: "x", kind: "artist" }]);
    expect(sugg.shown.value?.entries).toEqual([]);
  });

  it("makes a character with its proposed series in one call, though another kind has the name of the series", async () => {
    const eva = entry("unresolved", "asuka", [0], 0.9, { type: "character", name: "asuka", series: ["Eva"] });
    const { api, sugg } = await shown([eva]);
    const hero = await api.addNewTag([], "Eva"); // a general tag of the name
    const tagging = await import("./tagging");
    await tagging.readVocabulary();
    await sugg.createTag(eva);
    const series = (await api.tags()).find((t) => t.type === "series");
    expect(series?.name).toBe("Eva");
    expect(series?.id).not.toBe(hero.id);
    expect(api.createTags).toHaveBeenCalledWith([
      { key: "asuka", name: "asuka", kind: "character", series: [series?.id] },
    ]);
    expect(api.setTagSeries).not.toHaveBeenCalled();
  });

  it("ignores a new name with Not a tag", async () => {
    const { api, sugg } = await shown([newName]);
    await sugg.notATag(newName);
    expect(api.notATag).toHaveBeenCalledWith(["x"]);
    expect(sugg.shown.value?.entries).toEqual([]);
  });
});

describe("Why", () => {
  it("folds closed at first, is kept, and opens on a tag from the chip's menu", async () => {
    const { api, sugg, meta } = await shown([miku]);
    expect(meta.panel.value.why).toBe(false);
    sugg.openMenu({ tag: 10 }, { x: 4, y: 5 });
    expect(sugg.menu.value?.tag).toBe(10);
    sugg.explain(10);
    expect(sugg.menu.value).toBeNull();
    expect(sugg.whyTag.value).toBe(10);
    expect(meta.panel.value.why).toBe(true);
    expect(api.savePanel).toHaveBeenLastCalledWith(expect.objectContaining({ why: true }));
    sugg.setWhyOpen(false);
    expect(sugg.whyTag.value).toBe(0);
    expect(meta.panel.value.why).toBe(false);
  });
});
