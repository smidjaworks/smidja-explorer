// Which tags show where, as drawn (board 59), over a fake API: Settings ›
// Tags, the sidebar's pinned tags, hidden kinds and kind menu, "Applies to"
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
  await side.findByRole("button", { name: "dusk" });
  return { ...app, side };
}

describe("Settings › Tags", () => {
  it("has a row per kind whose choices are stored at once, and goes back to the defaults", async () => {
    const { api, show } = await tagged();
    await openSettingsAt("Tags");
    const table = within(await screen.findByRole("table", { name: "Which tags show, kind by kind" }));
    expect(table.getAllByRole("row").length).toBe(9);
    const sidebar = within(table.getByRole("group", { name: "Artist in the sidebar" }));
    expect(sidebar.getAllByRole("button").map((b) => b.textContent)).toEqual(["All", "Pinned only", "Off"]);
    fireEvent.click(sidebar.getByRole("button", { name: "Pinned only" }));
    await vi.waitFor(() => expect(show.display().artist.sidebar).toBe("pinned"));
    const tiles = within(table.getByRole("group", { name: "Character on the tiles" }));
    fireEvent.click(tiles.getByRole("button", { name: "Confirmed" }));
    await vi.waitFor(() => expect(show.display().character.tiles).toBe("confirmed"));
    expect(vi.mocked(api.saveSettings).mock.lastCall?.[0].tagDisplay?.["artist"]?.sidebar).toBe("pinned");
    fireEvent.click(screen.getByRole("button", { name: "Back to the defaults" }));
    await vi.waitFor(() => expect(show.isDefault(show.display())).toBe(true));
  });

  it("pins a tag found by name, and unpins it by its cross", async () => {
    const { show } = await tagged();
    await openSettingsAt("Tags");
    fireEvent.click(await screen.findByRole("button", { name: "Pin a tag" }));
    const pop = within(await screen.findByRole("dialog", { name: "Pin a tag" }));
    fireEvent.input(pop.getByRole("textbox", { name: "Find a tag to pin" }), { target: { value: "du" } });
    fireEvent.click(await pop.findByRole("checkbox", { name: "dusk" }));
    await vi.waitFor(() => expect(show.pinned()).toEqual([1]));
    fireEvent.click(await screen.findByRole("button", { name: "Unpin dusk" }));
    await vi.waitFor(() => expect(show.pinned()).toEqual([]));
  });
});

describe("the sidebar's tags in view", () => {
  it("lists a pinned tag first, names a kind set to Off on the folded line, and shows it for now", async () => {
    const { show, side } = await drawn();
    await show.togglePin(1);
    await show.setKind("artist", { sidebar: "off" });
    await vi.waitFor(() => expect(side.getByRole("img", { name: "Pinned" })).toBeTruthy());
    expect(side.queryByRole("button", { name: "xyz" })).toBeNull();
    const line = side.getByRole("button", { name: "Hidden here: Artist" });
    fireEvent.click(line);
    expect(await side.findByRole("button", { name: "xyz" })).toBeTruthy();
  });

  it("opens Settings › Tags at a kind's row from its menu", async () => {
    const { side, show } = await drawn();
    const set = await import("../settings");
    fireEvent.click(side.getByRole("button", { name: "More for General" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "General in Settings › Tags" }));
    await vi.waitFor(() => expect(set.open.value).toBe(true));
    expect(set.section.value).toBe("tags");
    expect(show.focusKind.value === "general" || show.focusKind.value === null).toBe(true);
  });

  it("keeps the heading of a kind set to Pinned only, with its pinned tags alone under it", async () => {
    const { show, side } = await drawn();
    await show.setKind("general", { sidebar: "pinned" });
    await vi.waitFor(() => expect(side.queryByRole("button", { name: "dusk" })).toBeNull());
    expect(side.getByRole("heading", { level: 3, name: /General/ })).toBeTruthy();
    await show.togglePin(1);
    await vi.waitFor(() => expect(side.getByRole("button", { name: "Pinned dusk" })).toBeTruthy());
    expect(side.getAllByRole("img", { name: "Pinned" }).length).toBe(1);
  });

  it("chooses tags in a popover: each kind's choice is the one of Settings", async () => {
    const { side, show } = await drawn();
    fireEvent.click(side.getByRole("button", { name: "Choose tags" }));
    const pop = within(await screen.findByRole("dialog", { name: "Choose tags" }));
    const meta = within(pop.getByRole("group", { name: "Meta in the sidebar" }));
    fireEvent.click(meta.getByRole("button", { name: "Off" }));
    await vi.waitFor(() => expect(show.display().meta.sidebar).toBe("off"));
  });
});

