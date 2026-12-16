import { describe, expect, it } from "vitest";
import {
  addSpan,
  all,
  carried,
  clear,
  cursorAlone,
  extendTo,
  has,
  moveTo,
  none,
  only,
  size,
  span,
  toggle,
  type Selection,
} from "./selection";

const BIG = 150_000;

/** The ranges as pairs, to compare. */
function pairs(selection: Selection): number[][] {
  return selection.ranges.map((r) => [r.from, r.to]);
}

describe("selection", () => {
  it("selects a group's span on a click on its header, the cursor on its first", () => {
    const group = span(10, 49);
    expect(pairs(group)).toEqual([[10, 49]]);
    expect([group.anchor, group.cursor]).toEqual([10, 10]);
    expect(span(5, 4)).toBe(none);
  });

  it("adds a group's span with Ctrl, joining what it touches", () => {
    const picked = toggle(toggle(none, 3), 60);
    expect(pairs(addSpan(picked, 10, 49))).toEqual([
      [3, 3],
      [10, 49],
      [60, 60],
    ]);
    expect(pairs(addSpan(span(0, 9), 10, BIG - 1))).toEqual([[0, BIG - 1]]);
    expect(addSpan(picked, 5, 4)).toBe(picked);
  });

  it("starts with nothing selected and no cursor", () => {
    expect(size(none)).toBe(0);
    expect(has(none, 0)).toBe(false);
    expect([none.anchor, none.cursor]).toEqual([-1, -1]);
  });

  it("selects one item on a click and forgets the rest", () => {
    const s = only(7);
    expect(pairs(s)).toEqual([[7, 7]]);
    expect([s.anchor, s.cursor]).toEqual([7, 7]);
    expect(pairs(only(3))).toEqual([[3, 3]]);
  });

  it("adds an item with toggle and takes it out again", () => {
    const two = toggle(only(2), 5);
    expect(pairs(two)).toEqual([
      [2, 2],
      [5, 5],
    ]);
    expect([two.anchor, two.cursor]).toEqual([5, 5]);
    const one = toggle(two, 2);
    expect(pairs(one)).toEqual([[5, 5]]);
    expect(one.cursor).toBe(2);
  });

  it("joins neighbours into one range", () => {
    const s = toggle(toggle(only(4), 6), 5);
    expect(pairs(s)).toEqual([[4, 6]]);
    expect(size(s)).toBe(3);
  });

  it("keeps the ranges in order whatever the order of the clicks", () => {
    const s = [9, 1, 5, 3].reduce(toggle, none);
    expect(pairs(s)).toEqual([
      [1, 1],
      [3, 3],
      [5, 5],
      [9, 9],
    ]);
  });

  it("cuts a range in two when an item in its middle is toggled off", () => {
    const s = toggle(extendTo(only(10), 20), 15);
    expect(pairs(s)).toEqual([
      [10, 14],
      [16, 20],
    ]);
    expect(has(s, 15)).toBe(false);
    expect(size(s)).toBe(10);
  });

  it("shortens a range when its first or last item is toggled off", () => {
    const range = extendTo(only(10), 12);
    expect(pairs(toggle(range, 10))).toEqual([[11, 12]]);
    expect(pairs(toggle(range, 12))).toEqual([[10, 11]]);
  });

  it("stretches from the anchor in either direction", () => {
    expect(pairs(extendTo(only(5), 9))).toEqual([[5, 9]]);
    expect(pairs(extendTo(only(5), 2))).toEqual([[2, 5]]);
  });

  it("keeps the anchor while the stretch moves, so it can shrink again", () => {
    const out = extendTo(only(5), 9);
    const back = extendTo(out, 3);
    expect(pairs(back)).toEqual([[3, 5]]);
    expect([back.anchor, back.cursor]).toEqual([5, 3]);
    expect(pairs(extendTo(back, 5))).toEqual([[5, 5]]);
  });

  it("replaces what was selected when it stretches", () => {
    const s = extendTo(toggle(only(1), 20), 22);
    expect(pairs(s)).toEqual([[20, 22]]);
  });

  it("stretches from the item itself when nothing was picked before", () => {
    const s = extendTo(none, 4);
    expect(pairs(s)).toEqual([[4, 4]]);
    expect([s.anchor, s.cursor]).toEqual([4, 4]);
  });

  it("moves the cursor without changing what is selected", () => {
    const s = moveTo(extendTo(only(2), 4), 9);
    expect(pairs(s)).toEqual([[2, 4]]);
    expect([s.anchor, s.cursor]).toEqual([9, 9]);
    expect(pairs(extendTo(s, 11))).toEqual([[9, 11]]);
  });

  it("selects everything and keeps the cursor", () => {
    const s = all(only(3), 10);
    expect(pairs(s)).toEqual([[0, 9]]);
    expect(s.cursor).toBe(3);
    expect(size(s)).toBe(10);
  });

  it("selects nothing in an empty list", () => {
    expect(all(only(3), 0)).toBe(none);
  });

  it("clears the selection and keeps the cursor", () => {
    const s = clear(extendTo(only(2), 8));
    expect(size(s)).toBe(0);
    expect([s.anchor, s.cursor]).toEqual([2, 8]);
  });

  it("answers has at the edges of every range", () => {
    const s = [1, 2, 3, 7, 9].reduce(toggle, none);
    expect([0, 1, 3, 4, 6, 7, 8, 9, 10].map((i) => has(s, i))).toEqual([
      false,
      true,
      true,
      false,
      false,
      true,
      false,
      true,
      false,
    ]);
  });

  it("never changes the selection it was given", () => {
    const before = extendTo(only(2), 4);
    const copy = pairs(before);
    toggle(before, 3);
    extendTo(before, 9);
    all(before, 100);
    expect(pairs(before)).toEqual(copy);
  });
});

