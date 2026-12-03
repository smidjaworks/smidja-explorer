// What floats: with its layer, a press outside closes it and goes no
// further; with passThrough (a tag field's list), the press outside reaches
// what it was on, and a press on what holds it leaves it open.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Floating } from "./Floating";

describe("Floating", () => {
  it("closes on a press on its layer, which covers what is under it", () => {
    const onClose = vi.fn<() => void>();
    const { container } = render(
      <Floating at={{ x: 0, y: 0 }} onClose={onClose}>
        <button type="button">Inside</button>
      </Floating>,
    );
    const layer = container.querySelector(".overlay");
    if (!layer) throw new Error("no layer");
    expect(layer.classList.contains("overlay--through")).toBe(false);
    fireEvent.mouseDown(screen.getByRole("button", { name: "Inside" }));
    expect(onClose).not.toHaveBeenCalled();
    fireEvent.mouseDown(layer);
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("is as wide as asked, what it holds filling it, or as wide as what it holds", () => {
    const { container, rerender } = render(
      <Floating at={{ x: 10, y: 20 }} width={320} onClose={() => undefined} passThrough>
        <div>List</div>
      </Floating>,
    );
    const box = container.querySelector<HTMLElement>(".overlay__box");
    expect(box?.style.width).toBe("320px");
    expect(box?.classList.contains("overlay__box--fill")).toBe(true);
    rerender(
      <Floating at={{ x: 10, y: 20 }} onClose={() => undefined} passThrough>
        <div>List</div>
      </Floating>,
    );
    expect(box?.style.width).toBe("");
    expect(box?.classList.contains("overlay__box--fill")).toBe(false);
  });

  it("with passThrough, lets a press outside through and closes, but not for one on what holds it", () => {
    const onClose = vi.fn<() => void>();
    const pressed = vi.fn<() => void>();
    render(
      <div>
        <button type="button" onMouseDown={pressed}>
          Below
        </button>
        <span>
          <input aria-label="Field" />
          <Floating at={{ x: 0, y: 0 }} onClose={onClose} passThrough>
            <button type="button">Inside</button>
          </Floating>
        </span>
      </div>,
    );
    fireEvent.mouseDown(screen.getByRole("button", { name: "Inside" }));
    fireEvent.mouseDown(screen.getByRole("textbox", { name: "Field" }));
    expect(onClose).not.toHaveBeenCalled();
    fireEvent.mouseDown(screen.getByRole("button", { name: "Below" }));
    expect(pressed).toHaveBeenCalledOnce();
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("keeps the keys pressed in it from the window, with passThrough too", () => {
    const heard = vi.fn<(event: KeyboardEvent) => void>();
    window.addEventListener("keydown", heard);
    render(
      <Floating at={{ x: 0, y: 0 }} onClose={() => undefined} passThrough>
        <button type="button">Inside</button>
      </Floating>,
    );
    fireEvent.keyDown(screen.getByRole("button", { name: "Inside" }), { key: "Delete" });
    window.removeEventListener("keydown", heard);
    expect(heard).not.toHaveBeenCalled();
  });
});
