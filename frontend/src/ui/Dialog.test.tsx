import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Dialog } from "./Dialog";

/** Escape on a dialog: the browser's cancel event. */
const escape = (): boolean => fireEvent(screen.getByRole("dialog"), new Event("cancel", { cancelable: true }));

describe("Dialog", () => {
  it("gives the focus back to what had it before the menu it was opened from", () => {
    const view = render(
      <>
        <button type="button">Grid</button>
        <div role="menu">
          <button type="button" role="menuitem">
            Rename
          </button>
        </div>
      </>,
    );
    screen.getByRole("button", { name: "Grid" }).focus();
    screen.getByRole("menuitem", { name: "Rename" }).focus();
    view.rerender(<button type="button">Grid</button>); // the menu closes as the dialog opens
    const dialog = render(<Dialog title="Rename" confirm="Rename" />);
    dialog.unmount();
    expect(document.activeElement?.textContent).toBe("Grid");
  });

  it("gives it back too when the menu is still there as the dialog opens and takes the focus", () => {
    vi.spyOn(HTMLDialogElement.prototype, "showModal").mockImplementation(function (this: HTMLDialogElement) {
      this.setAttribute("open", "");
      this.querySelector("button")?.focus(); // as the browser does
    });
    const view = render(
      <>
        <button type="button">Grid</button>
        <div role="menu">
          <button type="button" role="menuitem">
            Rename
          </button>
        </div>
      </>,
    );
    screen.getByRole("button", { name: "Grid" }).focus();
    screen.getByRole("menuitem", { name: "Rename" }).focus();
    const dialog = render(<Dialog title="Rename" cancel="Cancel" confirm="Rename" />);
    expect(screen.getByRole("dialog").contains(document.activeElement)).toBe(true);
    view.rerender(<button type="button">Grid</button>); // the menu closes just after
    dialog.unmount();
    expect(document.activeElement?.textContent).toBe("Grid");
  });

  it("says where an extension's dialog came from and shows its confirm busy", () => {
    const onConfirm = vi.fn<() => void>();
    render(<Dialog title="New rule" confirm="Save rule" confirmBusy from="From Rule engine" onConfirm={onConfirm} />);
    expect(screen.getByText("From Rule engine")).toBeTruthy();
    const save = screen.getByRole("button", { name: "Save rule" });
    expect(save.getAttribute("aria-busy")).toBe("true");
    fireEvent.click(save);
    expect(onConfirm).not.toHaveBeenCalled();
  });

  it("leads into the guide from the start of its foot, before its buttons", () => {
    const onHelp = vi.fn<() => void>();
    render(
      <Dialog title="Download the GPU pack" confirm="Download" cancel="Cancel" help="Learn more" onHelp={onHelp} />,
    );
    const names = screen.getAllByRole("button").map((b) => b.textContent);
    expect(names).toEqual(["Learn more", "Cancel", "Download"]);
    fireEvent.click(screen.getByRole("button", { name: "Learn more" }));
    expect(onHelp).toHaveBeenCalledTimes(1);
  });

  it("puts a secondary button at the very start of its foot, before where it came from", () => {
    const onSecondary = vi.fn<() => void>();
    const { container } = render(
      <Dialog
        title="Choose a folder"
        confirm="Choose"
        cancel="Cancel"
        from="For Rule engine"
        secondary="Clear"
        onSecondary={onSecondary}
      />,
    );
    const names = screen.getAllByRole("button").map((b) => b.textContent);
    expect(names).toEqual(["Clear", "Cancel", "Choose"]);
    const start = container.querySelector(".ap-dialog__start");
    expect(start?.firstElementChild?.textContent).toBe("Clear");
    expect(start?.textContent).toContain("For Rule engine");
    fireEvent.click(screen.getByRole("button", { name: "Clear" }));
    expect(onSecondary).toHaveBeenCalledTimes(1);
  });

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

  it("is described by its body's lines when it asks, not when it is wide", () => {
    const view = render(<Dialog title="Delete 3 files?">They go to the recycle bin.</Dialog>);
    const asked = screen.getByRole("dialog", { name: "Delete 3 files?" });
    const id = asked.getAttribute("aria-describedby") ?? "";
    expect(document.getElementById(id)?.textContent).toBe("They go to the recycle bin.");
    view.unmount();
    render(
      <Dialog title="Keyboard" width={1040}>
        <span>Close the tab</span>
      </Dialog>,
    );
    expect(screen.getByRole("dialog").hasAttribute("aria-describedby")).toBe(false);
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

  it("takes a width for a reference: wide, with its one Close button and no primary", () => {
    const onCancel = vi.fn<() => void>();
    const view = render(
      <Dialog title="Keyboard" width={1040} cancel="Close" onCancel={onCancel}>
        <span>Close the tab</span>
      </Dialog>,
    );
    const dialog = screen.getByRole("dialog", { name: "Keyboard" });
    expect(dialog.classList.contains("ap-dialog--wide")).toBe(true);
    expect(dialog.style.width).toBe("1040px");
    expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual(["Close"]);
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(onCancel).toHaveBeenCalledOnce();
    view.unmount();
    render(<Dialog title="Q" cancel="Cancel" />);
    const narrow = screen.getByRole("dialog", { name: "Q" });
    expect([narrow.classList.contains("ap-dialog--wide"), narrow.style.width]).toEqual([false, ""]);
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
