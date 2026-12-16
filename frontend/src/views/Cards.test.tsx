// The Cards view (board 115): a fourth view after Grid, kept per folder; each
// file on its own Card with its facts in words and the date of the sort's
// field; a picked card ringed whole, its picture not.

import { fireEvent, render } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

describe("Cards view", () => {
  it("draws each file as a card: the picture, the name, pixels, type and bytes, then when it was added", async () => {
    const { s } = await startedApp();
    const rows = await import("../rows");
    const viewmode = await import("../viewmode");
    viewmode.setView("cards");
    const { Folder } = await import("./Folder");
    const view = render(<Folder />);
    await vi.waitFor(() => expect(view.container.querySelectorAll(".file-card")).toHaveLength(3));
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--loading")).toHaveLength(0));
    const [first] = s.ids.value;
    const r = first === undefined ? undefined : rows.row(first);
    if (!r) throw new Error("no row");
    const card = view.container.querySelector(`.ap-card[aria-label="${r.name}"]`);
    expect(card?.querySelector(".ap-tile")).not.toBeNull();
    expect(card?.querySelector(".ap-tile__name")).toBeNull(); // the card says the name, not the tile
    expect(card?.querySelector(".file-card__name")?.textContent).toBe(r.name);
    expect(card?.querySelector(".file-card__facts")?.textContent).toContain(" · ");
    expect(card?.querySelector(".file-card__date")?.textContent ?? "").toMatch(/^(Added .+)?$/);
  });

  it("rings a picked card whole, not its picture", async () => {
    await startedApp();
    const viewmode = await import("../viewmode");
    viewmode.setView("cards");
    const { Folder } = await import("./Folder");
    const view = render(<Folder />);
    await vi.waitFor(() => expect(view.container.querySelectorAll(".file-card")).toHaveLength(3));
    const entry = view.container.querySelector(".file-card")?.closest(".entry");
    if (!entry) throw new Error("no entry");
    fireEvent.click(entry);
    await vi.waitFor(() => expect(view.container.querySelectorAll(".file-card.is-picked")).toHaveLength(1));
    expect(view.container.querySelectorAll(".ap-tile--selected")).toHaveLength(0);
  });

  it("draws no cursor's ring on the only picked item, and one among several picked (board 250)", async () => {
    await startedApp();
    const { Folder } = await import("./Folder");
    const view = render(<Folder />);
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile")).toHaveLength(3));
    const [first, second] = view.container.querySelectorAll(".entry:has(.ap-tile)");
    if (!first || !second) throw new Error("no entries");
    fireEvent.click(first);
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--selected")).toHaveLength(1));
    expect(view.container.querySelector(".ap-vgrid--ring")).toBeNull();
    fireEvent.click(second, { ctrlKey: true });
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--selected")).toHaveLength(2));
    expect(view.container.querySelector(".ap-vgrid--ring")).not.toBeNull();
  });

  it("is a fourth choice in View, kept for the folder, and Ctrl+4 chooses it", async () => {
    await startedApp();
    const viewmode = await import("../viewmode");
    const { Toolbar } = await import("./Toolbar");
    const bar = render(<Toolbar />);
    const options = [...bar.container.querySelectorAll('[aria-label="View"] button')].map((b) => b.textContent);
    expect(options).toEqual(["Grid", "Cards", "List", "Details"]);
    const { run } = await import("../actions");
    run("view.cards");
    expect(viewmode.view.value).toBe("cards");
    const { commandFor } = await import("../keymap");
    expect(commandFor("browser", { key: "4", ctrlKey: true, altKey: false, shiftKey: false, metaKey: false })).toBe(
      "view.cards",
    );
  });
});
