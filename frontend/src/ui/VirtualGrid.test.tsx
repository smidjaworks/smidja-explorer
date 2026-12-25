import { act, fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { fakeLayout, type FakeLayout } from "../test/layout";
import { VirtualGrid, type BoxSize, type DrawnRange, type GridSection, type VirtualGridProps } from "./VirtualGrid";

const BIG = 150_000;
/** Five columns of 200px and six rows of 100px on screen. */
const BOX: BoxSize = { width: 1000, height: 600 };

type OnRange = (drawn: readonly DrawnRange[]) => void;
type OnMove = (index: number, event: KeyboardEvent) => void;

function numbers(count: number, from: number = 0): number[] {
  return Array.from({ length: count }, (_, i) => from + i);
}

/** One section of 200px cells in 100px rows. */
function section(count: number, more: Partial<GridSection<number>> = {}): GridSection<number> {
  return { key: "items", items: numbers(count), cellWidth: 200, rowHeight: 100, ...more };
}

function props(count: number, more: Partial<VirtualGridProps<number>> = {}): VirtualGridProps<number> {
  return {
    sections: [section(count)],
    itemKey: (n) => n,
    renderItem: (n) => `item ${n}`,
    ...more,
  };
}

/** Seven folders, four to a row of 50px under a 30px heading; then files, five to a row of 100px under 40px. */
function mixed(files: number, more: Partial<VirtualGridProps<number>> = {}): VirtualGridProps<number> {
  return props(0, {
    sections: [
      section(7, { key: "folders", cellWidth: 250, rowHeight: 50, heading: "Folders", headingHeight: 30 }),
      { ...section(files, { key: "files", heading: "Files", headingHeight: 40 }), items: numbers(files, 1000) },
    ],
    ...more,
  });
}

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

  it("as a listbox, says of each option whether it is chosen, its place among all and its description", () => {
    const option = (at: number) => ({ selected: at % 2 === 1, describedBy: at === 3 ? "cut-note" : undefined });
    render(<VirtualGrid {...mixed(100)} role="listbox" option={option} aria-label="Files" />);
    expect(screen.getByRole("listbox", { name: "Files" }).getAttribute("aria-multiselectable")).toBe("true");
    const options = screen.getAllByRole("option");
    expect(options[0]?.getAttribute("aria-selected")).toBe("false");
    expect(options[1]?.getAttribute("aria-selected")).toBe("true");
    expect(options[3]?.getAttribute("aria-describedby")).toBe("cut-note");
    expect(options[0]?.hasAttribute("aria-describedby")).toBe(false);
    expect(options[2]?.getAttribute("aria-posinset")).toBe("3");
    expect(options[2]?.getAttribute("aria-setsize")).toBe("107");
    expect(screen.queryAllByRole("listitem")).toHaveLength(0);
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

  describe("a list taller than the browser can lay out", () => {
    /** One item to a row of 1000px: 150,000,000 px, five times the tallest box. */
    const tall = (more: Partial<VirtualGridProps<number>> = {}): VirtualGridProps<number> =>
      props(0, { sections: [section(BIG, { cellWidth: 1000, rowHeight: 1000 })], ...more });
    const spacer = (): HTMLElement => {
      const el = screen.getByRole("list").firstElementChild;
      if (!(el instanceof HTMLElement)) throw new Error("no spacer");
      return el;
    };
    /** Where the section drawn lies in the box that scrolls. */
    const placed = (): number => parseFloat(spacer().querySelector<HTMLElement>(".ap-vgrid__section")?.style.top ?? "");

    it("scrolls over a shorter box, whose foot is the last item", () => {
      render(<VirtualGrid {...tall()} />);
      expect(spacer().style.height).toBe("30000000px");
      scrollTo(30_000_000 - 600);
      expect(drawn().at(-1)).toBe(`item ${BIG - 1}`);
      expect(placed()).toBeLessThan(30_000_000);
    });

    it("draws the rows a part of the way down, where the box is scrolled, and reports the list's own place", () => {
      const onScroll = vi.fn<(top: number) => void>();
      render(<VirtualGrid {...tall({ onScroll })} />);
      scrollTo(15_000_000);
      expect(drawn()).toContain("item 75001");
      expect(drawn().length).toBeLessThan(8);
      expect(Math.abs(placed() - 15_000_000)).toBeLessThan(4000);
      expect(onScroll.mock.lastCall?.[0]).toBeCloseTo(75_001_200, -1);
    });

    it("brings the cursor's item on screen, the last one too", () => {
      const view = render(<VirtualGrid {...tall({ cursor: 0 })} />);
      view.rerender(<VirtualGrid {...tall({ cursor: BIG - 1 })} />);
      expect(drawn().at(-1)).toBe(`item ${BIG - 1}`);
      view.rerender(<VirtualGrid {...tall({ cursor: 100_000 })} />);
      expect(drawn()).toContain("item 100000");
    });
  });

  it("draws the end of a new list too short for the place it starts at", () => {
    const view = render(<VirtualGrid {...props(BIG)} listKey="a" />);
    const list = screen.getByRole("list");
    // The browser holds the scroll within the list, 100 items being 2000px tall in a box of 600.
    let at = 0;
    Object.defineProperty(list, "scrollTop", {
      configurable: true,
      get: () => at,
      set: (to: number) => (at = Math.min(to, 1400)),
    });
    view.rerender(<VirtualGrid {...props(100)} listKey="b" initialTop={9000} />);
    expect(drawn().at(-1)).toBe("item 99");
  });

  it("draws nothing for an empty list", () => {
    const onRange = vi.fn<OnRange>();
    render(<VirtualGrid {...props(0)} onRange={onRange} />);
    expect(drawn()).toEqual([]);
    expect(onRange).toHaveBeenLastCalledWith([]);
  });

  it("hands each item its index to renderItem", () => {
    render(<VirtualGrid {...props(BIG, { renderItem: (n, index) => `${n} at ${index}` })} />);
    scrollTo(1_500_000);
    expect(drawn()[0]).toBe("74990 at 74990");
  });

  it("reports the drawn range through onRange", () => {
    const onRange = vi.fn<OnRange>();
    render(<VirtualGrid {...props(BIG)} onRange={onRange} />);
    expect(onRange).toHaveBeenLastCalledWith([{ section: "items", start: 0, end: 40 }]);
    scrollTo(1000);
    expect(onRange).toHaveBeenLastCalledWith([{ section: "items", start: 40, end: 90 }]);
  });

  it("does not report again while the scroll stays within the same rows", () => {
    const onRange = vi.fn<OnRange>();
    render(<VirtualGrid {...props(BIG)} onRange={onRange} />);
    scrollTo(1010);
    onRange.mockClear();
    scrollTo(1090);
    expect(onRange).not.toHaveBeenCalled();
  });

  it("reports again when given a new list with the same range", () => {
    const onRange = vi.fn<OnRange>();
    const view = render(<VirtualGrid {...props(BIG)} onRange={onRange} />);
    onRange.mockClear();
    view.rerender(<VirtualGrid {...props(BIG)} onRange={onRange} />);
    expect(onRange.mock.calls).toEqual([[[{ section: "items", start: 0, end: 40 }]]]);
  });

  it("goes back to the top when told it is a new list", () => {
    const view = render(<VirtualGrid {...props(BIG)} listKey={1} />);
    scrollTo(1_500_000);
    view.rerender(<VirtualGrid {...props(BIG)} listKey={2} />);
    expect(screen.getByRole("list").scrollTop).toBe(0);
    expect(drawn()[0]).toBe("item 0");
  });

  it("starts a new list where it is told to", () => {
    const view = render(<VirtualGrid {...props(BIG)} listKey={1} initialTop={2000} />);
    expect(screen.getByRole("list").scrollTop).toBe(2000);
    expect(drawn()[0]).toBe("item 90");
    view.rerender(<VirtualGrid {...props(BIG)} listKey={2} initialTop={1_500_000} />);
    expect(screen.getByRole("list").scrollTop).toBe(1_500_000);
    expect(drawn()[0]).toBe("item 74990");
  });

  it("keeps its place when drawn again as the same list", () => {
    const p = props(BIG, { listKey: 1, initialTop: 300 });
    const view = render(<VirtualGrid {...p} />);
    scrollTo(1_500_000);
    view.rerender(<VirtualGrid {...p} aria-label="Files" />);
    expect(screen.getByRole("list").scrollTop).toBe(1_500_000);
    expect(drawn()[0]).toBe("item 74990");
  });

  it("tells the scroll position as it changes", () => {
    const onScroll = vi.fn<(top: number) => void>();
    render(<VirtualGrid {...props(BIG)} onScroll={onScroll} />);
    scrollTo(4200);
    expect(onScroll).toHaveBeenLastCalledWith(4200);
  });

  it("fits the columns again when the box changes size", () => {
    const onRange = vi.fn<OnRange>();
    render(<VirtualGrid {...props(BIG)} onRange={onRange} />);
    act(() => layout.resize({ width: 400, height: 300 }));
    expect(drawn()).toHaveLength(5 * 2);
    expect(onRange).toHaveBeenLastCalledWith([{ section: "items", start: 0, end: 10 }]);
  });

  it("shares the width between the columns", () => {
    const { container } = render(<VirtualGrid {...props(10)} />);
    const rows = container.querySelector<HTMLElement>(".ap-vgrid__rows");
    expect(rows?.style.gridTemplateColumns).toBe("repeat(5, minmax(0, 1fr))");
    expect(rows?.style.justifyContent).toBe("");
  });

  it("keeps fixed cells at their width, as many as fit, centred", () => {
    // 1000px holds three cells of 300px; the 100px over is left around them.
    const { container } = render(
      <VirtualGrid {...props(0, { sections: [section(10, { cellWidth: 300, fixed: true })] })} />,
    );
    const rows = container.querySelector<HTMLElement>(".ap-vgrid__rows");
    expect(rows?.style.gridTemplateColumns).toBe("repeat(3, min(100%, calc(300px - var(--space-2))))");
    expect(rows?.style.justifyContent).toBe("center");
    act(() => layout.resize({ width: 640, height: 600 }));
    expect(rows?.style.gridTemplateColumns).toBe("repeat(2, min(100%, calc(300px - var(--space-2))))");
  });

  it("stops watching its box when removed", () => {
    const view = render(<VirtualGrid {...props(10)} />);
    expect(layout.observed()).toBe(1);
    view.unmount();
    expect(layout.observed()).toBe(0);
  });

  it("can be the rows of a table instead of a list", () => {
    render(<VirtualGrid {...props(10)} role="rowgroup" />);
    expect(screen.getByRole("rowgroup")).toBeTruthy();
    expect(screen.queryAllByRole("listitem")).toEqual([]);
    expect(screen.getByRole("rowgroup").textContent).toContain("item 9");
  });
});

describe("VirtualGrid with sections", () => {
  let layout: FakeLayout;
  beforeEach(() => {
    layout = fakeLayout(BOX);
  });
  afterEach(() => layout.restore());

  const drawn = (): (string | null)[] => screen.queryAllByRole("listitem").map((cell) => cell.textContent);

  function scrollTo(top: number): void {
    const list = screen.getByRole("list");
    list.scrollTop = top;
    fireEvent.scroll(list);
  }

  it("draws each section under its heading, the second below the first", () => {
    render(<VirtualGrid {...mixed(BIG)} />);
    const list = screen.getByRole("list");
    expect(list.textContent).toContain("Folders");
    expect(list.textContent).toContain("Files");
    const cells = drawn();
    expect(cells.slice(0, 8)).toEqual([0, 1, 2, 3, 4, 5, 6, 1000].map((n) => `item ${n}`));
    const tops = [...list.querySelectorAll<HTMLElement>(".ap-vgrid__section")].map((s) => s.style.top);
    expect(tops).toEqual(["0px", "130px"]);
  });

  it("counts an item's index through the sections before it", () => {
    render(<VirtualGrid {...mixed(BIG, { renderItem: (n, index) => `${n} at ${index}` })} />);
    expect(drawn()).toContain("6 at 6");
    expect(drawn()).toContain("1000 at 7");
  });

  it("is as tall as every section and heading together", () => {
    render(<VirtualGrid {...mixed(23)} />);
    const spacer = screen.getByRole("list").firstElementChild;
    expect(spacer instanceof HTMLElement && spacer.style.height).toBe("670px");
  });

  it("draws neither the heading nor the rows of a section without items", () => {
    const p = mixed(23);
    const [folders, files] = p.sections;
    if (!folders || !files) throw new Error("no sections");
    render(<VirtualGrid {...p} sections={[{ ...folders, items: [] }, files]} />);
    expect(screen.getByRole("list").textContent).not.toContain("Folders");
    expect(drawn()[0]).toBe("item 1000");
  });

  it("reports the drawn range of each section, and leaves out one that is off screen", () => {
    const onRange = vi.fn<OnRange>();
    render(<VirtualGrid {...mixed(BIG)} onRange={onRange} />);
    expect(onRange).toHaveBeenLastCalledWith([
      { section: "folders", start: 0, end: 7 },
      { section: "files", start: 0, end: 35 },
    ]);
    scrollTo(100_170);
    expect(onRange).toHaveBeenLastCalledWith([{ section: "files", start: 4990, end: 5040 }]);
  });
  it("makes a sticky heading's section as tall as its rows, so the heading sticks while they scroll", () => {
    const groups = [
      section(12, { key: "today", heading: "Today", headingHeight: 36, sticky: true }),
      { ...section(BIG, { key: "older", heading: "2025", headingHeight: 36, sticky: true }), items: numbers(BIG, 100) },
    ];
    const { container } = render(<VirtualGrid {...props(0, { sections: groups })} />);
    const sections = [...container.querySelectorAll<HTMLElement>(".ap-vgrid__section")];
    expect(sections.map((s) => [s.style.top, s.style.height])).toEqual([
      ["0px", "336px"],
      ["336px", `${36 + (BIG / 5) * 100}px`],
    ]);
    expect(container.querySelectorAll(".ap-vgrid__heading--sticky")).toHaveLength(2);
    scrollTo(336 + 36 + 50_000);
    expect(drawn()[0]).toBe(`item ${100 + 498 * 5}`); // the rows of the second group, two above the screen
  });
});

describe("VirtualGrid with the keyboard", () => {
  let layout: FakeLayout;
  beforeEach(() => {
    layout = fakeLayout(BOX);
  });
  afterEach(() => layout.restore());

  function press(key: string, held: KeyboardEventInit = {}): boolean {
    return fireEvent.keyDown(screen.getByRole("list"), { key, ...held });
  }

  it("asks for the cursor to move with the arrow keys, Home, End and the page keys", () => {
    const onMove = vi.fn<OnMove>();
    render(<VirtualGrid {...props(BIG)} cursor={7} onMove={onMove} />);
    const asked = (key: string): number | undefined => {
      press(key);
      return onMove.mock.lastCall?.[0];
    };
    expect(asked("ArrowRight")).toBe(8);
    expect(asked("ArrowLeft")).toBe(6);
    expect(asked("ArrowDown")).toBe(12);
    expect(asked("ArrowUp")).toBe(2);
    expect(asked("PageDown")).toBe(37);
    expect(asked("Home")).toBe(0);
    expect(asked("End")).toBe(BIG - 1);
  });

  it("names the cell under the cursor by aria-activedescendant while it is drawn, and none once it is not", () => {
    const view = render(<VirtualGrid {...props(BIG)} cursor={7} onMove={vi.fn<OnMove>()} />);
    const list = screen.getByRole("list");
    const id = list.getAttribute("aria-activedescendant") ?? "";
    expect(id).not.toBe("");
    expect(document.getElementById(id)?.className).toContain("is-cursor");
    view.rerender(<VirtualGrid {...props(BIG)} cursor={BIG - 1} onMove={vi.fn<OnMove>()} />);
    const far = screen.getByRole("list").getAttribute("aria-activedescendant");
    expect(far === null || document.getElementById(far)?.className.includes("is-cursor") === true).toBe(true);
  });

  it("moves up and down by the columns of fixed cells that fit", () => {
    const onMove = vi.fn<OnMove>();
    // Cells of 300px: three to a row of 1000px, not the five that sharing the width would give 200px ones.
    const fixed = [section(BIG, { cellWidth: 300, fixed: true })];
    render(<VirtualGrid {...props(0, { sections: fixed })} cursor={7} onMove={onMove} />);
    press("ArrowDown");
    expect(onMove.mock.lastCall?.[0]).toBe(10);
    press("ArrowUp");
    expect(onMove.mock.lastCall?.[0]).toBe(4);
  });

  it("moves from one section into the next", () => {
    const onMove = vi.fn<OnMove>();
    render(<VirtualGrid {...mixed(BIG)} cursor={5} onMove={onMove} />);
    press("ArrowDown");
    expect(onMove.mock.lastCall?.[0]).toBe(8);
  });

  it("hands on the event, so the caller sees Shift", () => {
    const onMove = vi.fn<OnMove>();
    render(<VirtualGrid {...props(100)} cursor={0} onMove={onMove} />);
    press("ArrowRight", { shiftKey: true });
    expect(onMove.mock.lastCall?.[1].shiftKey).toBe(true);
  });

  it("keeps a movement key from scrolling the page, and lets every other key through", () => {
    render(<VirtualGrid {...props(100)} cursor={0} onMove={vi.fn<OnMove>()} />);
    expect(press("ArrowDown")).toBe(false);
    expect(press("Enter")).toBe(true);
    expect(press("a")).toBe(true);
  });

  it("leaves an arrow held with Alt to whoever else wants it", () => {
    const onMove = vi.fn<OnMove>();
    render(<VirtualGrid {...props(100)} cursor={0} onMove={onMove} />);
    expect(press("ArrowLeft", { altKey: true })).toBe(true);
    expect(onMove).not.toHaveBeenCalled();
  });

  it("moves with Ctrl and an arrow as with the arrow, handing on Ctrl (board 113, D3)", () => {
    const onMove = vi.fn<OnMove>();
    render(<VirtualGrid {...props(100)} cursor={0} onMove={onMove} />);
    expect(press("ArrowRight", { ctrlKey: true })).toBe(false);
    expect(onMove.mock.lastCall?.[0]).toBe(1);
    expect(onMove.mock.lastCall?.[1].ctrlKey).toBe(true);
  });

  it("starts at the first item when there is no cursor", () => {
    const onMove = vi.fn<OnMove>();
    render(<VirtualGrid {...props(100)} onMove={onMove} />);
    press("ArrowDown");
    expect(onMove.mock.lastCall?.[0]).toBe(0);
  });

  it("does not take the keyboard without onMove", () => {
    render(<VirtualGrid {...props(100)} cursor={3} />);
    expect(press("ArrowDown")).toBe(true);
    expect(screen.getByRole("list").hasAttribute("tabindex")).toBe(false);
  });

  it("scrolls to keep the cursor on screen", () => {
    const p = props(BIG, { onMove: vi.fn<OnMove>() });
    const view = render(<VirtualGrid {...p} cursor={0} />);
    view.rerender(<VirtualGrid {...p} cursor={30} />);
    expect(screen.getByRole("list").scrollTop).toBe(100);
    view.rerender(<VirtualGrid {...p} cursor={BIG - 1} />);
    expect(screen.getByRole("list").scrollTop).toBe(3_000_000 - 600);
    expect(screen.queryAllByRole("listitem").at(-1)?.textContent).toBe(`item ${BIG - 1}`);
    view.rerender(<VirtualGrid {...p} cursor={2} />);
    expect(screen.getByRole("list").scrollTop).toBe(0);
  });

  it("does not scroll when the cursor moves to an item on screen", () => {
    const p = props(BIG, { onMove: vi.fn<OnMove>() });
    const view = render(<VirtualGrid {...p} cursor={0} />);
    const list = screen.getByRole("list");
    list.scrollTop = 150;
    fireEvent.scroll(list);
    view.rerender(<VirtualGrid {...p} cursor={12} />);
    expect(list.scrollTop).toBe(150);
  });

  it("does not scroll when a list read again only moves the cursor's item to another place", () => {
    const p = props(BIG, { onMove: vi.fn<OnMove>() });
    const view = render(<VirtualGrid {...p} cursor={0} />);
    const list = screen.getByRole("list");
    list.scrollTop = 4000;
    fireEvent.scroll(list);
    // Item 0 is still under the cursor; ten items before it arrived.
    const moved = { ...p, sections: [{ ...section(BIG), items: [...numbers(10, -10), ...numbers(BIG)] }] };
    view.rerender(<VirtualGrid {...moved} cursor={10} />);
    expect(list.scrollTop).toBe(4000);
  });

  it("takes the keyboard focus when an item is pressed", () => {
    render(<VirtualGrid {...props(100)} onMove={vi.fn<OnMove>()} renderItem={(n) => <button>item {n}</button>} />);
    const list = screen.getByRole("list");
    expect(list.tabIndex).toBe(0);
    const kept = fireEvent.mouseDown(screen.getByText("item 3"));
    expect(kept).toBe(false);
    expect(document.activeElement).toBe(list);
  });

  it("marks the cell under the cursor for the ring, and only with ring", () => {
    const { container, rerender } = render(<VirtualGrid {...props(4)} cursor={2} onMove={() => undefined} />);
    expect(container.querySelector(".ap-vgrid")?.className).toBe("ap-vgrid");
    rerender(<VirtualGrid {...props(4)} cursor={2} onMove={() => undefined} ring />);
    expect(container.querySelector(".ap-vgrid")?.className).toBe("ap-vgrid ap-vgrid--ring");
    const marked = [...container.querySelectorAll(".ap-vgrid__cell.is-cursor")].map((c) => c.textContent);
    expect(marked).toEqual(["item 2"]);
  });

  it("never frames its box: not on a Shift+click nor on Shift and an arrow key", () => {
    const { container, rerender } = render(
      <VirtualGrid
        {...props(100)}
        cursor={3}
        onMove={vi.fn<OnMove>()}
        renderItem={(n) => <button>item {n}</button>}
        ring
      />,
    );
    const grid = (): HTMLElement | null => container.querySelector<HTMLElement>(".ap-vgrid");
    const framed = (): boolean => (grid()?.className.split(" ") ?? []).some((c) => c.startsWith("ap-ring"));
    press("Shift", { shiftKey: true });
    const kept = fireEvent.mouseDown(screen.getByText("item 3"), { shiftKey: true });
    expect(kept).toBe(false);
    expect(document.activeElement).toBe(grid());
    expect(framed()).toBe(false);
    press("ArrowRight", { shiftKey: true });
    rerender(
      <VirtualGrid
        {...props(100)}
        cursor={4}
        onMove={vi.fn<OnMove>()}
        renderItem={(n) => <button>item {n}</button>}
        ring
      />,
    );
    expect(framed()).toBe(false);
    expect(container.querySelector(".ap-vgrid__cell.is-cursor")?.textContent).toBe("item 4");
  });
});
