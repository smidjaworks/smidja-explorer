// poll: asks at once and then every so often, stops after the last answer
// or when stopped, and skips or hands on a failed ask.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { poll } from "./poll";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

describe("poll", () => {
  it("asks at once and every so often until an answer is the last", async () => {
    let n = 0;
    const read = vi.fn(() => Promise.resolve(++n));
    const taken: number[] = [];
    poll(read, (a) => taken.push(a), { every: 100, last: (a) => a === 3 });
    await vi.advanceTimersByTimeAsync(0);
    expect(taken).toEqual([1]);
    await vi.advanceTimersByTimeAsync(500);
    expect(taken).toEqual([1, 2, 3]);
    expect(read).toHaveBeenCalledTimes(3);
  });

  it("waits for the first ask when told, and stops when stopped", async () => {
    const read = vi.fn(() => Promise.resolve(1));
    const stop = poll(read, () => undefined, { every: 100, now: false });
    await vi.advanceTimersByTimeAsync(50);
    expect(read).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(100);
    expect(read).toHaveBeenCalledOnce();
    stop();
    await vi.advanceTimersByTimeAsync(500);
    expect(read).toHaveBeenCalledOnce();
  });

  it("skips a failed ask, or hands it on", async () => {
    const take = vi.fn();
    const fail = vi.fn();
    const stop = poll(() => Promise.reject(new Error("away")), take, { every: 100, fail });
    await vi.advanceTimersByTimeAsync(150);
    expect(take).not.toHaveBeenCalled();
    expect(fail).toHaveBeenCalledTimes(2);
    stop();
  });
});
