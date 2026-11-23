import { act, fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { fakeLayout, type FakeLayout } from "../test/layout";
import { gridWindow, VirtualGrid, type BoxSize, type GridMeasure, type VirtualGridProps } from "./VirtualGrid";

const BIG = 150_000;
/** Five columns of 200px and six rows of 100px on screen. */
const BOX: BoxSize = { width: 1000, height: 600 };

function numbers(count: number): number[] {
  return Array.from({ length: count }, (_, i) => i);
}

function props(count: number, more: Partial<VirtualGridProps<number>> = {}): VirtualGridProps<number> {
  return {
    items: numbers(count),
    itemKey: (n) => n,
    cellWidth: 200,
    rowHeight: 100,
    renderItem: (n) => `item ${n}`,
    ...more,
  };
}

/** The measures of the same grid, with the overscan the component defaults to. */
function measure(count: number, overscan: number = 2): GridMeasure {
  return { count, cellWidth: 200, rowHeight: 100, overscan };
}

describe("gridWindow", () => {
  it("never starts past the end when the scroll position is beyond the rows", () => {
    const w = gridWindow(measure(100), { width: 2000, height: 600 }, 100000);
    expect(w.first).toBeLessThanOrEqual(w.last);
    expect(w.last).toBe(w.rowCount);
  });

  it("fits as many whole columns as the width holds", () => {
    expect(gridWindow(measure(100), { width: 1000, height: 600 }, 0).cols).toBe(5);
    expect(gridWindow(measure(100), { width: 999, height: 600 }, 0).cols).toBe(4);
    expect(gridWindow(measure(100), { width: 200, height: 600 }, 0).cols).toBe(1);
  });

  it("keeps one column when the box has no width or is narrower than a cell", () => {
    expect(gridWindow(measure(100), { width: 0, height: 0 }, 0).cols).toBe(1);
    expect(gridWindow(measure(100), { width: 150, height: 600 }, 0).cols).toBe(1);
  });

  it("counts a partly filled last row", () => {
    expect(gridWindow(measure(10), BOX, 0).rowCount).toBe(2);
    expect(gridWindow(measure(11), BOX, 0).rowCount).toBe(3);
    expect(gridWindow(measure(1), BOX, 0).rowCount).toBe(1);
  });

  it("adds the overscan above and below the rows on screen", () => {
    const w = gridWindow(measure(1000), BOX, 1000);
    expect([w.first, w.last]).toEqual([8, 18]);
  });

  it("takes the overscan it is given", () => {
    const none = gridWindow(measure(1000, 0), BOX, 1000);
    expect([none.first, none.last]).toEqual([10, 16]);
    const five = gridWindow(measure(1000, 5), BOX, 1000);
    expect([five.first, five.last]).toEqual([5, 21]);
  });

  it("includes a row that is only partly on screen", () => {
    const w = gridWindow(measure(1000, 0), BOX, 1050);
    expect([w.first, w.last]).toEqual([10, 17]);
  });

  it("does not go above the first row", () => {
    expect(gridWindow(measure(1000), BOX, 0).first).toBe(0);
    expect(gridWindow(measure(1000), BOX, 100).first).toBe(0);
  });

  it("does not go past the last row", () => {
    const w = gridWindow(measure(1000), BOX, 200 * 100 - 600);
    expect(w.rowCount).toBe(200);
    expect([w.first, w.last]).toEqual([192, 200]);
  });

  it("draws a short list whole", () => {
    const w = gridWindow(measure(7), BOX, 0);
    expect([w.rowCount, w.first, w.last]).toEqual([2, 0, 2]);
  });

  it("has no rows for an empty list", () => {
    expect(gridWindow(measure(0), BOX, 0)).toEqual({ cols: 5, rowCount: 0, first: 0, last: 0 });
  });

  it("windows a list of 150,000 items at its top, middle and end", () => {
    const p = measure(BIG);
    expect(gridWindow(p, BOX, 0)).toEqual({ cols: 5, rowCount: 30_000, first: 0, last: 8 });
    expect(gridWindow(p, BOX, 1_500_000)).toEqual({ cols: 5, rowCount: 30_000, first: 14_998, last: 15_008 });
    expect(gridWindow(p, BOX, 30_000 * 100 - 600)).toEqual({ cols: 5, rowCount: 30_000, first: 29_992, last: 30_000 });
  });
});

describe("VirtualGrid", () => {
  let layout: FakeLayout;
  beforeEach(() => {
    layout = fakeLayout(BOX);
  });
  afterEach(() => layout.restore());

  function drawn(): (string | null)[] {
    return screen.queryAllByRole("listitem").map((cell) => cell.textContent);
  }

  function scrollTo(top: number): void {
    const list = screen.getByRole("list");
    list.scrollTop = top;
    fireEvent.scroll(list);
  }

  it("draws only the rows on screen and the overscan of a large list", () => {
    render(<VirtualGrid {...props(BIG)} aria-label="Files" />);
    const cells = drawn();
    expect(cells).toHaveLength(40);
    expect(cells[0]).toBe("item 0");
    expect(cells[39]).toBe("item 39");
    expect(screen.getByRole("list", { name: "Files" })).toBeTruthy();
  });

  it("draws the overscan the props ask for", () => {
    const none = render(<VirtualGrid {...props(BIG, { overscan: 0 })} />);
    expect(drawn()).toHaveLength(6 * 5);
    none.unmount();
    render(<VirtualGrid {...props(BIG, { overscan: 5 })} />);
    expect(drawn()).toHaveLength(11 * 5);
  });

  it("is as tall as the whole list", () => {
    render(<VirtualGrid {...props(BIG)} />);
    const spacer = screen.getByRole("list").firstElementChild;
    expect(spacer instanceof HTMLElement && spacer.style.height).toBe("3000000px");
  });

  it("draws the rows at the scroll position", () => {
    render(<VirtualGrid {...props(BIG)} />);
    scrollTo(1_500_000);
    const cells = drawn();
    expect(cells).toHaveLength(50);
    expect(cells[0]).toBe("item 74990");
    expect(cells[49]).toBe("item 75039");
  });

  it("draws a partly filled last row at the end", () => {
    render(<VirtualGrid {...props(BIG + 2)} />);
    scrollTo(30_001 * 100 - 600);
    const cells = drawn();
    expect(cells).toHaveLength(7 * 5 + 2);
    expect(cells.at(-1)).toBe(`item ${BIG + 1}`);
  });

  it("draws nothing for an empty list", () => {
    const onRange = vi.fn<(start: number, end: number) => void>();
    render(<VirtualGrid {...props(0)} onRange={onRange} />);
    expect(drawn()).toEqual([]);
    expect(onRange).toHaveBeenLastCalledWith(0, 0);
  });

  it("reports the drawn range through onRange", () => {
    const onRange = vi.fn<(start: number, end: number) => void>();
    render(<VirtualGrid {...props(BIG)} onRange={onRange} />);
    expect(onRange).toHaveBeenLastCalledWith(0, 40);
    scrollTo(1000);
    expect(onRange).toHaveBeenLastCalledWith(40, 90);
  });

  it("does not report again while the scroll stays within the same rows", () => {
    const onRange = vi.fn<(start: number, end: number) => void>();
    render(<VirtualGrid {...props(BIG)} onRange={onRange} />);
    scrollTo(1010);
    onRange.mockClear();
    scrollTo(1090);
    expect(onRange).not.toHaveBeenCalled();
  });

  it("reports again when given a new list with the same range", () => {
    const onRange = vi.fn<(start: number, end: number) => void>();
    const view = render(<VirtualGrid {...props(BIG)} onRange={onRange} />);
    onRange.mockClear();
    view.rerender(<VirtualGrid {...props(BIG)} onRange={onRange} />);
    expect(onRange.mock.calls).toEqual([[0, 40]]);
  });

  it("goes back to the top when given a new list", () => {
    const onRange = vi.fn<(start: number, end: number) => void>();
    const view = render(<VirtualGrid {...props(BIG)} onRange={onRange} />);
    scrollTo(1_500_000);
    view.rerender(<VirtualGrid {...props(BIG)} onRange={onRange} />);
    expect(screen.getByRole("list").scrollTop).toBe(0);
    expect(drawn()[0]).toBe("item 0");
    expect(onRange).toHaveBeenLastCalledWith(0, 40);
  });

  it("keeps its place when drawn again with the same list", () => {
    const p = props(BIG);
    const view = render(<VirtualGrid {...p} />);
    scrollTo(1_500_000);
    view.rerender(<VirtualGrid {...p} aria-label="Files" />);
    expect(screen.getByRole("list").scrollTop).toBe(1_500_000);
    expect(drawn()[0]).toBe("item 74990");
  });

  it("fits the columns again when the box changes size", () => {
    const onRange = vi.fn<(start: number, end: number) => void>();
    render(<VirtualGrid {...props(BIG)} onRange={onRange} />);
    act(() => layout.resize({ width: 400, height: 300 }));
    expect(drawn()).toHaveLength(5 * 2);
    expect(onRange).toHaveBeenLastCalledWith(0, 10);
  });

  it("stops watching its box when removed", () => {
    const view = render(<VirtualGrid {...props(10)} />);
    expect(layout.observed()).toBe(1);
    view.unmount();
    expect(layout.observed()).toBe(0);
  });
});
