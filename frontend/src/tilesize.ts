// How big the tiles of the grid are: Ctrl+ and Ctrl- step through a few
// sizes. The size is the height of a tile's picture; the default is the
// design system's `tile` token.

import { signal } from "@preact/signals";

export const sizes = [120, 168, 240, 320] as const;
export type TileSize = (typeof sizes)[number];

/** The height of a tile's picture in pixels. */
export const size = signal<TileSize>(168);

/** One size bigger or smaller; nothing past the biggest or the smallest. */
export function step(by: -1 | 1): void {
  const next = sizes[sizes.indexOf(size.value) + by];
  if (next !== undefined) size.value = next;
}

/**
 * Whether a tile asks for the large thumbnail: when its picture, in device pixels, is bigger than the normal
 * thumbnail (ADR 0026). tile is the picture's size in CSS pixels, ratio the screen's devicePixelRatio, normal
 * the thumbnail size setting.
 */
export function wantsLarge(tile: number, ratio: number, normal: number): boolean {
  return tile * ratio > normal;
}
