import type { JSX, RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { Button } from "./Button";
import {
  firstPoint,
  heatLayout,
  heatPad,
  PLOT_PAD,
  plotLayout,
  stepCell,
  stepPoint,
  type Box,
  type ChartCell,
  type ChartFocus,
  type ChartKind,
  type ChartPoint,
  type ChartSeries,
  type PlotMark,
} from "./chartLayout";
import { useControlled } from "./controlled";
import { cx } from "./cx";
import { takeFocus } from "./focus";
import { Table, type TableColumn, type TableRow } from "./Table";

export type { ChartCell, ChartFocus, ChartKind, ChartPoint, ChartSeries } from "./chartLayout";

/** The names of the table's columns when the axes have none. */
export interface ChartLabels {
  /** Over the series' names. */
  readonly series: string;
  /** Over a heatmap's rows. */
  readonly row: string;
  /** Over a heatmap's values. */
  readonly value: string;
  readonly x: string;
  readonly y: string;
}

export interface ChartProps {
  /** Default `bar`. */
  kind?: ChartKind;
  /** At most 10 series. The first in `chart-1` (`accent`), the next five in `chart-2` to `chart-6`; the seventh on take the six again in a second pass, a line dashed and a mark hollow. */
  series?: readonly ChartSeries[];
  /** A heatmap's cells, shaded by `v` in `chart-1`. */
  cells?: readonly ChartCell[];
  /** Above, in `label` weight. */
  title?: string;
  /** Names the x axis in the table. */
  xLabel?: string;
  /** Names the y axis, under the chart and in the table. */
  yLabel?: string;
  /** Default 240. */
  height?: number;
  /** The width before it is measured; it then fills its place. */
  width?: number;
  /** For a board: the point with the focus, its value drawn beside it. */
  focus?: ChartFocus | undefined;
  /** Shows the numbers as a Table; the head's button turns it. */
  asTable?: boolean;
  onTable?: (table: boolean) => void;
  /** The head's button: Show as table. */
  tableLabel: string;
  labels: ChartLabels;
  /** A bar chart's series on top of each other, not side by side. */
  stacked?: boolean;
  /** An x as it is written under the plot and in the table: a date, a number in the owner's language. */
  formatX?: ((x: string | number) => string) | undefined;
  /** A value as it is written at the gridlines, beside a mark and in the table. */
  formatY?: ((y: number) => string) | undefined;
  /** A mark's name for a screen reader, from its series, its x and its value as written; default `x: y`. */
  pointName?: (series: string, x: string, y: string) => string;
  /** A press, Enter or Space on a mark. */
  onPoint?: ((at: ChartFocus) => void) | undefined;
  /** What the chart shows, for screen readers. */
  "aria-label": string;
}

/** The series' colours, in order; a seventh series starts over in the second pass. */
const COLOURS: readonly string[] = [
  "var(--chart-1)",
  "var(--chart-2)",
  "var(--chart-3)",
  "var(--chart-4)",
  "var(--chart-5)",
  "var(--chart-6)",
];
const colourOf = (series: number): string => COLOURS[series % COLOURS.length] ?? "var(--chart-1)";

/** Whether a series is in the second pass of the colours: past six, drawn with a dashed line and hollow marks, never more hues. */
export const secondPass = (series: number): boolean => series >= COLOURS.length;

/** A mark's paint: filled in its series' colour, or in the second pass hollow, its edge in the colour on panel. */
function paintOf(series: number): { fill: string } | { style: { stroke: string } } {
  return secondPass(series) ? { style: { stroke: colourOf(series) } } : { fill: colourOf(series) };
}

/** Rows past this are windowed in the table. */
const WINDOWED = 200;

/** The width of an element, measured whenever it resizes; `fallback` until then. */
function useWidth(ref: RefObject<HTMLElement | null>, fallback: number): number {
  const [width, setWidth] = useState(fallback);
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el || typeof ResizeObserver === "undefined") return undefined;
    const watch = new ResizeObserver((entries) => {
      const w = Math.round(entries[0]?.contentRect.width ?? 0);
      if (w > 0) setWidth(w);
    });
    watch.observe(el);
    return () => watch.disconnect();
  }, [ref]);
  return width;
}

/** How the marks are written and what they do: the same for a plot and a heatmap. */
interface Marks {
  formatX: (x: string | number) => string;
  formatY: (y: number) => string;
  /** The mark whose value is drawn: under the pointer or with the focus. */
  shown: ChartFocus | undefined;
  /** The one mark Tab stops on. */
  stop: ChartFocus | undefined;
  /** The board's focused mark, drawn with the ring. */
  ring: ChartFocus | undefined;
  onShow: (at: ChartFocus | undefined) => void;
  onStop: (at: ChartFocus) => void;
  onPoint: ((at: ChartFocus) => void) | undefined;
  /** The mark an arrow key leads to from `at`. */
  step: (at: ChartFocus, key: string) => ChartFocus | undefined;
}

