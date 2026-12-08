// A window out of sight for a check (REFLIB_BACKGROUND) moves no focus: a
// focus moved then would bring the web view forward and take the owner's
// typing. A window in sight moves the focus as always.

import { render, screen } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Dialog } from "./Dialog";
import { closeQuietly, setOutOfSight, showModalQuietly, takeFocus, takeFocusSelected } from "./focus";
import { Popover } from "./Popover";

/** The window out of sight, the page focused or not. */
function outOfSight(focused: boolean): void {
  setOutOfSight(true);
  vi.spyOn(document, "hasFocus").mockReturnValue(focused);
}

/** A button on the page, the focus elsewhere. */
function button(): HTMLButtonElement {
  const b = document.createElement("button");
  document.body.append(b);
  return b;
}

afterEach(() => {
  setOutOfSight(false);
  vi.restoreAllMocks();
  if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
  document.body.replaceChildren();
});

describe("takeFocus", () => {
  it("moves the focus in a window in sight, focused or not", () => {
    vi.spyOn(document, "hasFocus").mockReturnValue(false);
    const b = button();
    expect(takeFocus(b)).toBe(true);
    expect(document.activeElement).toBe(b);
  });

  it("moves no focus in a window out of sight", () => {
    outOfSight(false);
    const b = button();
    const focus = vi.spyOn(b, "focus");
    expect(takeFocus(b)).toBe(false);
    expect(focus).not.toHaveBeenCalled();
    expect(document.activeElement).not.toBe(b);
  });

  it("moves none either once the page counts as focused: the web view may have taken the foreground", () => {
    outOfSight(true);
    const b = button();
    expect(takeFocus(b, { preventScroll: true })).toBe(false);
    expect(document.activeElement).not.toBe(b);
  });

  it("selects no text, which would focus too, in a window out of sight", () => {
    outOfSight(false);
    const input = document.createElement("input");
    document.body.append(input);
    const select = vi.spyOn(input, "select");
    takeFocusSelected(input);
    expect(select).not.toHaveBeenCalled();
  });

  it("does nothing without an element", () => {
    expect(takeFocus(null)).toBe(false);
    expect(takeFocus(undefined)).toBe(false);
  });
});

describe("what floats, out of sight", () => {
  it("a popover that takes the focus leaves it where it was", () => {
    outOfSight(false);
    render(
      <Popover at={{ x: 0, y: 0 }} autoFocus onClose={() => undefined}>
        <input aria-label="Hex code" />
      </Popover>,
    );
    expect(document.activeElement).not.toBe(screen.getByRole("textbox", { name: "Hex code" }));
  });

  it("a popover takes the focus in a window in sight", () => {
    render(
      <Popover at={{ x: 0, y: 0 }} autoFocus onClose={() => undefined}>
        <input aria-label="Hex code" />
      </Popover>,
    );
    expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "Hex code" }));
  });

  it("a dialog opens inert, so the browser moves no focus into it, and answers at once", () => {
    outOfSight(false);
    const inertAtOpen: boolean[] = [];
    vi.spyOn(HTMLDialogElement.prototype, "showModal").mockImplementation(function (this: HTMLDialogElement) {
      inertAtOpen.push(this.inert);
      this.setAttribute("open", "");
    });
    render(<Dialog title="Delete 3 files?" confirm="Delete" />);
    expect(inertAtOpen).toEqual([true]);
    expect(screen.getByRole("dialog").inert).toBe(false);
  });

  it("a dialog opens as always in a window in sight", () => {
    const d = document.createElement("dialog");
    document.body.append(d);
    const open = vi.spyOn(d, "showModal").mockImplementation(() => d.setAttribute("open", ""));
    showModalQuietly(d);
    expect(open).toHaveBeenCalledTimes(1);
    expect(d.inert).toBe(false);
  });

  it("a dialog closing out of sight lets the focus inside it go first, so none is given back", () => {
    const d = document.createElement("dialog");
    const inside = document.createElement("button");
    d.append(inside);
    document.body.append(d);
    inside.focus();
    outOfSight(false);
    const close = vi.spyOn(d, "close").mockImplementation(() => undefined);
    closeQuietly(d);
    expect(document.activeElement).not.toBe(inside);
    expect(close).toHaveBeenCalledTimes(1);
  });
});
