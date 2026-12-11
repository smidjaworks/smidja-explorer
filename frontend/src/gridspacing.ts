// The app's spacing (design board 154): Comfortable, the default, or Compact,
// clearly denser. One setting, kept between starts. The page's data-spacing
// sets the design system's density tokens (tokens.css): the stylesheets read
// them as variables, and the grids that lay their rows out in pixels (the
// browser's grid, Find similar and the other found tiles) read the same
// tokens here through ui/density.ts. Nothing else checks the setting.

import * as api from "./api";
import { live } from "./live";
import * as problem from "./problem";
import { densities, density, densityOf, type Density } from "./ui/density";

export const spacings = densities;
export type Spacing = Density;

/** The spacing until the owner changes it. */
export const DEFAULT_SPACING: Spacing = "comfortable";

/** The spacing of the app: the design system's density. */
export const spacing = density;

/** The space under a tile's last line, before the next row: the under-name token. */
export const underName = (): number => densityOf("under-name");

/** The space between the tiles of a grid with names: the grid-gap token. */
export const gridGap = (): number => densityOf("grid-gap");

/** One line under a picture, the gap above it and its line height: tile-gap and name-leading. */
export const nameLine = (): number => densityOf("tile-gap") + densityOf("name-leading");

/** Whether a tile writes its name alone, its second line in the tooltip (tile-lines). */
export const nameAlone = (): boolean => densityOf("tile-lines") === 1;

/** The spacing a value is, if the settings offer it. */
export const spacingOf = (value: string): Spacing | undefined => spacings.find((s) => s === value);

/** Marks the page with the spacing, for the grids laid out by the stylesheet. */
export function applySpacing(s: Spacing, root: HTMLElement = document.documentElement): void {
  root.dataset["spacing"] = s;
}

let saves: Promise<void> = Promise.resolve(); // one after another, so the last spacing chosen is the one kept

/** Shows a spacing in every grid and keeps it for the next start. */
export function setSpacing(next: Spacing): void {
  if (next === spacing.value) return;
  spacing.value = next;
  applySpacing(next);
  saves = saves.then(() => api.saveGridSpacing(next)).catch(problem.complain);
}

/** Takes the spacing kept by the last run from the boot information; none kept, or one not offered, is the default. */
export function startSpacing(boot: api.BootInfo | null): void {
  spacing.value = spacingOf(boot?.settings.gridSpacing ?? "") ?? DEFAULT_SPACING;
  applySpacing(spacing.value);
}

// Read at the start, before the first grid is laid out (live.ts).
live("gridspacing", { booted: startSpacing });
