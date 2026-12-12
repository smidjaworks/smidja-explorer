// A tag's context (board 111): the tooltip's first sentence, a link's host
// and address check, the order of the links, and the tags used often
// without a description.

import { describe, expect, it } from "vitest";
import type { Tag } from "./api";
import { firstSentence, hostOf, moved, undescribed, webAddress } from "./tagcontext";

const tag = (id: number, name: string, type: string, count: number, description = ""): Tag => ({
  id,
  name,
  type,
  series: [],
  characters: 0,
  otherNames: [],
  count,
  suggested: 0,
  aliases: [],
  description,
  media: "any",
  byFace: false,
  foundByFace: 0,
  builtin: "",
  links: [],
});

describe("a tag's context", () => {
  it("takes a description's first sentence for a tooltip", () => {
    expect(firstSentence("A thin outline. Lit from behind.")).toBe("A thin outline.");
    expect(firstSentence("  Mist over water\nmore")).toBe("Mist over water");
    expect(firstSentence("Version 2.5 art")).toBe("Version 2.5 art");
    expect(firstSentence("")).toBe("");
  });

  it("shows a link by its host and takes only a web address", () => {
    expect(hostOf("https://en.wikipedia.org/wiki/Backlighting")).toBe("en.wikipedia.org");
    expect(hostOf("not an address")).toBe("not an address");
    expect(webAddress(" https://example.com/a ")).toBe(true);
    expect(webAddress("http://example.com")).toBe(true);
    expect(webAddress("file:///C:/x")).toBe(false);
    expect(webAddress("javascript:alert(1)")).toBe(false);
    expect(webAddress("example.com")).toBe(false);
  });

  it("moves a link to another place", () => {
    const links = [
      { url: "https://a", title: "A" },
      { url: "https://b", title: "B" },
      { url: "https://c", title: "C" },
    ];
    expect(moved(links, 2, 0).map((l) => l.title)).toEqual(["C", "A", "B"]);
    expect(moved(links, 0, 1).map((l) => l.title)).toEqual(["B", "A", "C"]);
  });

  it("lists the describing kinds used often without a description, the most files first", () => {
    const list = [
      tag(1, "sword", "general", 512),
      tag(2, "fog", "general", 61),
      tag(3, "rim light", "general", 212, "An outline."),
      tag(4, "hatsune miku", "character", 412),
      tag(5, "rare", "subject", 19),
      tag(6, "photo", "medium", 61),
    ];
    expect(undescribed(list).map((t) => t.name)).toEqual(["sword", "fog", "photo"]);
  });
});
