import { fireEvent, render, screen } from "@testing-library/preact";
import { useState } from "preact/hooks";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import { Checkbox } from "./Checkbox";

/** The one checkbox drawn. */
const box = (): HTMLInputElement => {
  const input = screen.getByRole("checkbox");
  if (!(input instanceof HTMLInputElement)) throw new Error("not an input");
  return input;
};

export interface HolderProps {
  start: boolean | "mixed";
}

/** A parent that keeps the state, as a view does. */
function Holder({ start }: HolderProps): JSX.Element {
  const [checked, setChecked] = useState<boolean | "mixed">(start);
  return <Checkbox checked={checked} label="All 38" onChange={setChecked} />;
}

describe("Checkbox", () => {
  it("is ticked or not as the parent says, with a tick only when ticked", () => {
    const { container, rerender } = render(<Checkbox checked={false} label="Keep tags" />);
    expect(box().checked).toBe(false);
    expect(box().indeterminate).toBe(false);
    expect(box().hasAttribute("aria-checked")).toBe(false);
    expect(container.querySelector(".ap-check__box svg")).toBeNull();
    rerender(<Checkbox checked label="Keep tags" />);
    expect(box().checked).toBe(true);
    expect(container.querySelector(".ap-check__box svg")).not.toBeNull();
    expect(container.querySelector(".ap-check__dash")).toBeNull();
  });

  it("asks for the state a click gives, and keeps the parent's until the parent sets it", () => {
    const changed = vi.fn<(checked: boolean) => void>();
    render(<Checkbox checked={false} label="Keep tags" onChange={changed} />);
    fireEvent.click(box());
    expect(changed).toHaveBeenCalledWith(true);
    expect(box().checked).toBe(false);
  });

  it("draws a mixed box with a dash and says so to assistive technology", () => {
    const { container } = render(<Checkbox checked="mixed" label="All 38" />);
    expect(box().indeterminate).toBe(true);
    expect(box().checked).toBe(false);
    expect(box().getAttribute("aria-checked")).toBe("mixed");
    expect(container.querySelector(".ap-check__dash")).not.toBeNull();
    expect(container.querySelector(".ap-check__box svg")).toBeNull();
  });

  it("asks to be ticked when a mixed box is clicked, and stays mixed until the parent says", () => {
    const changed = vi.fn<(checked: boolean) => void>();
    render(<Checkbox checked="mixed" label="All 38" onChange={changed} />);
    fireEvent.click(box());
    expect(changed).toHaveBeenCalledWith(true);
    expect(box().indeterminate).toBe(true);
    expect(box().checked).toBe(false);
  });

  it("goes from mixed to ticked to unticked under a parent that keeps the state", () => {
    render(<Holder start="mixed" />);
    fireEvent.click(box());
    expect(box().checked).toBe(true);
    expect(box().indeterminate).toBe(false);
    expect(box().hasAttribute("aria-checked")).toBe(false);
    fireEvent.click(box());
    expect(box().checked).toBe(false);
  });

  it("is named by its label, or by aria-label without one", () => {
    const { rerender } = render(<Checkbox checked="mixed" label="All 38" />);
    expect(screen.getByRole("checkbox", { name: "All 38" })).toBe(box());
    rerender(<Checkbox checked="mixed" aria-label="Tick all" />);
    expect(screen.getByRole("checkbox", { name: "Tick all" })).toBe(box());
  });

  it("draws children in place of a label, a click on them ticking the box", () => {
    const changed = vi.fn<(checked: boolean) => void>();
    render(
      <Checkbox checked={false} aria-label="Character" onChange={changed}>
        <span>Character</span>
      </Checkbox>,
    );
    fireEvent.click(screen.getByText("Character"));
    expect(changed).toHaveBeenCalledWith(true);
  });

  it("does nothing when disabled", () => {
    const changed = vi.fn<(checked: boolean) => void>();
    render(<Checkbox checked="mixed" label="All 38" disabled onChange={changed} />);
    expect(box().disabled).toBe(true);
    fireEvent.click(box());
    expect(changed).not.toHaveBeenCalled();
  });

  it("takes the panel fill on a picture", () => {
    const { container } = render(<Checkbox checked={false} onPicture aria-label="Pick this file" />);
    expect(container.querySelector(".ap-check")?.className).toBe("ap-check ap-check--picture");
  });
});
