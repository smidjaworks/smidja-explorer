import { render, screen } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { DragHint } from "./DragHint";

describe("DragHint", () => {
  it("says what the drop does and, under it, how to change it, by the pointer", () => {
    render(<DragHint what="Tag 14 files Yae Miko" how="Ctrl+Z undoes it" at={{ x: 100, y: 40 }} />);
    const label = screen.getByRole("status");
    expect(label.classList.contains("ap-draghint--at")).toBe(true);
    expect(label.style.left).toBe("116px");
    expect(label.style.top).toBe("56px");
    expect(label.querySelector(".ap-draghint__what")?.textContent).toBe("Tag 14 files Yae Miko");
    expect(label.querySelector(".ap-draghint__how")?.textContent).toBe("Ctrl+Z undoes it");
  });

  it("is drawn in place without a point, and without the second line when there is nothing to say", () => {
    render(<DragHint what="These files are not in the library" how="" />);
    const label = screen.getByRole("status");
    expect(label.classList.contains("ap-draghint--at")).toBe(false);
    expect(label.getAttribute("style")).toBeNull();
    expect(label.querySelector(".ap-draghint__how")).toBeNull();
  });
});
