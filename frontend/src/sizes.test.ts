// The size terms as the UI reads them (board 114): the values Go reads,
// the chips' words, the popover's read-back and what it writes, the values
// offered while a key is typed, and a picture's size as shown.

import { describe, expect, it } from "vitest";
import * as st from "./searchterms";
import * as sz from "./sizes";
import { chipName } from "./sizesearch";

const term = (key: string, value: string, negated = false): sz.SizeTerm => ({ key, value, negated });

describe("a size value", () => {
  it("is read as Go reads it", () => {
    expect(sz.readSize("width", "1920")).toEqual({ form: "exact", from: "1920", to: "" });
    expect(sz.readSize("width", ">=1920")?.form).toBe("atLeast");
    expect(sz.readSize("height", "<800")?.form).toBe("under");
    expect(sz.readSize("long", "1000..2000")).toEqual({ form: "between", from: "1000", to: "2000" });
    expect(sz.readSize("long", "1000..")?.form).toBe("from");
    expect(sz.readSize("long", "..2000")?.form).toBe("upTo");
    expect(sz.readSize("ratio", "16:9")?.form).toBe("exact");
    expect(sz.readSize("ratio", "3/2")?.form).toBe("exact");
    expect(sz.readSize("ratio", ">1.5")?.form).toBe("over");
    expect(sz.readSize("orientation", "Landscape")?.from).toBe("landscape");
  });

  it("is none when Go would name it back", () => {
    for (const [key, value] of [
      ["width", "big"],
      ["width", "1,920"],
      ["width", "19.5"],
      ["width", "2000..1000"],
      ["width", ".."],
      ["width", ">="],
      ["ratio", "wide"],
      ["ratio", "16:0"],
      ["ratio", "0"],
      ["orientation", "tall"],
    ] as const)
      expect(sz.readSize(key, value), `${key}:${value}`).toBeUndefined();
  });
});

describe("a size chip", () => {
  it("says its term in words", () => {
    expect(chipName("width", "1000..2000")).toBe("Width 1,000 to 2,000");
    expect(chipName("width", ">=1920")).toBe("Width at least 1,920");
    expect(chipName("height", "<800")).toBe("Height under 800");
    expect(chipName("long", ">=2000")).toBe("Longer side at least 2,000");
    expect(chipName("long", "..2000")).toBe("Longer side at most 2,000");
    expect(chipName("ratio", "16:9")).toBe("Ratio 16:9");
    expect(chipName("ratio", ">1.5")).toBe("Ratio wider than 1.5");
    expect(chipName("orientation", "landscape")).toBe("Landscape");
  });

  it("is made from a finished term Go can read, with its minus, and not from one it cannot", () => {
    expect(st.complete("width:>=1920 ", [], true)?.term).toEqual({ key: "width", value: ">=1920", negated: false });
    expect(st.complete("-orientation:portrait", [], false)?.term).toEqual({
      key: "orientation",
      value: "portrait",
      negated: true,
    });
    expect(st.complete("ratio:16:9 ", [], true)?.term.value).toBe("16:9");
    expect(st.complete("width:big ", [], true)).toBeUndefined();
    expect(st.termText({ key: "width", value: ">=1920", negated: true })).toBe("-width:>=1920");
  });
});

describe("the popover", () => {
  it("reads a key of pixels back from the line, a minus aside", () => {
    const line = [term("width", ">1920"), term("height", "..800"), term("long", "500", true)];
    expect(sz.pixelRange(line, "width")).toEqual({ min: "1921", max: "" });
    expect(sz.pixelRange(line, "height")).toEqual({ min: "", max: "800" });
    expect(sz.pixelRange(line, "long")).toEqual({ min: "", max: "" });
  });

  it("writes one term from the two fields", () => {
    expect(sz.pixelValue({ min: "1000", max: "2000" })).toBe("1000..2000");
    expect(sz.pixelValue({ min: "1920", max: "" })).toBe(">=1920");
    expect(sz.pixelValue({ min: "", max: "800" })).toBe("<=800");
    expect(sz.pixelValue({ min: "640", max: "640" })).toBe("640");
    expect(sz.pixelValue({ min: "", max: " " })).toBeUndefined();
    expect(sz.pixelValue({ min: "big", max: "" })).toBeUndefined();
  });

  it("replaces the key's terms without a minus, or takes them out", () => {
    const line = [term("width", ">=10"), term("width", "<5", true), term("ratio", "16:9")];
    const made = (v: string): sz.SizeTerm => term("width", v);
    expect(sz.withSize(line, "width", "1..2", made)).toEqual([
      term("width", "<5", true),
      term("ratio", "16:9"),
      term("width", "1..2"),
    ]);
    expect(sz.withSize(line, "width", undefined, made)).toEqual([term("width", "<5", true), term("ratio", "16:9")]);
  });

  it("reads the orientation and an exact ratio back", () => {
    expect(sz.orientationOf([term("orientation", "Square")])).toBe("square");
    expect(sz.orientationOf([term("orientation", "square", true)])).toBeUndefined();
    expect(sz.ratioIn([term("ratio", "16:9")])).toBe("16:9");
    expect(sz.ratioIn([term("ratio", ">1.5")])).toBeUndefined();
  });
});

describe("typing a size key", () => {
  it("offers thresholds after a key of pixels and the values that fit after the others", () => {
    expect(st.typingSize("width:")?.choices).toEqual(sz.THRESHOLDS);
    expect(st.typingSize("golden -orientation:p")).toEqual({
      key: "orientation",
      negated: true,
      choices: ["portrait"],
    });
    expect(st.typingSize("ratio:1")?.choices).toEqual(["1:1", "16:9"]);
    expect(st.typingSize("ratio:2")?.choices).toEqual(["21:9", "2:3"]);
    expect(st.typingSize("golden")).toBeUndefined();
  });

  it("picks a value as a chip, the piece typed gone", () => {
    expect(st.pickSize("golden -width:>", "width", ">=1920")).toEqual({
      term: { key: "width", value: ">=1920", negated: true },
      text: "golden ",
    });
  });
});

describe("a picture's size as shown", () => {
  it("swaps the sides for a quarter turn and is not known for a video or a size not read", () => {
    expect(sz.shownSize({ width: 300, height: 200, turn: 1, kind: "image" })).toEqual({ width: 200, height: 300 });
    expect(sz.shownSize({ width: 300, height: 200, turn: 2, kind: "image" })).toEqual({ width: 300, height: 200 });
    expect(sz.shownSize({ width: 300, height: 200, turn: 0, kind: "video" })).toBeUndefined();
    expect(sz.shownSize({ width: 0, height: 0, turn: 0, kind: "image" })).toBeUndefined();
  });
});
