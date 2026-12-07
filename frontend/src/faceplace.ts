// Where a face's box lies on the picture as the viewer draws it (board
// 147): the box is given as fractions of the picture after orientation; the
// viewer turns the picture by quarter turns, flips it along the screen's
// sides, zooms and pans it (transform.ts). The boxes are drawn in a layer
// that has the drawn picture's box on screen, so their lines and names keep
// their size at any zoom; here the box is turned and flipped into that
// layer's fractions. Pure.

import type { FaceBox } from "./api";
import type { Look, Turn } from "./transform";
import type { Point, Size } from "./zoom";

/** A box after the picture's quarter turns clockwise, as fractions of the turned picture. */
function turned(box: FaceBox, turn: Turn): FaceBox {
  const { x, y, w, h } = box;
  if (turn === 1) return { x: 1 - y - h, y: x, w: h, h: w };
  if (turn === 2) return { x: 1 - x - w, y: 1 - y - h, w, h };
  if (turn === 3) return { x: y, y: 1 - x - w, w: h, h: w };
  return box;
}

/**
 * A face's box as fractions of the picture as drawn: turned first, then
 * flipped left to right and top to bottom, as the picture is
 * (pictureTransform turns, then flips along the screen's sides).
 */
export function drawnBox(box: FaceBox, look: Look): FaceBox {
  const t = turned(box, look.turn);
  return {
    x: look.flipX ? 1 - t.x - t.w : t.x,
    y: look.flipY ? 1 - t.y - t.h : t.y,
    w: t.w,
    h: t.h,
  };
}

/** Where the layer of the boxes goes on the stage: the drawn picture's size in CSS px, and its centre from the stage's. */
export interface Layer {
  width: number;
  height: number;
  /** The centre of the picture from the centre of the stage: the pan. */
  centre: Point;
}

/**
 * The drawn picture's box: its turned size in the picture's own pixels, at
 * the screen's pixel ratio, times the zoom; centred on the stage, moved by
 * the pan.
 */
export function layerOf(picture: Size, dpr: number, scale: number, pan: Point): Layer {
  const per = dpr > 0 ? dpr : 1;
  return { width: (picture.width / per) * scale, height: (picture.height / per) * scale, centre: pan };
}

/** The quarter turns that undo each number of quarter turns. */
const BACK: Readonly<Record<Turn, Turn>> = { 0: 0, 1: 3, 2: 2, 3: 1 };

/** A box turned back a number of quarter turns: what `turned` undoes. */
const turnedBack = (box: FaceBox, turn: Turn): FaceBox => turned(box, BACK[turn]);

/**
 * A box drawn on the picture as the viewer shows it, back in the picture's
 * own frame (board 156): unflipped, then turned back. What drawnBox undoes.
 */
export function pictureBox(drawn: FaceBox, look: Look): FaceBox {
  const unflipped = {
    x: look.flipX ? 1 - drawn.x - drawn.w : drawn.x,
    y: look.flipY ? 1 - drawn.y - drawn.h : drawn.y,
    w: drawn.w,
    h: drawn.h,
  };
  return turnedBack(unflipped, look.turn);
}

/** The box between two points, as fractions of the layer, cut to it. */
export function boxBetween(a: Point, b: Point): FaceBox {
  const clip = (v: number): number => Math.min(1, Math.max(0, v));
  const x0 = clip(Math.min(a.x, b.x));
  const y0 = clip(Math.min(a.y, b.y));
  return { x: x0, y: y0, w: clip(Math.max(a.x, b.x)) - x0, h: clip(Math.max(a.y, b.y)) - y0 };
}

/** The least side of a face the models read, in pixels of the picture (ADR 0065 §3): a box drawn smaller is not taken. */
export const LEAST_SIDE = 40;

/** Whether a box, in the picture's own frame, is large enough to be read in a picture of width by height pixels. */
export const readableSize = (box: FaceBox, width: number, height: number): boolean =>
  Math.min(box.w * width, box.h * height) >= LEAST_SIDE;
