// The Queue's picks (board 108): a click, Ctrl and a click, a run, Escape,
// the menu, one list at a time, and a list sorted or narrowed again.

import { beforeEach, describe, expect, it, vi } from "vitest";
import * as picks from "./queuepicks";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const rows = ["a", "b", "c", "d"];
const keyOf = (r: string): string => r;
const pickedIn = (list: picks.PickList): string[] => picks.pickedOf(list, rows, keyOf);

describe("the Queue's picks", () => {
  beforeEach(() => picks.resetAll());

  it("chooses a row alone with a click, and picks beside it with Ctrl and a click", () => {
    picks.choose("failed", "b", false);
    expect(pickedIn("failed")).toEqual(["b"]);
    expect(picks.chosenIn("failed")).toBe("b");
    picks.choose("failed", "d", true);
    expect(pickedIn("failed")).toEqual(["b", "d"]);
    picks.choose("failed", "b", true);
    expect(pickedIn("failed")).toEqual(["d"]);
    picks.choose("failed", "a", false);
    expect(pickedIn("failed")).toEqual(["a"]);
  });

  it("picks a run in place of the others, the row chosen staying, and none with Escape", () => {
    picks.choose("done", "a", false);
    picks.pickRun("done", ["a", "b", "c"]);
    expect(pickedIn("done")).toEqual(["a", "b", "c"]);
    expect(picks.chosenIn("done")).toBe("a");
    expect(picks.clear("done")).toBe(true);
    expect(picks.clear("done")).toBe(false);
    expect(pickedIn("done")).toEqual(["a"]);
  });

  it("unpicks one list when the other picks", () => {
    picks.pickRun("failed", ["a", "b"]);
    picks.choose("done", "c", true);
    expect(pickedIn("failed")).toEqual([]);
    expect(picks.chosenIn("failed")).toBe("");
    expect(pickedIn("done")).toEqual(["c"]);
  });

  it("keeps the picks on a right click on a picked row, and picks another row alone first", () => {
    picks.pickRun("failed", ["a", "b"]);
    picks.forMenu("failed", "b");
    expect(pickedIn("failed")).toEqual(["a", "b"]);
    picks.forMenu("failed", "d");
    expect(pickedIn("failed")).toEqual(["d"]);
  });

  it("leaves out rows no longer listed, and drops everything when the list is sorted or narrowed again", () => {
    picks.pickRun("failed", ["a", "z"]);
    expect(pickedIn("failed")).toEqual(["a"]);
    picks.reset("done");
    expect(pickedIn("failed")).toEqual(["a"]);
    picks.reset("failed");
    expect(pickedIn("failed")).toEqual([]);
  });
});

describe("the files picked shown in their folder", () => {
  it("selects every position, the first chosen and in view", async () => {
    const { selectionOf } = await import("./queuefiles");
    const sel = await import("./selection");
    const s = selectionOf([7, -1, 2, 3]);
    expect(s.cursor).toBe(2);
    expect(sel.size(s)).toBe(3);
    expect([2, 3, 7].every((p) => sel.has(s, p))).toBe(true);
    expect(selectionOf([-1])).toEqual(sel.none);
  });
});
