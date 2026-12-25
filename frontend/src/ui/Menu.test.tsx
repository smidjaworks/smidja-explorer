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

  it("names an item by its label alone, its key said as its description", () => {
    render(<Menu items={[{ value: "open", label: "Queue", hint: "Ctrl+J" }]} />);
    const queue = item("Queue");
    expect(queue.getAttribute("aria-description")).toBe("Ctrl+J");
    expect(queue.querySelector("kbd")?.getAttribute("aria-hidden")).toBe("true");
  });

  it("draws a greyed item's reason as muted words, never as a key", () => {
    render(
      <Menu items={[{ value: "open", label: "Compare", reason: "Pick 2 to 4 files", hint: "C", disabled: true }]} />,
    );
    const compare = item("Compare");
    expect(compare.getAttribute("aria-description")).toBe("Pick 2 to 4 files");
    expect(compare.querySelector("kbd")).toBeNull();
    expect(compare.querySelector(".ap-menu__reason")?.textContent).toBe("Pick 2 to 4 files");
  });

  it("gives an item its tooltip", () => {
    render(<Menu items={[{ value: "rim", label: "rim light", title: "A thin bright outline." }]} />);
    expect(item("rim light").getAttribute("title")).toBe("A thin bright outline.");
  });

  it("draws an item's colour as a swatch before its label", () => {
    const { container } = render(<Menu items={[{ value: "copy", label: "#b3402a", swatch: "#b3402a" }]} />);
    expect(item("#b3402a").querySelector(".ap-swatch__colour")).not.toBeNull();
    expect(container.querySelector(".ap-swatch__label")?.textContent).toBe("#b3402a");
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

  it("goes to the first and last items with Home and End, and closes on Tab", () => {
    const onClose = vi.fn<() => void>();
    render(<Menu autoFocus items={ITEMS} onClose={onClose} />);
    fireEvent.keyDown(item("Copy"), { key: "End" });
    expect(document.activeElement).toBe(item("Delete"));
    fireEvent.keyDown(item("Delete"), { key: "Home" });
    expect(document.activeElement).toBe(item("Open"));
    fireEvent.keyDown(item("Open"), { key: "Tab" });
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("says a choice among values as menuitemradio with aria-checked, starts on the current one, and arrows reach it", () => {
    const sizes: readonly MenuEntry<string>[] = [
      { value: "s", label: "Small", checked: false },
      { value: "m", label: "Medium", checked: true },
      { value: "l", label: "Large", checked: false },
    ];
    render(<Menu autoFocus items={sizes} />);
    const medium = screen.getByRole("menuitemradio", { name: "Medium" });
    expect(medium.getAttribute("aria-checked")).toBe("true");
    expect(medium.classList.contains("is-active")).toBe(true);
    expect(screen.getByRole("menuitemradio", { name: "Small" }).getAttribute("aria-checked")).toBe("false");
    expect(document.activeElement).toBe(medium);
    fireEvent.keyDown(medium, { key: "ArrowDown" });
    expect(document.activeElement).toBe(screen.getByRole("menuitemradio", { name: "Large" }));
  });

  it("says an on/off item as menuitemcheckbox, and a command as menuitem without aria-checked", () => {
    render(
      <Menu
        items={[
          { value: "open", label: "Open", active: true },
          { value: "pin", label: "Show first", checked: true, toggle: true },
        ]}
      />,
    );
    expect(screen.getByRole("menuitemcheckbox", { name: "Show first" }).getAttribute("aria-checked")).toBe("true");
    expect(item("Open").hasAttribute("aria-checked")).toBe(false);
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

  describe("with a submenu", () => {
    type Pick = "open" | "coat" | "armor" | "new" | "rename";
    const NESTED: readonly MenuEntry<Pick>[] = [
      { value: "open", label: "Open" },
      {
        label: "Add to a collection",
        items: [
          { value: "coat", label: "Coat project" },
          { value: "armor", label: "Armor sheets" },
          "-",
          { value: "new", label: "New collection" },
        ],
      },
      { value: "rename", label: "Rename" },
    ];
    const parent = (): HTMLElement => item("Add to a collection");
    const submenu = (): HTMLElement | null => screen.queryByRole("menu", { name: "Add to a collection" });

    it("marks the item that opens it, with a chevron, and draws nothing until it opens", () => {
      render(<Menu items={NESTED} aria-label="File" />);
      expect(parent().getAttribute("aria-haspopup")).toBe("menu");
      expect(parent().getAttribute("aria-expanded")).toBe("false");
      expect(parent().querySelector("svg")).not.toBeNull();
      expect(submenu()).toBeNull();
      expect(screen.getByRole("menu", { name: "File" }).querySelectorAll('[role="none"]').length).toBe(1);
    });

    it("opens on hover without taking the focus, and closes when another item is hovered", () => {
      render(<Menu items={NESTED} />);
      item("Open").focus();
      fireEvent.mouseEnter(parent());
      expect(submenu()).not.toBeNull();
      expect(parent().getAttribute("aria-expanded")).toBe("true");
      expect(document.activeElement).toBe(item("Open"));
      fireEvent.mouseEnter(item("Rename"));
      expect(submenu()).toBeNull();
    });

    it("opens on ArrowRight and Enter with the focus in it; ArrowLeft and Escape close it and give the focus back", () => {
      const onClose = vi.fn<() => void>();
      render(<Menu items={NESTED} onClose={onClose} />);
      parent().focus();
      fireEvent.keyDown(parent(), { key: "ArrowRight" });
      expect(document.activeElement).toBe(item("Coat project"));
      fireEvent.keyDown(item("Coat project"), { key: "ArrowDown" });
      expect(document.activeElement).toBe(item("Armor sheets"));
      fireEvent.keyDown(item("Armor sheets"), { key: "ArrowLeft" });
      expect(submenu()).toBeNull();
      expect(document.activeElement).toBe(parent());
      fireEvent.keyDown(parent(), { key: "Enter" });
      expect(document.activeElement).toBe(item("Coat project"));
      fireEvent.keyDown(item("Coat project"), { key: "Escape" });
      expect(submenu()).toBeNull();
      expect(document.activeElement).toBe(parent());
      expect(onClose).not.toHaveBeenCalled();
    });

    it("opens on Space with the focus in it", () => {
      render(<Menu items={NESTED} />);
      parent().focus();
      fireEvent.keyDown(parent(), { key: " " });
      expect(document.activeElement).toBe(item("Coat project"));
    });

    it("moves the focus into a submenu opened by hover when Right is pressed", () => {
      render(<Menu items={NESTED} />);
      parent().focus();
      fireEvent.mouseEnter(parent());
      fireEvent.keyDown(parent(), { key: "ArrowRight" });
      expect(document.activeElement).toBe(item("Coat project"));
    });

    it("keeps the arrows of the menu to its own items while the submenu is open", () => {
      render(<Menu items={NESTED} />);
      fireEvent.mouseEnter(parent());
      parent().focus();
      fireEvent.keyDown(parent(), { key: "ArrowDown" });
      expect(document.activeElement).toBe(item("Rename"));
    });

    it("hands what is chosen in it to the menu's onSelect", () => {
      const onSelect = vi.fn<(value: Pick) => void>();
      render(<Menu items={NESTED} onSelect={onSelect} />);
      fireEvent.click(parent());
      expect(document.activeElement).toBe(item("Coat project"));
      fireEvent.click(item("Armor sheets"));
      expect(onSelect.mock.calls).toEqual([["armor"]]);
    });

    it("opens to the left when the right has no room", () => {
      const rect = vi
        .spyOn(HTMLElement.prototype, "getBoundingClientRect")
        .mockReturnValue(new DOMRect(window.innerWidth - 100, 0, 240, 120));
      render(<Menu items={NESTED} />);
      fireEvent.mouseEnter(parent());
      expect(submenu()?.className).toBe("ap-menu ap-menu--sub is-flipped");
      rect.mockRestore();
    });

    it("moves up until its foot is in the window", () => {
      const rect = vi
        .spyOn(HTMLElement.prototype, "getBoundingClientRect")
        .mockReturnValue(new DOMRect(0, window.innerHeight - 50, 240, 120));
      render(<Menu items={NESTED} />);
      fireEvent.mouseEnter(parent());
      expect(submenu()?.style.marginTop).toBe("-78px"); // 70 px past the foot, and the margin of 8
      rect.mockRestore();
    });

    it("opens to the right when it fits", () => {
      render(<Menu items={NESTED} />);
      fireEvent.mouseEnter(parent());
      expect(submenu()?.className).toBe("ap-menu ap-menu--sub");
    });

    it("opens nothing from a disabled item", () => {
      render(<Menu items={[{ label: "Add to a collection", disabled: true, items: NESTED.slice(0, 1) }]} />);
      fireEvent.click(parent());
      fireEvent.mouseEnter(parent());
      expect(submenu()).toBeNull();
    });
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
