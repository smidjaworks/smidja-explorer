// Which tags show where, as drawn (boards 59 and 89), over a fake API:
// Settings › Tags, the sidebar's flat list with the tags chosen first, its
// menu and Choose tags, "Applies to"
// in the tag manager and the tag's menu, the question before a tag for
// videos goes on an image, and the tags under the tiles. Pictures (folder 4)
// is open.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app over a fake disk with a general tag (dusk) and an artist (xyz) on files of Pictures. */
async function tagged() {
  const app = await startedApp(async (fake) => {
    await fake.addNewTag([102, 103], "dusk");
    await fake.addNewTag([103], "artist:xyz");
  });
  const tagging = await import("../tagging");
  const show = await import("../tagdisplay");
  await tagging.readVocabulary();
  return { ...app, tagging, show };
}

/** The whole app drawn, its tags in view counted. */
async function drawn() {
  const app = await tagged();
  const { App } = await import("./App");
  app.tagging.start();
  render(<App />);
  const side = within(await screen.findByRole("region", { name: "Tags in this view" }));
  await side.findByRole("button", { name: /^dusk/ });
  return { ...app, side };
}

describe("Settings › Tags", () => {
  it("has a row per kind whose choices are stored at once, and goes back to the defaults", async () => {
    const { api, show } = await tagged();
    await openSettingsAt("Tags");
    const table = within(await screen.findByRole("table", { name: "Which tags show, kind by kind" }));
    expect(table.getAllByRole("row").length).toBe(9);
    expect(table.queryByRole("checkbox", { name: "Medium among the most used in the sidebar" })).toBeNull();
    const meta = table.getByRole("checkbox", { name: "Meta among the most used in the sidebar" });
    expect((meta as HTMLInputElement).checked).toBe(false);
    fireEvent.click(table.getByRole("checkbox", { name: "Artist among the most used in the sidebar" }));
    await vi.waitFor(() => expect(show.display().artist.sidebar).toBe("off"));
    const tiles = within(table.getByRole("radiogroup", { name: "Character on the tiles" }));
    fireEvent.click(tiles.getByRole("radio", { name: "Confirmed" }));
    await vi.waitFor(() => expect(show.display().character.tiles).toBe("confirmed"));
    expect(vi.mocked(api.saveSettings).mock.lastCall?.[0].tagDisplay?.["artist"]?.sidebar).toBe("off");
    fireEvent.click(screen.getByRole("button", { name: "Back to the defaults" }));
    await vi.waitFor(() => expect(show.isDefault(show.display())).toBe(true));
  });

  it("adds a tag found by name to those shown first, and takes it off by its cross", async () => {
    const { show } = await tagged();
    await openSettingsAt("Tags");
    fireEvent.click(await screen.findByRole("button", { name: "Add a tag" }));
    const pop = within(await screen.findByRole("dialog", { name: "Add a tag" }));
    fireEvent.input(pop.getByRole("textbox", { name: "Find a tag to add" }), { target: { value: "du" } });
    fireEvent.click(await pop.findByRole("checkbox", { name: "dusk" }));
    await vi.waitFor(() => expect(show.pinned()).toEqual([1]));
    fireEvent.click(await screen.findByRole("button", { name: "Stop showing dusk first" }));
    await vi.waitFor(() => expect(show.pinned()).toEqual([]));
    expect(await screen.findByText("None chosen yet. Choose tags from a tag's menu.")).toBeTruthy();
  });

  it("lists the tags left out of the most used, each taken back by its cross", async () => {
    const { show } = await tagged();
    await show.toggleLeftOut(1);
    await openSettingsAt("Tags");
    fireEvent.click(await screen.findByRole("button", { name: "Take dusk back among the most used" }));
    await vi.waitFor(() => expect(show.leftOut()).toEqual([]));
  });
});

