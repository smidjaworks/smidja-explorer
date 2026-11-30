import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Button } from "./Button";

describe("Button", () => {
  it("calls onClick when clicked", () => {
    const onClick = vi.fn<() => void>();
    render(<Button onClick={onClick}>Add folder</Button>);
    fireEvent.click(screen.getByRole("button", { name: "Add folder" }));
    expect(onClick).toHaveBeenCalledTimes(1);
  });

  it("does not call onClick when disabled", () => {
    const onClick = vi.fn<() => void>();
    render(
      <Button disabled onClick={onClick}>
        Add folder
      </Button>,
    );
    const button = screen.getByRole<HTMLButtonElement>("button", { name: "Add folder" });
    fireEvent.click(button);
    button.click();
    expect(button.disabled).toBe(true);
    expect(onClick).not.toHaveBeenCalled();
  });

  it("is named by aria-label when it shows only an icon", () => {
    render(
      <Button icon="close" iconOnly aria-label="Close">
        Not shown
      </Button>,
    );
    const button = screen.getByRole("button", { name: "Close" });
    expect(button.textContent).toBe("");
    expect(button.querySelector("svg")?.getAttribute("aria-hidden")).toBe("true");
  });

  it("keeps its label beside an icon", () => {
    render(<Button icon="plus">Add folder</Button>);
    const button = screen.getByRole("button", { name: "Add folder" });
    expect(button.querySelector("svg")).not.toBeNull();
  });

  it("is a plain button unless made a submit", () => {
    render(
      <>
        <Button>Cancel</Button>
        <Button type="submit">Save</Button>
      </>,
    );
    expect(screen.getByRole("button", { name: "Cancel" }).getAttribute("type")).toBe("button");
    expect(screen.getByRole("button", { name: "Save" }).getAttribute("type")).toBe("submit");
  });

  it("says aria-pressed only as a toggle, true or false", () => {
    const onClick = vi.fn<() => void>();
    const { rerender } = render(
      <>
        <Button>Open</Button>
        <Button variant="plain" icon="heart" pressed={false} onClick={onClick}>
          Favourite
        </Button>
      </>,
    );
    expect(screen.getByRole("button", { name: "Open" }).hasAttribute("aria-pressed")).toBe(false);
    const toggle = screen.getByRole("button", { name: "Favourite", pressed: false });
    fireEvent.click(toggle);
    expect(onClick).toHaveBeenCalledOnce();
    rerender(
      <>
        <Button>Open</Button>
        <Button variant="plain" icon="heart-filled" pressed onClick={onClick}>
          Favourite
        </Button>
      </>,
    );
    const pressed = screen.getByRole("button", { name: "Favourite", pressed: true });
    expect(pressed.getAttribute("aria-pressed")).toBe("true");
    expect(pressed.querySelector("path")?.getAttribute("fill")).toBe("currentColor");
  });

  it("carries the class of its variant and size", () => {
    render(
      <Button variant="danger" size="sm">
        Remove
      </Button>,
    );
    expect(screen.getByRole("button", { name: "Remove" }).className).toBe("ap-btn ap-btn--danger ap-btn--sm");
  });
});
