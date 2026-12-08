// The tags beside the descriptions (board 111): what the merge makes of
// the signals, and an answer to a suggested tag over a fake API.

import { describe, expect, it, vi } from "vitest";
import type { TagLike } from "./api";
import { shareOf } from "./descriptiontags";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the tags beside the descriptions", () => {
  it("gives one signal half its score and both together the rank's cap at most", () => {
    expect(shareOf({ tag: 1, name: "", type: "", score: 1, by: "words" })).toBeCloseTo(0.5);
    expect(shareOf({ tag: 1, name: "", type: "", score: 0.6, by: "reads_like" })).toBeCloseTo(0.3);
    expect(shareOf({ tag: 1, name: "", type: "", score: 0.8, by: "both" })).toBeCloseTo(0.6);
    expect(shareOf({ tag: 1, name: "", type: "", score: 0.2, by: "both" })).toBeCloseTo(0.55);
  });
});

const like = (tag: number, name: string): TagLike => ({ tag, name, type: "general", score: 0.7, by: "both" });

/** The side of file 101 with two tags suggested. */
async function suggestedFor101() {
  const { api } = await freshApi();
  const dt = await import("./descriptiontags");
  const problem = await import("./problem");
  api.suggestedTags.mockResolvedValueOnce({ tags: [like(7, "cat"), like(8, "dog")], marks: [] });
  await dt.readSuggested(101);
  return { api, dt, problem };
}

describe("an answer to a tag a description suggests", () => {
  it("confirms the tag on the file, takes it off the side and reads the file's tags again", async () => {
    const { api, dt } = await suggestedFor101();
    api.suggestedTags.mockResolvedValueOnce({ tags: [like(8, "dog")], marks: [] });
    await dt.answer(101, 7, true);
    expect(api.confirmTag).toHaveBeenCalledWith([101], 7);
    expect(api.rejectTag).not.toHaveBeenCalled();
    expect(api.suggestedTags).toHaveBeenCalledTimes(2);
    expect(dt.suggested.value?.tags.tags.map((l) => l.tag)).toEqual([8]);
  });

  it("rejects the tag on the file", async () => {
    const { api, dt } = await suggestedFor101();
    await dt.answer(101, 8, false);
    expect(api.rejectTag).toHaveBeenCalledWith([101], 8);
    expect(api.confirmTag).not.toHaveBeenCalled();
  });

  it("leaves the side as it is and shows why when Go refuses", async () => {
    const { api, dt, problem } = await suggestedFor101();
    api.confirmTag.mockRejectedValueOnce(new Error("refused"));
    await dt.answer(101, 7, true);
    expect(problem.problem.value?.message).toBe("refused");
    expect(dt.suggested.value?.tags.tags.map((l) => l.tag)).toEqual([7, 8]);
    expect(api.suggestedTags).toHaveBeenCalledTimes(1);
  });
});
