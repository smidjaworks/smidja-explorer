// Where a Chart's marks go: the scales, the gridlines, the ticks and each
// mark's place worked out from the series and the size of the plot, and the
// mark an arrow key leads to. No drawing: Chart.tsx draws what this gives.

export type ChartKind = "bar" | "line" | "scatter" | "heatmap";

/** A point of a series; `label` is its value in words, drawn in place of the number. */
export interface ChartPoint {
  readonly x: string | number;
  readonly y: number;
  readonly label?: string;
}

export interface ChartSeries {
  readonly name: string;
  readonly points: readonly ChartPoint[];
}

/** A heatmap's cell, shaded by `v`. */
export interface ChartCell {
  readonly x: string;
  readonly y: string;
  readonly v: number;
}

/** A mark of a chart: its series and its point there; of a heatmap, series 0 and the cell's index. */
export interface ChartFocus {
  readonly series: number;
  readonly point: number;
}

/** The room kept around the plot for the ticks. */
export interface Pad {
  readonly l: number;
  readonly r: number;
  readonly t: number;
  readonly b: number;
}

/** The svg's size and the room around its plot. */
export interface Box {
  readonly width: number;
  readonly height: number;
  readonly pad: Pad;
}

/** A mark's place: a bar's corner and size, or a dot's middle. */
export interface PlotMark extends ChartFocus {
  readonly x: number;
  readonly y: number;
  readonly width?: number;
  readonly height?: number;
}

/** A gridline and the value it stands for. */
export interface PlotGrid {
  readonly y: number;
  readonly value: number;
}

/** A tick under the plot and the x it names. */
export interface PlotTick {
  readonly x: number;
  readonly value: string | number;
}

/** A bar, line or scatter chart laid out. */
export interface Plot {
  readonly grid: readonly PlotGrid[];
  readonly ticks: readonly PlotTick[];
  /** A line chart's lines, one a series, as a polyline's points. */
  readonly lines: readonly string[];
  readonly marks: readonly PlotMark[];
}

/** The room a bar, line or scatter chart keeps for its ticks. */
export const PLOT_PAD: Pad = { l: 44, r: 16, t: 12, b: 28 };
/** The least room a tick under the plot takes: ticks past it are dropped. */
const TICK_ROOM = 56;
/** The gridlines: four steps from the foot to the top. */
const STEPS = 4;

/** The round figure at or above v that a scale ends on: 1, 2, 5 or 10 times a power of ten. */
export function niceMax(v: number): number {
  if (v <= 0) return 1;
  const m = Math.pow(10, Math.floor(Math.log10(v)));
  const n = v / m;
  return (n <= 1 ? 1 : n <= 2 ? 2 : n <= 5 ? 5 : 10) * m;
}

/** The x values of the series, each once, in the order met. */
function categoriesOf(series: readonly ChartSeries[]): (string | number)[] {
  const seen = new Map<string, string | number>();
  for (const s of series) for (const pt of s.points) if (!seen.has(String(pt.x))) seen.set(String(pt.x), pt.x);
  return [...seen.values()];
}

/** Whether x is a scale of numbers: a line or a scatter whose every x is a number. A bar chart stands on bands. */
function numericX(kind: ChartKind, series: readonly ChartSeries[]): boolean {
  if (kind === "bar") return false;
  const points = series.flatMap((s) => s.points);
  return points.length > 0 && points.every((pt) => typeof pt.x === "number");
}

/** Each point's foot when the bars stack: the sum of the series before it at its x. */
function stackFeet(series: readonly ChartSeries[]): number[][] {
  const sums = new Map<string, number>();
  return series.map((s) =>
    s.points.map((pt) => {
      const foot = sums.get(String(pt.x)) ?? 0;
      sums.set(String(pt.x), foot + pt.y);
      return foot;
    }),
  );
}

/** The foot and the top of the y scale: from 0, or the round figure under the least value, to the round figure over the greatest. */
function yRange(values: readonly number[]): { lo: number; hi: number } {
  const hi = niceMax(Math.max(0, ...values));
  const least = Math.min(0, ...values);
  return { lo: least < 0 ? -niceMax(-least) : 0, hi };
}

