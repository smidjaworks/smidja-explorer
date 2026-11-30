// What the comparison of the taggers shows before its report (board 47).

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";
import { answeredOf, MIN_ANSWERED, pairOf, stateOf } from "./taggercompare";
import { modelOf } from "./test/fakeModels";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the comparison", () => {
  it("has no report, or too few answers below the minimum", () => {
    expect(stateOf(null)).toEqual({ kind: "none" });
    expect(stateOf(64)).toEqual({ kind: "few", answered: 64 });
    expect(stateOf(MIN_ANSWERED)).toEqual({ kind: "none" });
  });

  it("waits on the kind with the most answered files", () => {
    expect(answeredOf({})).toBe(0);
    expect(answeredOf({ general: 37, character: 12, artist: 400 })).toBe(37);
  });

  it("reads the count from Go", async () => {
    const { fake } = await freshApi();
    fake.models.answered = { general: 37, character: 50 };
    const compare = await import("./taggercompare");
    await compare.load();
    expect(compare.answered.value).toBe(50);
    expect(compare.stateOf(compare.answered.value)).toEqual({ kind: "few", answered: 50 });
  });

  it("compares the active tagger with another, an installed one first", () => {
    const pixai = modelOf({ id: "pixai", state: "ready", active: ["tagger:image"] });
    const offered = modelOf({ id: "offered" });
    const wd = modelOf({ id: "wd", state: "ready" });
    const photo = modelOf({ id: "joy", roles: ["tagger:image:photo"], state: "ready" });
    const pair = pairOf([pixai, offered, wd, photo]);
    expect([pair.active?.id, pair.other?.id]).toEqual(["pixai", "wd"]);
    expect(pairOf([pixai, offered]).other?.id).toBe("offered");
  });
});
