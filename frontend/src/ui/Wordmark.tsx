import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";

/** One unit of the mark's 16 by 16 grid: x, y, width, height and its colour. */
type MarkUnit = readonly [number, number, number, number, string];

// The app's mark, the loupe over pixel tiles (design/icons/07-loupe-pixel.svg), in its own four colours: the one
// place the chrome shows a colour that is not an image's. On a dark ground the two paper tiles lose their stone edge.
const MARK_LIGHT: readonly MarkUnit[] = [
  [1, 1, 3, 3, "#b9b0a4"],
  [5, 1, 3, 3, "#b9b0a4"],
  [6, 2, 1, 1, "#f3efe8"],
  [9, 1, 3, 3, "#b9b0a4"],
  [1, 5, 3, 3, "#b9b0a4"],
  [2, 6, 1, 1, "#f3efe8"],
  [5, 5, 3, 3, "#b9b0a4"],
  [1, 9, 3, 3, "#b9b0a4"],
];
const MARK_DARK: readonly MarkUnit[] = [
  [1, 1, 3, 3, "#b9b0a4"],
  [5, 1, 3, 3, "#f3efe8"],
  [9, 1, 3, 3, "#b9b0a4"],
  [1, 5, 3, 3, "#f3efe8"],
  [5, 5, 3, 3, "#b9b0a4"],
  [1, 9, 3, 3, "#b9b0a4"],
];
const MARK_LOUPE: readonly MarkUnit[] = [
  [8, 8, 5, 5, "#f0b35a"],
  [7, 7, 7, 1, "#34495e"],
  [7, 13, 7, 1, "#34495e"],
  [7, 8, 1, 5, "#34495e"],
  [13, 8, 1, 5, "#34495e"],
  [14, 14, 2, 2, "#34495e"],
];

/** The product's name, the same in every language (ADR 0064). */
export const PRODUCT_NAME = "smidja explorer";

export type Ground = "light" | "dark";

export interface AppMarkProps {
  /** light (default) on a light or unknown ground; dark only on a known dark ground. */
  ground?: Ground;
}

/** The app's mark, a 16 by 16 grid of whole units drawn crisp. */
export function AppMark({ ground = "light" }: AppMarkProps): JSX.Element {
  const units = [...(ground === "dark" ? MARK_DARK : MARK_LIGHT), ...MARK_LOUPE];
  return (
    <svg
      class="ap-appmark"
      viewBox="0 0 16 16"
      shape-rendering="crispEdges"
      width="100%"
      height="100%"
      aria-hidden="true"
      focusable="false"
    >
      {units.map(([x, y, width, height, fill], i) => (
        <rect key={i} x={x} y={y} width={width} height={height} fill={fill} />
      ))}
    </svg>
  );
}

export interface WordmarkProps {
  /** The product's name; default smidja explorer. */
  name?: string;
  /** Leave out: the app's mark is drawn. Give one only for a picture of the mark at another size. */
  mark?: ComponentChildren;
  /** light (default) for a light or unknown ground; dark only where the ground is known to be dark. */
  ground?: Ground;
  /** sm (default): title type, the mark 32px. lg: display type, the mark 48px. xs: body type, the mark 16px, in the window's TitleBar only. */
  size?: "xs" | "sm" | "lg";
  /** Tooltip. */
  title?: string;
}

/** The app's name and mark, wherever the product names itself. */
export function Wordmark({
  name = PRODUCT_NAME,
  mark,
  ground = "light",
  size = "sm",
  title,
}: WordmarkProps): JSX.Element {
  return (
    <span class={cx("ap-wordmark", size !== "sm" && `ap-wordmark--${size}`)} title={title}>
      <span class="ap-wordmark__mark" aria-hidden="true">
        {mark ?? <AppMark ground={ground} />}
      </span>
      <span class="ap-wordmark__name">{name}</span>
    </span>
  );
}
