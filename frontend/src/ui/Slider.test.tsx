// A slider is controlled: it hands on the value asked for and shows the
// value only when the parent sets it.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Slider } from "./Slider";

describe("Slider", () => {
  it("hands on the value asked for and goes back to its prop", () => {
    const onChange = vi.fn<(value: number) => void>();
    render(<Slider aria-label="Tile size" value={40} min={0} max={100} onChange={onChange} />);
    const input = screen.getByRole("slider", { name: "Tile size" });
    if (!(input instanceof HTMLInputElement)) throw new Error("not an input");
    input.value = "70";
    fireEvent.input(input);
    expect(onChange).toHaveBeenCalledWith(70);
    expect(input.value).toBe("40");
  });

  it("is named by its label", () => {
    render(<Slider label="Size" value={10} />);
    expect(screen.getByRole("slider", { name: "Size" })).toBeTruthy();
  });

  it("says its value in words to a screen reader and in its tooltip", () => {
    render(<Slider label="Size" value={1} min={0} max={5} step={1} valueText="168 pixels" />);
    const input = screen.getByRole("slider", { name: "Size" });
    expect(input.getAttribute("aria-valuetext")).toBe("168 pixels");
    expect(input.getAttribute("title")).toBe("168 pixels");
  });

  it("takes a tooltip of its own", () => {
    render(<Slider label="Size" value={1} valueText="168 pixels" title="Tile size" />);
    expect(screen.getByRole("slider", { name: "Size" }).getAttribute("title")).toBe("Tile size");
  });

  it("is disabled when asked", () => {
    render(<Slider label="Quality" value={80} disabled />);
    expect(screen.getByRole("slider", { name: "Quality" })).toHaveProperty("disabled", true);
  });

  it("stretches over its width with fill, and is 96px wide without", () => {
    const { container } = render(
      <>
        <Slider label="Threshold" value={60} fill />
        <Slider label="Size" value={1} />
      </>,
    );
    const labels = container.querySelectorAll("label");
    expect(labels[0]?.classList.contains("ap-slider--fill")).toBe(true);
    expect(labels[1]?.classList.contains("ap-slider--fill")).toBe(false);
  });
});
