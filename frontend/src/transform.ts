// How the viewer draws a picture turned and flipped (board 35, ADR 0042).
// Pure. A turn is quarter turns clockwise, kept per file in the library;
// the flips are for the moment. None of it reaches the file.

import type { Point, Size } from "./zoom";

/** Quarter turns clockwise, 0 to 3. */
export type Turn = 0 | 1 | 2 | 3;

const TURNS: readonly Turn[] = [0, 1, 2, 3];

/** Any count of quarter turns as a turn: four are none, one to the left is three to the right. */
export const asTurn = (quarters: number): Turn => TURNS[((Math.round(quarters) % 4) + 4) % 4] ?? 0;

/** The turn after turning by a quarter to the right (1) or to the left (−1). */
export const turnBy = (turn: Turn, by: 1 | -1): Turn => asTurn(turn + by);

/** The size of a picture once turned: a quarter turn swaps its sides. */
export function turnedSize(size: Size, turn: Turn): Size {
  return turn % 2 === 1 ? { width: size.height, height: size.width } : size;
}

/** What the view does to the picture. */
export interface Look {
  turn: Turn;
  /** Left to right. */
  flipX: boolean;
  /** Top to bottom. */
  flipY: boolean;
}

export const plain: Look = { turn: 0, flipX: false, flipY: false };

/** What a look changes, each said in words in the viewer. */
export type Change = "turnRight" | "turnHalf" | "turnLeft" | "flipX" | "flipY";

const turnChange: Readonly<Record<Turn, Change | undefined>> = {
  0: undefined,
  1: "turnRight",
  2: "turnHalf",
  3: "turnLeft",
};

/** The changes a look makes, turn first; none for the picture as it is. */
export function changes({ turn, flipX, flipY }: Look): Change[] {
  const out: Change[] = [];
  const turned = turnChange[turn];
  if (turned) out.push(turned);
  if (flipX) out.push("flipX");
  if (flipY) out.push("flipY");
  return out;
}

/**
 * The CSS transform of a picture whose top left is at the centre of the
 * stage: centred on it, moved by the pan, turned, then scaled with the
 * flips as signs along the screen's sides.
 */
export function pictureTransform(look: Look, scale: number, pan: Point): string {
  const sx = (look.flipX ? -1 : 1) * scale;
  const sy = (look.flipY ? -1 : 1) * scale;
  return `translate(-50%, -50%) translate(${pan.x}px, ${pan.y}px) scale(${sx}, ${sy}) rotate(${look.turn * 90}deg)`;
}

/** The transform of a picture turned and flipped in place, at its own size: the grid's tile and the navigator. */
export const turnTransform = (look: Look): string => pictureTransform(look, 1, { x: 0, y: 0 });
