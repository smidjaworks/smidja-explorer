import type { JSX } from "preact";
import { cx } from "./cx";

export interface SparklineProps {
  /** The figures, oldest first, at even steps; an empty list draws a dashed line: nothing measured yet. */
  values: readonly number[];
  /** `line` (default) for a level over time; `bars` for a count per step. */
  kind?: "line" | "bars";
  /** In px. */
  width?: number;
  /** In px: one line of a Table. */
  height?: number;
  /** The foot of the scale; default the least value. Give 0 for counts. */
  min?: number;
  /** The top of the scale; default the greatest value. */
  max?: number;
  /** A dashed line at a figure that matters, such as the slow-query limit. */
  limit?: number;
  /** The line in warn or danger when the figure it follows is past its limit; the row says so in words too. */
  tone?: "warn" | "danger";
  /** Tooltip: the range in words. */
  title?: string;
  /** What it follows and its range in words, read in place of the line. */
  "aria-label": string;
}

/** The space kept between the marks and the edge. */
const PAD = 2;

/** The scale of a Sparkline: the foot and the top of its values, its limit and the bounds given. */
interface Scale {
  lo: number;
  hi: number;
}

/** The foot and the top the values are drawn between, the limit within them. */
function scaleOf(v: readonly number[], min?: number, max?: number, limit?: number): Scale {
  let lo = min ?? Math.min(...v);
  let hi = max ?? Math.max(...v);
  if (limit !== undefined) {
    lo = Math.min(lo, limit);
    hi = Math.max(hi, limit);
  }
  return { lo, hi: hi === lo ? lo + 1 : hi };
}

/** The marks of the values: a bar each, or a line with a dot on the last. */
function marks(
  v: readonly number[],
  kind: "line" | "bars",
  w: number,
  y: (n: number) => number,
  h: number,
): JSX.Element[] {
  if (kind === "bars") {
    const bw = (w - 2 * PAD) / v.length;
    return v.map((n, i) => (
      <rect
        key={i}
        class="ap-spark__bar"
        x={PAD + i * bw}
        y={y(n)}
        width={Math.max(1, bw - 1)}
        height={Math.max(1, h - PAD - y(n))}
      />
    ));
  }
  const x = (i: number): number => (v.length === 1 ? w - PAD : PAD + (i * (w - 2 * PAD)) / (v.length - 1));
  const points = v.map((n, i) => `${x(i).toFixed(1)},${y(n).toFixed(1)}`).join(" ");
  const last = v.length - 1;
  return [
    <polyline key="p" class="ap-spark__line" points={points} />,
    <circle key="d" class="ap-spark__dot" cx={x(last)} cy={y(v[last] ?? 0)} r={2} />,
  ];
}

/** A small line of figures over time with no axes, beside the figure it follows (board 218). */
export function Sparkline({
  values,
  kind = "line",
  width = 96,
  height = 20,
  min,
  max,
  limit,
  tone,
  title,
  "aria-label": ariaLabel,
}: SparklineProps): JSX.Element {
  const v = values.filter((n) => Number.isFinite(n));
  if (v.length === 0) {
    return (
      <span
        class="ap-spark ap-spark--empty"
        style={{ width: `${width}px`, height: `${height}px` }}
        role="img"
        aria-label={ariaLabel}
        title={title}
      />
    );
  }
  const { lo, hi } = scaleOf(v, min, max, limit);
  const y = (n: number): number => height - PAD - ((n - lo) / (hi - lo)) * (height - 2 * PAD);
  return (
    <svg
      class={cx("ap-spark", tone && `ap-spark--${tone}`)}
      width={width}
      height={height}
      viewBox={`0 0 ${width} ${height}`}
      role="img"
      aria-label={ariaLabel}
    >
      {title ? <title>{title}</title> : null}
      {limit !== undefined ? <line class="ap-spark__limit" x1={0} x2={width} y1={y(limit)} y2={y(limit)} /> : null}
      {marks(v, kind, width, y, height)}
    </svg>
  );
}
