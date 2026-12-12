import { describe, expect, it } from "vitest";
import * as sq from "./tagsquare";

const wide = { width: 1000, height: 500 };

const key = (name: string, held: KeyboardEventInit = {}): KeyboardEvent =>
  new KeyboardEvent("keydown", { key: name, ...held });

describe("the square of a tag's picture", () => {
  it("starts as the largest in the middle, and around a face a little wider than it", () => {
    expect(sq.centred(wide)).toEqual({ x: 250, y: 0, side: 500 });
    const on = sq.onFace({ x: 0.5, y: 0.4, w: 0.1, h: 0.2 }, 0, wide);
    expect(on.side).toBeGreaterThan(100);
    expect(on.x + on.side / 2).toBeCloseTo(550);
    expect(on.y + on.side / 2).toBeCloseTo(250);
  });

  it("never leaves the picture, and is at least 64 px of it or the whole of a smaller one", () => {
    const at = sq.centred(wide);
    expect(sq.moved(at, 9999, 9999, wide)).toEqual({ x: 500, y: 0, side: 500 });
    expect(sq.sized(at, 1, wide).side).toBe(64);
    const small = { width: 40, height: 30 };
    expect(sq.centred(small)).toEqual({ x: 5, y: 0, side: 30 });
    expect(sq.sized(sq.centred(small), 1, small).side).toBe(30);
    const corner = sq.moved(sq.sized(at, 100, wide), -9999, -9999, wide);
    expect(sq.sized(corner, 300, wide)).toEqual({ x: 0, y: 0, side: 300 });
  });

  it("gives Go the box in the picture before the owner's turn, and takes it back where it was", () => {
    const drawn = { width: 500, height: 1000 }; // a picture 1000 by 500, turned a quarter
    const square = { x: 100, y: 600, side: 200 };
    const box = sq.boxOf(square, 1, drawn);
    expect(box.w * 1000).toBeCloseTo(200);
    expect(box.h * 500).toBeCloseTo(200);
    const back = sq.squareOf(box, 1, drawn);
    expect(back.x).toBeCloseTo(100);
    expect(back.y).toBeCloseTo(600);
    expect(back.side).toBeCloseTo(200);
  });

  it("moves by the arrows, more with Shift, sizes by Ctrl+ and Ctrl-, and leaves other keys alone", () => {
    const at = { x: 100, y: 100, side: 200 };
    expect(sq.keyed(at, key("ArrowRight"), wide)).toEqual({ x: 105, y: 100, side: 200 });
    expect(sq.keyed(at, key("ArrowUp", { shiftKey: true }), wide)).toEqual({ x: 100, y: 50, side: 200 });
    expect(sq.keyed(at, key("+", { ctrlKey: true }), wide)?.side).toBe(225);
    expect(sq.keyed(at, key("-", { ctrlKey: true }), wide)?.side).toBe(175);
    expect(sq.keyed(at, key("Enter"), wide)).toBeUndefined();
    expect(sq.keyed(at, key("ArrowRight", { ctrlKey: true }), wide)).toBeUndefined();
  });

  it("says its size in percent, and places the picture in a frame it fills", () => {
    const at = { x: 100, y: 50, side: 250 };
    expect(sq.percentOf(at, wide)).toBe(50);
    expect(sq.atPercent(at, 100, wide).side).toBe(500);
    expect(sq.placeIn(at, 50, wide)).toEqual({ width: 200, height: 100, left: -20, top: -10 });
  });
});
