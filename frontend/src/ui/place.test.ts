import { describe, expect, it } from "vitest";
import { MARGIN, placeInside } from "./place";

const room = { width: 1280, height: 800 };
const menu = { width: 240, height: 130 };

describe("placeInside", () => {
  it("opens at the pointer when there is room", () => {
    expect(placeInside({ x: 300, y: 200 }, menu, room)).toEqual({ x: 300, y: 200 });
  });

  it("moves left when it would pass the right edge", () => {
    expect(placeInside({ x: 1200, y: 200 }, menu, room)).toEqual({ x: 1280 - 240 - MARGIN, y: 200 });
  });

  it("moves up when it would pass the bottom edge", () => {
    expect(placeInside({ x: 300, y: 780 }, menu, room)).toEqual({ x: 300, y: 800 - 130 - MARGIN });
  });

  it("keeps the margin at the top left corner", () => {
    expect(placeInside({ x: 0, y: 2 }, menu, room)).toEqual({ x: MARGIN, y: MARGIN });
  });

  it("starts at the margin when the box is larger than the window", () => {
    expect(placeInside({ x: 50, y: 50 }, { width: 2000, height: 900 }, room)).toEqual({ x: MARGIN, y: MARGIN });
  });
});
