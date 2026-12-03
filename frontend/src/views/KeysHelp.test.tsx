// The keyboard help (board 13): ? opens it, the field finds a shortcut,
// Escape closes it, and ? typed into a text is only text.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import * as help from "../keyhelp";
import { KeysHelp } from "./KeysHelp";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("KeysHelp", () => {
  it("opens with ?, finds a shortcut, and closes with Escape", async () => {
    help.hide();
    render(<KeysHelp />);
    fireEvent.keyDown(window, { key: "?", shiftKey: true });
    expect(await screen.findByText("Type a path")).toBeTruthy();
    fireEvent.input(screen.getByRole("textbox", { name: "Find a shortcut" }), { target: { value: "ctrl e" } });
    expect(await screen.findByText("Show in Explorer")).toBeTruthy();
    expect(screen.queryByText("Type a path")).toBeNull();
    fireEvent(screen.getByRole("dialog"), new Event("cancel", { cancelable: true }));
    expect(help.open.value).toBe(false);
  });

  it("lists the drags in a group of their own, Mouse, found by what they do (board 104)", async () => {
    help.hide();
    render(<KeysHelp />);
    fireEvent.keyDown(window, { key: "?", shiftKey: true });
    expect(await screen.findByRole("heading", { name: "Mouse" })).toBeTruthy();
    fireEvent.input(screen.getByRole("textbox", { name: "Find a shortcut" }), { target: { value: "onto a tag" } });
    expect(await screen.findByText("Tag the files, or set their medium")).toBeTruthy();
    expect(screen.getByText("Drag onto a tag")).toBeTruthy();
    expect(screen.queryByText("Move to a folder")).toBeNull();
    help.hide();
  });

  it("leaves ? typed into a text alone", () => {
    help.hide();
    render(
      <>
        <input aria-label="text" />
        <KeysHelp />
      </>,
    );
    fireEvent.keyDown(screen.getByRole("textbox", { name: "text" }), { key: "?", shiftKey: true });
    expect(help.open.value).toBe(false);
  });
});
