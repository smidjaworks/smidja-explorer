import { describe, expect, it } from "vitest";
import {
  hasNoPreview,
  isSmall,
  isStandIn,
  loadedSize,
  noPreviewText,
  shownText,
  smallText,
  summaryWord,
  undrawnOf,
} from "./standin";

describe("a stand-in in words (board 81)", () => {
  const raw = { source: "embedded-jpeg", width: 1620, height: 1080, adapter: "" };
  const thumb = { source: "embedded-thumbnail", width: 113, height: 160, adapter: "" };

  it("is a stand-in only with a source", () => {
    expect(isStandIn(raw)).toBe(true);
    expect(isStandIn({ source: "", width: 0, height: 0, adapter: "raw" })).toBe(false);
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
    expect(shownText(raw, "")).toBe("The camera's embedded preview, 1,620 × 1,080. The raw data is not decoded.");
    expect(shownText(thumb, "")).toBe("The file's thumbnail, 113 × 160");
    expect(shownText({ source: "canvas-preview", width: 1448, height: 2048, adapter: "" }, "")).toBe(
      "The canvas preview, 1,448 × 2,048",
    );
    expect(shownText({ source: "merged-image", width: 2048, height: 1024, adapter: "" }, "")).toBe(
      "The file's merged image, 2,048 × 1,024",
    );
    expect(shownText({ source: "board-thumbnail", width: 256, height: 256, adapter: "" }, "")).toBe(
      "The board's thumbnail, 256 × 256",
    );
    expect(shownText({ source: "new-kind", width: 10, height: 20, adapter: "" }, "")).toBe(
      "An embedded preview, 10 × 20",
    );
    expect(shownText({ source: "extension", width: 2048, height: 1024, adapter: "extension" }, "Voxel viewer")).toBe(
      "A picture made by Voxel viewer, 2,048 × 1,024",
    );
  });

  it("never tells the preview's size as the file's", () => {
    const loaded = { width: 256, height: 256 };
    expect(loadedSize({ standIn: "board-thumbnail" }, loaded)).toBeUndefined();
    expect(loadedSize({ standIn: "" }, loaded)).toBe(loaded);
  });

  it("says why a preview is small and what helps", () => {
    expect(smallText(thumb)).toMatch(/^This file was saved without maximum compatibility, so it carries a 160-pixel/);
    expect(smallText({ source: "board-thumbnail", width: 256, height: 256, adapter: "" })).toMatch(
      /^PureRef keeps a 256-pixel thumbnail/,
    );
    expect(smallText({ source: "embedded-jpeg", width: 256, height: 170, adapter: "" })).toBe(
      "The file carries only a 256-pixel preview. Tags and find similar read that.",
    );
  });
});

describe("a file without an embedded preview (board 81, rule 6)", () => {
  it("is one whose thumbnail failed with no_preview, not with any other code", () => {
    expect(hasNoPreview({ undrawn: "", thumbFailed: "no_preview" })).toBe(true);
    expect(hasNoPreview({ undrawn: "", thumbFailed: "unsupported" })).toBe(false);
    expect(hasNoPreview({ undrawn: "", thumbFailed: "" })).toBe(false);
  });

  it("is one its extension has no picture of, whatever its thumbnail said (board 249)", () => {
    expect(hasNoPreview({ undrawn: "waiting", thumbFailed: "" })).toBe(true);
    expect(undrawnOf({ undrawn: "unreadable" })).toBe("unreadable");
    expect(undrawnOf({ undrawn: "" })).toBeUndefined();
  });

  it("is said in its format's words, or in plain ones for a format the screen does not know", () => {
    expect(noPreviewText("raw")).toBe(
      "This file carries only the camera's raw data, and the app does not decode raw data.",
    );
    expect(noPreviewText("psd")).toMatch(/^This file carries neither its merged image nor a thumbnail/);
    expect(noPreviewText("clip")).toBe("This file carries no canvas preview, and the app does not read its layers.");
    expect(noPreviewText("pureref")).toMatch(/^This board carries no thumbnail\./);
    expect(noPreviewText("krita")).toMatch(/^This file carries neither its merged image nor a preview/);
    expect(noPreviewText("")).toBe("This file carries no picture of itself that the app can show.");
  });
});
