import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import * as keyhelp from "../keyhelp";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("the Help menu (board 178)", () => {
  it("lists the keyboard shortcuts with ? or F1, then About and diagnostics", async () => {
    const { helpItems } = await import("./HelpMenu");
    expect(helpItems()).toEqual([
      { value: "keys", label: "Keyboard shortcuts", hint: "? or F1" },
      "-",
      { value: "about", label: "About and diagnostics" },
    ]);
  });

  it("opens the key help from its first line", async () => {
    const { HelpMenu } = await import("./HelpMenu");
    render(<HelpMenu />);
    fireEvent.click(screen.getByRole("button", { name: "Help" }));
    fireEvent.click(screen.getByRole("menuitem", { name: /Keyboard shortcuts/ }));
    expect(keyhelp.open.value).toBe(true);
  });
});
