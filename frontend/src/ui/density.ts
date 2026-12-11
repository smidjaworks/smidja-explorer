// The density of the app (board 154): Comfortable or Compact. The stylesheets
// read the density tokens as variables, set by the root's data-spacing; the
// layout code that measures rows and cells in pixels reads the same tokens
// here, so a virtual grid or table lays out the rows the stylesheet draws.

import { signal } from "@preact/signals";
import { DENSITY, type DensityToken } from "./densityTokens";

export const densities = ["comfortable", "compact"] as const;
export type Density = (typeof densities)[number];

/** The density shown; the screens' setting (gridspacing.ts) sets it with the root's data-spacing. */
export const density = signal<Density>("comfortable");

/** A density token's value in the density shown, in pixels (tile-lines in lines). */
export const densityOf = (name: DensityToken): number => DENSITY[name][density.value];

export type { DensityToken };
