import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { onScreen, SETTLE_MS } from "./onscreen";

vi.mock("./api", () => ({ setVisible: vi.fn(() => Promise.resolve()) }));

describe("onScreen", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("sends the files drawn once the drawing stays the same", () => {
    const send = vi.fn<(ids: readonly number[]) => void>();
    const screen = onScreen(send);
    screen.show([1, 2]);
    vi.advanceTimersByTime(SETTLE_MS - 1);
    screen.show([2, 3]); // scrolled on: the wait starts again
    vi.advanceTimersByTime(SETTLE_MS - 1);
    expect(send).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1);
    expect(send).toHaveBeenCalledTimes(1);
    expect(send).toHaveBeenCalledWith([2, 3]);
  });

  it("sends nothing when the files are those sent last", () => {
    const send = vi.fn<(ids: readonly number[]) => void>();
    const screen = onScreen(send);
    screen.show([4, 5]);
    vi.advanceTimersByTime(SETTLE_MS);
    screen.show([4, 5]);
    vi.advanceTimersByTime(SETTLE_MS);
    expect(send).toHaveBeenCalledTimes(1);
  });

  it("sends an empty list when nothing is drawn any more", () => {
    const send = vi.fn<(ids: readonly number[]) => void>();
    const screen = onScreen(send);
    screen.show([7]);
    vi.advanceTimersByTime(SETTLE_MS);
    screen.show([]);
    vi.advanceTimersByTime(SETTLE_MS);
    expect(send).toHaveBeenLastCalledWith([]);
  });

  it("keeps the order the files are drawn in", () => {
    const send = vi.fn<(ids: readonly number[]) => void>();
    const screen = onScreen(send);
    screen.show([3, 1, 2]);
    vi.advanceTimersByTime(SETTLE_MS);
    screen.show([1, 2, 3]);
    vi.advanceTimersByTime(SETTLE_MS);
    expect(send.mock.calls).toEqual([[[3, 1, 2]], [[1, 2, 3]]]);
  });
});
