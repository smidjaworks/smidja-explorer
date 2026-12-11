import { render } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { LayoutMap, layoutInk } from "./LayoutMap";

describe("LayoutMap", () => {
  it("draws a cell per value, square by default", () => {
    const { getByRole } = render(<LayoutMap cells={[0, 0.5, 1, 2]} aria-label="The layout of a.png" />);
    const grid = getByRole("img", { name: "The layout of a.png" });
    expect(grid.querySelectorAll(".ap-layoutmap__cell")).toHaveLength(4);
    expect(grid.style.gridTemplateColumns).toBe("repeat(2, minmax(0, 1fr))");
    expect(grid.style.width).toBe("96px");
    expect(grid.style.height).toBe("96px");
  });

  it("inks a cell darker for more edge, held between none and all", () => {
    expect(layoutInk(0.5)).toBe("color-mix(in srgb, var(--text) 50%, var(--panel))");
    expect(layoutInk(2)).toContain(" 100%");
    expect(layoutInk(-1)).toContain(" 0%");
  });

  it("outlines the cells marked and says its caption", () => {
    const { container, getByText } = render(
      <LayoutMap cells={[0, 0, 0, 0]} marked={[2]} caption="sketch.png" aria-label="The sketch" />,
    );
    const marked = container.querySelectorAll(".is-marked");
    expect(marked).toHaveLength(1);
    expect(container.querySelectorAll(".ap-layoutmap__cell")[2]).toBe(marked[0]);
    expect(getByText("sketch.png").tagName).toBe("FIGCAPTION");
  });
});
