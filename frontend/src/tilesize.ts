// How big the tiles of every grid of pictures are (design board 66): one
// size for the app, kept between starts in the settings. The size is the
// height of a tile's picture, its width four thirds of it; the default is the
// design system's `tile` token. The browser's slider and Ctrl+ and Ctrl- step through the sizes;
// Ctrl+ and Ctrl- work in every tab with a grid of pictures.

import { signal } from "@preact/signals";
import * as api from "./api";
import { commandFor, type KeyPress } from "./keymap";
import { live } from "./live";
import { thumbSize } from "./settings";
import * as problem from "./problem";
import { screenRatio, watchScreenRatio } from "./ui/screenRatio";

export const sizes = [120, 168, 240, 320, 480, 640] as const;
export type TileSize = (typeof sizes)[number];

/** The size until the owner changes it: the `tile` token. */
export const DEFAULT_SIZE: TileSize = 168;

/** The height of a tile's picture in pixels. */
export const size = signal<TileSize>(DEFAULT_SIZE);

/** The size a number is, if the grids offer it. */
export const sizeOf = (px: number): TileSize | undefined => sizes.find((n) => n === px);

let saves: Promise<void> = Promise.resolve(); // one after another, so the last size asked is the one kept

/** Shows a size in every grid and keeps it for the next start. */
export function setSize(next: TileSize): void {
  if (next === size.value) return;
  size.value = next;
  saves = saves.then(() => api.saveTileSize(next)).catch(problem.complain);
}

/** One size bigger or smaller; nothing past the biggest or the smallest. */
export function step(by: -1 | 1): void {
  const next = sizes[sizes.indexOf(size.value) + by];
  if (next !== undefined) setSize(next);
}

/** Takes the size kept by the last run from the boot information; none kept, or one not offered, is the default. */
export function startSize(boot: api.BootInfo | null): void {
  size.value = sizeOf(boot?.settings.tileSize ?? 0) ?? DEFAULT_SIZE;
}

/** Which way Ctrl+ and Ctrl- step the size, or undefined for any other key. */
export function sizeStepFor(press: KeyPress): -1 | 1 | undefined {
  const command = commandFor("browser", press);
  if (command === "bigger") return 1;
  return command === "smaller" ? -1 : undefined;
}

/** In a tab with a grid of pictures: Ctrl+ and Ctrl- step the one size. Says whether the key was one of them. */
export function stepByKey(event: KeyboardEvent): boolean {
  const by = sizeStepFor(event);
  if (by === undefined) return false;
  event.preventDefault();
  step(by);
  return true;
}

/** The space beside a tile in a grid: the `space-2` token. */
export const GAP = 8;

/** The width of a tile at a picture height: four thirds of it, the shape of a landscape picture (board 66). */
export const tileWidth = (height: number): number => Math.round((height * 4) / 3);

/**
 * The cell of a tile in a grid, with the gap beside it. The cells keep this width however wide
 * the grid: as many columns as fit, centred, the space left over around them (board 66).
 */
export const cellWidth = (height: number): number => tileWidth(height) + GAP;

/**
 * Whether a tile asks for the large thumbnail: when its picture's width, in device pixels, is bigger than the
 * normal thumbnail's longest side (ADR 0026). The picture covers a cell four thirds as wide as it is high, so a
 * square or landscape picture is drawn at least that wide: the height alone would let a 168 tile at 150% draw a
 * 384 thumbnail 336 pixels high and 448 wide, soft (board 136). tile is the picture's height in CSS pixels, ratio
 * the screen's device pixel ratio, normal the thumbnail size setting. Past the large size the large one is
 * stretched: there is no bigger one.
 */
export function wantsLarge(tile: number, ratio: number, normal: number): boolean {
  return tileWidth(tile) * ratio > normal;
}

/** Whether a tile whose picture is this high on this screen asks for the large thumbnail; it follows the window to another monitor. */
export const wantsLargeAt = (tile: number): boolean => wantsLarge(tile, screenRatio.value, thumbSize());

// Kept up to date with Go (live.ts); the screen's ratio is followed from the start, so the grids and the viewer follow the window to a monitor of another scaling (board 136).
live("tilesize", { early: () => void watchScreenRatio(), booted: startSize });
