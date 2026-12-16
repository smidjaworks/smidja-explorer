// The likeness Tighter and Looser move: a step at a time, held at the
// bounds, the groups read again only after a step that worked.

import { describe, expect, it, vi } from "vitest";
import { likeness } from "./likeness";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** A likeness at 0.8 within 0.4 and 0.83, and what it called. */
function at80() {
  const step = vi.fn(async () => 0.83);
  const back = vi.fn(async () => 0.8);
  const moved = vi.fn(async () => undefined);
  const alike = likeness({ tighter: step, looser: back, moved });
  alike.took({ tau: 0.8, minTau: 0.4, maxTau: 0.83 });
  return { alike, step, moved };
}

describe("likeness", () => {
  it("moves a step, and stops at the bound", async () => {
    const { alike, step, moved } = at80();
    await alike.tighter();
    expect(alike.tau.value).toBe(0.83);
    expect(alike.atTightest()).toBe(true);
    await alike.tighter();
    expect(step).toHaveBeenCalledOnce();
    await alike.looser();
    expect(moved.mock.calls).toEqual([[true], [false]]);
  });

  it("reads nothing again after a step that failed, and can be pressed again", async () => {
    const { alike, step, moved } = at80();
    step.mockRejectedValueOnce(new Error("disk gone"));
    await alike.tighter();
    expect(moved).not.toHaveBeenCalled();
    expect(alike.moving.value).toBe(false);
    expect(alike.tau.value).toBe(0.8);
  });
});
