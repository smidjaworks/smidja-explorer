// The speed and the time left of a download (board 9, Q5).

import { describe, expect, it } from "vitest";
import { bytesPerSecond, secondsLeft, WINDOW_MS, withSample } from "./downloadrate";

describe("the speed of a download", () => {
  it("is unknown until two samples a second apart, then bytes a second and the time left", () => {
    let s = withSample([], { done: 0, atMs: 0 });
    expect(bytesPerSecond(s)).toBeNull();
    s = withSample(s, { done: 24, atMs: 1000 });
    expect(bytesPerSecond(s)).toBe(24);
    expect(secondsLeft(s, 100)).toBe(4);
  });

  it("looks back only over the window, and starts again when the bytes go back", () => {
    let s = withSample([], { done: 0, atMs: 0 });
    s = withSample(s, { done: 10, atMs: 1000 });
    s = withSample(s, { done: 100, atMs: WINDOW_MS + 500 });
    expect(s.map((x) => x.done)).toEqual([10, 100]);
    expect(withSample(s, { done: 5, atMs: WINDOW_MS + 600 })).toEqual([{ done: 5, atMs: WINDOW_MS + 600 }]);
    expect(
      secondsLeft(
        [
          { done: 5, atMs: 0 },
          { done: 5, atMs: 2000 },
        ],
        10,
      ),
    ).toBeNull();
  });
});
