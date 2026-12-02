import { describe, expect, it } from "vitest";
import { allState, carried, every, initial, startsTicked, tickedOf, toggle, withArrived } from "./reviewTicks";

describe("the ticks of a group", () => {
  it("ticks a suggestion's files at first, and none of an unsure item's or anything else's", () => {
    expect([...initial("suggested", [1, 2, 3])]).toEqual([1, 2, 3]);
    expect([...initial("unsure", [1, 2, 3])]).toEqual([]);
    expect(startsTicked("conflict")).toBe(false);
    expect(startsTicked("unresolved")).toBe(false);
  });

  it("ticks one file or unticks it, leaving the set it was given alone", () => {
    const before = new Set([1, 2]);
    const after = toggle(before, 2);
    expect([...after]).toEqual([1]);
    expect([...toggle(after, 3)]).toEqual([1, 3]);
    expect([...before]).toEqual([1, 2]);
  });

  it("keeps a file's tick when the group is read again, and leaves a new file unticked: the owner has not seen it", () => {
    const ticks = new Set([1]); // 2 was unticked by the owner
    expect([...carried(ticks, [1, 2, 4])]).toEqual([1]);
    expect([...carried(new Set([2]), [2, 4])]).toEqual([2]);
  });

  it("after Show them, starts a file new to the group as a fresh list of its kind, and keeps the owner's ticks", () => {
    const ticks = new Set([1]); // 2 was unticked by the owner
    expect([...withArrived("suggested", ticks, [1, 2], [1, 2, 4])]).toEqual([1, 4]);
    expect([...withArrived("unsure", ticks, [1, 2], [1, 2, 4])]).toEqual([1]);
    expect([...withArrived("suggested", ticks, [1, 2], [2, 4])]).toEqual([4]);
  });

  it("drops the ticks of files that left the group", () => {
    expect([...carried(new Set([1, 2]), [2])]).toEqual([2]);
  });

  it("ticks all files or none", () => {
    expect([...every([4, 5], true)]).toEqual([4, 5]);
    expect([...every([4, 5], false)]).toEqual([]);
  });

  it("lists the ticked files in the group's order", () => {
    expect(tickedOf(new Set([9, 3, 5]), [3, 4, 5, 9])).toEqual([3, 5, 9]);
  });
});

describe("the box All N", () => {
  const files = [1, 2, 3];

  it("is ticked when every file is", () => {
    expect(allState(new Set(files), files)).toBe(true);
  });

  it("is not ticked when none is", () => {
    expect(allState(new Set<number>(), files)).toBe(false);
    expect(allState(new Set([7]), files)).toBe(false); // a tick of a file no longer in the group does not count
  });

  it("is mixed when some are, as in 'All 38' with 36 ticked", () => {
    expect(allState(new Set([1, 3]), files)).toBe("mixed");
  });

  it("is not ticked for a group with no files", () => {
    expect(allState(new Set<number>(), [])).toBe(false);
  });
});
