import { describe, expect, it } from "vitest";
import { MAX_LINE, parseInline, parseNotes } from "./releasenotes";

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

  it("parses hostile notes in linear time", () => {
    const inputs = [
      "# a" + " ".repeat(100_000) + "b",
      "- a" + " ".repeat(100_000) + "\u2028b",
      "[".repeat(100_000),
      "<".repeat(100_000),
      "![".repeat(50_000),
      ("# a" + " ".repeat(4000) + "b\n").repeat(32),
      ("[a](" + "x".repeat(60) + " <" + "_*".repeat(30) + "\n").repeat(800),
    ];
    for (const text of inputs) {
      const started = performance.now();
      parseNotes(text);
      expect(performance.now() - started).toBeLessThan(100);
    }
  });

  it("cuts a very long line", () => {
    const blocks = parseNotes("x".repeat(MAX_LINE * 3));
    expect(blocks[0]?.runs[0]?.text.length).toBe(MAX_LINE);
  });

  it("keeps a heading's closing marks only when they are part of the text", () => {
    const heads = parseNotes("# C#\n\n## Fixed ##\n\n#No heading").map((b) => [b.kind, b.runs[0]?.text]);
    expect(heads).toEqual([
      ["heading", "C#"],
      ["heading", "Fixed"],
      ["text", "#No heading"],
    ]);
  });

  it("parses the same text once", () => {
    const text = "## Kept\n- once";
    expect(parseNotes(text)).toBe(parseNotes(text));
  });
});