describe("the sidebar's tags in view", () => {
  it("lists a chosen tag first, each with its kind's icon, and leaves a kind out of the most used", async () => {
    const { show, side } = await drawn();
    await show.togglePin(2);
    await vi.waitFor(() =>
      expect(side.getAllByRole("button", { name: /^(xyz|dusk)/ })[0]?.textContent).toMatch(/^xyz/),
    );
    expect(side.queryByRole("heading", { name: /Artist|General/ })).toBeNull();
    await show.togglePin(2);
    await show.setKind("artist", { sidebar: "off" });
    await vi.waitFor(() => expect(side.queryByRole("button", { name: /^xyz/ })).toBeNull());
    fireEvent.click(side.getByRole("button", { name: "Show all 2" }));
    expect(await side.findByRole("button", { name: /^xyz/ })).toBeTruthy();
  });

  it("orders the chosen tags by a move in the sidebar, the most used not moved (board 123)", async () => {
    const { api, show, side } = await drawn();
    await show.togglePin(1);
    await show.togglePin(2);
    const mine = within(await side.findByRole("list", { name: "My tags" }));
    await vi.waitFor(() => expect(mine.getAllByRole("button")).toHaveLength(2));
    fireEvent.keyDown(mine.getByRole("button", { name: /^xyz/ }), { key: "ArrowUp", ctrlKey: true, shiftKey: true });
    await vi.waitFor(() => expect(api.saveSidebarTags).toHaveBeenLastCalledWith([2, 1]));
    await show.togglePin(1);
    const rest = await side.findByRole("list", { name: "The most used here" });
    expect(rest.querySelector("li")?.getAttribute("draggable")).not.toBe("true");
  });

  it("shows only the chosen tags from the section's menu, and opens Settings › Tags from it", async () => {
    const { side, show } = await drawn();
    const set = await import("../settings");
    fireEvent.click(screen.getByRole("button", { name: "More for tags in this view" }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "Only my tags" }));
    await vi.waitFor(() => expect(show.fill()).toBe("none"));
    expect(await side.findByText("None of your tags is in this view")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "More for tags in this view" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Tags in Settings" }));
    await vi.waitFor(() => expect(set.open.value).toBe(true));
    expect(set.section.value).toBe("tags");
  });

  it("chooses tags in a popover: the kinds among the most used are those of Settings, the medium not offered", async () => {
    const { show } = await drawn();
    fireEvent.click(screen.getByRole("button", { name: "More for tags in this view" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Choose tags…" }));
    const pop = within(await screen.findByRole("dialog", { name: "Choose tags" }));
    expect(pop.queryByRole("checkbox", { name: "Medium among the most used in the sidebar" })).toBeNull();
    fireEvent.click(pop.getByRole("checkbox", { name: "Meta among the most used in the sidebar" }));
    await vi.waitFor(() => expect(show.display().meta.sidebar).toBe("all"));
    fireEvent.input(pop.getByRole("textbox", { name: "Find a tag to add" }), { target: { value: "du" } });
    fireEvent.click(await pop.findByRole("checkbox", { name: "dusk" }));
    await vi.waitFor(() => expect(show.pinned()).toEqual([1]));
    expect(await pop.findByRole("list", { name: "Shown first" })).toBeTruthy();
    fireEvent.click(pop.getByRole("radio", { name: "Nothing else" }));
    await vi.waitFor(() => expect(show.fill()).toBe("none"));
  });

  it("orders the chosen tags with Ctrl+Shift+Up and Down, the focus staying on the tag, or with a drag and its drop line, and takes one off with its cross", async () => {
    const { show } = await drawn();
    await show.togglePin(1);
    await show.togglePin(2);
    fireEvent.click(screen.getByRole("button", { name: "More for tags in this view" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Choose tags…" }));
    const pop = within(await screen.findByRole("dialog", { name: "Choose tags" }));
    expect(pop.getByText("Drag, or Ctrl+Shift+Up and Down, to order")).toBeTruthy();
    const press = (name: string): HTMLElement => pop.getByRole("button", { name });
    press("xyz").focus();
    fireEvent.keyDown(press("xyz"), { key: "ArrowUp", ctrlKey: true, shiftKey: true });
    await vi.waitFor(() => expect(show.pinned()).toEqual([2, 1]));
    await vi.waitFor(() => expect(document.activeElement).toBe(press("xyz")));
    fireEvent.keyDown(press("xyz"), { key: "ArrowUp", ctrlKey: true, shiftKey: true }); // the top stops it
    fireEvent.keyDown(press("dusk"), { key: "ArrowDown", ctrlKey: true, shiftKey: true });
    expect(show.pinned()).toEqual([2, 1]);

    const row = (name: string): HTMLElement => press(name).closest("li") ?? document.body;
    fireEvent.dragStart(row("dusk"));
    fireEvent.dragOver(row("xyz"));
    expect(document.querySelectorAll(".ap-reorder .ap-drop-line")).toHaveLength(1);
    fireEvent.drop(row("xyz"));
    await vi.waitFor(() => expect(show.pinned()).toEqual([1, 2]));
    expect(document.querySelectorAll(".ap-reorder .ap-drop-line")).toHaveLength(0);
    fireEvent.click(pop.getByRole("button", { name: "Stop showing xyz first" }));
    await vi.waitFor(() => expect(show.pinned()).toEqual([1]));
  });

  it("chooses a tag and leaves one out from the tag's menu", async () => {
    const { show, side } = await drawn();
    fireEvent.contextMenu(side.getByRole("button", { name: /^dusk/ }), { clientX: 20, clientY: 300 });
    fireEvent.click(await screen.findByRole("menuitemcheckbox", { name: "Show first in the sidebar" }));
    await vi.waitFor(() => expect(show.pinned()).toEqual([1]));
    fireEvent.contextMenu(side.getByRole("button", { name: /^xyz/ }), { clientX: 20, clientY: 300 });
    fireEvent.click(await screen.findByRole("menuitemcheckbox", { name: "Leave out of the most used" }));
    await vi.waitFor(() => expect(show.leftOut()).toEqual([2]));
  });
});

describe("Applies to", () => {
  it("is set from a tag's menu, one call", async () => {
    const { api, tagging, side } = await drawn();
    fireEvent.contextMenu(side.getByRole("button", { name: /^dusk/ }), { clientX: 20, clientY: 300 });
    fireEvent.click(await screen.findByRole("menuitem", { name: "Applies to" }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "Videos" }));
    await vi.waitFor(() => expect(api.setTagMedia).toHaveBeenCalledWith(1, "video"));
    await vi.waitFor(() => expect(tagging.tagById(1)?.media).toBe("video"));
  });

  it("is a choice in the tag manager's panel, and no column of a narrow list (board 248)", async () => {
    const { api } = await tagged();
    const tabs = await import("../tabs");
    const { TagManager } = await import("./TagManager");
    tabs.openTags(1);
    render(<TagManager />);
    const choice = within(await screen.findByRole("radiogroup", { name: "Applies to" }));
    fireEvent.click(choice.getByRole("radio", { name: "Images" }));
    await vi.waitFor(() => expect(api.setTagMedia).toHaveBeenCalledWith(1, "image"));
    await vi.waitFor(() =>
      expect(choice.getByRole("radio", { name: "Images" }).getAttribute("aria-checked")).toBe("true"),
    );
    const table = within(screen.getByRole("grid"));
    expect(table.queryByRole("columnheader", { name: "Applies to" })).toBeNull();
  });

  it("asks before a tag for videos goes on an image by hand; Cancel leaves it off", async () => {
    const { api, tagging } = await tagged();
    const { MediaQuestion } = await import("./TagMenu");
    render(<MediaQuestion />);
    await api.setTagMedia(2, "video");
    await tagging.readVocabulary();
    const xyz = tagging.tagById(2);
    if (!xyz) throw new Error("no xyz");
    const rows = await import("../rows");
    rows.need([101]);
    await vi.waitFor(() => expect(rows.row(101)).toBeDefined());
    const added = tagging.add([101], xyz);
    const dialog = within(await screen.findByRole("dialog", { name: 'Add "xyz" by hand?' }));
    expect(dialog.getByText(/applies to videos only, and 1 of these files is an image/)).toBeTruthy();
    fireEvent.click(dialog.getByRole("button", { name: "Cancel" }));
    expect(await added).toBe(false);
    expect(api.addTag).not.toHaveBeenCalled();
  });
});

describe("tags on the tiles", () => {
  it("are drawn on the tile's picture as chips once a kind is set to show them", async () => {
    const { show, tagging } = await tagged();
    const rows = await import("../rows");
    const { GridCell } = await import("./GridView");
    rows.need([103]);
    await vi.waitFor(() => expect(rows.row(103)?.tags?.length).toBe(2));
    const before = render(<GridCell item={103} selected={false} editing={false} />);
    expect(before.container.querySelector(".ap-tile__tags")).toBeNull();
    before.unmount();
    await show.setKind("general", { tiles: "confirmed" });
    const after = render(<GridCell item={103} selected={false} editing={false} />);
    const chips = after.container.querySelector(".ap-tile__img .ap-tile__tags");
    expect(chips?.textContent).toBe("dusk");
    expect(tagging.tagById(2)?.type).toBe("artist");
  });

  it("take no room under the tiles, so the rows are as close as without tags, whatever a scroll reads (board 154), in either spacing", async () => {
    const { show } = await tagged();
    const rows = await import("../rows");
    const spacing = await import("../gridspacing");
    const { GridCell, gridSections } = await import("./GridView");
    const filesRow = (ids: number[]): number | undefined =>
      gridSections([], { ids, groups: null }).find((x) => x.key === "files")?.rowHeight;
    expect(filesRow([101, 103])).toBe(168 + 6 + 20 + 12); // no kind shows on the tiles
    await show.setKind("general", { tiles: "confirmed" });
    expect(filesRow([101, 103])).toBe(168 + 6 + 20 + 12);
    spacing.setSpacing("compact");
    rows.need([101]); // the first screen: a file with no tag to show
    await vi.waitFor(() => expect(rows.row(101)).toBeDefined());
    const first = filesRow([101, 103]);
    expect(first).toBe(168 + 2 + 16 + 4); // tile-gap, name-leading and under-name of Compact
    rows.need([103]); // a scroll reads a file that shows dusk: the rows stay as they were
    await vi.waitFor(() => expect(rows.row(103)?.tags?.length).toBe(2));
    expect(filesRow([101, 103])).toBe(first);
    const files = gridSections([], { ids: [101], groups: null }).find((x) => x.key === "files");
    expect([files?.gap, files?.cellWidth]).toEqual([4, 224 + 4]); // grid-gap of Compact beside a 224 wide tile
    const plain = render(<GridCell item={101} selected={false} editing={false} />);
    expect(plain.container.querySelector(".ap-tile__foot")).toBeNull(); // a tile with nothing to show draws no empty box
  });
});