const same = (a: ChartFocus | undefined, b: ChartFocus): boolean =>
  a !== undefined && a.series === b.series && a.point === b.point;

/** The mark of the svg that stands for `at`. */
const markAt = (svg: Element | null, at: ChartFocus): SVGElement | null =>
  svg?.querySelector<SVGElement>(`[data-at="${at.series}-${at.point}"]`) ?? null;

/** What every mark takes. */
export interface MarkProps {
  class: string;
  tabindex: number;
  role: "button" | "img";
  "aria-label": string;
  "data-at": string;
  onMouseEnter: () => void;
  onMouseLeave: () => void;
  onFocus: () => void;
  onBlur: () => void;
  onClick: () => void;
  onKeyDown: (e: KeyboardEvent) => void;
}

/** What every mark takes: its name, the one Tab stop, the pointer, the focus and the keys. */
function markProps(m: Marks, mark: ChartFocus, name: string): MarkProps {
  const at: ChartFocus = { series: mark.series, point: mark.point }; // a mark may carry its shape too: only where it is goes on
  const onKeyDown = (e: KeyboardEvent): void => {
    if (e.key === "Enter" || e.key === " ") {
      if (!m.onPoint) return;
      e.preventDefault();
      m.onPoint(at);
      return;
    }
    const next = m.step(at, e.key);
    if (!next) return;
    e.preventDefault();
    const svg = e.currentTarget instanceof Element ? e.currentTarget.closest("svg") : null;
    takeFocus(markAt(svg, next));
  };
  return {
    class: cx("ap-chart__mark", same(m.ring, at) && "is-focus"),
    tabindex: same(m.stop, at) ? 0 : -1, // lower case: an SVG element takes the attribute as it is spelled
    role: m.onPoint ? "button" : "img",
    "aria-label": name,
    "data-at": `${at.series}-${at.point}`,
    onMouseEnter: () => m.onShow(at),
    onMouseLeave: () => m.onShow(undefined),
    onFocus: () => {
      m.onStop(at);
      m.onShow(at);
    },
    onBlur: () => m.onShow(undefined),
    onClick: () => m.onPoint?.(at),
    onKeyDown,
  };
}

export interface PlotProps {
  kind: ChartKind;
  series: readonly ChartSeries[];
  box: Box;
  stacked: boolean;
  marks: Marks;
  pointName: (series: string, x: string, y: string) => string;
}

/** A point's value as drawn beside its mark. */
const valueOf = (pt: ChartPoint, m: Marks): string => pt.label ?? m.formatY(pt.y);

/** One mark of a plot: a bar or a dot, and its value beside it while it is shown. */
function PlotMarkView({
  kind,
  series,
  mark,
  marks,
  pointName,
}: Omit<PlotProps, "box" | "stacked"> & { mark: PlotMark }): JSX.Element | null {
  const s = series[mark.series];
  const pt = s?.points[mark.point];
  if (!s || !pt) return null;
  const on = same(marks.shown, mark);
  const named = markProps(marks, mark, pointName(s.name, marks.formatX(pt.x), valueOf(pt, marks)));
  const props = {
    ...named,
    ...paintOf(mark.series),
    class: cx(named.class, secondPass(mark.series) && "ap-chart__mark--hollow"),
  };
  return (
    <>
      {kind === "bar" ? (
        <rect x={mark.x} y={mark.y} width={mark.width ?? 1} height={mark.height ?? 0} {...props} />
      ) : (
        <circle cx={mark.x} cy={mark.y} r={on ? 5 : kind === "line" ? 3 : 4} {...props} />
      )}
      {on ? (
        <text x={mark.x + (kind === "bar" ? 0 : 8)} y={mark.y - 8} class="ap-chart__value">
          {valueOf(pt, marks)}
        </text>
      ) : null}
    </>
  );
}

