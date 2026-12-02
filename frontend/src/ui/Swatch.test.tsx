import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { darkOn, Swatch } from "./Swatch";

describe("Swatch", () => {
  it("shows its colour, its code and its share, and is no button without a press", () => {
    const { container } = render(<Swatch color="#b3402a" label="#b3402a" share="34%" />);
    const square = container.querySelector<HTMLElement>(".ap-swatch__colour");
    expect(square?.style.background).toContain("#b3402a");
    expect(container.querySelector(".ap-swatch__label")?.textContent).toBe("#b3402a");
    expect(container.querySelector(".ap-swatch__share")?.textContent).toBe("34%");
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("without a colour is the dashed empty square", () => {
    const { container } = render(<Swatch aria-label="No colour" />);
    expect(container.querySelector(".ap-swatch__colour.is-none")).not.toBeNull();
    expect(screen.getByRole("img", { name: "No colour" })).toBeTruthy();
  });

  it("with a press is a button; picked, a toggle with a check", () => {
    const pressed = vi.fn<() => void>();
    const { container, rerender } = render(<Swatch color="#c62828" size="lg" aria-label="#c62828" onClick={pressed} />);
    fireEvent.click(screen.getByRole("button", { name: "#c62828" }));
    expect(pressed).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("button").getAttribute("aria-pressed")).toBeNull();
    rerender(<Swatch color="#c62828" size="lg" aria-label="#c62828" onClick={pressed} selected />);
    expect(screen.getByRole("button").getAttribute("aria-pressed")).toBe("true");
    expect(container.querySelector(".ap-swatch__colour svg")).not.toBeNull();
  });

  it("hands on a right click and the keys pressed on it", () => {
    const menu = vi.fn<(e: MouseEvent) => void>();
    const key = vi.fn<(e: KeyboardEvent) => void>();
    render(<Swatch color="#2f6fb5" label="#2f6fb5" onClick={() => undefined} onContextMenu={menu} onKeyDown={key} />);
    fireEvent.contextMenu(screen.getByRole("button"));
    fireEvent.keyDown(screen.getByRole("button"), { key: "c", ctrlKey: true });
    expect(menu).toHaveBeenCalledTimes(1);
    expect(key).toHaveBeenCalledTimes(1);
  });

  it("puts the check in the colour that reads on it", () => {
    expect(darkOn("#ffffff")).toBe(true);
    expect(darkOn("#f2c230")).toBe(true);
    expect(darkOn("#151515")).toBe(false);
    expect(darkOn("#1f355f")).toBe(false);
  });
});
