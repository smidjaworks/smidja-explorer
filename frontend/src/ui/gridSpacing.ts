// The spacing of the picture grids (board 154): Comfortable or Compact. It
// spaces only the grids of image tiles; rows, panels and Settings keep their
// size in both. The stylesheets read the grid spacing tokens as variables, set
// by the root's data-spacing; the layout code that measures a grid's rows in
// pixels reads the same tokens here, so a virtual grid lays out the rows the
// stylesheet draws.

import { signal } from "@preact/signals";
import { GRID_SPACING, type GridToken } from "./gridTokens";

export const gridSpacings = ["comfortable", "compact"] as const;
export type GridSpacing = (typeof gridSpacings)[number];

/** The grids' spacing shown; the screens' setting (gridspacing.ts) sets it with the root's data-spacing. */
export const gridSpacing = signal<GridSpacing>("comfortable");

/** A grid spacing token's value in the spacing shown, in pixels (tile-lines in lines). */
export const gridOf = (name: GridToken): number => GRID_SPACING[name][gridSpacing.value];

export { ROW } from "./gridTokens";
export type { GridToken };
