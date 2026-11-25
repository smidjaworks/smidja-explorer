// A menu at the pointer holds the keys: the keys of the browser and the
// viewer, which listen on the window, must not act under it.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

describe("Popover", () => {
  it("keeps the keys pressed in it from the window", async () => {
    const { Popover } = await import("./Popover");
    const heard = vi.fn();
    window.addEventListener("keydown", heard);
    render(
      <Popover at={{ x: 0, y: 0 }} onClose={() => undefined}>
        <button type="button">Inside</button>
      </Popover>,
    );
    fireEvent.keyDown(screen.getByRole("button", { name: "Inside" }), { key: "Delete" });
    window.removeEventListener("keydown", heard);
    expect(heard).not.toHaveBeenCalled();
  });

  it("lets the browser's keys alone while the context menu is open, and Escape still closes it", async () => {
    const { s } = await startedApp();
    const act = await import("../actions");
    const { Browser } = await import("./Browser");
    render(<Browser />);
    act.openMenu(-1, { x: 10, y: 10 });
    const menu = await screen.findByRole("menu");
    const item = menu.querySelector<HTMLElement>("[role=menuitem]");
    if (!item) throw new Error("no item");
    fireEvent.keyDown(item, { key: "a", ctrlKey: true });
    expect(s.selection.value.ranges).toEqual([]);
    fireEvent.keyDown(item, { key: "Escape" });
    expect(act.menu.value).toBeNull();
  });
});
