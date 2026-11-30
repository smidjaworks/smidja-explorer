// What the comparison of the taggers shows before its report (board 47).

import { describe, expect, it } from "vitest";
import { MIN_ANSWERED, pairOf, stateOf } from "./taggercompare";
import { modelOf } from "./test/fakeModels";

describe("the comparison", () => {
  it("has no report, or too few answers below the minimum", () => {
    expect(stateOf(null)).toEqual({ kind: "none" });
    expect(stateOf(64)).toEqual({ kind: "few", answered: 64 });
    expect(stateOf(MIN_ANSWERED)).toEqual({ kind: "none" });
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
