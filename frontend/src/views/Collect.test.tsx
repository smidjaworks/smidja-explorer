// Favourites, collections and undo on screen (boards 40, 41 and 42), over a
// fake API: the heart's three looks on a tile and its toggle in the viewer,
// the sidebar's sections and menus, the submenu of a file's menu, a
// collection in the tab, the toasts' buttons and the History tab.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The app with collections, views and undo read, and the browser's parts drawn. */
async function started() {
  const app = await startedApp();
  const coll = await import("../collections");
  const views = await import("../savedviews");
  const undo = await import("../undo");
  coll.listen();
  views.listen();
  undo.listen();
  const { Folder } = await import("./Folder");
  const { Sidebar } = await import("./Sidebar");
  const { Toolbar } = await import("./Toolbar");
  const { ContextMenu } = await import("./ContextMenu");
  const { CollectionMenu } = await import("./Collections");
  const { NewCollectionDialog } = await import("./CollectDialogs");
  const { Notice } = await import("./Notice");
  const view = render(
    <>
      <Toolbar />
      <Sidebar />
      <Folder />
      <ContextMenu />
      <CollectionMenu />
      <NewCollectionDialog />
      <Notice />
    </>,
  );
  await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile--loading")).toHaveLength(0));
  await vi.waitFor(() => expect(coll.list.value.length).toBe(1));
  return { ...app, coll, views, undo, view };
}

/** The corner of the tile of a file, by its position. */
function cornerAt(container: Element, index: number): HTMLElement {
  const corner = container.querySelectorAll<HTMLElement>(".ap-tile__corner")[index];
  if (!corner) throw new Error(`no corner at ${index}`);
  return corner;
}

/** The entry of the first file: the one whose tile has a corner. */
function firstFile(container: Element): HTMLElement {
  const entry = container.querySelector<HTMLElement>(".ap-tile__corner")?.closest<HTMLElement>(".entry");
  if (!entry) throw new Error("no file entry");
  return entry;
}

const filled = (corner: HTMLElement): boolean => corner.querySelector("path[fill='currentColor']") !== null;

describe("Find similar on a tile and in the menu (board 71)", () => {
  it("sits left of the heart, Tab reaching it first, and opens the tab without selecting", async () => {
    const { view, s } = await started();
    const corner = cornerAt(view.container, 0);
    const buttons = within(corner).getAllByRole("button");
    expect(buttons.map((b) => b.getAttribute("aria-label"))).toEqual(["Find similar", "Favourite"]);
    expect(buttons[0]?.getAttribute("title")).toBe("Find similar");
    const tabs = await import("../tabs");
    if (buttons[0]) fireEvent.click(buttons[0]);
    await vi.waitFor(() => expect(tabs.similarShown()).toBeDefined());
    expect(s.selection.value.ranges).toEqual([]);
  });

  it("stays in its place, disabled with the reason, without the model; Shift+S says it in a toast", async () => {
    const { view, fake } = await started();
    fake.lookalikes.inUse = false;
    const fs = await import("../findsimilar");
    fs.forget();
    await vi.waitFor(() =>
      expect(within(cornerAt(view.container, 0)).getByRole("button", { name: "Find similar" })).toHaveProperty(
        "disabled",
        true,
      ),
    );
    const button = within(cornerAt(view.container, 0)).getByRole("button", { name: "Find similar" });
    expect(button.getAttribute("title")).toBe("Find similar needs the image similarity model");
    const tile = firstFile(view.container);
    fireEvent.click(tile);
    fireEvent.contextMenu(tile);
    const line = within(await screen.findByRole("menu")).getByRole("menuitem", { name: /Find similar/ });
    expect(line.textContent).toBe("Find similarNeeds the image model");
    expect(line).toHaveProperty("disabled", true);
    const act = await import("../actions");
    act.run("similar");
    await screen.findByText("Find similar needs the image similarity model");
  });
});

