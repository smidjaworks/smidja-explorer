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
});
