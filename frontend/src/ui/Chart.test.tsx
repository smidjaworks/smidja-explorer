import { fireEvent, render, screen, within, type RenderResult } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Chart, type ChartCell, type ChartFocus, type ChartProps, type ChartSeries } from "./Chart";

const LABELS = { series: "Series", row: "Row", value: "Value", x: "X", y: "Value" };

const MONTHS: readonly ChartSeries[] = [
  {
    name: "Downloaded",
    points: [
      { x: "Jan", y: 120 },
      { x: "Feb", y: 340 },
      { x: "Mar", y: 90 },
    ],
  },
  {
    name: "Imported",
    points: [
      { x: "Jan", y: 40 },
      { x: "Feb", y: 60 },
    ],
  },
];

const CELLS: readonly ChartCell[] = [
  { x: "Mon", y: "new", v: 4 },
  { x: "Tue", y: "new", v: 1 },
  { x: "Mon", y: "old", v: 2 },
];

function draw(more: Partial<ChartProps> = {}): RenderResult {
  return render(
    <Chart
      series={MONTHS}
      title="Files added each month"
      tableLabel="Show as table"
      labels={LABELS}
      aria-label="Files added"
      {...more}
    />,
  );
}

/** The marks, in the order drawn. */
const marks = (c: Element): Element[] => [...c.querySelectorAll(".ap-chart__mark")];
const mark = (c: Element, at: string): Element => {
  const found = c.querySelector(`[data-at="${at}"]`);
  if (!found) throw new Error(`no mark ${at}`);
  return found;
};

/** The place of the plot, which the table takes. */
const plotOf = (c: Element): HTMLElement => {
  const found = c.querySelector<HTMLElement>(".ap-chart__plot");
  if (!found) throw new Error("no plot");
  return found;
};

