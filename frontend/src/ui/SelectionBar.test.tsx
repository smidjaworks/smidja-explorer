// The selection bar moves the buttons that do not fit into More at its
// end, Clear always staying (board 119): measured from the boxes, chosen
// from More's menu by pointer or keys.

import { act, fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { fitCount } from "./overflow";
import { SelectionBar } from "./SelectionBar";

/** Every button 100 wide, the summary 100, More 60, the bar as wide as `bar`. */
function boxes(bar: number): void {
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(function (this: HTMLElement) {
    const width = this.classList.contains("ap-selbar")
      ? bar
      : this.classList.contains("ap-selbar__more")
        ? 60
        : this.classList.contains("ap-selbar__summary") || this.tagName === "BUTTON"
          ? 100
          : 0;
    return new DOMRect(0, 0, width, 28);
  });
}

const pressed: string[] = [];

function Bar(): preact.JSX.Element {
  return (
    <SelectionBar summary="4 of 9 selected" aria-label="Selection" moreLabel="More">
      {["Find similar", "Tags", "Favourite", "Copy path", "Clear"].map((name) => (
        <button
          key={name}
          type="button"
          onClick={() => pressed.push(name)}
          disabled={name === "Favourite"}
          title={name === "Favourite" ? "Not now" : undefined}
        >
          {name}
        </button>
      ))}
    </SelectionBar>
  );
}

describe("SelectionBar", () => {
  beforeEach(() => (pressed.length = 0));
  afterEach(() => vi.restoreAllMocks());

  it("keeps every button while they fit, and no More", () => {
    boxes(700);
    render(<Bar />);
    expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual([
      "Find similar",
      "Tags",
      "Favourite",
      "Copy path",
      "Clear",
    ]);
  });

  it("moves those that do not fit into More, in order, Clear kept, and runs the one chosen", () => {
    boxes(500);
    render(<Bar />);
    const shown = screen.getAllByRole("button").filter((b) => !b.closest("[data-over]"));
    expect(shown.map((b) => b.textContent?.trim())).toEqual(["Find similar", "Tags", "Clear", "More"]);
    const more = screen.getByRole("button", { name: /More/ });
    fireEvent.keyDown(more, { key: "ArrowDown" });
    const items = screen.getAllByRole("menuitem");
    expect(items.map((i) => i.textContent)).toEqual([expect.stringContaining("Favourite"), "Copy path"]);
    expect(items[0]?.hasAttribute("disabled")).toBe(true);
    act(() => {
      fireEvent.click(screen.getByRole("menuitem", { name: "Copy path" }));
    });
    expect(pressed).toEqual(["Copy path"]);
  });
});

describe("fitCount", () => {
  it("keeps all that fit beside the last, else leaves room for More", () => {
    expect(fitCount({ widths: [100, 100], pinned: 50, more: 40, room: 250, gap: 0 })).toBe(2);
    expect(fitCount({ widths: [100, 100, 100], pinned: 50, more: 40, room: 250, gap: 0 })).toBe(1);
    expect(fitCount({ widths: [100, 100, 100], pinned: 50, more: 40, room: 100, gap: 0 })).toBe(0);
    expect(fitCount({ widths: [100, 100], pinned: 50, more: 40, room: 260, gap: 6 })).toBe(1);
  });
});