/** A bar, line or scatter chart's gridlines, ticks, lines and marks. */
function Plot({ kind, series, box, stacked, marks, pointName }: PlotProps): JSX.Element {
  const plot = plotLayout(kind, series, box, stacked);
  const last = plot.grid.length - 1;
  return (
    <>
      {plot.grid.map((g, i) => (
        <line
          key={`g${i}`}
          x1={box.pad.l}
          x2={box.width - box.pad.r}
          y1={g.y}
          y2={g.y}
          class={i === last ? "ap-chart__axis" : "ap-chart__grid"}
        />
      ))}
      {plot.grid.map((g, i) => (
        <text key={`gt${i}`} x={box.pad.l - 6} y={g.y + 4} class="ap-chart__tick" text-anchor="end">
          {marks.formatY(g.value)}
        </text>
      ))}
      {plot.ticks.map((tick, i) => (
        <text key={`x${i}`} x={tick.x} y={box.height - box.pad.b + 16} class="ap-chart__tick" text-anchor="middle">
          {marks.formatX(tick.value)}
        </text>
      ))}
      {plot.lines.map((points, si) => (
        <polyline
          key={`l${si}`}
          class={secondPass(si) ? "ap-chart__line--second" : undefined}
          points={points}
          fill="none"
          stroke={colourOf(si)}
          stroke-width={2}
          stroke-linejoin="round"
        />
      ))}
      {plot.marks.map((mark) => (
        <PlotMarkView
          key={`${mark.series}-${mark.point}`}
          kind={kind}
          series={series}
          mark={mark}
          marks={marks}
          pointName={pointName}
        />
      ))}
    </>
  );
}

export interface HeatProps {
  cells: readonly ChartCell[];
  box: Box;
  marks: Marks;
}

/** A heatmap's cells, each shaded by its value, with its rows' and columns' names. */
function Heat({ cells, box, marks }: HeatProps): JSX.Element {
  const heat = heatLayout(cells, box);
  const shown = marks.shown === undefined ? undefined : heat.marks[marks.shown.point];
  const value = shown ? cells[shown.cell] : undefined;
  return (
    <>
      {heat.marks.map((m) => {
        const c = cells[m.cell];
        const name = c ? `${marks.formatX(c.x)}, ${c.y}: ${marks.formatY(c.v)}` : "";
        return (
          <rect
            key={m.cell}
            x={m.x}
            y={m.y}
            width={m.width}
            height={m.height}
            rx={2}
            fill={colourOf(0)}
            fill-opacity={m.shade}
            {...markProps(marks, { series: 0, point: m.cell }, name)}
          />
        );
      })}
      {heat.rows.map((r, i) => (
        <text key={`r${i}`} x={box.pad.l - 6} y={r.y} class="ap-chart__tick" text-anchor="end">
          {r.text}
        </text>
      ))}
      {heat.cols.map((c, i) => (
        <text key={`c${i}`} x={c.x} y={box.height - box.pad.b + 16} class="ap-chart__tick" text-anchor="middle">
          {marks.formatX(c.text)}
        </text>
      ))}
      {shown && value ? (
        <text
          x={shown.x + shown.width / 2}
          y={shown.y + shown.height / 2 + 4}
          class="ap-chart__value"
          text-anchor="middle"
        >
          {marks.formatY(value.v)}
        </text>
      ) : null}
    </>
  );
}

/** A line of the table: the series or the row, the x and the value, as written. */
interface NumberRow {
  key: string;
  cells: readonly [string, string, string];
}

type NumberColumn = "s" | "x" | "y";

/** The chart's numbers as the table's rows. */
function numberRows(heat: boolean, series: readonly ChartSeries[], cells: readonly ChartCell[], m: Marks): NumberRow[] {
  if (heat) return cells.map((c, i) => ({ key: `c${i}`, cells: [c.y, m.formatX(c.x), m.formatY(c.v)] }));
  return series.flatMap((s, si) =>
    s.points.map((pt, pi): NumberRow => ({ key: `${si}-${pi}`, cells: [s.name, m.formatX(pt.x), valueOf(pt, m)] })),
  );
}

export interface NumbersProps {
  heat: boolean;
  rows: readonly NumberRow[];
  xLabel: string | undefined;
  yLabel: string | undefined;
  labels: ChartLabels;
  height: number;
  label: string;
}

/** The same numbers as a Table, for reading and copying. */
function Numbers({ heat, rows, xLabel, yLabel, labels, height, label }: NumbersProps): JSX.Element {
  const columns: readonly TableColumn<NumberColumn>[] = [
    { key: "s", label: heat ? (yLabel ?? labels.row) : labels.series },
    { key: "x", label: xLabel ?? labels.x },
    { key: "y", label: heat ? labels.value : (yLabel ?? labels.y), align: "end" },
  ];
  const draw = (row: NumberRow): TableRow => ({ key: row.key, cells: [...row.cells] });
  return (
    <Table
      columns={columns}
      rows={rows}
      draw={draw}
      maxHeight={height}
      virtual={rows.length > WINDOWED}
      aria-label={label}
    />
  );
}

