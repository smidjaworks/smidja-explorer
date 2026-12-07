// The screen's device pixel ratio (board 136): followed when the window
// moves to a monitor of another scaling, and lengths put on its pixel grid.

import { afterEach, describe, expect, it, vi } from "vitest";
import { onDevicePixels, screenRatio, watchScreenRatio } from "./screenRatio";

/** A "resolution" query as the browser gives it: it tells its listeners once the ratio is no longer its own. */
class Query {
  readonly listeners = new Set<() => void>();
  constructor(readonly media: string) {}
  addEventListener(_type: string, fn: () => void): void {
    this.listeners.add(fn);
  }
  removeEventListener(_type: string, fn: () => void): void {
    this.listeners.delete(fn);
  }
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("the screen's ratio", () => {
  it("follows the window to a monitor of another scaling, asking again for each new ratio", () => {
    const queries: Query[] = [];
    vi.stubGlobal("devicePixelRatio", 1);
    vi.stubGlobal("matchMedia", (media: string) => {
      const q = new Query(media);
      queries.push(q);
      return q;
    });
    const stop = watchScreenRatio();
    expect(screenRatio.value).toBe(1);
    expect(queries.map((q) => q.media)).toEqual(["(resolution: 1dppx)"]);
    vi.stubGlobal("devicePixelRatio", 1.5);
    for (const fn of queries[0]?.listeners ?? []) fn();
    expect(screenRatio.value).toBe(1.5);
    expect(queries.map((q) => q.media)).toEqual(["(resolution: 1dppx)", "(resolution: 1.5dppx)"]);
    expect(queries[0]?.listeners.size).toBe(0);
    stop();
    expect(queries[1]?.listeners.size).toBe(0);
  });

  it("puts a length on the device's pixel grid", () => {
    expect(onDevicePixels(213, 1.5)).toBeCloseTo(213.3333, 3); // 320 device pixels, not 319.5
    expect(onDevicePixels(213, 1)).toBe(213);
    expect(onDevicePixels(101, 1.25)).toBe(100.8); // 126 device pixels
    expect(onDevicePixels(50, 2)).toBe(50);
    expect(onDevicePixels(7, 0)).toBe(7);
  });
});
