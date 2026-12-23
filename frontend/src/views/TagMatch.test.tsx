// "Images for a tag" (board 27) over a fake API: opened in its own tab, the
// images with their scores, picked with a click and tagged from the bar;
// a tag without a description says so with "Add a description".

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { fileRow } from "../test/fakeApi";
import { matchesOf } from "../test/fakeModels";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The app started, with the strip and the tab drawn. */
async function drawn() {
  const app = await startedApp();
  await app.api.addNewTag([], "rim light");
  const tagging = await import("../tagging");
  await tagging.readVocabulary();
  const tabs = await import("../tabs");
  const { WindowStrip } = await import("./WindowStrip");
  const { TagMatch } = await import("./TagMatch");
  const { PictureMenu } = await import("./PictureMenu");
  render(
    <>
      <WindowStrip />
      <TagMatch />
      <PictureMenu />
    </>,
  );
  return { ...app, tabs, tagging };
}

describe("images for a tag", () => {
  it("opens a tab with the images, most alike first, and confirms the tag on those ticked (board 134)", async () => {
    const { api, fake, tabs, tagging } = await drawn();
    const tag = tagging.vocabulary.value[0];
    if (!tag) throw new Error("no tag");
    const rows = [201, 202].map(fileRow);
    fake.models.matches.set(tag.id, matchesOf(rows, [0.91, 0.84], "description", 300, 412));
    tabs.findImagesFor(tag.id);
    expect(await screen.findByRole("tab", { name: `Images for ${tag.name}` })).toBeTruthy();
    expect(
      await screen.findByText("Image similarity has read 300 of 412 images. The others are not in the results yet."),
    ).toBeTruthy();
    expect(screen.getByText("91%")).toBeTruthy();
    fireEvent.click(screen.getByText("84%"));
    fireEvent.click(screen.getByRole("button", { name: "Confirm 1 ticked" }));
    await vi.waitFor(() => expect(api.confirmTag).toHaveBeenCalledWith([202], tag.id));
    await vi.waitFor(() => expect(screen.queryByText("84%")).toBeNull());
  });

  it("ranks a person by faces: the face that matched on each picture, and how many photos are still looked at", async () => {
    const { fake, tabs, tagging } = await drawn();
    const tag = tagging.vocabulary.value[0];
    if (!tag) throw new Error("no tag");
    const box = { x: 0.1, y: 0.1, w: 0.2, h: 0.2 };
    fake.models.matches.set(tag.id, {
      ...matchesOf([201, 202].map(fileRow), [0.91, 0.84], "faces", 0, 0),
      faces: [box, box],
      looking: 12,
    });
    tabs.findImagesFor(tag.id);
    expect(await screen.findByText(/^By the faces in your confirmed pictures/)).toBeTruthy();
    expect(screen.getByText(/^Faces are still looked for in 12 photos/)).toBeTruthy();
    expect(screen.getAllByLabelText("The face that matched")).toHaveLength(2);
    fireEvent.click(screen.getByText("84%"));
    fireEvent.click(screen.getByRole("button", { name: "Confirm 1 ticked" }));
    await vi.waitFor(() => expect(screen.getAllByLabelText("The face that matched")).toHaveLength(1));
  });

  it("opens a picture over the tab with Enter, and Escape is back on the tab, the cursor on it (board 57)", async () => {
    const { fake, tabs, tagging } = await drawn();
    const { Viewer } = await import("./Viewer");
    render(<Viewer />);
    const v = await import("../viewer");
    const tm = await import("../tagmatch");
    const tag = tagging.vocabulary.value[0];
    if (!tag) throw new Error("no tag");
    fake.models.matches.set(tag.id, matchesOf([201, 202].map(fileRow), [0.91, 0.84], "description", 412, 412));
    tabs.findImagesFor(tag.id);
    await screen.findByText("84%");
    const open = tabs.tabs.value.length;
    tm.moveTo(1);
    await vi.waitFor(() => {
      if (!v.isOpen()) fireEvent.keyDown(window, { key: "Enter" }); // once the tab listens to the keys
      expect(v.looking()).toBe(true);
    });
    expect(v.file()).toBe(202);
    expect(await screen.findByRole("button", { name: "Images for a tag" })).toBeTruthy();
    expect(screen.getByText(`2 of 2 in ${tag.name}`)).toBeTruthy();
    await vi.waitFor(() => {
      fireEvent.keyDown(window, { key: "Escape" }); // once the viewer listens to the keys
      expect(v.isOpen()).toBe(false);
    });
    expect(tabs.tagMatchShown()).toBe(true); // not a tab of the file's folder
    expect(tabs.tabs.value).toHaveLength(open);
    expect(tm.cursorRow()?.id).toBe(202);
    expect(screen.getByText("84%")).toBeTruthy();
  });

  it("opened from the viewer over a folder, Escape closes the tab and the viewer is back on its picture (#2)", async () => {
    const { fake, tabs, tagging, s } = await drawn();
    const { Viewer } = await import("./Viewer");
    render(<Viewer />);
    const v = await import("../viewer");
    const tag = tagging.vocabulary.value[0];
    if (!tag) throw new Error("no tag");
    fake.models.matches.set(tag.id, matchesOf([201, 202].map(fileRow), [0.91, 0.84], "description", 412, 412));
    tabs.start(null);
    await vi.waitFor(() => expect(s.ids.value.length).toBeGreaterThan(0));
    const first = s.ids.value[0];
    if (first === undefined) throw new Error("no file");
    v.open(first);
    const folder = tabs.active.value;
    tabs.findImagesFor(tag.id);
    await screen.findByText("84%");
    expect(v.isOpen()).toBe(false);
    await vi.waitFor(() => {
      fireEvent.keyDown(window, { key: "Escape" }); // once the tab listens to the keys
      expect(tabs.active.value).toBe(folder);
    });
    expect(v.isOpen()).toBe(true);
    expect(v.looking()).toBe(false);
    expect(v.file()).toBe(first);
    fireEvent.keyDown(window, { key: "Escape" });
    await vi.waitFor(() => expect(v.isOpen()).toBe(false));
    await tabs.activate(tabs.tabs.value.find((t) => t.id !== folder)?.id ?? folder);
    await tabs.activate(folder);
    expect(v.isOpen()).toBe(false); // the viewer closed by the owner stays closed
  });

  it("starts a picture's menu with the three lines, then Confirm and Reject after the rule (boards 71, 134)", async () => {
    const { api, fake, tabs, tagging } = await drawn();
    const tag = tagging.vocabulary.value[0];
    if (!tag) throw new Error("no tag");
    fake.models.matches.set(tag.id, matchesOf([201, 202].map(fileRow), [0.91, 0.84], "description", 412, 412));
    tabs.findImagesFor(tag.id);
    const tile = (await screen.findByText("84%")).closest<HTMLElement>(".review__tile");
    if (!tile) throw new Error("no tile");
    expect(within(tile).getByRole("button", { name: "Find similar" })).toBeTruthy();
    fireEvent.contextMenu(tile);
    const menu = await screen.findByRole("menu");
    const lines = within(menu).getAllByRole("menuitem");
    expect(lines.map((m) => m.textContent)).toEqual([
      "OpenEnter",
      "Find similarShift S",
      "Like this palette",
      "Show in Explorer",
      `Confirm "${tag.name}"`,
      `Reject "${tag.name}"`,
    ]);
    fireEvent.click(lines[5] ?? menu);
    await vi.waitFor(() => expect(api.rejectTag).toHaveBeenCalledWith([202], tag.id));
  });

  it("puts Find images like these first on the bar of the picked, and Shift+S finds like them", async () => {
    const { api, fake, tabs, tagging } = await drawn();
    const tag = tagging.vocabulary.value[0];
    if (!tag) throw new Error("no tag");
    fake.models.matches.set(tag.id, matchesOf([201, 202].map(fileRow), [0.91, 0.84], "description", 412, 412));
    tabs.findImagesFor(tag.id);
    await screen.findByText("84%");
    const bar = await vi.waitFor(() => {
      fireEvent.keyDown(window, { key: "a", ctrlKey: true }); // once the tab listens to the keys
      return screen.getByRole("toolbar", { name: /./ });
    });
    expect(within(bar).getAllByRole("button")[0]?.textContent).toBe("Find images like these");
    await vi.waitFor(() => {
      fireEvent.keyDown(window, { key: "S", shiftKey: true }); // once the tab listens to the keys
      expect(api.findSimilar).toHaveBeenCalled();
    });
    expect(vi.mocked(api.findSimilar).mock.calls[0]?.[0].files).toEqual([201, 202]);
  });

  it("has Review's keys: the arrows move the cursor, Space ticks, Shift runs, Ctrl+A ticks all; Clear last (board 113, D5)", async () => {
    const { fake, tabs, tagging } = await drawn();
    const tm = await import("../tagmatch");
    const tag = tagging.vocabulary.value[0];
    if (!tag) throw new Error("no tag");
    const rows = [201, 202, 203, 204].map(fileRow);
    fake.models.matches.set(tag.id, matchesOf(rows, [0.9, 0.8, 0.7, 0.6], "description", 412, 412));
    tabs.findImagesFor(tag.id);
    await screen.findByText("90%");
    const grid = screen.getByLabelText(`Images for ${tag.name}`, { selector: ".ap-vgrid" });
    expect(within(grid).getAllByRole("checkbox")).toHaveLength(4);
    fireEvent.keyDown(grid, { key: "ArrowRight" });
    expect(tm.cursor.value).toBe(0);
    await vi.waitFor(() => {
      fireEvent.keyDown(window, { key: " " }); // once the tab listens to the keys
      expect(tm.pickedFiles()).toEqual([201]);
    });
    fireEvent.keyDown(grid, { key: "ArrowRight", shiftKey: true });
    fireEvent.keyDown(grid, { key: "ArrowRight", shiftKey: true });
    expect(tm.cursor.value).toBe(2);
    expect(tm.pickedFiles()).toEqual([201, 202, 203]);
    const bar = screen.getByRole("toolbar", { name: "Images ticked" });
    expect(within(bar).getByText("3 of 4 ticked")).toBeTruthy();
    const buttons = within(bar).getAllByRole("button");
    expect(buttons.map((b) => b.textContent)).toEqual([
      "Find images like these",
      "Confirm 3 ticked",
      "Reject 3 ticked",
      "Clear",
    ]);
    fireEvent.click(buttons[3] ?? bar);
    expect(tm.pickedFiles()).toEqual([]);
    fireEvent.keyDown(window, { key: "a", ctrlKey: true });
    expect(tm.pickedFiles()).toEqual([201, 202, 203, 204]);
  });

  it("says when a tag has no description, and opens the description", async () => {
    const { tabs, tagging } = await drawn();
    const tag = tagging.vocabulary.value[0];
    if (!tag) throw new Error("no tag");
    tabs.findImagesFor(tag.id);
    fireEvent.click(await screen.findByRole("button", { name: "Add a description" }));
    expect(tagging.describing.value?.id).toBe(tag.id);
  });
});
