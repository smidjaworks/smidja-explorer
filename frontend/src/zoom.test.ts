import { describe, expect, it } from "vitest";
import * as z from "./zoom";

const stage = { width: 1000, height: 800 };

describe("the scales of the modes", () => {
  it("fits the whole picture and never enlarges past 100%", () => {
    expect(z.fitScale({ width: 4000, height: 2000 }, stage, 1)).toBe(0.25);
    expect(z.fitScale({ width: 2000, height: 3200 }, stage, 1)).toBe(0.25);
    expect(z.fitScale({ width: 200, height: 100 }, stage, 1)).toBe(1);
  });

  it("fills the stage, cutting the edges", () => {
    expect(z.fillScale({ width: 4000, height: 2000 }, stage, 1)).toBe(0.4);
    expect(z.fillScale({ width: 200, height: 100 }, stage, 1)).toBe(8);
  });

  it("takes the display's scaling out: at 100% one pixel of the file is one pixel of the screen", () => {
    expect(z.shownSize({ width: 3000, height: 1500 }, 1, 1.5)).toEqual({ width: 2000, height: 1000 });
    expect(z.fitScale({ width: 3000, height: 1500 }, stage, 1.5)).toBe(0.5);
  });

  it("has 100% for full and the custom scale for custom, and 1 until sizes are known", () => {
    const picture = { width: 4000, height: 2000 };
    expect(z.scaleFor("full", 3, picture, stage, 1)).toBe(1);
    expect(z.scaleFor("custom", 3, picture, stage, 1)).toBe(3);
    expect(z.fitScale(picture, { width: 0, height: 0 }, 1)).toBe(1);
  });
});

describe("steps", () => {
  it("go through the steps from 10% to 1600% and stop at the ends", () => {
    expect(z.stepUp(0.25)).toBe(0.33);
    expect(z.stepUp(0.4)).toBe(0.5);
    expect(z.stepUp(16)).toBe(16);
    expect(z.stepDown(1)).toBe(0.67);
    expect(z.stepDown(0.7)).toBe(0.67);
    expect(z.stepDown(0.1)).toBe(0.1);
  });

  it("zoom smoothly with the wheel, inside the range", () => {
    expect(z.wheelScale(1, -100)).toBeCloseTo(1.2);
    expect(z.wheelScale(1, 100)).toBeCloseTo(1 / 1.2);
    expect(z.wheelScale(16, -500)).toBe(16);
  });
});

describe("a typed zoom", () => {
  it("is a number with or without %, between 10% and 1600%", () => {
    expect(z.parsePercent("250%")).toBe(2.5);
    expect(z.parsePercent(" 33 ")).toBe(0.33);
    expect(z.parsePercent("12,5")).toBe(0.125);
    expect(z.parsePercent("2000")).toBeUndefined();
    expect(z.parsePercent("5%")).toBeUndefined();
    expect(z.parsePercent("big")).toBeUndefined();
    expect(z.percentOf(0.666)).toBe(67);
  });
});

describe("the pan", () => {
  const shown = { width: 2000, height: 600 };

  it("leaves no gap at an edge the picture could fill, and centres it along a side where it is smaller", () => {
    expect(z.clampPan({ x: 900, y: 50 }, shown, stage)).toEqual({ x: 500, y: 0 });
    expect(z.clampPan({ x: -200, y: 0 }, shown, stage)).toEqual({ x: -200, y: 0 });
    expect(z.isLarger(shown, stage)).toBe(true);
    expect(z.isLarger({ width: 1000, height: 800 }, stage)).toBe(false);
  });

  it("keeps the pixel under the pointer where it is when zooming", () => {
    const at = { x: 100, y: -50 };
    // At twice the scale the pixel under the pointer lies twice as far from the picture's centre, so the picture moves back by that much.
    expect(z.zoomAround({ x: 0, y: 0 }, 1, 2, at)).toEqual({ x: -100, y: 50 });
    expect(z.zoomAround({ x: -100, y: 50 }, 2, 1, at)).toEqual({ x: 0, y: 0 });
  });

  it("frames the part on screen for the navigator, and centres a point of it", () => {
    expect(z.visibleFrame({ x: 0, y: 0 }, shown, stage)).toEqual({ left: 0.25, top: 0, width: 0.5, height: 1 });
    expect(z.visibleFrame({ x: 500, y: 0 }, shown, stage)).toEqual({ left: 0, top: 0, width: 0.5, height: 1 });
    expect(z.panTo({ x: 0.75, y: 0.5 }, shown, stage)).toEqual({ x: -500, y: 0 });
    expect(z.panTo({ x: 1, y: 0.5 }, shown, stage)).toEqual({ x: -500, y: 0 });
  });
});

describe("one zoom followed by another (board 220)", () => {
  const big = { picture: { width: 4000, height: 2000 }, stage };
  const small = { picture: { width: 2000, height: 1000 }, stage };

  it("keeps Fit and Fill as they are", () => {
    const fit = z.follow({ ...big, mode: "fit", scale: 0.25, pan: z.origin }, small, 1);
    expect(fit).toEqual({ mode: "fit", scale: 0.5, pan: { x: 0, y: 0 } });
    expect(z.follow({ ...big, mode: "fill", scale: 0.4, pan: z.origin }, small, 1).scale).toBe(0.8);
  });

  it("zooms in proportion to each one's Fit and pans to the same place of each picture", () => {
    const next = z.follow({ ...big, mode: "custom", scale: 0.5, pan: { x: 200, y: -100 } }, small, 1);
    expect(next.mode).toBe("custom");
    expect(next.scale).toBe(1); // twice its Fit, as the lead is
    expect(next.pan).toEqual({ x: 200, y: -100 }); // the same fraction of a picture drawn as large
  });
});
