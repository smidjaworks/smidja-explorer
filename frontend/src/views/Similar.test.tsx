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
      "Mark as NSFWShift N",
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
      "Tags",
      "Find similar",
      "Add to favourites",
      "Add to a collection",
      "Mark as NSFW",
      "Write metadata files…",
      "Copy path",
      "Show in Explorer",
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

describe("a key on a button", () => {
  it("is the button's: Enter on the scope's button opens no file", async () => {
    const { tabs } = await started();
    const v = await import("../viewer");
    const similar = await import("../similar");
    ask(tabs);
    await screen.findByLabelText("The files found");
    similar.moveTo(tabs.similarShown() ?? 0, 0);
    const scope = screen.getByRole("button", { name: /The whole library/ });
    expect(fireEvent.keyDown(scope, { key: "Enter" })).toBe(true);
    expect(fireEvent.keyDown(scope, { key: " " })).toBe(true);
    expect(v.isOpen()).toBe(false);
  });
});

describe("alike by layout (board 221)", () => {
  const byLayout: Similar = {
    files: [dupRow(911, "render.png"), dupRow(912, "paint.png")],
    similarity: [0.91, 0.64],
    inScope: 10,
    read: 4,
  };

  it("orders by layout when Layout is chosen, each tile saying its layout likeness", async () => {
    const app = await started();
    app.fake.lookalikes.byLayout = () => byLayout;
    ask(app.tabs);
    await screen.findByText("97%");
    fireEvent.click(screen.getByRole("radio", { name: "Layout" }));
    await vi.waitFor(() =>
      expect(app.api.findSimilarByLayout).toHaveBeenLastCalledWith({ files: [101], scope: "library", dir: 4 }),
    );
    const grid = await screen.findByLabelText("The files found");
    await within(grid).findByText("Layout 91%");
    expect(screen.getByText(/Most alike in layout first/)).toBeTruthy();
    expect(screen.getByText(/4 of 10 images here have their layout read/)).toBeTruthy();
  });

  it("greys Content with its reason while the image model is not in use", async () => {
    const app = await started();
    app.fake.lookalikes.inUse = false;
    app.fake.lookalikes.byLayout = () => byLayout;
    const fs = await import("../findsimilar");
    fs.blockOf([101]);
    await vi.waitFor(() => expect(fs.blockOf([101])).toBe("noModel"));
    await fs.findSimilarOf([dupRow(101, "file_101.png")], { dir: 4, name: "Pictures" });
    const content = await screen.findByRole("radio", { name: "Content" });
    expect(content.hasAttribute("disabled") || content.getAttribute("aria-disabled") === "true").toBe(true);
    expect(content.getAttribute("title")).toBe("Needs the image model");
    expect(screen.getByRole("radio", { name: "Layout" }).getAttribute("aria-checked")).toBe("true");
    const grid = await screen.findByLabelText("The files found");
    await within(grid).findByText("Layout 91%");
    fireEvent.keyDown(grid, { key: "ArrowRight" });
    fireEvent.keyDown(document.activeElement ?? grid, { key: "i" });
    await screen.findByText(/is 91% alike in layout to file_101.png/);
  });

  it("says why a file is here with the two layouts, I under the cursor", async () => {
    const app = await started();
    app.fake.lookalikes.byLayout = () => byLayout;
    ask(app.tabs);
    await screen.findByText("97%");
    fireEvent.click(screen.getByRole("radio", { name: "Layout" }));
    const grid = await screen.findByLabelText("The files found");
    await within(grid).findByText("Layout 91%");
    fireEvent.keyDown(grid, { key: "ArrowRight" });
    fireEvent.keyDown(document.activeElement ?? grid, { key: "i" });
    await screen.findByText(/is 91% alike in layout to file_101.png/);
    expect(screen.getByRole("img", { name: "The layout of file_101.png" })).toBeTruthy();
    expect(screen.getByText("Outlined: where they differ most.")).toBeTruthy();
  });
});
