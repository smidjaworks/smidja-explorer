import { signal } from "@preact/signals";
import { useEffect, useRef } from "preact/hooks";

/**
 * Which animated tile plays (ADR 0068, board 150). One at a time: the tile the pointer has been over for
 * playDelay; while the pointer is over no animated tile, a tile told to play, the cursor's.
 */

/** How long the pointer rests on a tile before it plays, in ms: passing over the grid starts nothing. */
export const playDelay = 300;

/** The tile the pointer plays, by the key of its own; null while the pointer is over no animated tile. */
const pointed = signal<object | null>(null);

/** The pointer left every tile: for a test, and for a screen that takes the tiles away under the pointer. */
export function nothingPointed(): void {
  pointed.value = null;
}

export interface TilePointer {
  onMouseEnter: () => void;
  onMouseLeave: () => void;
}

export interface TilePlays {
  /** The tile plays now. */
  plays: boolean;
  /** What the tile listens to; none for a tile without an animation. */
  pointer: TilePointer | Record<string, never>;
}

/** Whether a tile with this animation plays, and the pointer's events that decide it. */
export function useTilePlays(animation: string | undefined, playing: boolean): TilePlays {
  const key = useRef<object>({}).current;
  const timer = useRef<number>(0);
  const leave = (): void => {
    window.clearTimeout(timer.current);
    if (pointed.value === key) pointed.value = null;
  };
  const enter = (): void => {
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => (pointed.value = key), playDelay);
  };
  const animated = animation !== undefined && animation !== "";
  useEffect(() => (animated ? leave : undefined), [animated]);
  if (!animated) return { plays: false, pointer: {} };
  const plays = pointed.value === key || (playing && pointed.value === null);
  return { plays, pointer: { onMouseEnter: enter, onMouseLeave: leave } };
}