/** The x scale of numbers: a point's x in the plot. */
function numberScale(
  series: readonly ChartSeries[],
  box: Box,
  iw: number,
): { x: (v: number) => number; ticks: PlotTick[] } {
  const xs = series.flatMap((s) => s.points.map((pt) => Number(pt.x)));
  const min = Math.min(...xs);
  const max = Math.max(...xs);
  const x = (v: number): number => box.pad.l + (max === min ? iw / 2 : ((v - min) / (max - min)) * iw);
  if (max === min) return { x, ticks: [{ x: x(min), value: min }] };
  const n = Math.max(1, Math.min(STEPS, Math.floor(iw / TICK_ROOM)));
  const ticks = Array.from({ length: n + 1 }, (_, i) => {
    const value = min + ((max - min) * i) / n;
    return { x: x(value), value };
  });
  return { x, ticks };
}

/** The bands of a chart on categories: each category's start, and a tick under every one the width has room for. */
function bandScale(
  cats: readonly (string | number)[],
  box: Box,
  iw: number,
): { band: number; at: Map<string, number>; ticks: PlotTick[] } {
  const band = iw / Math.max(cats.length, 1);
  const at = new Map(cats.map((c, i) => [String(c), box.pad.l + band * i]));
  const step = Math.ceil(cats.length / Math.max(1, Math.floor(iw / TICK_ROOM)));
  const ticks = cats.flatMap((value, i) => (i % step === 0 ? [{ x: box.pad.l + band * i + band / 2, value }] : []));
  return { band, at, ticks };
}

/** What plotLayout places the marks with. */
interface Placing {
  kind: ChartKind;
  count: number;
  stack: boolean;
  feet: readonly (readonly number[])[];
  y: (v: number) => number;
  /** A point's x: on bands, the band's start. */
  x: (pt: ChartPoint) => number;
  band: number;
  numeric: boolean;
}

/** One point's mark: a bar from its foot to its value, or a dot at its value. */
function markOf(p: Placing, pt: ChartPoint, series: number, point: number): PlotMark {
  const x0 = p.x(pt);
  if (p.kind !== "bar") return { series, point, x: p.numeric ? x0 : x0 + p.band / 2, y: p.y(pt.y) };
  const bw = (p.band * 0.7) / (p.stack ? 1 : p.count);
  const foot = p.stack ? (p.feet[series]?.[point] ?? 0) : 0;
  const a = p.y(foot);
  const b = p.y(foot + pt.y);
  return {
    series,
    point,
    x: x0 + p.band * 0.15 + (p.stack ? 0 : bw * series),
    y: Math.min(a, b),
    width: Math.max(bw - 1, 1),
    height: Math.abs(a - b),
  };
}

/** A bar, line or scatter chart laid out in its box; `stacked` puts a bar chart's series on top of each other. */
export function plotLayout(kind: ChartKind, series: readonly ChartSeries[], box: Box, stacked = false): Plot {
  const iw = Math.max(box.width - box.pad.l - box.pad.r, 1);
  const ih = Math.max(box.height - box.pad.t - box.pad.b, 1);
  const stack = stacked && kind === "bar";
  const feet = stack ? stackFeet(series) : [];
  const tops = series.flatMap((s, si) => s.points.map((pt, pi) => (feet[si]?.[pi] ?? 0) + pt.y));
  const { lo, hi } = yRange(tops);
  const y = (v: number): number => box.pad.t + ih - ((v - lo) / (hi - lo)) * ih;
  const numeric = numericX(kind, series);
  const numbers = numeric ? numberScale(series, box, iw) : undefined;
  const bands = bandScale(numeric ? [] : categoriesOf(series), box, iw);
  const x = (pt: ChartPoint): number => (numbers ? numbers.x(Number(pt.x)) : (bands.at.get(String(pt.x)) ?? box.pad.l));
  const placing: Placing = { kind, count: Math.max(series.length, 1), stack, feet, y, x, band: bands.band, numeric };
  const marks = series.flatMap((s, si) => s.points.map((pt, pi) => markOf(placing, pt, si, pi)));
  const grid = Array.from({ length: STEPS + 1 }, (_, g) => ({
    y: box.pad.t + (ih * g) / STEPS,
    value: Math.round((lo + ((hi - lo) * (STEPS - g)) / STEPS) * 100) / 100,
  }));
  const lines =
    kind === "line"
      ? series.map((_, si) =>
          marks
            .filter((m) => m.series === si)
            .map((m) => `${m.x},${m.y}`)
            .join(" "),
        )
      : [];
  return { grid, ticks: numbers ? numbers.ticks : bands.ticks, lines, marks };
}

