import { describe, expect, it } from "vitest";
import { chooserStep, nextNamed, OVERSCAN, rowWindow, TYPED_FOR_MS, type Typed } from "./chooserKeys";

describe("chooserStep", () => {
  it("moves by one, by a page and to the ends, held at both", () => {
    expect(chooserStep("ArrowDown", 2, 10, 8)).toBe(3);
    expect(chooserStep("ArrowUp", 0, 10, 8)).toBe(0);
    expect(chooserStep("PageDown", 5, 10, 8)).toBe(9);
    expect(chooserStep("PageUp", 5, 10, 8)).toBe(0);
    expect(chooserStep("Home", 7, 10, 8)).toBe(0);
    expect(chooserStep("End", 1, 10, 8)).toBe(9);
  });

  it("starts at the first row when none is picked", () => {
    expect(chooserStep("ArrowDown", -1, 10, 8)).toBe(0);
    expect(chooserStep("ArrowUp", -1, 10, 8)).toBe(0);
  });

  it("moves nowhere for another key, or without rows", () => {
    expect(chooserStep("Enter", 2, 10, 8)).toBe(-1);
    expect(chooserStep("a", 2, 10, 8)).toBe(-1);
    expect(chooserStep("ArrowDown", -1, 0, 8)).toBe(-1);
  });
});

describe("nextNamed", () => {
  const items = [{ name: "arms" }, { name: "feet" }, { name: "Hands" }, { name: "heads" }, { name: "torso" }];

  it("goes to the next name starting with a letter, around the end", () => {
    const typed: Typed = { text: "", at: 0 };
    expect(nextNamed(items, -1, typed, "h", 10_000)).toBe(2);
    expect(nextNamed(items, 2, typed, "h", 10_000 + TYPED_FOR_MS)).toBe(3);
    expect(nextNamed(items, 3, typed, "H", 10_000 + 3 * TYPED_FOR_MS)).toBe(2);
  });

  it("adds letters typed soon after each other, staying on a row that still fits", () => {
    const typed: Typed = { text: "", at: 0 };
    expect(nextNamed(items, -1, typed, "h", 10_000)).toBe(2);
    expect(nextNamed(items, 2, typed, "e", 10_100)).toBe(3);
    expect(typed.text).toBe("he");
  });

  it("finds nothing for a name no row starts with", () => {
    expect(nextNamed(items, 0, { text: "", at: 0 }, "z", 10_000)).toBe(-1);
  });
});

describe("rowWindow", () => {
  it("draws every row until the list is measured", () => {
    expect(rowWindow(500, 0, 0, 0, 0)).toEqual({ start: 0, end: 500, step: 0, gap: 0 });
    expect(rowWindow(500, 34, 2, 0, 0)).toEqual({ start: 0, end: 500, step: 0, gap: 0 });
  });

  it("draws the rows in view and some around them", () => {
    const top = rowWindow(500, 34, 2, 0, 306);
    expect(top).toEqual({ start: 0, end: 9 + OVERSCAN, step: 34, gap: 2 });
    const mid = rowWindow(500, 34, 2, 3400, 306);
    expect(mid.start).toBe(100 - OVERSCAN);
    expect(mid.end).toBe(109 + OVERSCAN);
  });

  it("draws the end of a list that became shorter than its scroll", () => {
    const short = rowWindow(12, 34, 2, 3400, 306);
    expect(short.start).toBe(0);
    expect(short.end).toBe(12);
    const few = rowWindow(3, 34, 2, 0, 306);
    expect(few).toEqual({ start: 0, end: 3, step: 34, gap: 2 });
  });
});