/** What useMarks reads of a Chart's props. */
type MarksOf = Pick<ChartProps, "series" | "cells" | "focus" | "onPoint" | "formatX" | "formatY">;

/** What the marks of a Chart share, from its props and what it keeps: the mark shown, the one Tab stops on. */
function useMarks({ series = [], cells = [], focus, onPoint, formatX, formatY }: MarksOf, heat: boolean): Marks {
  const [shown, setShown] = useState<ChartFocus | undefined>(undefined);
  const [stop, setStop] = useState<ChartFocus | undefined>(undefined);
  const first = heat ? (cells.length > 0 ? { series: 0, point: 0 } : undefined) : firstPoint(series);
  const has = (at: ChartFocus | undefined): boolean =>
    at !== undefined && (heat ? at.point < cells.length : at.point < (series[at.series]?.points.length ?? 0));
  const step = (at: ChartFocus, key: string): ChartFocus | undefined => {
    if (!heat) return stepPoint(series, at, key);
    const cell = stepCell(cells, at.point, key);
    return cell === undefined ? undefined : { series: 0, point: cell };
  };
  return {
    formatX: formatX ?? String,
    formatY: formatY ?? String,
    shown: focus ?? (has(shown) ? shown : undefined),
    stop: has(stop) ? stop : first,
    ring: focus,
    onShow: setShown,
    onStop: setStop,
    onPoint,
    step,
  };
}

export interface HeadProps {
  title: string | undefined;
  /** The series named in the legend: none for one series or a heatmap. */
  legend: readonly ChartSeries[];
  table: boolean;
  tableLabel: string;
  onTable: (table: boolean) => void;
}

/** A Chart's head: its title, its legend with more than one series, and Show as table. */
function Head({ title, legend, table, tableLabel, onTable }: HeadProps): JSX.Element {
  return (
    <div class="ap-chart__head">
      {title ? <span class="ap-chart__title">{title}</span> : <span />}
      {legend.length > 1 ? (
        <div class="ap-chart__legend">
          {legend.map((s, i) => (
            <span key={i} class="ap-chart__key">
              {secondPass(i) ? (
                <i class="is-second" style={{ color: colourOf(i) }} />
              ) : (
                <i style={{ background: colourOf(i) }} />
              )}
              {s.name}
            </span>
          ))}
        </div>
      ) : null}
      <Button size="xs" variant="plain" pressed={table} onClick={() => onTable(!table)}>
        {tableLabel}
      </Button>
    </div>
  );
}

/**
 * A chart from an extension's numbers, in the system's colours: bar, line, scatter or heatmap. The first series is in
 * `accent`, the others in the chart palette; a mark's value is drawn only while it has the focus or the pointer; Tab
 * stops on one mark and the arrow keys go along a series and between series; Show as table gives the same numbers as
 * a Table.
 */
export function Chart({
  kind = "bar",
  series = [],
  cells = [],
  title,
  xLabel,
  yLabel,
  height = 240,
  width = 560,
  focus,
  asTable,
  onTable,
  tableLabel,
  labels,
  stacked = false,
  formatX,
  formatY,
  pointName = (_: string, x: string, y: string): string => `${x}: ${y}`,
  onPoint,
  "aria-label": ariaLabel,
}: ChartProps): JSX.Element {
  const ref = useRef<HTMLDivElement>(null);
  const measured = useWidth(ref, width);
  const [table, setTable] = useControlled(asTable, false, onTable);
  const heat = kind === "heatmap";
  const marks = useMarks({ series, cells, focus, onPoint, formatX, formatY }, heat);
  const box: Box = { width: measured, height, pad: heat ? heatPad(cells) : PLOT_PAD };
  const numbers = { heat, xLabel, yLabel, labels, height, label: ariaLabel };
  return (
    <figure class="ap-chart">
      <Head title={title} legend={heat ? [] : series} table={table} tableLabel={tableLabel} onTable={setTable} />
      <div ref={ref} class="ap-chart__plot">
        {table ? (
          <Numbers rows={numberRows(heat, series, cells, marks)} {...numbers} />
        ) : (
          <svg
            class="ap-chart__svg"
            width={measured}
            height={height}
            viewBox={`0 0 ${measured} ${height}`}
            role="group"
            aria-label={ariaLabel}
          >
            {heat ? (
              <Heat cells={cells} box={box} marks={marks} />
            ) : (
              <Plot kind={kind} series={series} box={box} stacked={stacked} marks={marks} pointName={pointName} />
            )}
          </svg>
        )}
      </div>
      {yLabel && !table && !heat ? <span class="ap-chart__axislabel">{yLabel}</span> : null}
    </figure>
  );
}
