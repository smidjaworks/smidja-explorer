// The square a tag's picture is cut by (ADR 0078, board 231): where it
// starts, how it moves and is sized, and the box Go cuts. It is kept in the
// pixels of the picture as it is drawn, turned as the owner turned it; it
// never leaves the picture and is at least 64 px of it a side, the whole
// short side of a smaller one. Pure.

import type { FaceBox } from "./api";
import { FACE_MARGIN } from "./facecrop";
import { drawnBox, pictureBox } from "./faceplace";
import { plain, type Turn } from "./transform";
import type { CutoutPlace } from "./ui";
import type { Size } from "./zoom";

/** A square of the picture as drawn, in its pixels. */
export interface Square {
  x: number;
  y: number;
  side: number;
}

/** The least side of the square, in pixels of the picture. */
export const LEAST = 64;

/** The largest side the picture has room for. */
export const mostSide = (pic: Size): number => Math.min(pic.width, pic.height);
/** The least side on the picture: a smaller picture is used whole. */
export const leastSide = (pic: Size): number => Math.min(LEAST, mostSide(pic));

const between = (low: number, value: number, high: number): number => Math.min(Math.max(value, low), high);

/** The square of a side around a middle, kept in the picture. */
function around(midX: number, midY: number, asked: number, pic: Size): Square {
  const side = between(leastSide(pic), asked, mostSide(pic));
  return {
    x: between(0, midX - side / 2, pic.width - side),
    y: between(0, midY - side / 2, pic.height - side),
    side,
  };
}

/** The largest square in the middle: where it starts on a picture without a face. */
export const centred = (pic: Size): Square => around(pic.width / 2, pic.height / 2, mostSide(pic), pic);

/** The square a little wider than a face, as a face's cut-out is; the box is in the picture's own frame. */
export function onFace(box: FaceBox, turn: Turn, pic: Size): Square {
  const b = drawnBox(box, { ...plain, turn });
  const side = Math.max(b.w * pic.width, b.h * pic.height) * (1 + 2 * FACE_MARGIN);
  return around((b.x + b.w / 2) * pic.width, (b.y + b.h / 2) * pic.height, side, pic);
}

/** The square a box of the picture's own frame was cut by: where it was left. */
export function squareOf(box: FaceBox, turn: Turn, pic: Size): Square {
  const b = drawnBox(box, { ...plain, turn });
  return around(
    (b.x + b.w / 2) * pic.width,
    (b.y + b.h / 2) * pic.height,
    Math.max(b.w * pic.width, b.h * pic.height),
    pic,
  );
}

/** The square as fractions of the picture as drawn. */
export const fractions = (sq: Square, pic: Size): FaceBox => ({
  x: sq.x / pic.width,
  y: sq.y / pic.height,
  w: sq.side / pic.width,
  h: sq.side / pic.height,
});

/** The box Go cuts, in the picture's own frame: before the owner's turn. */
export const boxOf = (sq: Square, turn: Turn, pic: Size): FaceBox => pictureBox(fractions(sq, pic), { ...plain, turn });

/** The square moved, stopped at the picture's edges. */
export const moved = (sq: Square, dx: number, dy: number, pic: Size): Square => ({
  ...sq,
  x: between(0, sq.x + dx, pic.width - sq.side),
  y: between(0, sq.y + dy, pic.height - sq.side),
});

/** The square sized about its middle, moved in where it would leave the picture. */
export const sized = (sq: Square, side: number, pic: Size): Square =>
  around(sq.x + sq.side / 2, sq.y + sq.side / 2, side, pic);

/** How large the square is of the largest there is, in percent. */
export const percentOf = (sq: Square, pic: Size): number => Math.round((100 * sq.side) / mostSide(pic));
/** The least percent the size goes to. */
export const leastPercent = (pic: Size): number => Math.ceil((100 * leastSide(pic)) / mostSide(pic));
/** The square at a percent of the largest. */
export const atPercent = (sq: Square, percent: number, pic: Size): Square =>
  sized(sq, (percent / 100) * mostSide(pic), pic);

/** How much of the largest square a press of an arrow moves it, and a press or a notch of the wheel sizes it; with Shift an arrow moves ten times that. */
const STEP = 0.01;
const SIZE_STEP = 0.05;

/** What a key on the square does to it; undefined for a key that is not its own. The arrows move it, Ctrl with + or - sizes it. */
export function keyed(sq: Square, event: KeyboardEvent, pic: Size): Square | undefined {
  if (event.altKey || event.metaKey) return undefined;
  if (event.ctrlKey) {
    if (event.key === "+" || event.key === "=") return grown(sq, 1, pic);
    return event.key === "-" ? grown(sq, -1, pic) : undefined;
  }
  const by = mostSide(pic) * STEP * (event.shiftKey ? 10 : 1);
  if (event.key === "ArrowLeft") return moved(sq, -by, 0, pic);
  if (event.key === "ArrowRight") return moved(sq, by, 0, pic);
  if (event.key === "ArrowUp") return moved(sq, 0, -by, pic);
  return event.key === "ArrowDown" ? moved(sq, 0, by, pic) : undefined;
}

/** The square one step larger (1) or smaller (-1). */
export const grown = (sq: Square, by: 1 | -1, pic: Size): Square =>
  sized(sq, sq.side + by * SIZE_STEP * mostSide(pic), pic);

/** Where the picture as drawn goes in a square frame of `side` px so that the square fills it: the previews. */
export function placeIn(sq: Square, side: number, pic: Size): CutoutPlace {
  const scale = side / sq.side;
  return { width: pic.width * scale, height: pic.height * scale, left: -sq.x * scale, top: -sq.y * scale };
}

/** The scale that fits the picture in a stage of `most` px a side, never drawn larger than twice its size. */
export const stageScale = (pic: Size, most: number): number => Math.min(most / pic.width, most / pic.height, 2);
