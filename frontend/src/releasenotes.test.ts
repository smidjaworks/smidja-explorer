import { describe, expect, it } from "vitest";
import { parseInline, parseNotes } from "./releasenotes";

describe("release notes", () => {
  it("reads headings, list items and paragraphs", () => {
    const blocks = parseNotes(
      "## New\n\n- Search by size\n* The Cards view\n1. Czech\n\nA line\nwrapped.\n\n---\n### Fixed ##\n",
    );
    expect(blocks.map((b) => [b.kind, b.runs.map((r) => r.text).join("")])).toEqual([
      ["heading", "New"],
      ["item", "Search by size"],
      ["item", "The Cards view"],
      ["item", "Czech"],
      ["text", "A line wrapped."],
      ["heading", "Fixed"],
    ]);
  });

  it("shows links and images as their text, and drops HTML", () => {
    const runs = parseInline("See [the page](https://example.com) and ![a picture](x.png) <b>now</b> `code`");
    expect(runs.map((r) => r.text).join("")).toBe("See the page and a picture now code");
  });

  it("keeps bold and italic", () => {
    expect(parseInline("a **b** _c_ d")).toEqual([
      { text: "a ", strong: false, em: false },
      { text: "b", strong: true, em: false },
      { text: " ", strong: false, em: false },
      { text: "c", strong: false, em: true },
      { text: " d", strong: false, em: false },
    ]);
  });

  it("has nothing for empty notes", () => {
    expect(parseNotes("  \n\n")).toEqual([]);
  });
});
