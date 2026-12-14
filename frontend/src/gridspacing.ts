// The spacing of the picture grids (design board 154): Comfortable, the
// default, or Compact, clearly denser. One setting, kept between starts. It
// spaces only the grids of image tiles (the browser's grid, Find similar and
// the other found tiles, Duplicates' copies, Sequences' steps); rows, panels
// and Settings look the same in both. The page's data-spacing sets the design
// system's grid spacing tokens (tokens.css): the stylesheets read them as
// variables, and the grids that lay their rows out in pixels read the same
// tokens here through ui/gridSpacing.ts. Nothing else checks the setting.

import * as api from "./api";
import { live } from "./live";
import * as problem from "./problem";
import { gridOf, gridSpacing, gridSpacings, type GridSpacing } from "./ui/gridSpacing";

export const spacings = gridSpacings;
export type Spacing = GridSpacing;

/** The spacing until the owner changes it. */
export const DEFAULT_SPACING: Spacing = "comfortable";

/** The spacing of the picture grids: the design system's grid spacing. */
export const spacing = gridSpacing;

/** The space under a tile's last line, before the next row: the under-name token. */
export const underName = (): number => gridOf("under-name");

/** The space between the tiles of a grid with names: the grid-gap token. */
export const gridGap = (): number => gridOf("grid-gap");

/** One line under a picture, the gap above it and its line height: tile-gap and name-leading. */
export const nameLine = (): number => gridOf("tile-gap") + gridOf("name-leading");

const CHIP = 24; // a tag chip's height, the control-xs token
const CHIP_SPACE = 4; // above the chips and between their lines, the space-1 token

/** The tag chips' lines a tile keeps room for while the tiles show tags (tag-lines), with the space between them. */
export const chipLines = (): number => {
  const lines = gridOf("tag-lines");
  return lines * CHIP + (lines - 1) * CHIP_SPACE;
};

/** The chips' lines under a tile's name, and the space above them. */
export const tagLines = (): number => CHIP_SPACE + chipLines();

/** Whether a tile writes its name alone, its second line in the tooltip (tile-lines). */
export const nameAlone = (): boolean => gridOf("tile-lines") === 1;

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
