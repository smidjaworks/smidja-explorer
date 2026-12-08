import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { GridTile } from "./GridTile";
import { Strip, stripStep } from "./Strip";

const NAMES = ["a.jpg", "b.jpg", "c.jpg"] as const;

/** A strip of three, the second shown. */
function drawn(onShow: (name: string) => void): void {
  render(
    <Strip
      items={NAMES}
      itemKey={(n) => n}
      itemName={(n) => n}
      isCurrent={(n) => n === "b.jpg"}
      renderTile={(n, current) => <GridTile height={56} title={n} state={current ? "selected" : "default"} />}
      onShow={onShow}
      aria-label="The folder"
    />,
  );
}

describe("Strip", () => {
  it("draws one button per tile, named by its file, the one shown current and selected", () => {
    drawn(vi.fn<(name: string) => void>());
    expect(screen.getByRole("group", { name: "The folder" })).toBeTruthy();
    const shown = screen.getByRole("button", { name: "b.jpg" });
    expect(shown.getAttribute("aria-current")).toBe("true");
    expect(shown.querySelector(".ap-tile--selected")).not.toBeNull();
    expect(screen.getByRole("button", { name: "a.jpg" }).getAttribute("aria-current")).toBe("false");
  });

  it("shows a tile on a click, and the next or the one before with Right and Left, the focus going along", () => {
    const onShow = vi.fn<(name: string) => void>();
    drawn(onShow);
    fireEvent.click(screen.getByRole("button", { name: "c.jpg" }));
    expect(onShow).toHaveBeenLastCalledWith("c.jpg");
    const shown = screen.getByRole("button", { name: "b.jpg" });
    fireEvent.keyDown(shown, { key: "ArrowLeft" });
    expect(onShow).toHaveBeenLastCalledWith("a.jpg");
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "a.jpg" }));
  });

  it("goes no further than its ends, and leaves other keys alone", () => {
    expect(stripStep("ArrowLeft", 0, 3)).toBe(-1);
    expect(stripStep("ArrowRight", 2, 3)).toBe(-1);
    expect(stripStep("ArrowRight", 1, 3)).toBe(2);
    expect(stripStep("Enter", 1, 3)).toBe(-1);
  });
});