describe("Chart", () => {
  it("draws a bar a point in its series' colour, with the title, the legend and the y axis' name", () => {
    const { container } = draw({ yLabel: "Files" });
    expect(screen.getByRole("group", { name: "Files added" }).tagName.toLowerCase()).toBe("svg");
    expect(container.querySelector(".ap-chart__title")?.textContent).toBe("Files added each month");
    expect([...container.querySelectorAll(".ap-chart__key")].map((k) => k.textContent)).toEqual([
      "Downloaded",
      "Imported",
    ]);
    expect(container.querySelectorAll("rect.ap-chart__mark")).toHaveLength(5);
    expect(mark(container, "0-0").getAttribute("fill")).toBe("var(--chart-1)");
    expect(mark(container, "1-0").getAttribute("fill")).toBe("var(--chart-2)");
    expect(container.querySelector(".ap-chart__axislabel")?.textContent).toBe("Files");
    expect(container.querySelector(".ap-chart__value")).toBeNull();
  });

  it("has no legend for one series", () => {
    const { container } = draw({ series: MONTHS.slice(0, 1) });
    expect(container.querySelector(".ap-chart__legend")).toBeNull();
  });

  it("names each mark by its x and its value as written, or as the place names it", () => {
    const { container, rerender } = draw({ formatY: (y) => `${y} files` });
    expect(mark(container, "0-1").getAttribute("aria-label")).toBe("Feb: 340 files");
    rerender(
      <Chart
        series={MONTHS}
        tableLabel="Show as table"
        labels={LABELS}
        aria-label="Files added"
        pointName={(s, x, y) => `${s}, ${x}: ${y}`}
      />,
    );
    expect(mark(container, "1-1").getAttribute("aria-label")).toBe("Imported, Feb: 60");
  });

  it("writes the gridlines and the ticks as the formats say", () => {
    const { container } = draw({ formatX: (x) => `${x}.`, formatY: (y) => `${y}!` });
    const ticks = [...container.querySelectorAll(".ap-chart__tick")].map((t) => t.textContent);
    expect(ticks).toEqual(["500!", "375!", "250!", "125!", "0!", "Jan.", "Feb.", "Mar."]);
  });

  it("stops Tab on one mark: the first, then the one that had the focus", () => {
    const { container } = draw();
    const stops = (): string[] =>
      marks(container)
        .filter((m) => m.getAttribute("tabindex") === "0")
        .map((m) => m.getAttribute("data-at") ?? "");
    expect(stops()).toEqual(["0-0"]);
    fireEvent.focus(mark(container, "1-1"));
    expect(stops()).toEqual(["1-1"]);
  });

  it("goes along a series with Left and Right and between series with Up and Down", () => {
    const { container } = draw();
    const from = mark(container, "0-0");
    if (!(from instanceof SVGElement)) throw new Error("not a mark");
    from.focus();
    fireEvent.keyDown(from, { key: "ArrowRight" });
    expect(document.activeElement?.getAttribute("data-at")).toBe("0-1");
    fireEvent.keyDown(mark(container, "0-1"), { key: "ArrowRight" });
    expect(document.activeElement?.getAttribute("data-at")).toBe("0-2");
    fireEvent.keyDown(mark(container, "0-2"), { key: "ArrowDown" });
    expect(document.activeElement?.getAttribute("data-at")).toBe("1-1");
    fireEvent.keyDown(mark(container, "1-1"), { key: "ArrowRight" });
    expect(document.activeElement?.getAttribute("data-at")).toBe("1-1");
    fireEvent.keyDown(mark(container, "1-1"), { key: "ArrowUp" });
    expect(document.activeElement?.getAttribute("data-at")).toBe("0-1");
  });

  it("draws a mark's value only while it has the pointer or the focus", () => {
    const { container } = draw({ formatY: (y) => `${y} files` });
    fireEvent.mouseEnter(mark(container, "0-1"));
    expect(container.querySelector(".ap-chart__value")?.textContent).toBe("340 files");
    fireEvent.mouseLeave(mark(container, "0-1"));
    expect(container.querySelector(".ap-chart__value")).toBeNull();
    fireEvent.focus(mark(container, "1-0"));
    expect(container.querySelector(".ap-chart__value")?.textContent).toBe("40 files");
    fireEvent.blur(mark(container, "1-0"));
    expect(container.querySelector(".ap-chart__value")).toBeNull();
  });

  it("draws a board's focused point with the ring and its value", () => {
    const { container } = draw({ focus: { series: 0, point: 2 } });
    expect(mark(container, "0-2").getAttribute("class")).toBe("ap-chart__mark is-focus");
    expect(container.querySelector(".ap-chart__value")?.textContent).toBe("90");
  });

  it("presses a mark by a click, Enter and Space; without onPoint a mark is a picture", () => {
    const onPoint = vi.fn<(at: ChartFocus) => void>();
    const { container, unmount } = draw({ onPoint });
    expect(mark(container, "0-0").getAttribute("role")).toBe("button");
    fireEvent.click(mark(container, "0-1"));
    fireEvent.keyDown(mark(container, "1-0"), { key: "Enter" });
    fireEvent.keyDown(mark(container, "1-1"), { key: " " });
    expect(onPoint.mock.calls).toEqual([
      [{ series: 0, point: 1 }],
      [{ series: 1, point: 0 }],
      [{ series: 1, point: 1 }],
    ]);
    unmount();
    const plain = draw();
    expect(mark(plain.container, "0-0").getAttribute("role")).toBe("img");
  });

  it("draws series past six in the six colours again, dashed and hollow, their legend keys hollow", () => {
    const many: ChartSeries[] = Array.from({ length: 8 }, (_, i) => ({
      name: `S${i + 1}`,
      points: [{ x: 1, y: i + 1 }],
    }));
    const { container } = draw({ kind: "line", series: many });
    const lines = container.querySelectorAll("polyline");
    expect(lines[5]?.getAttribute("class")).toBeNull();
    expect(lines[6]?.getAttribute("class")).toBe("ap-chart__line--second");
    expect(lines[6]?.getAttribute("stroke")).toBe("var(--chart-1)");
    expect(mark(container, "5-0").getAttribute("fill")).toBe("var(--chart-6)");
    const hollow = mark(container, "7-0");
    expect(hollow.classList.contains("ap-chart__mark--hollow")).toBe(true);
    expect(hollow.getAttribute("fill")).toBeNull();
    expect(hollow.getAttribute("style")).toContain("var(--chart-2)");
    const keys = container.querySelectorAll(".ap-chart__key i");
    expect(keys[5]?.classList.contains("is-second")).toBe(false);
    expect(keys[7]?.classList.contains("is-second")).toBe(true);
  });

  it("draws a line with a dot a point, and a scatter without the line", () => {
    const line = draw({ kind: "line" });
    expect(line.container.querySelectorAll("polyline")).toHaveLength(2);
    expect(line.container.querySelectorAll("circle.ap-chart__mark")).toHaveLength(5);
    line.unmount();
    const scatter = draw({ kind: "scatter" });
    expect(scatter.container.querySelectorAll("polyline")).toHaveLength(0);
    expect(scatter.container.querySelectorAll("circle.ap-chart__mark")).toHaveLength(5);
  });

  it("draws a heatmap's cells shaded by their values, named, with the keys by row and column", () => {
    const onPoint = vi.fn<(at: ChartFocus) => void>();
    const { container } = draw({ kind: "heatmap", cells: CELLS, onPoint });
    expect(container.querySelector(".ap-chart__legend")).toBeNull();
    expect(marks(container).map((m) => m.getAttribute("aria-label"))).toEqual([
      "Mon, new: 4",
      "Tue, new: 1",
      "Mon, old: 2",
    ]);
    expect(Number(mark(container, "0-0").getAttribute("fill-opacity"))).toBeCloseTo(1);
    expect(Number(mark(container, "0-1").getAttribute("fill-opacity"))).toBeCloseTo(0.31);
    const from = mark(container, "0-0");
    if (!(from instanceof SVGElement)) throw new Error("not a mark");
    from.focus();
    fireEvent.keyDown(from, { key: "ArrowDown" });
    expect(document.activeElement?.getAttribute("data-at")).toBe("0-2");
    expect(container.querySelector(".ap-chart__value")?.textContent).toBe("2");
    fireEvent.click(mark(container, "0-1"));
    expect(onPoint).toHaveBeenCalledWith({ series: 0, point: 1 });
  });

  it("shows the same numbers as a table, and turns back", () => {
    const onTable = vi.fn<(table: boolean) => void>();
    const { container } = draw({ xLabel: "Month", yLabel: "Files", onTable });
    const button = screen.getByRole("button", { name: "Show as table" });
    expect(button.getAttribute("aria-pressed")).toBe("false");
    fireEvent.click(button);
    expect(onTable).toHaveBeenCalledWith(true);
    expect(container.querySelector("svg.ap-chart__svg")).toBeNull();
    expect(container.querySelector(".ap-chart__axislabel")).toBeNull();
    const table = within(plotOf(container));
    expect(table.getByText("Series")).not.toBeNull();
    expect(table.getByText("Month")).not.toBeNull();
    expect(table.getByText("Files")).not.toBeNull();
    expect(table.getAllByText("Downloaded")).toHaveLength(3);
    expect(table.getByText("340")).not.toBeNull();
    expect(screen.getByRole("button", { name: "Show as table" }).getAttribute("aria-pressed")).toBe("true");
    fireEvent.click(screen.getByRole("button", { name: "Show as table" }));
    expect(container.querySelector("svg.ap-chart__svg")).not.toBeNull();
  });

  it("names a heatmap's table by its rows and values, and is a table when the board says so", () => {
    const { container } = draw({ kind: "heatmap", cells: CELLS, asTable: true });
    const table = within(plotOf(container));
    expect(table.getByText("Row")).not.toBeNull();
    expect(table.getByText("X")).not.toBeNull();
    expect(table.getByText("Value")).not.toBeNull();
    expect(table.getAllByText("new")).toHaveLength(2);
  });
});
