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
    expect(button.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(button);
    expect(onClick).toHaveBeenCalledOnce();
  });
});
