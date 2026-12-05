// Find similar as it is drawn (design board 25), over a fake API: the tab
// named after the file, the likeness on each tile, the scope's picker, the
// banner while some of the scope is not read, the banner without the model,
// Find images like these from a selection of the files found, and Escape.

import { act, fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { Similar } from "../api";
import { rejection } from "../test/fakeApi";
import { startedApp } from "../test/app";
import { dupRow } from "../test/fakeDuplicates";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const found: Similar = {
  files: [dupRow(901, "near.png"), dupRow(902, "close.png"), dupRow(903, "far.png")],
  similarity: [0.97, 0.9, 0.61],
  inScope: 10,
  read: 10,
};

/** The app with the tabs, the strip and the find similar tab drawn; find similar asked for file 101 from Pictures. */
async function started(answer: Similar = found) {
  const app = await startedApp();
  app.fake.lookalikes.similar = () => answer;
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  const { WindowStrip } = await import("./WindowStrip");
  const { Similar } = await import("./Similar");
  render(
    <>
      <WindowStrip />
      <Similar />
    </>,
  );
  return { ...app, tabs };
}

/** Asks for the files like 101 from Pictures. */
function ask(tabs: Awaited<ReturnType<typeof started>>["tabs"]): void {
  tabs.openSimilar({ files: [101], name: "file_101.png", dir: 4, dirName: "Pictures", rows: [] });
}

describe("the tab", () => {
  it("is named after the file and shows the likeness on each tile", async () => {
    const { tabs } = await started();
    ask(tabs);
    await screen.findByRole("heading", { name: "Similar to file_101.png" });
    expect(screen.getByRole("tab", { name: /Similar to file_101.png/ })).toBeTruthy();
    expect(screen.getByText("3 files")).toBeTruthy();
    const grid = screen.getByLabelText("The files found");
    expect(within(grid).getByText("97%")).toBeTruthy();
    expect(within(grid).getByText("61%")).toBeTruthy();
  });

  it("looks in the folder and below it when the picker says so", async () => {
    const { tabs, api } = await started();
    ask(tabs);
    fireEvent.click(await screen.findByRole("button", { name: /The whole library/ }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "Pictures and every folder below it" }));
    await vi.waitFor(() => expect(api.findSimilar).toHaveBeenLastCalledWith({ files: [101], scope: "below", dir: 4 }));
    await screen.findByRole("button", { name: /Pictures and every folder below it/ });
  });

  it("says how many of the scope are read while some are not", async () => {
    const { tabs } = await started({ ...found, inScope: 150000, read: 41208 });
    ask(tabs);
    await screen.findByText(/41,208 of 150,000 images here are read/);
  });

  it("explains the model is needed, and shows no problem", async () => {
    const app = await started();
    app.fake.lookalikes.similarFails = rejection("unavailable", "no_embedder");
    ask(app.tabs);
    await screen.findByText(/Find similar needs the image similarity model/);
    expect(app.problem.problem.value).toBeNull();
  });
});

