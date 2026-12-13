import { describe, expect, it } from "vitest";
import {
  firstPoint,
  heatLayout,
  heatPad,
  niceMax,
  PLOT_PAD,
  plotLayout,
  stepCell,
  stepPoint,
  type Box,
  type ChartCell,
  type ChartSeries,
} from "./chartLayout";

/** A plot 500 px wide and 200 px tall inside its room. */
const BOX: Box = { width: 560, height: 240, pad: PLOT_PAD };

const WEEKS: readonly ChartSeries[] = [
  {
    name: "Added",
    points: [
      { x: "w44", y: 120 },
      { x: "w45", y: 340 },
    ],
  },
];

describe("niceMax", () => {
  it("ends a scale on 1, 2, 5 or 10 times a power of ten", () => {
    expect([0, 5, 45, 120, 340, 610].map(niceMax)).toEqual([1, 5, 50, 200, 500, 1000]);
  });
});

describe("plotLayout", () => {
  it("stands a bar chart on bands, from 0 to a round top", () => {
    const plot = plotLayout("bar", WEEKS, BOX);
    expect(plot.grid.map((g) => g.value)).toEqual([500, 375, 250, 125, 0]);
    expect(plot.grid.map((g) => g.y)).toEqual([12, 62, 112, 162, 212]);
    expect(plot.ticks.map((t) => t.value)).toEqual(["w44", "w45"]);
    expect(plot.ticks.map((t) => t.x)).toEqual([169, 419]);
    const [first, second] = plot.marks;
    expect(first).toMatchObject({ series: 0, point: 0 });
    expect(first?.x).toBeCloseTo(81.5);
    expect(first?.width).toBeCloseTo(174);
    expect(first?.y).toBeCloseTo(164);
    expect(first?.height).toBeCloseTo(48);
    expect(second?.x).toBeCloseTo(331.5);
    expect(second?.y).toBeCloseTo(76);
    expect(plot.lines).toEqual([]);
  });

  it("puts two series side by side in a band, or on top of each other when stacked", () => {
    const two: readonly ChartSeries[] = [
      { name: "a", points: [{ x: "m", y: 10 }] },
      { name: "b", points: [{ x: "m", y: 30 }] },
    ];
    const side = plotLayout("bar", two, BOX).marks;
    expect(side[0]?.x).toBeCloseTo(119);
    expect(side[1]?.x).toBeCloseTo(294);
    expect(side[0]?.width).toBeCloseTo(174);
    const stacked = plotLayout("bar", two, BOX, true);
    expect(stacked.grid[0]?.value).toBe(50);
    expect(stacked.marks[0]?.x).toBeCloseTo(119);
    expect(stacked.marks[1]?.x).toBeCloseTo(119);
    expect(stacked.marks[1]?.width).toBeCloseTo(349);
    expect(stacked.marks[0]?.y).toBeCloseTo(172);
    expect(stacked.marks[0]?.height).toBeCloseTo(40);
    expect(stacked.marks[1]?.y).toBeCloseTo(52);
    expect(stacked.marks[1]?.height).toBeCloseTo(120);
  });

  it("draws a line over numbers on a scale of numbers, with its ticks", () => {
    const line: readonly ChartSeries[] = [
      {
        name: "s",
        points: [
          { x: 0, y: 1 },
          { x: 10, y: 2 },
        ],
      },
    ];
    const plot = plotLayout("line", line, BOX);
    expect(plot.lines).toEqual(["44,112 544,12"]);
    expect(plot.ticks.map((t) => t.value)).toEqual([0, 2.5, 5, 7.5, 10]);
    expect(plot.ticks.map((t) => t.x)).toEqual([44, 169, 294, 419, 544]);
  });

  it("draws a line over categories in the middle of their bands", () => {
    const plot = plotLayout("line", WEEKS, BOX);
    expect(plot.marks.map((m) => m.x)).toEqual([169, 419]);
    expect(plot.marks.every((m) => m.width === undefined)).toBe(true);
  });

  it("puts one number in the middle of the plot", () => {
    const plot = plotLayout("scatter", [{ name: "s", points: [{ x: 3, y: 3 }] }], BOX);
    expect(plot.marks[0]?.x).toBe(294);
    expect(plot.ticks).toEqual([{ x: 294, value: 3 }]);
  });

  it("drops the ticks a narrow place has no room for", () => {
    const year: readonly ChartSeries[] = [
      { name: "s", points: Array.from({ length: 12 }, (_, i) => ({ x: `m${i + 1}`, y: i })) },
    ];
    const narrow = plotLayout("bar", year, { ...BOX, width: 260 });
    expect(narrow.ticks.map((t) => t.value)).toEqual(["m1", "m5", "m9"]);
    expect(plotLayout("bar", year, { ...BOX, width: 800 }).ticks).toHaveLength(12);
  });

  it("goes below 0 for a value under it", () => {
    const plot = plotLayout(
      "bar",
      [
        {
          name: "s",
          points: [
            { x: "a", y: -5 },
            { x: "b", y: 10 },
          ],
        },
      ],
      BOX,
    );
    expect(plot.grid[0]?.value).toBe(10);
    expect(plot.grid[4]?.value).toBe(-5);
    const [down] = plot.marks;
    expect(down?.height).toBeCloseTo((5 / 15) * 200);
    expect((down?.y ?? 0) + (down?.height ?? 0)).toBeCloseTo(212);
  });

  it("lays nothing out of no series", () => {
    const plot = plotLayout("bar", [], BOX);
    expect(plot.marks).toEqual([]);
    expect(plot.ticks).toEqual([]);
    expect(plot.grid).toHaveLength(5);
  });
});

