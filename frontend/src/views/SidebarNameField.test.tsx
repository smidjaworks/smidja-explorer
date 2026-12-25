import { fireEvent, render } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { once, SidebarNameField } from "./SidebarNameField";

describe("SidebarNameField", () => {
  it("keeps the name once on Enter, the focusout that follows does nothing", () => {
    const keep = vi.fn();
    const cancel = vi.fn();
    const { getByRole } = render(<SidebarNameField name="Old" label="Name" onKeep={keep} onCancel={cancel} />);
    const input = getByRole("textbox");
    fireEvent.input(input, { target: { value: "New" } });
    fireEvent.keyDown(input, { key: "Enter" });
    fireEvent.focusOut(input);
    expect(keep).toHaveBeenCalledTimes(1);
    expect(keep).toHaveBeenCalledWith("New");
    expect(cancel).not.toHaveBeenCalled();
  });

  it("leaves Enter and Escape to an input method that composes", () => {
    const keep = vi.fn();
    const cancel = vi.fn();
    const { getByRole } = render(<SidebarNameField name="Old" label="Name" onKeep={keep} onCancel={cancel} />);
    const input = getByRole("textbox");
    fireEvent.keyDown(input, { key: "Enter", isComposing: true });
    fireEvent.keyDown(input, { key: "Escape", isComposing: true });
    expect(keep).not.toHaveBeenCalled();
    expect(cancel).not.toHaveBeenCalled();
  });

  it("goes back on Escape, the focusout that follows keeps nothing", () => {
    const keep = vi.fn();
    const cancel = vi.fn();
    const { getByRole } = render(<SidebarNameField name="Old" label="Name" onKeep={keep} onCancel={cancel} />);
    const input = getByRole("textbox");
    fireEvent.input(input, { target: { value: "New" } });
    fireEvent.keyDown(input, { key: "Escape" });
    fireEvent.focusOut(input);
    expect(cancel).toHaveBeenCalledTimes(1);
    expect(keep).not.toHaveBeenCalled();
  });

  it("keeps the name when the focus leaves", () => {
    const keep = vi.fn();
    const { getByRole } = render(<SidebarNameField name="Old" label="Name" onKeep={keep} onCancel={vi.fn()} />);
    fireEvent.focusOut(getByRole("textbox"));
    expect(keep).toHaveBeenCalledWith("Old");
  });

  it("once runs only the first answer", () => {
    const keep = vi.fn();
    const cancel = vi.fn();
    const answer = once(keep, cancel);
    answer.cancel();
    answer.keep();
    answer.cancel();
    expect(cancel).toHaveBeenCalledTimes(1);
    expect(keep).not.toHaveBeenCalled();
  });
});