describe("the heart on a tile (board 41)", () => {
  it("is hidden and outlined on a file not in favourites, shown and filled on one in, and a click toggles it", async () => {
    const { view, coll, s } = await started();
    const first = s.ids.value[0] ?? 0;
    const corner = cornerAt(view.container, 0);
    const heart = within(corner).getByRole("button", { name: "Favourite" });
    expect(corner.classList.contains("is-shown")).toBe(false); // shown only under the pointer or the focus
    expect(filled(corner)).toBe(false);
    expect(heart.getAttribute("aria-pressed")).toBe("false");
    expect(heart.getAttribute("title")).toBe("Add to favourites");
    fireEvent.click(heart);
    await vi.waitFor(() => expect(coll.favourites.value.has(first)).toBe(true));
    const after = cornerAt(view.container, 0);
    expect(after.classList.contains("is-shown")).toBe(true);
    expect(filled(after)).toBe(true);
    expect(within(after).getByRole("button", { name: "Favourite" }).getAttribute("aria-pressed")).toBe("true");
    expect(within(after).getByRole("button", { name: "Favourite" }).getAttribute("title")).toBe(
      "Take it out of favourites",
    );
    expect(s.selection.value.ranges).toEqual([]); // the click neither selects nor opens
    await screen.findByText("Added 1 file to favourites");
  });

  it("S takes the selection in, and out again when every file is in", async () => {
    const { coll, s } = await started();
    const act = await import("../actions");
    act.run("selectAll");
    act.run("favourite"); // S
    await vi.waitFor(() => expect(coll.favourites.value.size).toBe(3));
    expect(s.ids.value.every((id) => coll.favourites.value.has(id))).toBe(true);
    act.run("favourite");
    await vi.waitFor(() => expect(coll.favourites.value.size).toBe(0));
  });
});

