import type { JSX } from "preact";
import { cx } from "./cx";

export interface LayoutMapProps {
  /** One value from 0 to 1 per cell, row by row: how much edge the cell holds, 1 the most. Go sends them. */
  cells: readonly number[];
  /** Cells across and down; default the square root of the count. */
  side?: number;
  /** The map's side in px. */
  size?: number;
  /** The cells, by index, two pictures differ in most: outlined in warn, at most a handful. */
  marked?: readonly number[];
  /** Under the map in mute: the file's name or what it is. */
  caption?: string;
  /** What it shows, in words: "The layout of sketch_04.png". */
  "aria-label": string;
}

/** A cell's ink: text mixed into panel by its value, held between 0 and 1; never a colour of the picture. */
export const layoutInk = (value: number): string =>
  `color-mix(in srgb, var(--text) ${Math.round(Math.max(0, Math.min(1, value)) * 100)}%, var(--panel))`;

/** A picture's layout at a low resolution, colour left out: where its edges are, darker for more (board 221). */
export function LayoutMap({
  cells,
  side,
  size = 96,
  marked = [],
  caption,
  "aria-label": ariaLabel,
}: LayoutMapProps): JSX.Element {
  const across = side ?? Math.max(1, Math.round(Math.sqrt(cells.length)));
  const outlined = new Set(marked);
  const grid = (
    <span
      class="ap-layoutmap__grid"
      style={{ width: `${size}px`, height: `${size}px`, gridTemplateColumns: `repeat(${across}, minmax(0, 1fr))` }}
      role="img"
      aria-label={ariaLabel}
    >
      {cells.map((c, i) => (
        <span
          key={i}
          class={cx("ap-layoutmap__cell", outlined.has(i) && "is-marked")}
          style={{ background: layoutInk(c) }}
        />
      ))}
    </span>
  );
  if (caption === undefined || caption === "") return <span class="ap-layoutmap">{grid}</span>;
  return (
    <figure class="ap-layoutmap">
      {grid}
      <figcaption class="ap-layoutmap__caption">{caption}</figcaption>
    </figure>
  );
}
