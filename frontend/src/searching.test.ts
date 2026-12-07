// What a search shows beside its files: the excerpts as marked lines,
// the matches fetched for the rows on screen only, the index's progress,
// the count over the whole library, and "Best match" falling back.

import { describe, expect, it, onTestFinished, vi } from "vitest";
import type { RowMatch } from "./api";
import { markParts } from "./ui";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const match = (over: Partial<RowMatch> = {}): RowMatch => ({
  id: 101,
  field: "title",
  excerpt: "Golden armor at dusk",
  cutStart: false,
  cutEnd: false,
  marks: [
    { start: 0, end: 6 },
    { start: 7, end: 12 },
  ],
  ...over,
});

/** The marked words of a line, as Marked draws them. */
const markedWords = (line: { text: string; marks: { start: number; end: number }[] }): string[] =>
  markParts(line.text, line.marks)
    .filter((p) => p.marked)
    .map((p) => p.text);

/** The app started in Pictures, made a library folder, with a search typed. */
async function searchedFor(text: string) {
  const all = await startedApp(async (api) => {
    const { controlsOf } = await import("./test/fakeApi");
    controlsOf(api).libraryFolder(4);
  });
  const searching = await import("./searching");
  onTestFinished(searching.listen());
  all.filtering.changeFilter({ ...all.filtering.filter.value, text });
  await vi.waitFor(() => expect(all.s.searched.value.text).toBe(text));
  return { ...all, searching };
}

describe("excerpts", () => {
  it("marks the words of an excerpt in a list cell, after the mark of text cut before it", async () => {
    const { excerptLine } = await import("./searching");
    const plain = excerptLine(match());
    expect(plain.text).toBe("Golden armor at dusk");
    expect(markedWords(plain)).toEqual(["Golden", "armor"]);
    const cut = excerptLine(match({ cutStart: true, cutEnd: true }));
    expect(cut.text).toBe("…Golden armor at dusk…");
    expect(markedWords(cut)).toEqual(["Golden", "armor"]);
  });

  it("names the field in a tile's caption, even when its name holds the same words", async () => {
    const { captionLine } = await import("./searching");
    const title = captionLine(match({ cutEnd: true }));
    expect(title.text).toBe("Title: Golden armor at dusk…");
    expect(markedWords(title)).toEqual(["Golden", "armor"]);
    const name = captionLine(match({ field: "name", excerpt: "Name", marks: [{ start: 0, end: 4 }] }));
    expect(name.text).toBe("Name: Name");
    expect(name.marks).toEqual([{ start: 6, end: 10 }]);
  });

  it("names a field the catalogue does not know by its code", async () => {
    const { fieldName } = await import("./searching");
    expect(fieldName("sidecar_tag")).toBe("Sidecar");
    expect(fieldName("new_field")).toBe("new_field");
  });
});

describe("where the rows matched", () => {
  it("is asked for the rows on screen only, each once, while words are searched", async () => {
    const { api, fake, searching } = await searchedFor("file");
    fake.search.matches.set(102, match({ id: 102 }));
    searching.needMatches([101, 102]);
    await vi.waitFor(() => expect(searching.matchOf(102)?.field).toBe("title"));
    expect(api.matches).toHaveBeenLastCalledWith([101, 102], "file");
    expect(searching.matchOf(101)).toBeUndefined();
    searching.needMatches([102, 103]);
    expect(api.matches).toHaveBeenLastCalledWith([103], "file");
    expect(api.matches).toHaveBeenCalledTimes(2);
  });

  it("is not asked without words, and is dropped when the text changes", async () => {
    const { api, s, searching } = await searchedFor("tag:x");
    const filtering = await import("./filtering");
    searching.needMatches([101]);
    expect(api.matches).not.toHaveBeenCalled();
    filtering.changeFilter({ ...filtering.filter.value, text: "file" });
    await vi.waitFor(() => expect(s.searched.value.search.words).toBe(true));
    searching.needMatches([101]);
    expect(api.matches).toHaveBeenLastCalledWith([101], "file");
  });
});

describe("the index", () => {
  it("says how much it covers while it is filled, and nothing once it is full", async () => {
    const { coverText, building } = await import("./searching");
    expect(coverText({ rev: 1, files: 148212, indexed: 31960 })).toBe(
      "Text search covers 31,960 of 148,212 files so far. Names and tags are searched in all of them.",
    );
    expect(coverText({ rev: 2, files: 148212, indexed: 148212 })).toBeNull();
    expect(coverText(null)).toBeNull();
    expect(building({ rev: 1, files: 1, indexed: 0 })).toBe(true);
  });

  it("follows search.index, an older state never replacing a newer one", async () => {
    const { fake, searching } = await searchedFor("file");
    await vi.waitFor(() => expect(searching.index.value).not.toBeNull());
    fake.searchIndex(10, 4);
    expect(searching.index.value).toEqual({ rev: 1, files: 10, indexed: 4 });
    fake.searchIndex(10, 10);
    expect(searching.building(searching.index.value)).toBe(false);
  });
});

describe("the strip and the order", () => {
  it("counts the search over the whole library while it looks narrower", async () => {
    const { api, searching } = await searchedFor("file");
    await vi.waitFor(() => expect(searching.libraryCount.value).toBe(64));
    expect(api.filesIn).toHaveBeenCalledWith(4, expect.objectContaining({ scope: "library", text: "file" }));
  });

  it("sends best match first while words are searched, and falls back when they go", async () => {
    const { api } = await searchedFor("file");
    const sorting = await import("./sorting");
    const filtering = await import("./filtering");
    filtering.setBestMatch(true);
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(
        4,
        expect.objectContaining({ order: [{ key: "match", ascending: false }, ...sorting.order.value] }),
      ),
    );
    filtering.changeFilter({ ...filtering.filter.value, text: "tag:x" });
    await vi.waitFor(() => expect(filtering.filter.value.bestMatch).toBe(false));
    expect(sorting.order.value).toEqual([{ key: "created", ascending: false }]);
  });

  it("drops best match when a key is chosen, and lists the folder alone again when the search is cleared", async () => {
    const { api, s } = await searchedFor("file");
    const sorting = await import("./sorting");
    const filtering = await import("./filtering");
    expect(api.filesIn).toHaveBeenCalledWith(4, expect.objectContaining({ scope: "below", text: "file" }));
    filtering.setBestMatch(true);
    sorting.quickSort("created");
    expect(filtering.filter.value.bestMatch).toBe(false);
    filtering.changeFilter({ ...filtering.filter.value, text: "" });
    await vi.waitFor(() => expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ scope: "" })));
    expect(s.searched.value.search.active).toBe(false);
  });
});