describe("Applies to", () => {
  it("is set from a tag's menu, one call", async () => {
    const { api, tagging, side } = await drawn();
    fireEvent.contextMenu(side.getByRole("button", { name: "dusk" }), { clientX: 20, clientY: 300 });
    fireEvent.click(await screen.findByRole("menuitem", { name: "Applies to" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Videos" }));
    await vi.waitFor(() => expect(api.setTagMedia).toHaveBeenCalledWith(1, "video"));
    await vi.waitFor(() => expect(tagging.tagById(1)?.media).toBe("video"));
  });

  it("is a choice in the tag manager's panel, and a column of its table, blank for any", async () => {
    const { api } = await tagged();
    const tabs = await import("../tabs");
    const { TagManager } = await import("./TagManager");
    tabs.openTags(1);
    render(<TagManager />);
    const choice = within(await screen.findByRole("group", { name: "Applies to" }));
    fireEvent.click(choice.getByRole("button", { name: "Images" }));
    await vi.waitFor(() => expect(api.setTagMedia).toHaveBeenCalledWith(1, "image"));
    const table = within(screen.getByRole("table"));
    expect(table.getByRole("columnheader", { name: "Applies to" })).toBeTruthy();
    await vi.waitFor(() => expect(table.getByText("Images")).toBeTruthy());
  });

  it("asks before a tag for videos goes on an image by hand; Cancel leaves it off", async () => {
    const { api, tagging } = await tagged();
    const { MediaQuestion } = await import("./TagMenu");
    render(<MediaQuestion />);
    await api.setTagMedia(2, "video");
    await tagging.readVocabulary();
    const xyz = tagging.tagById(2);
    if (!xyz) throw new Error("no xyz");
    const s = await import("../state");
    s.need([101]);
    await vi.waitFor(() => expect(s.row(101)).toBeDefined());
    const added = tagging.add([101], xyz);
    const dialog = within(await screen.findByRole("dialog", { name: 'Add "xyz" by hand?' }));
    expect(dialog.getByText(/applies to videos only, and 1 of these files is an image/)).toBeTruthy();
    fireEvent.click(dialog.getByRole("button", { name: "Cancel" }));
    expect(await added).toBe(false);
    expect(api.addTag).not.toHaveBeenCalled();
  });
});

describe("tags on the tiles", () => {
  it("are drawn under the tile as chips once a kind is set to show them", async () => {
    const { show, tagging } = await tagged();
    const s = await import("../state");
    const { GridCell } = await import("./GridView");
    s.need([103]);
    await vi.waitFor(() => expect(s.row(103)?.tags?.length).toBe(2));
    const before = render(<GridCell item={103} selected={false} editing={false} />);
    expect(before.container.querySelector(".tile-tags")).toBeNull();
    before.unmount();
    await show.setKind("general", { tiles: "confirmed" });
    const after = render(<GridCell item={103} selected={false} editing={false} />);
    const chips = after.container.querySelector(".tile-tags");
    expect(chips?.textContent).toBe("dusk");
    expect(tagging.tagById(2)?.type).toBe("artist");
  });
});
