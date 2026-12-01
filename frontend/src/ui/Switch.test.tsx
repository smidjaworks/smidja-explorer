// A switch is controlled: a click asks for the other state, and the parent sets it.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Switch } from "./Switch";

describe("Switch", () => {
  it("says its state and asks for the other one on a click", () => {
    const onChange = vi.fn<(checked: boolean) => void>();
    render(<Switch checked={false} label="Show hidden files" onChange={onChange} />);
    const box = screen.getByRole("switch", { name: "Show hidden files" });
    expect(box.getAttribute("aria-checked")).toBe("false");
    fireEvent.click(box);
    expect(onChange).toHaveBeenCalledWith(true);
  });

  it("is named by aria-label without a label, and does nothing while disabled", () => {
    const onChange = vi.fn<(checked: boolean) => void>();
    render(<Switch checked aria-label="Watch" disabled onChange={onChange} />);
    const box = screen.getByRole("switch", { name: "Watch" });
    expect(box.getAttribute("aria-checked")).toBe("true");
    fireEvent.click(box);
    expect(onChange).not.toHaveBeenCalled();
  });
});
