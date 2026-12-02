// How big the tiles of every grid of pictures are (design board 66): one
// size for the app, kept between starts in the settings. The size is the
// height of a tile's picture; the default is the design system's `tile`
// token. The browser's slider and Ctrl+ and Ctrl- step through the sizes;
// Ctrl+ and Ctrl- work in every tab with a grid of pictures.

import { signal } from "@preact/signals";
import * as api from "./api";
import { commandFor, type KeyPress } from "./keymap";
import { thumbSize } from "./settings";
import * as s from "./state";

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
  saves = saves.then(() => api.saveTileSize(next)).catch(s.report);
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
  const command = commandFor(press);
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

/** The width of a cell of a grid whose tiles are all 3 by 4, at a picture height. */
export const portraitWidth = (height: number): number => Math.round((height * 3) / 4);

/**
 * Whether a tile asks for the large thumbnail: when its picture, in device pixels, is bigger than the normal
 * thumbnail (ADR 0026). tile is the picture's size in CSS pixels, ratio the screen's devicePixelRatio, normal
 * the thumbnail size setting. Past the large size the large one is stretched: there is no bigger one.
 */
export function wantsLarge(tile: number, ratio: number, normal: number): boolean {
  return tile * ratio > normal;
}

/** Whether a tile whose picture is this high on this screen asks for the large thumbnail. */
export const wantsLargeAt = (tile: number): boolean => wantsLarge(tile, window.devicePixelRatio || 1, thumbSize());
