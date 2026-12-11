// The rows of a look-alike group's Why it is here (board 64): the layout as
// a second clue beside the model's (board 221), when it is known.

import { describe, expect, it } from "vitest";
import type { LookalikeGroup, LookalikeMember } from "../api";
import { dupRow } from "../test/fakeDuplicates";
import { whyItems } from "./lookalikeText";

const group: LookalikeGroup = {
  id: 1,
  size: 3,
  show: dupRow(1, "named.png"),
  others: [],
  alike: 0.9,
  model: "m",
  modelName: "SigLIP 2",
  tau: 0.85,
};

const member = (layout: number): LookalikeMember => ({
  file: dupRow(2, "sketch.png"),
  similarity: 0.72,
  mutual: false,
  reason: "mutual",
  copies: [],
  copyOf: 0,
  layout,
});

const layoutRow = (m: LookalikeMember): unknown => whyItems(m, group).find((row) => row.label === "Layout")?.value;

describe("the layout in Why it is here", () => {
  it("says Same layout from 80% on, as a clue", () => {
    expect(layoutRow(member(0.91))).toBe("Same layout, 91% (a clue, not why it is in the group)");
  });

  it("says the likeness under it, and nothing while a layout is not read", () => {
    expect(layoutRow(member(0.55))).toBe("55% (a clue, not why it is in the group)");
    expect(layoutRow(member(-1))).toBeUndefined();
  });
});
