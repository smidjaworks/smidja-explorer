// The tags beside the descriptions (board 111): what the merge makes of
// the signals.

import { describe, expect, it } from "vitest";
import { shareOf } from "./descriptiontags";

describe("the tags beside the descriptions", () => {
  it("gives one signal half its score and both together the rank's cap at most", () => {
    expect(shareOf({ tag: 1, name: "", type: "", score: 1, by: "words" })).toBeCloseTo(0.5);
    expect(shareOf({ tag: 1, name: "", type: "", score: 0.6, by: "reads_like" })).toBeCloseTo(0.3);
    expect(shareOf({ tag: 1, name: "", type: "", score: 0.8, by: "both" })).toBeCloseTo(0.6);
    expect(shareOf({ tag: 1, name: "", type: "", score: 0.2, by: "both" })).toBeCloseTo(0.55);
  });
});
