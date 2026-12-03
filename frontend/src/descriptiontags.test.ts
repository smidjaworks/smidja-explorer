// The tags beside the descriptions (board 111): a tag's passage as the
// text model reads it, and what the merge makes of the signals.

import { describe, expect, it } from "vitest";
import type { Tag } from "./api";
import { passageOf, shareOf } from "./descriptiontags";

const rim: Tag = {
  id: 1,
  name: "rim light",
  type: "general",
  series: [],
  characters: 0,
  otherNames: [],
  count: 3,
  suggested: 0,
  aliases: ["backlighting", "edge light"],
  description: " A thin bright outline. ",
  media: "any",
  links: [],
};

describe("the tags beside the descriptions", () => {
  it("reads a tag as its name, its other names and its description, as Go does", () => {
    expect(passageOf(rim)).toBe("rim light (backlighting, edge light): A thin bright outline.");
    expect(passageOf({ ...rim, aliases: [], description: "" })).toBe("rim light");
  });

  it("gives one signal half its score and both together the rank's cap at most", () => {
    expect(shareOf({ tag: 1, name: "", type: "", score: 1, by: "words" })).toBeCloseTo(0.5);
    expect(shareOf({ tag: 1, name: "", type: "", score: 0.6, by: "reads_like" })).toBeCloseTo(0.3);
    expect(shareOf({ tag: 1, name: "", type: "", score: 0.8, by: "both" })).toBeCloseTo(0.6);
    expect(shareOf({ tag: 1, name: "", type: "", score: 0.2, by: "both" })).toBeCloseTo(0.55);
  });
});
