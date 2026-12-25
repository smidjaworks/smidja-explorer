import { signal } from "@preact/signals";
import { describe, expect, it } from "vitest";
import { tickRuns } from "./tickruns";

const items = [1, 2, 3, 4, 5, 6];

/** The runs over these ticks. */
function runs(...on: number[]) {
  const ticks = signal<ReadonlySet<number>>(new Set(on));
  return { ticks, of: tickRuns(ticks), now: () => [...ticks.value].sort() };
}

describe("runs of ticks (ADR 0060)", () => {
  it("give the items passed with the keys the anchor's state, not that of the item the cursor leaves", () => {
    const { of, now } = runs();
    of.toggle(3);
    of.pass({ items, cursor: 4 }, 5); // moved to 5 without Shift, then Shift to 6
    expect(now()).toEqual([3, 5, 6]);
    of.toggle(1);
    of.toggle(1); // unticked: the anchor
    of.pass({ items, cursor: 5 }, 4);
    expect(now()).toEqual([3]);
  });

  it("run from the anchor by a click, else from the cursor, and a run does not move the anchor", () => {
    const { of, now } = runs(2);
    expect(of.run({ items, cursor: -1 }, 3)).toBe(false);
    expect(of.run({ items, cursor: 1 }, 3)).toBe(true);
    expect(now()).toEqual([2, 3, 4]);
    of.toggle(3); // unticked: the anchor
    of.run({ items, cursor: 5 }, 3);
    of.run({ items, cursor: 5 }, 1);
    expect(now()).toEqual([]);
    expect(of.anchor()).toBe(3);
  });

  it("keep the anchor on its item when the list changes, and start at the cursor once it is gone", () => {
    const { of, now } = runs(6);
    of.toggle(4);
    of.run({ items: [2, 3, 4, 5, 6], cursor: 0 }, 3);
    expect(now()).toEqual([4, 5, 6]);
    of.run({ items: [2, 3, 5, 6], cursor: 0 }, 2); // from 2, which is not ticked
    expect(now()).toEqual([4, 6]);
    of.forget();
    expect(of.anchor()).toBeNull();
  });
});