const CELLS: readonly ChartCell[] = [
  { x: "Mon", y: "new", v: 4 },
  { x: "Tue", y: "new", v: 1 },
  { x: "Mon", y: "old", v: 0 },
  { x: "Wed", y: "old", v: 2 },
];

describe("heatLayout", () => {
  it("keeps room for the longest row's name", () => {
    expect(heatPad(CELLS)).toEqual({ l: 33, r: 8, t: 8, b: 24 });
  });

  it("gives each cell its row and column, shaded by its share of the greatest", () => {
    const box: Box = { width: 341, height: 232, pad: heatPad(CELLS) };
    const heat = heatLayout(CELLS, box);
    expect(heat.rows.map((r) => r.text)).toEqual(["new", "old"]);
    expect(heat.cols.map((c) => c.text)).toEqual(["Mon", "Tue", "Wed"]);
    expect(heat.marks[0]).toMatchObject({ cell: 0, x: 34, y: 9, width: 98, height: 98 });
    expect(heat.marks[0]?.shade).toBeCloseTo(1);
    expect(heat.marks[1]?.shade).toBeCloseTo(0.08 + 0.92 / 4);
    expect(heat.marks[2]?.shade).toBeCloseTo(0.08);
    expect(heat.marks[3]).toMatchObject({ x: 234, y: 109 });
  });

  it("shades nothing when no cell has a value", () => {
    expect(heatLayout([{ x: "a", y: "b", v: 0 }], { width: 200, height: 100, pad: PLOT_PAD }).marks[0]?.shade).toBe(0);
  });
});

describe("the keys", () => {
  const series: readonly ChartSeries[] = [
    {
      name: "a",
      points: [
        { x: 1, y: 1 },
        { x: 2, y: 2 },
        { x: 3, y: 3 },
      ],
    },
    { name: "none", points: [] },
    { name: "b", points: [{ x: 1, y: 1 }] },
  ];

  it("come in at the first mark", () => {
    expect(firstPoint(series)).toEqual({ series: 0, point: 0 });
    expect(firstPoint([{ name: "none", points: [] }])).toBeUndefined();
  });

  it("go along a series with Left and Right, and stop at its ends", () => {
    expect(stepPoint(series, { series: 0, point: 1 }, "ArrowRight")).toEqual({ series: 0, point: 2 });
    expect(stepPoint(series, { series: 0, point: 1 }, "ArrowLeft")).toEqual({ series: 0, point: 0 });
    expect(stepPoint(series, { series: 0, point: 2 }, "ArrowRight")).toBeUndefined();
    expect(stepPoint(series, { series: 0, point: 0 }, "ArrowLeft")).toBeUndefined();
  });

  it("go between series with Up and Down, past one without points, to its nearest point", () => {
    expect(stepPoint(series, { series: 0, point: 2 }, "ArrowDown")).toEqual({ series: 2, point: 0 });
    expect(stepPoint(series, { series: 2, point: 0 }, "ArrowUp")).toEqual({ series: 0, point: 0 });
    expect(stepPoint(series, { series: 0, point: 0 }, "ArrowUp")).toBeUndefined();
    expect(stepPoint(series, { series: 0, point: 0 }, "a")).toBeUndefined();
  });

  it("go through a heatmap by its rows and columns, past a cell without a value", () => {
    expect(stepCell(CELLS, 0, "ArrowRight")).toBe(1);
    expect(stepCell(CELLS, 1, "ArrowRight")).toBeUndefined();
    expect(stepCell(CELLS, 2, "ArrowRight")).toBe(3);
    expect(stepCell(CELLS, 3, "ArrowLeft")).toBe(2);
    expect(stepCell(CELLS, 0, "ArrowDown")).toBe(2);
    expect(stepCell(CELLS, 2, "ArrowUp")).toBe(0);
    expect(stepCell(CELLS, 1, "ArrowDown")).toBeUndefined();
    expect(stepCell(CELLS, 0, "Enter")).toBeUndefined();
    expect(stepCell(CELLS, 9, "ArrowRight")).toBeUndefined();
  });
});
