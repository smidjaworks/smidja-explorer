import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Chip } from "./Chip";

describe("Chip", () => {
  it("without a press is plain text with its cross", () => {
    const { container } = render(
      <Chip onRemove={() => undefined} removeLabel="Take rim light off">
        rim light
      </Chip>,
    );
    expect(container.querySelector(".ap-chip__press")).toBeNull();
    expect(container.querySelector(".is-pressable")).toBeNull();
    expect(screen.getAllByRole("button")).toHaveLength(1);
    expect(screen.getByRole("button").tabIndex).toBe(0); // the cross is the chip's only control
  });

  it("with a press makes the name and its confidence one button, apart from the cross", () => {
    const pressed = vi.fn<() => void>();
    const removed = vi.fn<() => void>();
    const { container } = render(
      <Chip variant="suggested" confidence="90%" onClick={pressed} onRemove={removed} removeLabel="Reject miku">
        miku
      </Chip>,
    );
    const press = screen.getByRole("button", { name: "miku 90%" });
    expect(press.className).toBe("ap-chip__press");
    expect(container.querySelector(".ap-chip")?.classList.contains("is-pressable")).toBe(true);
    fireEvent.click(press);
    expect(pressed).toHaveBeenCalledTimes(1);
    expect(removed).not.toHaveBeenCalled();
    expect(screen.getByRole("button", { name: "Reject miku" }).tabIndex).toBe(-1); // one stop for Tab; Backspace stands in
    fireEvent.click(screen.getByRole("button", { name: "Reject miku" }));
    expect(removed).toHaveBeenCalledTimes(1);
    expect(pressed).toHaveBeenCalledTimes(1);
  });

  it("is focusable and named by its press label when it has one", () => {
    render(
      <Chip count="3" onClick={() => undefined} pressLabel="Put rim light on every file">
        rim light
      </Chip>,
    );
    const press = screen.getByRole("button", { name: "Put rim light on every file" });
    press.focus();
    expect(document.activeElement).toBe(press);
  });

  it("does what the cross does on Backspace, and nothing on Delete", () => {
    const pressed = vi.fn<() => void>();
    const removed = vi.fn<() => void>();
    render(
      <Chip variant="suggested" onClick={pressed} onRemove={removed} removeLabel="Reject miku">
        miku
      </Chip>,
    );
    const press = screen.getByRole("button", { name: "miku" });
    expect(fireEvent.keyDown(press, { key: "Delete" })).toBe(true);
    expect(removed).not.toHaveBeenCalled();
    expect(fireEvent.keyDown(press, { key: "Backspace" })).toBe(false); // the default is prevented
    expect(removed).toHaveBeenCalledTimes(1);
    expect(pressed).not.toHaveBeenCalled();
  });

  it("leaves Backspace alone without a cross", () => {
    render(<Chip onClick={() => undefined}>miku</Chip>);
    expect(fireEvent.keyDown(screen.getByRole("button", { name: "miku" }), { key: "Backspace" })).toBe(true);
  });

  it("puts its kind in words before the name, and a warning mark named by what it means", () => {
    const { container } = render(
      <Chip kind="artist" warning warningLabel="Named as an artist on 34 files" title="Answered in Review">
        xyz
      </Chip>,
    );
    const chip = container.querySelector(".ap-chip");
    expect(chip?.querySelector(".ap-chip__kind")?.textContent).toBe("artist");
    expect(chip?.classList.contains("has-warning")).toBe(true);
    expect(chip?.getAttribute("title")).toBe("Answered in Review");
    expect(screen.getByRole("img", { name: "Named as an artist on 34 files" })).toBeTruthy();
    expect(chip?.textContent).toBe("artistxyz");
  });

  it("has no mark and no kind unless asked", () => {
    const { container } = render(<Chip>xyz</Chip>);
    expect(container.querySelector(".ap-chip__kind")).toBeNull();
    expect(container.querySelector(".ap-chip__warn")).toBeNull();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("opens its menu from the chevron, which says whether it is open", () => {
    const menu = vi.fn<() => void>();
    const { rerender } = render(
      <Chip onMenu={menu} menuLabel="More for 申鶴" onRemove={() => undefined} removeLabel="Remove 申鶴">
        申鶴
      </Chip>,
    );
    const button = screen.getByRole("button", { name: "More for 申鶴" });
    expect(button.getAttribute("aria-haspopup")).toBe("menu");
    expect(button.getAttribute("aria-expanded")).toBe("false");
    expect(button.tabIndex).toBe(0);
    fireEvent.click(button);
    expect(menu).toHaveBeenCalledTimes(1);
    rerender(
      <Chip onMenu={menu} menuLabel="More for 申鶴" menuOpen>
        申鶴
      </Chip>,
    );
    expect(screen.getByRole("button", { name: "More for 申鶴" }).getAttribute("aria-expanded")).toBe("true");
  });

  it("on a press, opens the menu with Shift+F10 or the menu key and keeps the chevron out of Tab", () => {
    const menu = vi.fn<() => void>();
    render(
      <Chip onClick={() => undefined} onMenu={menu} menuLabel="More for xyz">
        xyz
      </Chip>,
    );
    expect(screen.getByRole("button", { name: "More for xyz" }).tabIndex).toBe(-1);
    const press = screen.getByRole("button", { name: "xyz" });
    expect(fireEvent.keyDown(press, { key: "F10", shiftKey: true })).toBe(false);
    expect(fireEvent.keyDown(press, { key: "ContextMenu" })).toBe(false);
    expect(fireEvent.keyDown(press, { key: "F10" })).toBe(true);
    expect(menu).toHaveBeenCalledTimes(2);
  });

  it("with a swatch draws the colour before the name", () => {
    const { container } = render(
      <Chip variant="filter" swatch="#2f6fb5">
        Colour: #2f6fb5
      </Chip>,
    );
    const square = container.querySelector<HTMLElement>(".ap-swatch--xs .ap-swatch__colour");
    expect(square?.style.background).toContain("#2f6fb5");
    expect(container.querySelector(".ap-chip")?.textContent).toBe("Colour: #2f6fb5");
  });

  it("cuts its name to the width it is given with truncate", () => {
    const { container } = render(
      <Chip truncate title="Jean (Genshin Impact)">
        Jean (Genshin Impact)
      </Chip>,
    );
    const chip = container.querySelector(".ap-chip");
    expect(chip?.className).toContain("ap-chip--truncate");
    expect(chip?.querySelector(".ap-chip__name")?.textContent).toBe("Jean (Genshin Impact)");
    expect(chip?.getAttribute("title")).toBe("Jean (Genshin Impact)");
  });

  it("draws what its press does with pressIcon, named by pressLabel", () => {
    const onClick = vi.fn<() => void>();
    const { container } = render(
      <Chip variant="suggested" onClick={onClick} pressIcon="check" pressLabel="Confirm long hair">
        long hair
      </Chip>,
    );
    const press = screen.getByRole("button", { name: "Confirm long hair" });
    expect(press.title).toBe("Confirm long hair");
    expect(press.querySelector(".ap-chip__act svg")).not.toBeNull();
    fireEvent.click(press);
    expect(onClick).toHaveBeenCalledTimes(1);
    expect(container.querySelector(".ap-chip")?.textContent).toBe("long hair");
  });

  it("draws no press icon on a chip without a press", () => {
    const { container } = render(<Chip pressIcon="check">portrait</Chip>);
    expect(container.querySelector(".ap-chip__act")).toBeNull();
  });
});
