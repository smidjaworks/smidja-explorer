import { describe, expect, it } from "vitest";
import { toggled } from "./sets";

describe("toggled", () => {
  it("adds an item or takes it out, leaving the set it was given alone", () => {
    const before = new Set([1, 2]);
    const after = toggled(before, 2);
    expect([...after]).toEqual([1]);
    expect([...toggled(after, 3)]).toEqual([1, 3]);
    expect([...before]).toEqual([1, 2]);
  });
});
