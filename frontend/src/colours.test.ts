// Search by colour over the fake API (board 78): a swatch picks and unpicks,
// picking Best match; the colours searched are kept as recent ones; a
// typed value that is no colour is named under the field; outside the
// library color: is an error; the palettes of the rows on screen come
// while a colour is searched; the picker's grid moves with the arrows.

import { describe, expect, it, onTestFinished, vi } from "vitest";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The app in Pictures, a library folder or not. */
async function opened(library: boolean) {
  const all = await startedApp(async (api) => {
    const { controlsOf } = await import("./test/fakeApi");
    if (library) controlsOf(api).libraryFolder(4);
  });
  const colours = await import("./colours");
  const field = await import("./searchfield");
  const palettes = await import("./palettes");
  vi.useFakeTimers();
  onTestFinished(() => void vi.useRealTimers());
  return { ...all, colours, field, palettes };
}

describe("picking a colour", () => {
  it("puts it in the line with Best match, keeps it as recent, and a second press takes it out", async () => {
    const { api, s, colours } = await opened(true);
    const filtering = await import("./filtering");
    colours.toggle("#2f6fb5");
    expect(filtering.filter.value.terms).toEqual([{ key: "color", value: "#2f6fb5", negated: false }]);
    expect(filtering.filter.value.bestMatch).toBe(true);
    await vi.runAllTimersAsync();
    expect(api.saveRecentColour).toHaveBeenCalledWith("#2f6fb5");
    expect(colours.recent()).toEqual(["#2f6fb5"]);
    expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ text: "color:#2f6fb5" }));
    expect(s.searched.value.search.colours).toBe(true);
    colours.toggle("#2f6fb5");
    expect(filtering.filter.value.terms).toEqual([]);
  });

  it("takes a typed hex code, and Clear takes every colour out", async () => {
    const { colours } = await opened(true);
    const filtering = await import("./filtering");
    expect(colours.addTyped("teal")).toBe(false);
    expect(colours.addTyped("C33")).toBe(true);
    filtering.changeFilter({
      ...filtering.filter.value,
      terms: [...filtering.filter.value.terms, { key: "color", value: "#151515", negated: true }],
    });
    expect(colours.picked()).toEqual(["#cc3333"]);
    expect(colours.any()).toBe(true);
    colours.clear();
    expect(colours.any()).toBe(false);
  });
});

describe("typing a colour", () => {
  it("makes chips of color: with two codes, picking Best match and keeping both", async () => {
    const { api, field } = await opened(true);
    const filtering = await import("./filtering");
    field.typeText("harbour color:#c03030,2f6fb5 ");
    expect(filtering.filter.value.terms.map((t) => t.value)).toEqual(["#c03030", "#2f6fb5"]);
    expect(filtering.filter.value.text).toBe("harbour ");
    expect(filtering.filter.value.bestMatch).toBe(true);
    expect(field.chipName(filtering.filter.value.terms[0] ?? { key: "color", value: "", negated: false })).toBe(
      "Colour: #c03030",
    );
    await vi.runAllTimersAsync();
    expect(api.saveRecentColour).toHaveBeenCalledTimes(2);
  });

  it("names a value that is no colour under the field", async () => {
    const { s, field } = await opened(true);
    const filtering = await import("./filtering");
    field.typeText("color:teal ");
    await vi.runAllTimersAsync();
    expect(filtering.filter.value.terms).toEqual([]);
    expect(field.unknownText(s.searched.value.search)).toBe(
      'Not a colour: "teal". A colour is a hex code, as #1f8f86.',
    );
  });

  it("offers the recent colours while color: is typed, and is an error outside the library", async () => {
    const lib = await opened(true);
    lib.colours.toggle("#b3402a");
    await vi.runAllTimersAsync();
    lib.filtering.setFilterText("color:b3");
    expect(lib.field.colourSuggestions()).toEqual(["#b3402a"]);
    lib.field.pickRecentColour("#b3402a");
    expect(lib.filtering.filter.value.text).toBe("");
    expect(lib.field.libraryOnlyError()).toBeUndefined();
  });

  it("says outside the library that colours are searched in library folders", async () => {
    const { field } = await opened(false);
    const filtering = await import("./filtering");
    filtering.setFilterText("color:#c03030");
    expect(field.colourSuggestions()).toBeUndefined();
    expect(field.libraryOnlyError()).toBe("Search by colour works in library folders.");
  });
});

describe("the palettes of the rows", () => {
  it("are asked for the rows on screen only while a colour is searched, the band found marked", async () => {
    const { api, s, colours, palettes } = await opened(true);
    const { controlsOf } = await import("./test/fakeApi");
    controlsOf(api).palette.palettes.set(101, [
      { hex: "#2f6fb5", share: 380 },
      { hex: "#c62828", share: 210 },
    ]);
    palettes.needPalettes([101]);
    expect(api.palettes).not.toHaveBeenCalled();
    colours.toggle("#2f6fb5");
    await vi.runAllTimersAsync();
    palettes.needPalettes([101, 102]);
    await vi.runAllTimersAsync();
    expect(api.palettes).toHaveBeenCalledWith([101, 102], s.searched.value.text);
    expect(palettes.rowPalette(101)?.matched).toBe("#2f6fb5");
    expect(palettes.stripOf(palettes.rowPalette(101)?.swatches ?? [])[0]?.title).toBe("#2f6fb5 · 38%");
  });
});

describe("the picker's grid", () => {
  it("moves with the arrows by one and by a row, and stops at its edges", async () => {
    const { colours } = await opened(true);
    expect(colours.moveIn(0, "ArrowRight", 24)).toBe(1);
    expect(colours.moveIn(0, "ArrowDown", 24)).toBe(8);
    expect(colours.moveIn(0, "ArrowUp", 24)).toBe(0);
    expect(colours.moveIn(23, "ArrowDown", 24)).toBe(23);
    expect(colours.moveIn(5, "End", 24)).toBe(23);
    expect(colours.moveIn(5, "Home", 24)).toBe(0);
    expect(colours.moveIn(5, "a", 24)).toBeUndefined();
  });
});
