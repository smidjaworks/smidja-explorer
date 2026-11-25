import { act, fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Menu, type MenuEntry } from "./Menu";

type Command = "open" | "copy" | "delete";
const ITEMS: readonly MenuEntry<Command>[] = [
  { value: "open", label: "Open" },
  { value: "copy", label: "Copy", active: true },
  "-",
  { value: "delete", label: "Delete", danger: true },
];

const item = (name: string): HTMLElement => screen.getByRole("menuitem", { name });

describe("Menu", () => {
  it("calls onSelect with the value of the clicked item", () => {
    const onSelect = vi.fn<(value: Command) => void>();
    render(<Menu items={ITEMS} onSelect={onSelect} />);
    fireEvent.click(item("Delete"));
    expect(onSelect.mock.calls).toEqual([["delete"]]);
  });

  it("starts on the active item, moves with the arrows and closes on Escape", () => {
    const onClose = vi.fn<() => void>();
    render(<Menu autoFocus items={ITEMS} onClose={onClose} />);
    expect(document.activeElement).toBe(item("Copy"));
    fireEvent.keyDown(item("Copy"), { key: "ArrowDown" });
    expect(document.activeElement).toBe(item("Delete"));
    fireEvent.keyDown(item("Delete"), { key: "Escape" });
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("gives the focus back to what had it when it goes", () => {
    const view = render(<button type="button">More</button>);
    const opener = screen.getByRole("button", { name: "More" });
    opener.focus();
    const menu = render(<Menu autoFocus items={ITEMS} />);
    expect(document.activeElement).toBe(item("Copy"));
    act(() => menu.unmount()); // Preact runs the cleanups when its effects are flushed
    expect(document.activeElement).toBe(opener);
    view.unmount();
  });

  it("leaves the focus where something else put it", () => {
    render(
      <>
        <button type="button">More</button>
        <button type="button">Elsewhere</button>
      </>,
    );
    screen.getByRole("button", { name: "More" }).focus();
    const menu = render(<Menu autoFocus items={ITEMS} />);
    const elsewhere = screen.getByRole("button", { name: "Elsewhere" });
    elsewhere.focus();
    act(() => menu.unmount()); // Preact runs the cleanups when its effects are flushed
    expect(document.activeElement).toBe(elsewhere);
  });

  it("keeps the keys pressed on its items from the window, and Escape without onClose goes on", () => {
    const heard = vi.fn<(event: KeyboardEvent) => void>();
    window.addEventListener("keydown", heard);
    const view = render(<Menu items={ITEMS} />);
    fireEvent.keyDown(item("Copy"), { key: "Delete" });
    fireEvent.keyDown(item("Copy"), { key: "g" });
    expect(heard).not.toHaveBeenCalled();
    fireEvent.keyDown(item("Copy"), { key: "Escape" });
    expect(heard).toHaveBeenCalledOnce();
    view.unmount();
    render(<Menu items={ITEMS} onClose={() => undefined} />);
    fireEvent.keyDown(item("Copy"), { key: "Escape" });
    window.removeEventListener("keydown", heard);
    expect(heard).toHaveBeenCalledOnce();
  });
});
