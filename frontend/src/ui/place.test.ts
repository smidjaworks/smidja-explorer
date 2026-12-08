import { describe, expect, it } from "vitest";
import { MARGIN, centreOf, menuPointOf, middleOf, sideOfMiddle, placeInside, pointOf, under } from "./place";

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

describe("pointOf", () => {
  it("is where the pointer was", () => {
    expect(pointOf(new MouseEvent("contextmenu", { clientX: 12, clientY: 34 }))).toEqual({ x: 12, y: 34 });
  });
});

describe("sideOfMiddle", () => {
  const box = { left: 100, top: 200, width: 40, height: 20 };

  it("reads x across and y down", () => {
    expect(sideOfMiddle(box, { x: 121, y: 0 }, "x")).toBe(1);
    expect(sideOfMiddle(box, { x: 119, y: 999 }, "x")).toBe(-1);
    expect(sideOfMiddle(box, { x: 0, y: 211 }, "y")).toBe(1);
    expect(sideOfMiddle(box, { x: 999, y: 209 }, "y")).toBe(-1);
  });

  it("is 0 on the middle itself", () => {
    expect(sideOfMiddle(box, { x: 120, y: 0 }, "x")).toBe(0);
    expect(sideOfMiddle(box, { x: 0, y: 210 }, "y")).toBe(0);
  });
});

describe("centreOf", () => {
  it("is the middle of the element's box on screen", () => {
    const el = document.createElement("div");
    el.getBoundingClientRect = () => new DOMRect(10, 20, 100, 30);
    expect(centreOf(el)).toEqual({ x: 60, y: 35 });
  });
});

describe("middleOf", () => {
  it("is the middle of the element found in the grid", () => {
    const grid = document.createElement("div");
    grid.innerHTML = '<div data-index="1"></div><div data-index="2"></div>';
    const tile = grid.querySelector('[data-index="2"]');
    if (!tile) throw new Error("no tile");
    tile.getBoundingClientRect = () => new DOMRect(10, 20, 100, 50);
    expect(middleOf(grid, '[data-index="2"]')).toEqual({ x: 60, y: 45 });
  });

  it("is undefined when the element is not drawn, or there is no grid", () => {
    expect(middleOf(document.createElement("div"), '[data-index="9"]')).toBeUndefined();
    expect(middleOf(null, '[data-index="9"]')).toBeUndefined();
  });

  it("opens what goes under a control a space-1 below it, at its start or its end", () => {
    const el = document.createElement("div");
    el.getBoundingClientRect = (): DOMRect => DOMRect.fromRect({ x: 10, y: 20, width: 100, height: 30 });
    expect(under(el)).toEqual({ x: 10, y: 54 });
    expect(under(el, "end")).toEqual({ x: 110, y: 54 });
    expect(under(null)).toEqual({ x: 0, y: 0 });
  });
});

describe("menuPointOf", () => {
  it("opens at the pointer for a right click, under the element for the menu key", () => {
    const el = document.createElement("button");
    el.getBoundingClientRect = () => new DOMRect(10, 20, 30, 16);
    document.body.append(el);
    const click = new MouseEvent("contextmenu", { clientX: 50, clientY: 60 });
    expect(menuPointOf(click, el)).toEqual({ x: 50, y: 60 });
    const key = new MouseEvent("contextmenu");
    expect(menuPointOf(key, el)).toEqual(under(el));
    el.remove();
  });
});
