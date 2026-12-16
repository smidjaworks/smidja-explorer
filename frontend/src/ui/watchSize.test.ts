// What measures an element now and as it resizes, and stops.

import { expect, it, vi } from "vitest";
import { watchSize } from "./watchSize";

it("measures now, again on a resize, and no more once stopped", () => {
  let resized: () => void = () => undefined;
  const disconnect = vi.fn();
  vi.stubGlobal(
    "ResizeObserver",
    class {
      constructor(changed: () => void) {
        resized = changed;
      }
      observe = vi.fn();
      disconnect = disconnect;
    },
  );
  const measure = vi.fn();
  const stop = watchSize(document.body, measure);
  expect(measure).toHaveBeenCalledOnce();
  resized();
  expect(measure).toHaveBeenCalledTimes(2);
  stop();
  expect(disconnect).toHaveBeenCalledOnce();
  vi.unstubAllGlobals();
});

it("measures once where sizes cannot be watched", () => {
  vi.stubGlobal("ResizeObserver", undefined);
  const measure = vi.fn();
  watchSize(document.body, measure)();
  expect(measure).toHaveBeenCalledOnce();
  vi.unstubAllGlobals();
});
