import { render, screen } from "@testing-library/preact";
import type { JSX } from "preact";
import { act } from "preact/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import tokens from "./tokens.json";
import { useWaited, WAIT_SLOW_MS } from "./wait";

interface ProbeProps {
  on: boolean;
}

/** Says whether the wait has passed. */
function Probe({ on }: ProbeProps): JSX.Element {
  return <span data-testid="probe">{useWaited(on) ? "waited" : "quiet"}</span>;
}

describe("useWaited", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("is the wait-slow token", () => {
    const token = tokens.motion.tokens.find((t) => t.name === "wait-slow");
    expect(token?.value).toBe(`${WAIT_SLOW_MS}ms`);
  });

  it("says nothing for a read faster than the wait, and that it waits past it", () => {
    const { rerender } = render(<Probe on />);
    act(() => void vi.advanceTimersByTime(WAIT_SLOW_MS - 1));
    expect(screen.getByTestId("probe").textContent).toBe("quiet");
    act(() => void vi.advanceTimersByTime(1));
    expect(screen.getByTestId("probe").textContent).toBe("waited");
    rerender(<Probe on={false} />);
    expect(screen.getByTestId("probe").textContent).toBe("quiet");
  });
});
