import { describe, expect, it } from "vitest";
import {
  columnsOf,
  isMoveKey,
  layoutGrid,
  locate,
  moveIndex,
  placeOf,
  rowsInView,
  scaleOf,
  scrollToShow,
  TALLEST,
  type GridLayout,
  type RowWindow,
  type SectionMeasure,
} from "./gridLayout";

const BIG = 150_000;
const WIDTH = 1000;
const HEIGHT = 600;

/** One section of 200px cells in 100px rows, with no heading: five columns in the box. */
function plain(count: number): SectionMeasure {
  return { count, cellWidth: 200, rowHeight: 100, headingHeight: 0 };
}

function one(count: number, width: number = WIDTH): GridLayout {
  return layoutGrid([plain(count)], width);
}

/** The rows of the only section on screen at a scroll position. */
function rows(count: number, top: number, overscan: number = 2, width: number = WIDTH): RowWindow {
  const box = one(count, width).sections[0];
  if (!box) throw new Error("no section");
  return rowsInView(box, top, HEIGHT, overscan);
}

/**
 * Folders above files: 7 folders, four to a row (250px cells) of 50px under
 * a 30px heading; then 23 files, five to a row of 100px under a 40px heading.
 *
 *   0..29     heading "folders"
 *   30..129   folders 0-3, 4-6
 *   130..169  heading "files"
 *   170..669  files 7-11, 12-16, 17-21, 22-26, 27-29
 */
function mixed(folders: number = 7, files: number = 23): GridLayout {
  return layoutGrid(
    [
      { count: folders, cellWidth: 250, rowHeight: 50, headingHeight: 30 },
      { count: files, cellWidth: 200, rowHeight: 100, headingHeight: 40 },
    ],
    WIDTH,
  );
}

describe("layoutGrid", () => {
  it("fits as many whole columns as the width holds", () => {
    expect(one(100, 1000).sections[0]?.cols).toBe(5);
    expect(one(100, 999).sections[0]?.cols).toBe(4);
    expect(one(100, 200).sections[0]?.cols).toBe(1);
  });

  it("keeps one column when the box has no width or is narrower than a cell", () => {
    expect(one(100, 0).sections[0]?.cols).toBe(1);
    expect(one(100, 150).sections[0]?.cols).toBe(1);
  });

  it("has one column for a cell wider than any box: a list of rows", () => {
    const list = layoutGrid([{ count: 50, cellWidth: Infinity, rowHeight: 32, headingHeight: 0 }], 1600);
    expect(list.sections[0]).toMatchObject({ cols: 1, rows: 50 });
    expect(list.height).toBe(1600);
  });

  it("counts a partly filled last row", () => {
    expect(one(10).sections[0]?.rows).toBe(2);
    expect(one(11).sections[0]?.rows).toBe(3);
    expect(one(1).sections[0]?.rows).toBe(1);
  });

  it("is as tall as its rows", () => {
    expect(one(BIG).height).toBe(3_000_000);
    expect(one(0).height).toBe(0);
  });

  it("puts each section under the one before, heading first", () => {
    const [folders, files] = mixed().sections;
    expect(folders).toEqual({
      start: 0,
      count: 7,
      cols: 4,
      rows: 2,
      rowHeight: 50,
      top: 0,
      bodyTop: 30,
      height: 130,
      sticky: false,
    });
    expect(files).toEqual({
      start: 7,
      count: 23,
      cols: 5,
      rows: 5,
      rowHeight: 100,
      top: 130,
      bodyTop: 170,
      height: 540,
      sticky: false,
    });
    expect(mixed().height).toBe(670);
    expect(mixed().count).toBe(30);
  });

  it("gives an empty section no height, heading included", () => {
    const layout = mixed(0, 23);
    expect(layout.sections[0]?.height).toBe(0);
    expect(layout.sections[1]).toMatchObject({ start: 0, top: 0, bodyTop: 40 });
  });
});

