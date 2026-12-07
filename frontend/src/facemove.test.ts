// The cursor in the Faces view's grid (board 163): Suggested and Confirmed
// are two parts of one grid, and the arrows go through both.

import { describe, expect, it } from "vitest";
import { moveIn, partAt } from "./facemove";

// Suggested: 5 faces (rows of 3: 0 1 2 / 3 4); Confirmed: 4 (5 6 7 / 8).
const parts = [5, 4];

describe("the cursor through a person's two parts", () => {
  it("goes left and right through both", () => {
    expect(moveIn(parts, 3, 4, "ArrowRight")).toBe(5);
    expect(moveIn(parts, 3, 5, "ArrowLeft")).toBe(4);
    expect(moveIn(parts, 3, 8, "ArrowRight")).toBe(8);
    expect(moveIn(parts, 3, 0, "ArrowLeft")).toBe(0);
  });

  it("goes down a row, from a short last row to the next part at the same column", () => {
    expect(moveIn(parts, 3, 1, "ArrowDown")).toBe(4);
    expect(moveIn(parts, 3, 2, "ArrowDown")).toBe(4);
    expect(moveIn(parts, 3, 4, "ArrowDown")).toBe(6);
    expect(moveIn(parts, 3, 6, "ArrowDown")).toBe(8);
    expect(moveIn(parts, 3, 8, "ArrowDown")).toBe(8);
  });

  it("goes up a row, into the last row of the part before", () => {
    expect(moveIn(parts, 3, 6, "ArrowUp")).toBe(4);
    expect(moveIn(parts, 3, 7, "ArrowUp")).toBe(4);
    expect(moveIn(parts, 3, 5, "ArrowUp")).toBe(3);
    expect(moveIn(parts, 3, 1, "ArrowUp")).toBe(1);
  });

  it("skips a part with no faces, goes to the first and the last, and starts on the first", () => {
    expect(moveIn([0, 4], 3, 0, "ArrowUp")).toBe(0);
    expect(moveIn([2, 0, 3], 3, 1, "ArrowDown")).toBe(3);
    expect(moveIn(parts, 3, 4, "Home")).toBe(0);
    expect(moveIn(parts, 3, 4, "End")).toBe(8);
    expect(moveIn(parts, 3, -1, "ArrowDown")).toBe(0);
    expect(moveIn([0, 0], 3, -1, "ArrowDown")).toBe(-1);
  });

  it("names the part and the place of a face", () => {
    expect(partAt(parts, 6)).toEqual({ part: 1, at: 1 });
    expect(partAt(parts, 9)).toBeUndefined();
  });
});
