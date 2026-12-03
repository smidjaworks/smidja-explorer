import { render, screen, within } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { KeyHints } from "./KeyHints";

const items = [
  { keys: ["Y"], text: "Accept" },
  { keys: ["Up", "Down"], text: "Another group" },
];

describe("KeyHints", () => {
  it("draws each hint as its key badges, then what it does", () => {
    render(<KeyHints items={items} aria-label="Keys" />);
    const list = screen.getByRole("list", { name: "Keys" });
    expect(list.className).toBe("ap-keys");
    const hints = within(list).getAllByRole("listitem");
    expect(hints).toHaveLength(2);
    const second = hints[1];
    if (!second) throw new Error("no second hint");
    expect([...second.querySelectorAll(".ap-badge--key")].map((b) => b.textContent)).toEqual(["Up", "Down"]);
    expect(second.lastElementChild?.textContent).toBe("Another group");
  });

  it("stacks the hints in a column when asked", () => {
    render(<KeyHints items={items} layout="column" aria-label="Keys" />);
    expect(screen.getByRole("list").className).toBe("ap-keys ap-keys--column");
  });
});