describe("the files found", () => {
  it("asks for images like the ones selected, in a tab of their own", async () => {
    const { tabs, api } = await started();
    ask(tabs);
    const grid = await screen.findByLabelText("The files found");
    fireEvent.click(within(grid).getByTitle("near.png"));
    fireEvent.click(within(grid).getByTitle("close.png"), { ctrlKey: true });
    fireEvent.contextMenu(within(grid).getByTitle("close.png"));
    const menu = await screen.findByRole("menu", { name: "File found" });
    expect(
      within(menu)
        .getAllByRole("menuitem")
        .map((m) => m.textContent),
    ).toEqual([
      "OpenEnter",
      "Find images like theseShift S",
      "Show in Explorer",
      "TagsT",
      "Add to favouritesS",
      "Add to a collection",
    ]); // the first lines of every picture's menu (board 71), then the browse grid's lines on the picked (board 112)
    expect(within(grid).getAllByRole("button", { name: "Find similar" })).toHaveLength(3);
    fireEvent.click(await screen.findByRole("menuitem", { name: /Find images like these/ }));
    await screen.findByRole("heading", { name: "Like these 2 files" });
    expect(api.findSimilar).toHaveBeenLastCalledWith({ files: [901, 902], scope: "library", dir: 4 });
    expect(tabs.tabs.value).toHaveLength(3);
  });

  it("shows the browse grid's bar from one file picked, and T opens the tag editor on the picked (board 112)", async () => {
    const { tabs } = await started();
    const tagging = await import("../tagging");
    ask(tabs);
    const grid = await screen.findByLabelText("The files found");
    expect(screen.queryByRole("toolbar", { name: "Selection" })).toBeNull();
    fireEvent.click(within(grid).getByTitle("near.png"));
    const bar = screen.getByRole("toolbar", { name: "Selection" });
    expect(within(bar).getByText("1 of 3 selected")).toBeTruthy();
    expect(
      within(bar)
        .getAllByRole("button")
        .map((b) => b.textContent),
    ).toEqual([
      "Show in Explorer",
      "Find similar",
      "Tags",
      "Add to favourites",
      "Add to a collection",
      "Write metadata files…",
      "Copy path",
      "Clear",
    ]);
    fireEvent.click(within(grid).getByTitle("far.png"), { ctrlKey: true });
    expect(within(bar).getByText("2 of 3 selected")).toBeTruthy();
    expect(within(bar).queryByRole("button", { name: "Show in Explorer" })).toBeNull();
    fireEvent.keyDown(window, { key: "t" });
    expect(tagging.editing.value).toEqual([901, 903]);
    act(() => tagging.closeEditor());
    fireEvent.click(within(bar).getByRole("button", { name: "Clear" }));
    expect(screen.queryByRole("toolbar", { name: "Selection" })).toBeNull();
  });

  it("shows the same bar when the results are drawn as cards (board 115)", async () => {
    const { tabs } = await started();
    const { setFoundView } = await import("../foundview");
    ask(tabs);
    const grid = await screen.findByLabelText("The files found");
    act(() => setFoundView("cards"));
    try {
      fireEvent.click(within(grid).getByTitle("near.png"));
      fireEvent.click(within(grid).getByTitle("close.png"), { ctrlKey: true });
      const bar = screen.getByRole("toolbar", { name: "Selection" });
      expect(within(bar).getByText("2 of 3 selected")).toBeTruthy();
      expect(within(bar).getByRole("button", { name: "Tags" })).toBeTruthy();
      fireEvent.click(within(bar).getByRole("button", { name: "Clear" }));
      expect(screen.queryByRole("toolbar", { name: "Selection" })).toBeNull();
    } finally {
      act(() => setFoundView("grid"));
    }
  });

  it("picks the file under the cursor with Space and Ctrl+Space, and moves with Ctrl and an arrow (board 113, D2, D3)", async () => {
    const { tabs } = await started();
    const similar = await import("../similar");
    ask(tabs);
    const grid = await screen.findByLabelText("The files found");
    const tab = tabs.similarShown() ?? 0;
    act(() => similar.moveTo(tab, 0));
    fireEvent.keyDown(grid, { key: "ArrowRight", ctrlKey: true });
    expect(similar.searchOf(tab)?.selection.cursor).toBe(1);
    fireEvent.keyDown(window, { key: " " });
    expect(similar.selectedFiles(tab).map((r) => r.id)).toEqual([902]);
    act(() => similar.moveTo(tab, 2));
    fireEvent.keyDown(window, { key: " ", ctrlKey: true });
    expect(similar.selectedFiles(tab).map((r) => r.id)).toEqual([902, 903]);
    fireEvent.keyDown(window, { key: " " });
    expect(similar.selectedFiles(tab).map((r) => r.id)).toEqual([902]);
  });

  it("opens the menu of the file under the cursor on the menu key, and Escape gives the focus back to the grid", async () => {
    const { tabs } = await started();
    const similar = await import("../similar");
    ask(tabs);
    const grid = await screen.findByLabelText("The files found");
    const tab = tabs.similarShown() ?? 0;
    act(() => similar.moveTo(tab, 1));
    grid.focus();
    fireEvent.contextMenu(grid, { button: 0 });
    const menu = await screen.findByRole("menu", { name: "File found" });
    expect(similar.selectedFiles(tab).map((r) => r.id)).toEqual([902]);
    fireEvent.keyDown(within(menu).getAllByRole("menuitem")[0] ?? menu, { key: "Escape" });
    await vi.waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
    expect(document.activeElement).toBe(grid);
  });

  it("opens no menu on a right click on the grid's empty part", async () => {
    const { tabs } = await started();
    const similar = await import("../similar");
    ask(tabs);
    const grid = await screen.findByLabelText("The files found");
    act(() => similar.moveTo(tabs.similarShown() ?? 0, 1));
    fireEvent.contextMenu(grid, { button: 2 });
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("clears the selection with Escape, then closes the tab", async () => {
    const { tabs } = await started();
    ask(tabs);
    const grid = await screen.findByLabelText("The files found");
    fireEvent.click(within(grid).getByTitle("near.png"));
    fireEvent.keyDown(window, { key: "Escape" });
    expect(tabs.tabs.value).toHaveLength(2);
    fireEvent.keyDown(window, { key: "Escape" });
    expect(tabs.tabs.value).toHaveLength(1);
    expect(screen.queryByLabelText("The files found")).toBeNull();
  });
});

describe("the look-only viewer over the files found (board 57)", () => {
  it("opens on a double-click with the file asked about leading, and Escape comes back with the file selected", async () => {
    const { tabs } = await started();
    const { Viewer } = await import("./Viewer");
    render(<Viewer />);
    const v = await import("../viewer");
    const similar = await import("../similar");
    ask(tabs);
    const grid = await screen.findByLabelText("The files found");
    const tile = within(grid).getAllByRole("img")[1]?.closest(".ap-tile");
    if (!tile) throw new Error("no second tile");
    fireEvent.dblClick(tile);
    await screen.findByText("Look only");
    expect(v.ids()).toEqual([101, 901, 902, 903]);
    expect(v.file()).toBe(902);
    expect(screen.getAllByRole("button", { name: "Find similar" }).some((b) => b.textContent === "Find similar")).toBe(
      true,
    );
    await vi.waitFor(() => {
      fireEvent.keyDown(window, { key: "ArrowRight" }); // once the viewer listens to the keys
      expect(v.file()).toBe(903);
    });
    fireEvent.keyDown(window, { key: "Escape" });
    expect(v.isOpen()).toBe(false);
    const tab = tabs.similarShown();
    expect(tab).toBeDefined();
    expect(similar.selectedFiles(tab ?? 0).map((r) => r.id)).toEqual([903]);
  });

  it("opens the file under the cursor on Enter", async () => {
    const { tabs } = await started();
    const { Viewer } = await import("./Viewer");
    render(<Viewer />);
    const v = await import("../viewer");
    const similar = await import("../similar");
    ask(tabs);
    await screen.findByLabelText("The files found");
    similar.moveTo(tabs.similarShown() ?? 0, 0);
    fireEvent.keyDown(window, { key: "Enter" });
    await screen.findByText("Look only");
    expect(v.file()).toBe(901);
  });
});