describe("collections from the menu, the sidebar and the tab (boards 40 and 41)", () => {
  it("adds through the submenu, making a new collection with its files", async () => {
    const { view, coll, api, s } = await started();
    const tile = firstFile(view.container);
    fireEvent.click(tile);
    fireEvent.contextMenu(tile);
    const menu = await screen.findByRole("menu");
    const lines = within(menu).getAllByRole("menuitem");
    expect(lines.slice(0, 4).map((m) => m.textContent)).toEqual([
      "OpenEnter",
      "Find similarShift S",
      "Like this paletteShift C",
      "Show in Explorer",
    ]);
    expect(menu.textContent).not.toContain("Nothing to undo"); // undo is the empty area's menu's (board 169)
    fireEvent.click(within(menu).getByRole("menuitem", { name: /Add to a collection/ }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "New collection…" }));
    const dialog = await screen.findByRole("dialog", { name: "New collection" });
    fireEvent.input(within(dialog).getByRole("textbox", { name: "Name" }), { target: { value: "Coat project" } });
    fireEvent.click(within(dialog).getByRole("button", { name: "Make it and add 1 file" }));
    await vi.waitFor(() => expect(api.createCollection).toHaveBeenCalledWith("Coat project", [s.ids.value[0]]));
    await vi.waitFor(() => expect(coll.list.value.length).toBe(2));
    const section = screen.getByRole("region", { name: "Collections" });
    expect(within(section).getByRole("button", { name: /Coat project/ })).toBeTruthy();
    expect(within(section).getByRole("button", { name: /Favourites/ })).toBeTruthy();
  });

  it("opens the menu of the file under the cursor on the menu key, keeping the selection", async () => {
    const { view, s } = await started();
    const file = firstFile(view.container);
    const index = Number(file.closest<HTMLElement>("[data-index]")?.dataset["index"]);
    fireEvent.click(file);
    const grid = view.container.querySelector<HTMLElement>(".ap-vgrid");
    if (!grid) throw new Error("no grid");
    fireEvent.contextMenu(grid, { button: 0 });
    const menu = await screen.findByRole("menu");
    expect(within(menu).getByRole("menuitem", { name: /Add to a collection/ })).toBeTruthy();
    expect(s.selection.value.cursor).toBe(index);
    expect(s.selection.value.ranges).toEqual([{ from: index, to: index }]);
  });

  it("opens the folder's menu on a right click on the empty part", async () => {
    const { view, s } = await started();
    fireEvent.click(firstFile(view.container));
    const grid = view.container.querySelector<HTMLElement>(".ap-vgrid");
    if (!grid) throw new Error("no grid");
    fireEvent.contextMenu(grid, { button: 2 });
    const menu = await screen.findByRole("menu");
    expect(within(menu).queryByRole("menuitem", { name: /Add to a collection/ })).toBeNull();
    expect(s.selection.value.ranges).toEqual([]);
  });

  it("opens a collection in the tab with its heading, your order and its own menu", async () => {
    const { view, coll, api } = await started();
    await api.createCollection("Coats", [102, 101]);
    await coll.load();
    fireEvent.click(within(screen.getByRole("region", { name: "Collections" })).getByRole("button", { name: /Coats/ }));
    await screen.findByText("Collection · your order");
    expect(screen.getByText("2 files")).toBeTruthy();
    expect(screen.getByRole("textbox", { name: /Search/ }).getAttribute("placeholder")).toBe("Search this collection");
    expect(screen.getByRole("radio", { name: "Your order" }).getAttribute("aria-checked")).toBe("true");
    await vi.waitFor(() => expect(view.container.querySelectorAll(".ap-tile__corner")).toHaveLength(2));
    const tile = firstFile(view.container);
    fireEvent.click(tile);
    fireEvent.contextMenu(tile);
    const menu = await screen.findByRole("menu");
    expect(within(menu).getByRole("menuitem", { name: /Remove from this collection/ })).toBeTruthy();
    expect(within(menu).getByRole("menuitem", { name: "Move to the start" })).toBeTruthy();
  });

  it("shows the empty favourites with how to fill them", async () => {
    await started();
    fireEvent.click(
      within(screen.getByRole("region", { name: "Collections" })).getByRole("button", { name: /Favourites/ }),
    );
    await screen.findByText("No favourites yet");
    expect(screen.getByText("Press S on a picture, or use the heart on its thumbnail or in the viewer.")).toBeTruthy();
  });

  it("deletes a collection from its menu without asking, and the toast has Undo", async () => {
    const { coll, api } = await started();
    await api.createCollection("Old", []);
    await coll.load();
    const row = within(screen.getByRole("region", { name: "Collections" })).getByRole("button", { name: /Old/ });
    fireEvent.contextMenu(row);
    fireEvent.click(await screen.findByRole("menuitem", { name: "Delete the collection" }));
    await vi.waitFor(() => expect(api.deleteCollection).toHaveBeenCalledTimes(1));
    expect(screen.queryByRole("dialog")).toBeNull();
    await screen.findByText('Deleted the collection "Old"');
    fireEvent.click(screen.getByRole("button", { name: "Undo" }));
    await vi.waitFor(() => expect(api.undo).toHaveBeenCalledTimes(1));
  });
});

