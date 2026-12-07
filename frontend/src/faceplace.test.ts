import { describe, expect, it } from "vitest";
import type { FaceBox } from "./api";
import { boxBetween, drawnBox, layerOf, pictureBox, readableSize } from "./faceplace";
import { plain, turnedSize, type Look, type Turn } from "./transform";

/** A point of the picture, as fractions, where the viewer's transform puts it: turned about the centre, then flipped along the screen's sides; as fractions of the turned picture. */
function drawnPoint(u: number, v: number, look: Look): { x: number; y: number } {
  const size = { width: 400, height: 200 };
  let x = (u - 0.5) * size.width;
  let y = (v - 0.5) * size.height;
  for (let i = 0; i < look.turn; i++) [x, y] = [-y, x]; // CSS rotate(90deg): clockwise on screen
  if (look.flipX) x = -x;
  if (look.flipY) y = -y;
  const now = turnedSize(size, look.turn);
  return { x: x / now.width + 0.5, y: y / now.height + 0.5 };
}

/** The box that holds a box's four corners after the transform. */
function expected(box: FaceBox, look: Look): FaceBox {
  const a = drawnPoint(box.x, box.y, look);
  const b = drawnPoint(box.x + box.w, box.y + box.h, look);
  return { x: Math.min(a.x, b.x), y: Math.min(a.y, b.y), w: Math.abs(a.x - b.x), h: Math.abs(a.y - b.y) };
}

const close = (got: FaceBox, want: FaceBox): void => {
  expect(got.x).toBeCloseTo(want.x);
  expect(got.y).toBeCloseTo(want.y);
  expect(got.w).toBeCloseTo(want.w);
  expect(got.h).toBeCloseTo(want.h);
};

describe("a face's box on the picture as drawn", () => {
  const box: FaceBox = { x: 0.22, y: 0.18, w: 0.13, h: 0.26 };

  it("is the box itself on the picture as the file is", () => {
    expect(drawnBox(box, plain)).toEqual(box);
  });

  it("turns with the picture: a quarter to the right puts the top at the right", () => {
    close(drawnBox(box, { ...plain, turn: 1 }), { x: 1 - 0.18 - 0.26, y: 0.22, w: 0.26, h: 0.13 });
    close(drawnBox(box, { ...plain, turn: 2 }), { x: 1 - 0.22 - 0.13, y: 1 - 0.18 - 0.26, w: 0.13, h: 0.26 });
    close(drawnBox(box, { ...plain, turn: 3 }), { x: 0.18, y: 1 - 0.22 - 0.13, w: 0.26, h: 0.13 });
  });

  it("flips along the screen's sides, after the turn", () => {
    close(drawnBox(box, { ...plain, flipX: true }), { x: 1 - 0.22 - 0.13, y: 0.18, w: 0.13, h: 0.26 });
    close(drawnBox(box, { ...plain, flipY: true }), { x: 0.22, y: 1 - 0.18 - 0.26, w: 0.13, h: 0.26 });
  });

  it("agrees with the viewer's transform for every turn and flip", () => {
    const turns: Turn[] = [0, 1, 2, 3];
    for (const turn of turns)
      for (const flipX of [false, true])
        for (const flipY of [false, true]) {
          const look = { turn, flipX, flipY };
          close(drawnBox(box, look), expected(box, look));
        }
  });

  it("stays inside the picture", () => {
    const edge: FaceBox = { x: 0.9, y: 0, w: 0.1, h: 0.2 };
    const got = drawnBox(edge, { turn: 1, flipX: true, flipY: false });
    expect(got.x).toBeGreaterThanOrEqual(-1e-9);
    expect(got.x + got.w).toBeLessThanOrEqual(1 + 1e-9);
    expect(got.y + got.h).toBeLessThanOrEqual(1 + 1e-9);
  });
});

describe("the layer the boxes are drawn in", () => {
  it("has the drawn picture's size: its pixels over the screen's ratio, times the zoom, moved by the pan", () => {
    const turnedPicture = turnedSize({ width: 4000, height: 2000 }, 1);
    expect(layerOf(turnedPicture, 2, 0.25, { x: 30, y: -12 })).toEqual({
      width: 250,
      height: 500,
      centre: { x: 30, y: -12 },
    });
    expect(layerOf({ width: 800, height: 600 }, 1, 2, { x: 0, y: 0 })).toEqual({
      width: 1600,
      height: 1200,
      centre: { x: 0, y: 0 },
    });
  });
});

describe("a box drawn on the picture as shown, back in the picture's frame (board 156)", () => {
  const box: FaceBox = { x: 0.22, y: 0.18, w: 0.13, h: 0.26 };
  const looks: Look[] = [];
  for (const turn of [0, 1, 2, 3] as const)
    for (const flipX of [false, true]) for (const flipY of [false, true]) looks.push({ turn, flipX, flipY });

  it("undoes drawnBox at every turn and flip", () => {
    for (const look of looks) close(pictureBox(drawnBox(box, look), look), box);
  });

  it("is the box between two points pressed and let go, either way round, cut to the picture", () => {
    expect(boxBetween({ x: 0.5, y: 0.6 }, { x: 0.2, y: 0.1 })).toEqual({ x: 0.2, y: 0.1, w: 0.3, h: 0.5 });
    close(boxBetween({ x: -0.2, y: 0.9 }, { x: 0.1, y: 1.4 }), { x: 0, y: 0.9, w: 0.1, h: 0.1 });
  });

  it("is read only from the least side the models read", () => {
    expect(readableSize({ x: 0, y: 0, w: 0.05, h: 0.1 }, 1000, 1000)).toBe(true);
    expect(readableSize({ x: 0, y: 0, w: 0.039, h: 0.1 }, 1000, 1000)).toBe(false);
  });
});
