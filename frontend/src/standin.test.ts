import { describe, expect, it } from "vitest";
import { isSmall, isStandIn, shownText, smallText, summaryWord } from "./standin";

describe("a stand-in in words (board 81)", () => {
  const raw = { source: "embedded-jpeg", width: 1620, height: 1080 };
  const thumb = { source: "embedded-thumbnail", width: 113, height: 160 };

  it("is a stand-in only with a source", () => {
    expect(isStandIn(raw)).toBe(true);
    expect(isStandIn({ source: "", width: 0, height: 0 })).toBe(false);
    expect(isStandIn(undefined)).toBe(false);
  });

  it("is small below 512 pixels on its long side", () => {
    expect(isSmall(thumb)).toBe(true);
    expect(isSmall({ ...raw, width: 511, height: 300 })).toBe(true);
    expect(isSmall({ ...raw, width: 300, height: 512 })).toBe(false);
    expect(summaryWord(thumb)).toBe("small preview");
    expect(summaryWord(raw)).toBe("preview");
  });

  it("names each source in its own words, with the preview's size", () => {
    expect(shownText(raw)).toBe("The camera's embedded preview, 1,620 × 1,080. The raw data is not decoded.");
    expect(shownText(thumb)).toBe("The file's thumbnail, 113 × 160");
    expect(shownText({ source: "canvas-preview", width: 1448, height: 2048 })).toBe(
      "The canvas preview, 1,448 × 2,048",
    );
    expect(shownText({ source: "merged-image", width: 2048, height: 1024 })).toBe(
      "The file's merged image, 2,048 × 1,024",
    );
    expect(shownText({ source: "new-kind", width: 10, height: 20 })).toBe("An embedded preview, 10 × 20");
  });

  it("says why a preview is small and what helps", () => {
    expect(smallText(thumb)).toMatch(/^This file was saved without maximum compatibility, so it carries a 160-pixel/);
    expect(smallText({ source: "embedded-jpeg", width: 256, height: 170 })).toBe(
      "The file carries only a 256-pixel preview. Tags and find similar read that.",
    );
  });
});
