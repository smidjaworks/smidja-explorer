import { act, fireEvent, render, screen } from "@testing-library/preact";
import { useState } from "preact/hooks";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import type { MenuEntry } from "./Menu";
import { MenuButton } from "./MenuButton";

type Kind = "general" | "artist" | "character";
const ITEMS: readonly MenuEntry<Kind>[] = [
  { value: "general", label: "General", active: true },
  { value: "artist", label: "Artist" },
  { value: "character", label: "Character" },
];

const trigger = (): HTMLElement => screen.getByRole("button", { name: /Kind/ });

describe("MenuButton", () => {
  it("opens its menu on a press, says so, and closes on a choice with the focus back", () => {
    const onSelect = vi.fn<(value: Kind) => void>();
    render(<MenuButton label="Kind" value="General" items={ITEMS} onSelect={onSelect} />);
    const button = trigger();
    expect(button.getAttribute("aria-haspopup")).toBe("menu");
    expect(button.getAttribute("aria-expanded")).toBe("false");
    expect(button.classList.contains("ap-picker")).toBe(true);
    button.focus();
    fireEvent.click(button);
    expect(button.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByRole("menu", { name: "Kind" })).toBeTruthy();
    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "General" }));
    act(() => {
      fireEvent.click(screen.getByRole("menuitem", { name: "Artist" }));
    });
    expect(onSelect.mock.calls).toEqual([["artist"]]);
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(button);
  });

  it("closes on Escape and on a press outside", () => {
    render(<MenuButton label="Kind" value="General" items={ITEMS} onSelect={() => undefined} />);
    fireEvent.click(trigger());
    fireEvent.keyDown(screen.getByRole("menuitem", { name: "General" }), { key: "Escape" });
    expect(screen.queryByRole("menu")).toBeNull();
    fireEvent.click(trigger());
    const overlay = document.querySelector(".overlay");
    if (!overlay) throw new Error("no overlay");
    fireEvent.mouseDown(overlay);
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("closes on a right click outside", () => {
    render(<MenuButton label="Kind" value="General" items={ITEMS} onSelect={() => undefined} />);
    fireEvent.click(trigger());
    const overlay = document.querySelector(".overlay");
    if (!overlay) throw new Error("no overlay");
    fireEvent.contextMenu(overlay);
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("gives its whole value as the tooltip with a value, a Picker cut with an ellipsis, and a Button's look without", () => {
    const { rerender } = render(
      <MenuButton label="Model" value="siglip2-so400m-patch16-512" items={ITEMS} onSelect={() => undefined} />,
    );
    const picker = screen.getByRole("button");
    expect(picker.title).toBe("siglip2-so400m-patch16-512");
    expect(picker.className).toBe("ap-picker");
    rerender(<MenuButton label="Kind" items={ITEMS} onSelect={() => undefined} size="sm" variant="plain" />);
    const button = screen.getByRole("button");
    expect(button.className).toBe("ap-btn ap-btn--plain ap-btn--sm");
    expect(button.title).toBe("");
  });

  it("opens from the keyboard with Down", () => {
    render(<MenuButton label="Kind" items={ITEMS} onSelect={() => undefined} />);
    fireEvent.keyDown(trigger(), { key: "ArrowDown" });
    expect(screen.getByRole("menu")).toBeTruthy();
  });

  it("looks like a Button without a value, or an icon button named by its label", () => {
    const { rerender } = render(<MenuButton label="Kind" size="sm" items={ITEMS} onSelect={() => undefined} />);
    expect(trigger().classList.contains("ap-btn")).toBe(true);
    expect(trigger().classList.contains("ap-btn--sm")).toBe(true);
    rerender(<MenuButton iconOnly icon="tag" aria-label="Kind" items={ITEMS} onSelect={() => undefined} />);
    expect(trigger().classList.contains("ap-btn--icon")).toBe(true);
    expect(trigger().textContent).toBe("");
  });

  it("keeps the parent's state when it gives open", () => {
    const asked = vi.fn<(open: boolean) => void>();
    /** A parent that keeps the menu's state. */
    function Parent(): JSX.Element {
      const [open, setOpen] = useState<boolean>(false);
      return (
        <MenuButton
          label="Kind"
          items={ITEMS}
          open={open}
          onOpenChange={(v) => {
            asked(v);
            setOpen(v);
          }}
          onSelect={() => undefined}
        />
      );
    }
    render(<Parent />);
    fireEvent.click(trigger());
    expect(asked.mock.calls).toEqual([[true]]);
    expect(screen.getByRole("menu")).toBeTruthy();
    fireEvent.click(screen.getByRole("menuitem", { name: "Character" }));
    expect(asked.mock.calls).toEqual([[true], [false]]);
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("stays closed when the parent keeps it so", () => {
    render(<MenuButton label="Kind" items={ITEMS} open={false} onSelect={() => undefined} />);
    fireEvent.click(trigger());
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("starts open with defaultOpen and keeps its own state", () => {
    render(<MenuButton label="Kind" items={ITEMS} onSelect={() => undefined} defaultOpen />);
    expect(screen.getByRole("menu")).not.toBeNull();
    fireEvent.click(screen.getByRole("menuitem", { name: "Artist" }));
    expect(screen.queryByRole("menu")).toBeNull();
  });
});
