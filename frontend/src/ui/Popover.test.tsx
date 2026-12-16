// What floats holds the keys: the keys of the browser and the viewer, which
// listen on the window, must not act under it.

import { act, fireEvent, render, screen, waitFor } from "@testing-library/preact";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import { Popover } from "./Popover";

describe("Popover", () => {
  it("keeps the keys pressed in it from the window", () => {
    const heard = vi.fn<(event: KeyboardEvent) => void>();
    window.addEventListener("keydown", heard);
    render(
      <Popover at={{ x: 0, y: 0 }} onClose={() => undefined}>
        <button type="button">Inside</button>
      </Popover>,
    );
    fireEvent.keyDown(screen.getByRole("button", { name: "Inside" }), { key: "Delete" });
    window.removeEventListener("keydown", heard);
    expect(heard).not.toHaveBeenCalled();
  });

  it("has a title, a close button and a footer, and is named by its title", () => {
    const onClose = vi.fn<() => void>();
    render(
      <Popover title="Applies to" closeLabel="Close" onClose={onClose} footer={<button type="button">Save</button>}>
        <p>Pictures</p>
      </Popover>,
    );
    const dialog = screen.getByRole("dialog", { name: "Applies to" });
    expect(dialog.querySelector(".ap-popover__foot")?.textContent).toBe("Save");
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("keeps the focus when the control that has it turns off, so Escape still closes it", async () => {
    const onClose = vi.fn<() => void>();
    const popover = (cleared: boolean): JSX.Element => (
      <Popover title="Colours" closeLabel="Close" at={{ x: 0, y: 0 }} onClose={onClose}>
        <button type="button" disabled={cleared}>
          Clear
        </button>
      </Popover>
    );
    const { rerender } = render(popover(false));
    screen.getByRole("button", { name: "Clear" }).focus();
    rerender(popover(true));
    await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("button", { name: "Close" })));
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "Escape" });
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("closes on Escape and on a press outside, floating or in place", () => {
    const onClose = vi.fn<() => void>();
    const { unmount } = render(
      <Popover aria-label="Facts" at={{ x: 10, y: 10 }} onClose={onClose}>
        <p>Facts</p>
      </Popover>,
    );
    fireEvent.keyDown(screen.getByRole("dialog", { name: "Facts" }), { key: "Escape" });
    const overlay = document.querySelector(".overlay");
    if (!overlay) throw new Error("no overlay");
    fireEvent.mouseDown(overlay);
    expect(onClose).toHaveBeenCalledTimes(2);
    unmount();
    render(
      <div>
        <button type="button">Elsewhere</button>
        <Popover aria-label="Facts" onClose={onClose}>
          <p>Facts</p>
        </Popover>
      </div>,
    );
    fireEvent.mouseDown(screen.getByText("Facts"));
    expect(onClose).toHaveBeenCalledTimes(2);
    fireEvent.mouseDown(screen.getByRole("button", { name: "Elsewhere" }));
    expect(onClose).toHaveBeenCalledTimes(3);
  });

  it("closes on a right click outside, floating or in place, and lets the right click go on", () => {
    const onClose = vi.fn<() => void>();
    const { unmount } = render(
      <Popover aria-label="Facts" at={{ x: 10, y: 10 }} onClose={onClose}>
        <p>Facts</p>
      </Popover>,
    );
    const overlay = document.querySelector(".overlay");
    if (!overlay) throw new Error("no overlay");
    fireEvent.contextMenu(overlay);
    expect(onClose).toHaveBeenCalledTimes(1);
    unmount();
    const menu = vi.fn<(e: MouseEvent) => void>();
    render(
      <div>
        <button type="button" onContextMenu={menu}>
          Elsewhere
        </button>
        <Popover aria-label="Facts" onClose={onClose}>
          <p>Facts</p>
        </Popover>
      </div>,
    );
    fireEvent.contextMenu(screen.getByText("Facts"));
    expect(onClose).toHaveBeenCalledTimes(1);
    fireEvent.contextMenu(screen.getByRole("button", { name: "Elsewhere" }));
    expect(onClose).toHaveBeenCalledTimes(2);
    expect(menu).toHaveBeenCalledOnce();
  });

  it("takes the focus when asked and gives it back when it goes", () => {
    render(<button type="button">Open</button>);
    const opener = screen.getByRole("button", { name: "Open" });
    opener.focus();
    const pop = render(
      <Popover autoFocus title="Rename" onClose={() => undefined}>
        <input aria-label="Name" />
      </Popover>,
    );
    expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "Name" }));
    act(() => pop.unmount());
    expect(document.activeElement).toBe(opener);
  });

  it("is as wide as asked", () => {
    render(
      <Popover aria-label="Facts" width={320} onClose={() => undefined}>
        <p>Facts</p>
      </Popover>,
    );
    expect(screen.getByRole("dialog").style.width).toBe("320px");
  });
});

describe("Floating", () => {
  it("moves what floats back on screen when it grows", () => {
    let grown: () => void = () => undefined;
    class Watch {
      constructor(on: () => void) {
        grown = on;
      }
      observe(): void {}
      disconnect(): void {}
    }
    vi.stubGlobal("ResizeObserver", Watch);
    let height = 40;
    const rect = vi
      .spyOn(HTMLElement.prototype, "getBoundingClientRect")
      .mockImplementation(() => new DOMRect(0, 0, 100, height));
    render(
      <Popover aria-label="Found" at={{ x: 10, y: window.innerHeight - 60 }} onClose={() => undefined}>
        <p>Found</p>
      </Popover>,
    );
    const box = (): HTMLElement | null => screen.getByRole("dialog", { name: "Found" }).closest(".overlay__box");
    expect(box()?.style.top).toBe(`${window.innerHeight - 60}px`);
    height = 200;
    act(() => grown());
    expect(Number.parseFloat(box()?.style.top ?? "0")).toBeLessThanOrEqual(window.innerHeight - 200);
    rect.mockRestore();
    vi.unstubAllGlobals();
  });
});