describe("a collection's export and the history from elsewhere (boards 40, 43 and 44)", () => {
  it("exports one collection from its menu", async () => {
    const { coll, api } = await started();
    const made = await api.createCollection("Coats", []);
    await coll.load();
    const row = within(screen.getByRole("region", { name: "Collections" })).getByRole("button", { name: /Coats/ });
    fireEvent.contextMenu(row);
    fireEvent.click(await screen.findByRole("menuitem", { name: "Export this collection" }));
    await vi.waitFor(() => expect(api.exportPlan).toHaveBeenCalledWith(made.id));
  });

  it("gives the toast of a restored copy Show the history, which opens the History tab", async () => {
    const { actionsOf } = await import("./Notice");
    const tabs = await import("../tabs");
    const [button] = actionsOf({ kind: "restored", atMs: 1000 });
    expect(button?.label).toBe("Show the history");
    button?.onClick();
    expect(tabs.historyShown()).toBe(true);
  });

  it("gives the toast of files copied or moved into a folder Undo and Show", async () => {
    const { actionsOf } = await import("./Notice");
    const moved = actionsOf({ kind: "movedTo", count: 3, dest: "Refs", dir: 7 });
    expect(moved.map((a) => a.label)).toEqual(["Undo", "Show"]);
    const copied = actionsOf({ kind: "copiedTo", count: 3, dest: "Refs", dir: 7 });
    expect(copied.map((a) => a.label)).toEqual(["Undo", "Show"]);
  });

  it("gives the toast's Undo its key, Ctrl Z, in the button and its tooltip; Show has none (board 184)", async () => {
    const { actionsOf } = await import("./Notice");
    const [undo, show] = actionsOf({ kind: "movedTo", count: 3, dest: "Refs", dir: 7 });
    expect(undo?.keys).toEqual(["Ctrl", "Z"]);
    expect(undo?.title).toBe("Undo (Ctrl Z)");
    expect(show?.keys).toBeUndefined();
  });
});

describe("the heart in the viewer (board 41)", () => {
  it("is one toggle labelled Favourite: outlined while out, filled and pressed while in", async () => {
    const { s } = await startedApp();
    const coll = await import("../collections");
    coll.listen();
    const v = await import("../viewer");
    const { Viewer } = await import("./Viewer");
    await s.openDir(5);
    v.open(260);
    render(<Viewer />);
    const heart = await screen.findByRole("button", { name: "Favourite" });
    expect(heart.getAttribute("aria-pressed")).toBe("false");
    expect(heart.getAttribute("title")).toBe("Add to favourites (S)");
    fireEvent.keyDown(window, { key: "s" });
    await vi.waitFor(() =>
      expect(screen.getByRole("button", { name: "Favourite" }).getAttribute("aria-pressed")).toBe("true"),
    );
    expect(screen.getByRole("button", { name: "Favourite" }).getAttribute("title")).toBe(
      "Take it out of favourites (S)",
    );
    const part = screen.getByRole("region", { name: "Collections" });
    await within(part).findByText("In 1 collection"); // folded at first (board 88)
    fireEvent.click(within(part).getByRole("button", { name: "Collections" }));
    await within(part).findByText("Favourites");
    fireEvent.click(within(part).getByRole("button", { name: "Take it out of Favourites" }));
    await vi.waitFor(() => expect(coll.favourites.value.has(260)).toBe(false));
  });
});

describe("the History tab (board 42)", () => {
  it("lists the steps newest first with their state, and undoes to the row chosen", async () => {
    const { fake, api } = await startedApp();
    const undo = await import("../undo");
    const tabs = await import("../tabs");
    undo.listen();
    fake.made({ action: "missing.remove", files: 12, undoable: false, reason: "removed" });
    fake.made({ action: "view.save", args: { name: "Backlit armour" } });
    fake.made({ action: "tags.add", args: { tag: "rim light" }, files: 500 });
    const { History } = await import("./History");
    tabs.openHistory();
    render(<History />);
    await screen.findByText('Added "rim light" to 500 files');
    expect(screen.getByText("3 steps")).toBeTruthy();
    expect(screen.getByText("Can't be undone: removed for good")).toBeTruthy();
    const undoTo = screen.getByRole("button", { name: "Undo to here" });
    expect(undoTo.hasAttribute("disabled")).toBe(true);
    fireEvent.click(screen.getByText('Saved the view "Backlit armour"'));
    fireEvent.click(screen.getByRole("button", { name: "Undo to here" }));
    const asked = await screen.findByRole("dialog", { name: "Undo 2 steps?" });
    expect(api.undoTo).not.toHaveBeenCalled();
    fireEvent.click(within(asked).getByRole("button", { name: "Undo 2 steps" }));
    await vi.waitFor(() => expect(api.undoTo).toHaveBeenCalledWith(2));
    await vi.waitFor(() => expect(screen.getAllByText("Undone")).toHaveLength(2));
  });
});
