import { fireEvent, render, screen } from "@testing-library/preact";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import { useControlled } from "./controlled";

export interface CounterProps {
  value?: number;
  onChange?: (value: number) => void;
}

/** A button that counts its presses, kept by the parent when it gives a value. */
function Counter({ value, onChange }: CounterProps): JSX.Element {
  const [now, set] = useControlled<number>(value, 0, onChange);
  return (
    <button type="button" onClick={() => set(now + 1)}>
      {String(now)}
    </button>
  );
}

describe("useControlled", () => {
  it("keeps its own value from the start when the parent gives none, and tells onChange", () => {
    const change = vi.fn<(value: number) => void>();
    render(<Counter onChange={change} />);
    fireEvent.click(screen.getByRole("button"));
    fireEvent.click(screen.getByRole("button"));
    expect(screen.getByRole("button").textContent).toBe("2");
    expect(change).toHaveBeenLastCalledWith(2);
  });

  it("shows the parent's value and only asks for a change", () => {
    const change = vi.fn<(value: number) => void>();
    const { rerender } = render(<Counter value={5} onChange={change} />);
    fireEvent.click(screen.getByRole("button"));
    expect(change).toHaveBeenCalledWith(6);
    expect(screen.getByRole("button").textContent).toBe("5");
    rerender(<Counter value={6} onChange={change} />);
    expect(screen.getByRole("button").textContent).toBe("6");
  });
});