describe("selection of a large list", () => {
  it("holds all of 150,000 items as one range", () => {
    const s = all(none, BIG);
    expect(s.ranges).toHaveLength(1);
    expect(size(s)).toBe(BIG);
    expect(has(s, BIG - 1)).toBe(true);
    expect(has(s, BIG)).toBe(false);
  });

  it("stretches over the whole list one key at a time without growing", () => {
    let s = only(0);
    for (let i = 1; i < BIG; i++) s = extendTo(s, i);
    expect(pairs(s)).toEqual([[0, BIG - 1]]);
  });

  it("takes one item out of the whole list by cutting the range", () => {
    const s = toggle(all(none, BIG), 75_000);
    expect(pairs(s)).toEqual([
      [0, 74_999],
      [75_001, BIG - 1],
    ]);
    expect(size(s)).toBe(BIG - 1);
  });

  it("finds an item among many separate ranges", () => {
    let s = none;
    for (let i = 0; i < 2000; i += 2) s = toggle(s, i);
    expect(s.ranges).toHaveLength(1000);
    expect(has(s, 1998)).toBe(true);
    expect(has(s, 1999)).toBe(false);
    expect(has(s, 0)).toBe(true);
  });
});

describe("cursorAlone", () => {
  it("is the cursor on the only item selected, not on one of several nor on one not selected", () => {
    expect(cursorAlone(only(4))).toBe(true);
    expect(cursorAlone(extendTo(only(4), 5))).toBe(false);
    expect(cursorAlone(toggle(only(4), 9))).toBe(false);
    expect(cursorAlone({ ...only(4), cursor: 5 })).toBe(false);
    expect(cursorAlone(none)).toBe(false);
  });
});

describe("carried", () => {
  // The old list: a b c d e. The new one: x a c e d (b left, x came first, d and e swapped).
  const old = ["a", "b", "c", "d", "e"];
  const at = new Map(["x", "a", "c", "e", "d"].map((k, i) => [k, i]));
  const keyAt = (i: number): string | undefined => old[i];

  it("follows each item to its new place and drops those that left", () => {
    const picked = carried(extendTo(only(0), 3), keyAt, at); // a b c d
    expect(pairs(picked)).toEqual([
      [1, 2],
      [4, 4],
    ]);
    expect(picked.anchor).toBe(1);
    expect(picked.cursor).toBe(4);
  });

  it("loses the cursor of an item that left, and keeps nothing for an empty selection", () => {
    expect(carried(only(1), keyAt, at)).toEqual({ ranges: [], anchor: -1, cursor: -1 });
    expect(carried(none, keyAt, at)).toEqual(none);
  });
});
