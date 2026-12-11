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

describe("KeyHints as a table", () => {
  it("puts the words first, the keys after, with the word between keys that each do it", () => {
    const rows = [
      { keys: ["Left", "Right"], text: "Another picture" },
      { keys: ["Ctrl", "A"], text: "Pick all", chord: true },
    ];
    render(<KeyHints items={rows} layout="table" or="or" aria-label="Keys" />);
    const list = screen.getByRole("list", { name: "Keys" });
    expect(list.className).toBe("ap-keys ap-keys--table");
    const [first, second] = within(list).getAllByRole("listitem");
    if (!first || !second) throw new Error("no rows");
    expect(first.firstElementChild?.textContent).toBe("Another picture");
    expect(first.lastElementChild?.textContent).toBe("LeftorRight");
    expect(second.querySelector(".ap-keys__or")).toBeNull();
  });
});
