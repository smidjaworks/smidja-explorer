import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import * as keyhelp from "../keyhelp";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("the Help menu (boards 138 and 178)", () => {
  it("lists the guide with F1, the keyboard shortcuts with ?, what is new, then About and diagnostics (board 138)", async () => {
    const { helpItems } = await import("./HelpMenu");
    expect(helpItems()).toEqual([
      { value: "guide", label: "User guide", hint: "F1" },
      { value: "keys", label: "Keyboard shortcuts", hint: "?" },
      { value: "new", label: "What is new in this version" },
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