/** A heatmap's cell placed: its box and how deep its shade is, 0 to 1. */
export interface HeatMark {
  readonly cell: number;
  readonly x: number;
  readonly y: number;
  readonly width: number;
  readonly height: number;
  readonly shade: number;
}

/** A heatmap laid out: its cells, the names of its rows at the left and of its columns under it. */
export interface Heat {
  readonly marks: readonly HeatMark[];
  readonly rows: readonly { y: number; text: string }[];
  readonly cols: readonly { x: number; text: string }[];
}

/** The room a heatmap keeps: its rows' names at the left, by the longest. */
export function heatPad(cells: readonly ChartCell[]): Pad {
  const longest = cells.reduce((m, c) => Math.max(m, c.y.length), 0);
  return { l: 12 + 7 * longest, r: 8, t: 8, b: 24 };
}

/** The values of a list, each once, in the order met. */
const once = (values: readonly string[]): string[] => [...new Set(values)];

/** A heatmap laid out in its box: a cell a row and a column, shaded by its share of the greatest value. */
export function heatLayout(cells: readonly ChartCell[], box: Box): Heat {
  const rows = once(cells.map((c) => c.y));
  const cols = once(cells.map((c) => c.x));
  const max = cells.reduce((m, c) => Math.max(m, c.v), 0);
  const iw = Math.max(box.width - box.pad.l - box.pad.r, 1);
  const cw = iw / Math.max(cols.length, 1);
  const ch = Math.max(box.height - box.pad.t - box.pad.b, 1) / Math.max(rows.length, 1);
  const marks = cells.map((c, cell) => ({
    cell,
    x: box.pad.l + cols.indexOf(c.x) * cw + 1,
    y: box.pad.t + rows.indexOf(c.y) * ch + 1,
    width: Math.max(cw - 2, 1),
    height: Math.max(ch - 2, 1),
    shade: max > 0 ? 0.08 + (0.92 * Math.max(c.v, 0)) / max : 0,
  }));
  const step = Math.ceil(cols.length / Math.max(1, Math.floor(iw / TICK_ROOM)));
  return {
    marks,
    rows: rows.map((text, i) => ({ y: box.pad.t + i * ch + ch / 2 + 4, text })),
    cols: cols.flatMap((text, i) => (i % step === 0 ? [{ x: box.pad.l + i * cw + cw / 2, text }] : [])),
  };
}

/** The first mark of the series: where Tab comes in; undefined with no points. */
export function firstPoint(series: readonly ChartSeries[]): ChartFocus | undefined {
  const at = series.findIndex((s) => s.points.length > 0);
  return at < 0 ? undefined : { series: at, point: 0 };
}

/** The way an arrow key leads: Right and Left along (1, -1), Down and Up across; both 0 for another key. */
function arrowOf(key: string): { along: number; across: number } {
  return {
    along: key === "ArrowRight" ? 1 : key === "ArrowLeft" ? -1 : 0,
    across: key === "ArrowDown" ? 1 : key === "ArrowUp" ? -1 : 0,
  };
}

/** The mark an arrow key leads to: Left and Right along a series, Up and Down between series; undefined for another key or at an end. */
export function stepPoint(series: readonly ChartSeries[], at: ChartFocus, key: string): ChartFocus | undefined {
  const { along, across } = arrowOf(key);
  if (along !== 0) {
    const point = at.point + along;
    return point >= 0 && point < (series[at.series]?.points.length ?? 0) ? { series: at.series, point } : undefined;
  }
  for (let s = at.series + across; across !== 0 && s >= 0 && s < series.length; s += across) {
    const count = series[s]?.points.length ?? 0;
    if (count > 0) return { series: s, point: Math.min(at.point, count - 1) };
  }
  return undefined;
}

/** The cell an arrow key leads to in a heatmap: the next one in its row or its column that has a value; undefined for another key or at an edge. */
export function stepCell(cells: readonly ChartCell[], at: number, key: string): number | undefined {
  const from = cells[at];
  if (!from) return undefined;
  const { along, across } = arrowOf(key);
  if (along === 0 && across === 0) return undefined;
  const line = once(cells.map((c) => (along !== 0 ? c.x : c.y)));
  const by = along !== 0 ? along : across;
  for (let i = line.indexOf(along !== 0 ? from.x : from.y) + by; i >= 0 && i < line.length; i += by) {
    const found = cells.findIndex((c) =>
      along !== 0 ? c.x === line[i] && c.y === from.y : c.y === line[i] && c.x === from.x,
    );
    if (found >= 0) return found;
  }
  return undefined;
}
