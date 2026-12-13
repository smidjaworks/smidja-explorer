import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Picker } from "./Picker";

describe("Picker", () => {
  it("shows its label and choice, opens what it opens on a press, and claims no menu", () => {
    const onClick = vi.fn<() => void>();
    render(<Picker label="Into" value="D:/Pictures" mono onClick={onClick} />);
    const button = screen.getByRole("button", { name: /Into/ });
    expect(button.textContent).toContain("D:/Pictures");
    expect(button.hasAttribute("aria-haspopup")).toBe(false);
    expect(button.hasAttribute("aria-expanded")).toBe(false);
    fireEvent.click(button);
    expect(onClick).toHaveBeenCalledOnce();
  });

  it("says it is expanded only when told", () => {
    render(<Picker value="Name" expanded />);
    expect(screen.getByRole("button").getAttribute("aria-expanded")).toBe("true");
  });

  it("gives the whole value as its tooltip, so one cut with an ellipsis can be read, unless given another", () => {
    const { rerender } = render(<Picker value="D:/Pictures/Reference/Armour/Plate" />);
    const button = screen.getByRole("button");
    expect(button.title).toBe("D:/Pictures/Reference/Armour/Plate");
    expect(button.querySelector(".ap-picker__value")).toBeTruthy();
    rerender(<Picker value="D:/Pictures" title="Choose the folder" />);
    expect(screen.getByRole("button").title).toBe("Choose the folder");
  });

  it("says its placeholder in mute while it has no value, never in mono and with no tooltip", () => {
    const { rerender } = render(<Picker value="" placeholder="Choose a folder" mono fill />);
    const value = (): Element | null => screen.getByRole("button").querySelector(".ap-picker__value");
    expect(screen.getByRole("button", { name: "Choose a folder" }).title).toBe("");
    expect(value()?.className).toBe("ap-picker__value is-empty");
    rerender(<Picker value="Refs/anatomy" placeholder="Choose a folder" mono fill />);
    expect(value()?.className).toBe("ap-picker__value ap-mono");
    expect(value()?.textContent).toBe("Refs/anatomy");
  });
});