describe("rowsInView", () => {
  it("never starts past the end when the scroll position is beyond the rows", () => {
    const w = rows(100, 100_000, 2, 2000);
    expect(w.first).toBeLessThanOrEqual(w.last);
    expect(w.last).toBe(10);
  });

  it("adds the overscan above and below the rows on screen", () => {
    expect(rows(1000, 1000)).toEqual({ first: 8, last: 18 });
  });

  it("takes the overscan it is given", () => {
    expect(rows(1000, 1000, 0)).toEqual({ first: 10, last: 16 });
    expect(rows(1000, 1000, 5)).toEqual({ first: 5, last: 21 });
  });

  it("includes a row that is only partly on screen", () => {
    expect(rows(1000, 1050, 0)).toEqual({ first: 10, last: 17 });
  });

  it("does not go above the first row", () => {
    expect(rows(1000, 0).first).toBe(0);
    expect(rows(1000, 100).first).toBe(0);
  });

  it("does not go past the last row", () => {
    expect(rows(1000, 200 * 100 - 600)).toEqual({ first: 192, last: 200 });
  });

  it("draws a short list whole", () => {
    expect(rows(7, 0)).toEqual({ first: 0, last: 2 });
  });

  it("has no rows for an empty list", () => {
    expect(rows(0, 0)).toEqual({ first: 0, last: 0 });
  });

  it("windows a list of 150,000 items at its top, middle and end", () => {
    expect(rows(BIG, 0)).toEqual({ first: 0, last: 8 });
    expect(rows(BIG, 1_500_000)).toEqual({ first: 14_998, last: 15_008 });
    expect(rows(BIG, 30_000 * 100 - 600)).toEqual({ first: 29_992, last: 30_000 });
  });

  it("counts rows from where the section begins, not from the top of the grid", () => {
    const files = mixed(7, 1000).sections[1];
    if (!files) throw new Error("no section");
    // The files begin at 170: at 1170 the tenth row of files is the first on screen.
    expect(rowsInView(files, 1170, HEIGHT, 0)).toEqual({ first: 10, last: 16 });
  });

  it("draws nothing of a section that is wholly above or below the screen", () => {
    const [folders, files] = mixed(7, 1000).sections;
    if (!folders || !files) throw new Error("no section");
    const above = rowsInView(folders, 5000, HEIGHT, 2);
    expect(above.first).toBe(above.last);
    const tall = layoutGrid([plain(1000), plain(1000)], WIDTH).sections[1];
    if (!tall) throw new Error("no section");
    const below = rowsInView(tall, 0, HEIGHT, 2);
    expect(below.first).toBe(below.last);
  });
});

describe("locate", () => {
  it("finds the section, row and column of an item", () => {
    expect(locate(mixed(), 0)).toEqual({ section: 0, row: 0, col: 0 });
    expect(locate(mixed(), 6)).toEqual({ section: 0, row: 1, col: 2 });
    expect(locate(mixed(), 7)).toEqual({ section: 1, row: 0, col: 0 });
    expect(locate(mixed(), 29)).toEqual({ section: 1, row: 4, col: 2 });
  });

  it("skips a section without items", () => {
    expect(locate(mixed(0, 23), 0)).toEqual({ section: 1, row: 0, col: 0 });
  });

  it("knows no place for an index outside the grid", () => {
    expect(locate(mixed(), -1)).toBeUndefined();
    expect(locate(mixed(), 30)).toBeUndefined();
    expect(locate(one(0), 0)).toBeUndefined();
  });
});

