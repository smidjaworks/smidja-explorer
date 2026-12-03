import { describe, expect, it } from "vitest";
import { OVERSCAN, rowRange, scrollToShow, tableLayout, windowPage } from "./tableWindow";

describe("tableWindow", () => {
  it("lays out rows and the headings of runs with a group", () => {
    const layout = tableLayout(
      [
        { start: 0, length: 2, heading: true },
        { start: 2, length: 1, heading: true },
        { start: 3, length: 2, heading: false },
      ],
      32,
      36,
    );
    expect(layout.rowTop).toEqual([36, 68, 136, 168, 200]);
    expect([...layout.headingTop]).toEqual([
      [0, 0],
      [2, 100],
    ]);
    expect(layout.total).toBe(232);
  });

  it("draws the rows that show and a few more each way", () => {
    const layout = tableLayout([{ start: 0, length: 1000, heading: false }], 32, 36);
    expect(rowRange(layout, 32, 0, 320)).toEqual({ first: 0, last: 11 + OVERSCAN });
    expect(rowRange(layout, 32, 3200, 320)).toEqual({ first: 100 - OVERSCAN, last: 111 + OVERSCAN });
    expect(rowRange(layout, 32, 32000, 320)).toEqual({ first: 1000 - OVERSCAN, last: 1000 });
    expect(rowRange(tableLayout([], 32, 36), 32, 0, 320)).toEqual({ first: 0, last: 0 });
  });

  it("pages by the rows that show, less two, at least one", () => {
    expect(windowPage(320, 32)).toBe(8);
    expect(windowPage(40, 32)).toBe(1);
  });

  it("scrolls as little as it can to show a row under the header and a sticky heading", () => {
    const layout = tableLayout([{ start: 0, length: 100, heading: false }], 32, 36);
    const view = { top: 320, height: 352, header: 32, inset: 0 };
    expect(scrollToShow(layout, 32, 12, view)).toBeUndefined();
    expect(scrollToShow(layout, 32, 5, view)).toBe(160);
    expect(scrollToShow(layout, 32, 5, { ...view, inset: 36 })).toBe(124);
    expect(scrollToShow(layout, 32, 30, view)).toBe(32 * 31 - 320);
    expect(scrollToShow(layout, 32, 200, view)).toBeUndefined();
  });
});
