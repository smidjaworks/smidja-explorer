// The spacing of the grids that write names under their pictures (design
// board 154): Comfortable, today's, or Compact. One setting for the app,
// kept between starts. It changes only the space under a tile's last line:
// the browser's grid, Find similar and the other found tiles lay their rows
// out with underName(); Duplicates' copies and Sequences' steps follow the
// page's data-spacing in style.css. Cards and the grids without names stay.

import { signal } from "@preact/signals";
import * as api from "./api";
import { live } from "./live";
import * as problem from "./problem";

export const spacings = ["comfortable", "compact"] as const;
export type Spacing = (typeof spacings)[number];

/** The spacing until the owner changes it. */
export const DEFAULT_SPACING: Spacing = "comfortable";

/** The spacing of every grid. */
export const spacing = signal<Spacing>(DEFAULT_SPACING);

/** The space under a tile's last line, in pixels: the space-3 token, or space-1 in Compact. */
export const UNDER: Readonly<Record<Spacing, number>> = { comfortable: 12, compact: 4 };

/** The space under a tile's last line in the spacing chosen. */
export const underName = (): number => UNDER[spacing.value];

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
