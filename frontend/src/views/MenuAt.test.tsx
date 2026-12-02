// A menu at a point: a choice closes it first, then runs; Escape closes it.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import type { MenuEntry } from "../ui";
import { MenuAt } from "./MenuAt";

const items: readonly MenuEntry<"open" | "rename">[] = [
  { value: "open", label: "Open" },
  { value: "rename", label: "Rename" },
];

/** The menu, with what it was told in the order it was told. */
function drawn(): string[] {
  const told: string[] = [];
  render(
    <MenuAt
      at={{ x: 10, y: 20 }}
      label="The menu"
      items={items}
      onSelect={(value) => told.push(`select ${value}`)}
      onClose={() => told.push("close")}
    />,
  );
  return told;
}

describe("MenuAt", () => {
  it("is a menu named by its label", () => {
    drawn();
    expect(screen.getByRole("menu", { name: "The menu" })).toBeTruthy();
  });

  it("closes, then runs the choice", () => {
    const told = drawn();
    fireEvent.click(screen.getByRole("menuitem", { name: "Rename" }));
    expect(told).toEqual(["close", "select rename"]);
  });

  it("closes on Escape without a choice", () => {
    const told = drawn();
    fireEvent.keyDown(screen.getByRole("menu"), { key: "Escape" });
    expect(told).toEqual(["close"]);
  });
});
