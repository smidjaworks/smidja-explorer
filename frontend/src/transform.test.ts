import { describe, expect, it } from "vitest";
import * as tf from "./transform";

describe("turns", () => {
  it("count quarter turns clockwise, four being none and a turn left three right", () => {
    expect(tf.turnBy(0, 1)).toBe(1);
    expect(tf.turnBy(0, -1)).toBe(3);
    expect(tf.turnBy(3, 1)).toBe(0);
    expect(tf.asTurn(6)).toBe(2);
    expect(tf.asTurn(-5)).toBe(3);
  });

  it("swap the sides of the picture on a quarter turn", () => {
    expect(tf.turnedSize({ width: 300, height: 200 }, 1)).toEqual({ width: 200, height: 300 });
    expect(tf.turnedSize({ width: 300, height: 200 }, 2)).toEqual({ width: 300, height: 200 });
  });
});

describe("what the view changes", () => {
  it("is said turn first, then the flips; nothing for the picture as it is", () => {
    expect(tf.changes(tf.plain)).toEqual([]);
    expect(tf.changes({ turn: 1, flipX: true, flipY: false })).toEqual(["turnRight", "flipX"]);
    expect(tf.changes({ turn: 2, flipX: false, flipY: true })).toEqual(["turnHalf", "flipY"]);
    expect(tf.changes({ turn: 3, flipX: false, flipY: false })).toEqual(["turnLeft"]);
  });
});

describe("the transform", () => {
  it("centres, pans, then scales with the flips as signs along the screen, after the turn", () => {
    expect(tf.pictureTransform({ turn: 1, flipX: true, flipY: false }, 0.5, { x: 10, y: -4 })).toBe(
      "translate(-50%, -50%) translate(10px, -4px) scale(-0.5, 0.5) rotate(90deg)",
    );
    expect(tf.turnTransform({ turn: 2, flipX: false, flipY: true })).toBe(
      "translate(-50%, -50%) translate(0px, 0px) scale(1, -1) rotate(180deg)",
    );
  });
});