describe("moveIndex", () => {
  const move = (index: number, key: string, layout: GridLayout = one(23)): number | undefined =>
    isMoveKey(key) ? moveIndex(layout, index, key, HEIGHT) : undefined;

  it("steps left and right through the items, across the ends of rows", () => {
    expect(move(7, "ArrowRight")).toBe(8);
    expect(move(4, "ArrowRight")).toBe(5);
    expect(move(5, "ArrowLeft")).toBe(4);
  });

  it("stops at the first and the last item", () => {
    expect(move(0, "ArrowLeft")).toBe(0);
    expect(move(22, "ArrowRight")).toBe(22);
    expect(move(2, "ArrowUp")).toBe(2);
    expect(move(21, "ArrowDown")).toBe(21);
  });

  it("goes a row up and down in the same column", () => {
    expect(move(7, "ArrowDown")).toBe(12);
    expect(move(12, "ArrowUp")).toBe(7);
  });

  it("goes to the last item when the row below is shorter than the column", () => {
    // 23 items: the last row holds 20, 21 and 22.
    expect(move(19, "ArrowDown")).toBe(22);
    expect(move(16, "ArrowDown")).toBe(21);
  });

  it("goes to the first and the last item with Home and End", () => {
    expect(move(12, "Home")).toBe(0);
    expect(move(12, "End")).toBe(22);
  });

  it("starts at the first item when there is no cursor yet, and at the last with End", () => {
    expect(move(-1, "ArrowDown")).toBe(0);
    expect(move(-1, "ArrowLeft")).toBe(0);
    expect(move(-1, "PageDown")).toBe(0);
    expect(move(-1, "End")).toBe(22);
    expect(move(99, "ArrowUp")).toBe(0);
  });

  it("has nowhere to go in an empty grid", () => {
    expect(move(-1, "ArrowDown", one(0))).toBeUndefined();
    expect(move(-1, "End", one(0))).toBeUndefined();
  });

  it("moves a screen of rows with the page keys", () => {
    const big = one(BIG);
    expect(move(2, "PageDown", big)).toBe(32);
    expect(move(32, "PageUp", big)).toBe(2);
    expect(move(BIG - 3, "PageDown", big)).toBe(BIG - 3);
    expect(move(BIG - 12, "PageDown", big)).toBe(BIG - 2);
    expect(move(7, "PageUp", big)).toBe(2);
  });

  it("goes from the last row of a section into the first row of the next, in the same column", () => {
    expect(move(5, "ArrowDown", mixed())).toBe(8);
    expect(move(4, "ArrowDown", mixed())).toBe(7);
  });

  it("goes from the first row of a section into the last row of the one above", () => {
    expect(move(8, "ArrowUp", mixed())).toBe(5);
    // Column 4 of the files: the folders have four columns and their last row three items.
    expect(move(11, "ArrowUp", mixed())).toBe(6);
  });

  it("steps over an empty section", () => {
    const layout = layoutGrid([plain(3), plain(0), plain(3)], WIDTH);
    expect(move(1, "ArrowDown", layout)).toBe(4);
    expect(move(4, "ArrowUp", layout)).toBe(1);
  });

  it("steps from one section into the next with left and right", () => {
    expect(move(6, "ArrowRight", mixed())).toBe(7);
    expect(move(7, "ArrowLeft", mixed())).toBe(6);
  });

  it("does not take other keys for movement", () => {
    expect(isMoveKey("Enter")).toBe(false);
    expect(isMoveKey("a")).toBe(false);
    expect(isMoveKey("PageDown")).toBe(true);
  });
});

describe("scrollToShow", () => {
  it("stays put when the item is on screen", () => {
    expect(scrollToShow(one(BIG), 12, 0, HEIGHT)).toBe(0);
    expect(scrollToShow(one(BIG), 27, 0, HEIGHT)).toBe(0);
  });

  it("scrolls down just far enough to show a row below the screen", () => {
    // Item 30 is in row 6, from 600 to 700.
    expect(scrollToShow(one(BIG), 30, 0, HEIGHT)).toBe(100);
  });

  it("scrolls up to the top of a row above the screen", () => {
    expect(scrollToShow(one(BIG), 12, 1000, HEIGHT)).toBe(200);
  });

  it("shows a row that is cut off by the edge", () => {
    expect(scrollToShow(one(BIG), 5, 150, HEIGHT)).toBe(100);
    expect(scrollToShow(one(BIG), 35, 150, HEIGHT)).toBe(200);
  });

  it("brings the heading along for the first row of a section", () => {
    expect(scrollToShow(mixed(), 2, 100, HEIGHT)).toBe(0);
    expect(scrollToShow(mixed(7, 1000), 8, 2000, HEIGHT)).toBe(130);
  });

  it("goes to the far end of a long list", () => {
    expect(scrollToShow(one(BIG), BIG - 1, 0, HEIGHT)).toBe(3_000_000 - HEIGHT);
  });

  it("stays put for an index the grid does not have", () => {
    expect(scrollToShow(one(10), -1, 40, HEIGHT)).toBe(40);
    expect(scrollToShow(one(10), 10, 40, HEIGHT)).toBe(40);
  });
});

/**
 * Folders above files in three date groups, each under a 36px sticky header:
 * 3 folders (one row of 50px under a 30px heading), then groups of 7, 5
 * and 12 files, five to a row of 100px.
 *
 *   0..29     heading "folders"
 *   30..79    folders 0-2
 *   80..115   header "Today"; 116..315 files 3-7, 8-9
 *   316..351  header "Yesterday"; 352..451 files 10-14
 *   452..487  header "Last week"; 488..787 files 15-19, 20-24, 25-26
 */
