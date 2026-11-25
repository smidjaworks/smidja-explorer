import { describe, expect, it, vi } from "vitest";

const picture = { width: 2000, height: 1000 };

/** Fresh state with a stage of 1000 by 800 CSS pixels. */
async function fresh() {
  vi.resetModules();
  const vz = await import("./viewzoom");
  vz.measuredStage({ width: 1000, height: 800 });
  return vz;
}

describe("the zoom of the viewer", () => {
  it("fits by default and centres a mode", async () => {
    const vz = await fresh();
    expect(vz.scale(picture)).toBe(0.5);
    expect(vz.larger(picture)).toBe(false);
    vz.setMode("full");
    expect(vz.scale(picture)).toBe(1);
    expect(vz.larger(picture)).toBe(true);
    expect(vz.panNow(picture)).toEqual({ x: 0, y: 0 });
  });

  it("steps in and out from the scale shown, and takes a typed one", async () => {
    const vz = await fresh();
    vz.zoomIn(picture);
    expect([vz.mode.value, vz.custom.value]).toEqual(["custom", 0.67]);
    vz.zoomOut(picture);
    vz.zoomOut(picture);
    expect(vz.custom.value).toBe(0.33);
    expect(vz.typed(picture, "3000")).toBe(false);
    expect(vz.typed(picture, "400%")).toBe(true);
    expect(vz.custom.value).toBe(4);
  });

  it("zooms around the pointer and keeps the pan inside the picture", async () => {
    const vz = await fresh();
    vz.setMode("full");
    vz.wheel(picture, -100, { x: 400, y: 0 });
    expect(vz.custom.value).toBeCloseTo(1.2);
    expect(vz.panNow(picture).x).toBeCloseTo(400 - 400 * 1.2);
    vz.panBy(picture, { x: -10_000, y: 10_000 });
    expect(vz.panNow(picture)).toEqual({ x: -700, y: 200 });
  });

  it("goes to 100% at the point of a double-click and back to Fit", async () => {
    const vz = await fresh();
    vz.toggleFull(picture, { x: 200, y: 100 });
    expect(vz.mode.value).toBe("full");
    expect(vz.panNow(picture)).toEqual({ x: -200, y: -100 });
    vz.toggleFull(picture, { x: 0, y: 0 });
    expect(vz.mode.value).toBe("fit");
  });

  it("keeps Fit, Fill and 100% for the next file, and turns a custom zoom back into Fit", async () => {
    const vz = await fresh();
    vz.setMode("fill");
    vz.nextFile();
    expect(vz.mode.value).toBe("fill");
    vz.zoomIn(picture);
    vz.nextFile();
    expect(vz.mode.value).toBe("fit");
  });

  it("centres the view on a point the navigator gives", async () => {
    const vz = await fresh();
    vz.setMode("full");
    vz.centreOn(picture, { x: 0, y: 0 });
    expect(vz.panNow(picture)).toEqual({ x: 500, y: 100 });
  });
});
