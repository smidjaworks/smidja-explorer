// The search field over the fake API: chips made as tags are typed in a
// library folder and not outside it, the error for a name no tag has, and
// the lines of the strip and the empty state.

import { describe, expect, it, vi } from "vitest";
import type { SearchState } from "./api";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const state = (over: Partial<SearchState> = {}): SearchState => ({
  active: true,
  words: true,
  colours: false,
  scope: "below",
  unknownTags: [],
  unknownBatches: [],
  unknownKinds: [],
  unknownColours: [],
  unknownSizes: [],
  size: { asked: false, unknown: 0, unread: 0, others: 0 },
  sentence: { ready: false, asked: false, reason: "", tooLong: false, images: 0, read: 0, sources: [], described: 0 },
  people: [],
  unknownPeople: [],
  unknownSites: [],
  unknownSequences: [],
  noMinus: [],
  ...over,
});

/** The app in Pictures, a library folder or not, with the tag "rim light" on file 101. */
async function opened(library: boolean) {
  const all = await startedApp(async (api) => {
    const { controlsOf } = await import("./test/fakeApi");
    if (library) controlsOf(api).libraryFolder(4);
    await api.addNewTag([101], "rim light");
  });
  const tagging = await import("./tagging");
  await tagging.readVocabulary();
  const field = await import("./searchfield");
  vi.useFakeTimers();
  return { ...all, field };
}

describe("typing in a library folder", () => {
  it("makes a chip of a tag the library has once a space follows it, and sends it in the syntax", async () => {
    const { api, field } = await opened(true);
    const filtering = await import("./filtering");
    field.typeText("golden tag:rim_light ");
    expect(filtering.filter.value.terms).toEqual([{ key: "tag", value: "rim_light", negated: false }]);
    expect(filtering.filter.value.text).toBe("golden ");
    expect(field.chipName(filtering.filter.value.terms[0] ?? { key: "tag", value: "", negated: false })).toBe(
      "rim light",
    );
    await vi.runAllTimersAsync();
    expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ text: "tag:rim_light golden" }));
  });

  it("leaves a name no tag has in the text, and the error names it", async () => {
    const { s, field } = await opened(true);
    const filtering = await import("./filtering");
    field.typeText("tag:rim_lite ");
    expect(filtering.filter.value.terms).toEqual([]);
    await vi.runAllTimersAsync();
    expect(s.searched.value.search.unknownTags).toEqual(["rim_lite"]);
    expect(field.unknownText(s.searched.value.search)).toBe('No tag is named "rim lite".');
    expect(s.ids.value).toEqual([]);
  });

  it("offers the tags under the field and makes a chip of the one picked", async () => {
    const { field } = await opened(true);
    const filtering = await import("./filtering");
    field.typeText("tag:rim");
    const [first] = field.suggestions();
    expect(first?.label).toBe("tag:rim light");
    if (first) field.pickSuggestion(first);
    expect(filtering.filter.value.terms).toEqual([{ key: "tag", value: "rim light", negated: false }]);
    expect(filtering.filter.value.text).toBe("");
  });

  it("takes the last chip out on Backspace in the empty field, and only the text out on Escape", async () => {
    const { field } = await opened(true);
    const filtering = await import("./filtering");
    field.typeText("tag:rim_light ");
    field.typeText("site:pixiv ");
    expect(filtering.filter.value.terms.map((t) => t.key)).toEqual(["tag", "site"]);
    field.removeLastTerm();
    expect(filtering.filter.value.terms.map((t) => t.key)).toEqual(["tag"]);
    field.typeText("golden");
    field.clearText();
    expect(filtering.filter.value).toEqual(expect.objectContaining({ text: "" }));
    expect(filtering.filter.value.terms.map((t) => t.key)).toEqual(["tag"]);
  });
});

describe("typing outside the library", () => {
  it("makes no chip and offers no tag: the field matches names as before", async () => {
    const { field } = await opened(false);
    const filtering = await import("./filtering");
    field.typeText("tag:rim_light ");
    expect(filtering.filter.value.terms).toEqual([]);
    field.typeText("tag:rim");
    expect(field.suggestions()).toEqual([]);
  });
});

describe("what the search says", () => {
  it("names the first thing the library lacks, a tag before a batch before a kind", async () => {
    const searchfield = await import("./searchfield");
    expect(searchfield.unknownText(state())).toBeUndefined();
    expect(searchfield.unknownText(state({ unknownBatches: ["refs"], unknownKinds: ["gif"] }))).toBe(
      'No batch is labelled "refs".',
    );
    expect(searchfield.unknownText(state({ unknownKinds: ["gif"] }))).toBe('No kind of file is named "gif".');
    expect(searchfield.unknownText(state({ unknownSites: ["nowhere"] }))).toBe(
      'No file comes from the site "nowhere".',
    );
    expect(searchfield.unknownText(state({ unknownSequences: ["knight"] }))).toBe('No sequence is named "knight".');
    expect(searchfield.unknownText(state({ noMinus: ["-site:pixiv"] }))).toBe(
      '"-site:pixiv" does not work: a site, a batch, a kind or a sentence takes no minus.',
    );
    expect(searchfield.unknownText(state({ unknownPeople: ["sunset"], unknownTags: ["x"] }))).toBe(
      'No person is named "sunset".',
    );
  });

  it("counts the files where the search looked", async () => {
    const { foundText } = await import("./searchfield");
    expect(foundText(state(), 214, "Armor")).toBe("214 files match in Armor and the folders below it");
    expect(foundText(state({ scope: "folder" }), 1, "Armor")).toBe("1 file matches in Armor");
    expect(foundText(state({ scope: "library" }), 1086, "Armor")).toBe("1,086 files match in the library");
  });

  it("says nothing of a sentence when a name the library lacks stopped the search", async () => {
    const { foundText } = await import("./searchfield");
    const sentence = { ...state().sentence, ready: true, asked: true, images: 696, read: 696 };
    expect(foundText(state({ sentence }), 200, "lib")).toBe(
      "The 200 that fit best, of 696 images read in lib and its subfolders",
    );
    expect(foundText(state({ sentence: { ...sentence, images: 0, read: 0 }, unknownTags: ["zzqq"] }), 0, "lib")).toBe(
      "0 files match in lib and the folders below it",
    );
  });

  it("titles the empty state after where the search looked", async () => {
    const { emptyTitle } = await import("./searchfield");
    expect(emptyTitle(state(), "Armor")).toBe("Nothing matches in Armor and its subfolders");
    expect(emptyTitle(state({ scope: "library" }), "Armor")).toBe("Nothing matches in the library");
  });
});