function grouped(): GridLayout {
  const group = (count: number): SectionMeasure => ({
    count,
    cellWidth: 200,
    rowHeight: 100,
    headingHeight: 36,
    sticky: true,
  });
  return layoutGrid(
    [{ count: 3, cellWidth: 250, rowHeight: 50, headingHeight: 30 }, group(7), group(5), group(12)],
    WIDTH,
  );
}

describe("date groups as sections", () => {
  it("makes each group's header one more row above its files", () => {
    const [, today, yesterday, lastWeek] = grouped().sections;
    expect(today).toMatchObject({ start: 3, top: 80, bodyTop: 116, rows: 2, height: 236, sticky: true });
    expect(yesterday).toMatchObject({ start: 10, top: 316, bodyTop: 352, rows: 1 });
    expect(lastWeek).toMatchObject({ start: 15, top: 452, bodyTop: 488, rows: 3 });
    expect(grouped().height).toBe(788);
  });

  it("has a sticky heading only where there is a heading", () => {
    const layout = layoutGrid([{ count: 0, cellWidth: 200, rowHeight: 100, headingHeight: 36, sticky: true }], WIDTH);
    expect(layout.sections[0]?.sticky).toBe(false);
  });

  it("moves the arrow keys over the headers, keeping the column", () => {
    const layout = grouped();
    expect(moveIndex(layout, 9, "ArrowDown", HEIGHT)).toBe(11); // the second column of the next group
    expect(moveIndex(layout, 11, "ArrowUp", HEIGHT)).toBe(9);
    expect(moveIndex(layout, 14, "ArrowDown", HEIGHT)).toBe(19); // past the end of the next group's first row: its last column
    expect(moveIndex(layout, 9, "ArrowRight", HEIGHT)).toBe(10);
    expect(moveIndex(layout, 10, "ArrowLeft", HEIGHT)).toBe(9);
  });

  it("keeps a row clear of its sticky header when it scrolls into view from below", () => {
    const layout = grouped();
    // File 20, the second row of "Last week", lies at 588..687; its header sticks above it.
    expect(scrollToShow(layout, 20, 700, HEIGHT)).toBe(552);
    // A first row brings its header along, as before.
    expect(scrollToShow(layout, 15, 600, HEIGHT)).toBe(452);
  });

  it("lays out 150,000 files in many groups without visiting the files", () => {
    const measures: SectionMeasure[] = Array.from({ length: 60 }, () => ({
      count: BIG / 60,
      cellWidth: 200,
      rowHeight: 100,
      headingHeight: 36,
      sticky: true,
    }));
    const layout = layoutGrid(measures, WIDTH);
    expect(layout.count).toBe(BIG);
    expect(layout.height).toBe(60 * 36 + (BIG / 5) * 100);
    expect(locate(layout, BIG - 1)).toEqual({ section: 59, row: 499, col: 4 });
  });
});

describe("a layout taller than the browser can lay out", () => {
  it("scrolls px for px while it fits", () => {
    expect(scaleOf(TALLEST, HEIGHT, 1)).toEqual({ height: TALLEST, by: 1 });
    expect(scaleOf(3_000_000, HEIGHT, 1.5)).toEqual({ height: 3_000_000, by: 1 });
  });

  it("scrolls over a box as tall as the device allows, the two ends the same", () => {
    const scale = scaleOf(150_000_000, HEIGHT, 1.5);
    expect(scale.height).toBe(20_000_000);
    expect((scale.height - HEIGHT) * scale.by).toBeCloseTo(150_000_000 - HEIGHT, 3);
  });

  it("places the rows drawn, never past the box", () => {
    const box = one(2_000_000).sections[0]; // 40,000,000 px
    if (!box) throw new Error("no section");
    const drawn = { first: 399_990, last: 400_000 };
    expect(placeOf(box, drawn, 0, false)).toEqual({ top: 0, rows: 39_999_000, height: 40_000_000 });
    expect(placeOf(box, drawn, -10_000_000, true)).toEqual({ top: 29_999_000, rows: 0, height: 1000 });
  });
});

describe("columnsOf", () => {
  it("shares the width between columns that are not fixed", () => {
    expect(columnsOf(5, 200, false)).toBe("repeat(5, minmax(0, 1fr))");
  });

  it("keeps fixed cells at their width less the gap, never wider than the box", () => {
    expect(columnsOf(3, 232, true)).toBe("repeat(3, min(100%, calc(232px - var(--space-2))))");
    expect(columnsOf(3, 228, true, 4)).toBe("repeat(3, min(100%, 224px))");
  });
});
