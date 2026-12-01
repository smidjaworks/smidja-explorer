import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Dialog } from "./Dialog";

/** Escape on a dialog: the browser's cancel event. */
const escape = (): boolean => fireEvent(screen.getByRole("dialog"), new Event("cancel", { cancelable: true }));

describe("Dialog", () => {
  it("names itself after its question and calls the button pressed", () => {
    const onConfirm = vi.fn<() => void>();
    const onCancel = vi.fn<() => void>();
    render(
      <Dialog title="Delete 3 files?" confirm="Delete" cancel="Cancel" onConfirm={onConfirm} onCancel={onCancel} />,
    );
    expect(screen.getByRole("dialog", { name: "Delete 3 files?" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Delete" }));
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect([onConfirm.mock.calls.length, onCancel.mock.calls.length]).toEqual([1, 1]);
  });

  it("cancels on Escape, and calls onClose instead when there is one", () => {
    const onCancel = vi.fn<() => void>();
    const view = render(<Dialog title="Q" cancel="Cancel" onCancel={onCancel} />);
    expect(escape()).toBe(false); // the dialog is not closed by the browser
    expect(onCancel).toHaveBeenCalledOnce();
    view.unmount();
    const onClose = vi.fn<() => void>();
    render(<Dialog title="Q" cancel="Cancel" onCancel={onCancel} onClose={onClose} />);
    escape();
    expect([onClose.mock.calls.length, onCancel.mock.calls.length]).toEqual([1, 1]);
  });

  it("greys the primary button while it cannot be pressed", () => {
    const onConfirm = vi.fn<() => void>();
    render(<Dialog title="Import?" confirm="Import" cancel="Back" confirmDisabled onConfirm={onConfirm} />);
    const button = screen.getByRole("button", { name: "Import" });
    expect(button.hasAttribute("disabled")).toBe(true);
    fireEvent.click(button);
    expect(onConfirm).not.toHaveBeenCalled();
  });
});
