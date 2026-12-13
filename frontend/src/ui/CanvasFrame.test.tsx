import { render } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { CanvasFrame } from "./CanvasFrame";

describe("CanvasFrame", () => {
  it("draws its content at the height given, 320 by default, with the extension's name in its corner", () => {
    const { container, rerender } = render(
      <CanvasFrame from="Gesture timer">
        <p>the component</p>
      </CanvasFrame>,
    );
    const frame = container.querySelector<HTMLElement>(".ap-canvas");
    expect(frame?.style.height).toBe("320px");
    expect(container.querySelector(".ap-canvas__content")?.textContent).toBe("the component");
    expect(container.querySelector(".ap-canvas__from")?.textContent).toBe("Gesture timer");
    expect(container.querySelector(".ap-canvas__hint, .ap-canvas__limit")).toBeNull();
    rerender(<CanvasFrame height={720} />);
    expect(container.querySelector<HTMLElement>(".ap-canvas")?.style.height).toBe("720px");
    expect(container.querySelector(".ap-canvas__from")).toBeNull();
  });

  it("rings while the focus is inside and says how to give it back, only then", () => {
    const { container, rerender } = render(<CanvasFrame escapeHint="Esc gives the focus back" />);
    expect(container.querySelector(".ap-canvas__hint")).toBeNull();
    rerender(<CanvasFrame focused hovered escapeHint="Esc gives the focus back" />);
    expect(container.querySelector(".ap-canvas")?.className).toBe("ap-canvas is-focus is-hover");
    expect(container.querySelector(".ap-canvas__hint")?.textContent).toBe("Esc gives the focus back");
  });

  it("draws the warn line at its foot when the component asked past the place's limit", () => {
    const { container } = render(<CanvasFrame resizing />);
    expect(container.querySelector(".ap-canvas__limit")).not.toBeNull();
  });
});
