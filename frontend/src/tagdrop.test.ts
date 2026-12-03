// Files dropped onto a tag or a medium (board 104): what the label by the
// pointer says, which drags a place takes, and what a drop puts on the
// files. The app's drags are given as Transfers.test gives them; Explorer's
// carry "Files" and the library's files Go named on entering.

import { describe, expect, it, vi } from "vitest";
import type { DragData, DragPress } from "./dragging";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const press = (over: Partial<DragPress> = {}): DragPress => ({
  ctrlKey: false,
  shiftKey: false,
  clientX: 10,
  clientY: 20,
  dataTransfer: null,
  currentTarget: null,
  defaultPrevented: false,
  preventDefault: vi.fn(),
  ...over,
});

/** What a drag of files from Explorer carries: their count, under the type "Files". */
const files = (count: number): DragData => ({
  types: ["Files"],
  items: { length: count },
  dropEffect: "none",
  effectAllowed: "all",
  setData: vi.fn(),
});

/** The started app with a tag, Yae Miko on file 101, and a medium, photo; the modules of the drag. */
async function started() {
  const app = await startedApp();
  const yae = await app.api.addNewTag([101], "Yae Miko");
  const photo = await app.api.createTag("medium", "photo");
  const tagging = await import("./tagging");
  await tagging.readVocabulary();
  const drag = await import("./dragging");
  const tagdrop = await import("./tagdrop");
  const { tagLines } = await import("./views/DragHint");
  const yaePlace = { key: "view:yae", tag: yae.id, name: "Yae Miko", medium: false };
  const photoPlace = { key: "medium:photo", tag: photo.id, name: "Photo", medium: true };
  return { ...app, drag, tagdrop, tagLines, yae, photo, yaePlace, photoPlace };
}

describe("the app's files dragged onto a tag", () => {
  it("says how many would get it, then how many have it already, and tags them as one step", async () => {
    const { api, drag, tagdrop, tagLines, yae, yaePlace } = await started();
    drag.begin(press(), { files: [101, 102, 103], dirs: [], from: 4 });
    const over = press();
    tagdrop.overTag(over, yaePlace);
    expect(over.preventDefault).toHaveBeenCalled();
    expect(tagdrop.overKey.value).toBe("view:yae");
    const first = drag.hint.value?.tag;
    if (!first) throw new Error("no label");
    expect(tagLines(first)).toEqual(["Tag 3 files Yae Miko", "Ctrl+Z undoes it"]);
    await vi.waitFor(() => expect(api.tagCounts).toHaveBeenCalledWith([101, 102, 103]));
    await vi.waitFor(() => {
      tagdrop.overTag(press(), yaePlace);
      const again = drag.hint.value?.tag;
      expect(again && tagLines(again)).toEqual(["Tag 2 more files Yae Miko", "1 has it already"]);
    });
    tagdrop.dropOnTag(press(), yaePlace);
    await vi.waitFor(() => expect(api.addTag).toHaveBeenCalledWith([101, 102, 103], yae.id));
    expect(drag.hint.value).toBeNull();
    expect(tagdrop.overKey.value).toBe("");
  });

  it("takes nothing once every file has the tag, and says so", async () => {
    const { api, drag, tagdrop, tagLines, yaePlace } = await started();
    drag.begin(press(), { files: [101], dirs: [], from: 4 });
    tagdrop.overTag(press(), yaePlace);
    await vi.waitFor(() => {
      const over = press();
      tagdrop.overTag(over, yaePlace);
      expect(over.preventDefault).not.toHaveBeenCalled();
    });
    const hint = drag.hint.value?.tag;
    expect(hint && tagLines(hint)).toEqual(["This file has Yae Miko already", ""]);
    expect(tagdrop.overKey.value).toBe("");
    tagdrop.dropOnTag(press(), yaePlace);
    expect(api.addTag).not.toHaveBeenCalled();
  });

  it("confirms a tag only suggested here, and says so", async () => {
    const { drag, tagdrop, tagLines, yaePlace } = await started();
    drag.begin(press(), { files: [102], dirs: [], from: 4 });
    tagdrop.overTag(press(), { ...yaePlace, suggested: true });
    const hint = drag.hint.value?.tag;
    expect(hint && tagLines(hint)).toEqual(["Tag 1 file Yae Miko", "Confirmed, as a tag you add"]);
  });

  it("makes a medium their medium in place of the old one", async () => {
    const { api, drag, tagdrop, tagLines, photo, photoPlace } = await started();
    drag.begin(press(), { files: [101, 102], dirs: [7], from: 4 });
    tagdrop.overTag(press(), photoPlace);
    const hint = drag.hint.value?.tag;
    expect(hint && tagLines(hint)).toEqual(["Mark 2 files as Photo", "In place of what they were; Ctrl+Z undoes it"]);
    tagdrop.dropOnTag(press(), photoPlace);
    await vi.waitFor(() => expect(api.setMedium).toHaveBeenCalledWith([101, 102], photo.id));
  });

  it("says a group of several kinds takes nothing, and takes nothing", async () => {
    const { drag, tagdrop, tagLines } = await started();
    drag.begin(press(), { files: [101], dirs: [], from: 4 });
    const over = press();
    tagdrop.overGroup(over, "Art");
    expect(over.preventDefault).not.toHaveBeenCalled();
    const hint = drag.hint.value?.tag;
    expect(hint && tagLines(hint)).toEqual(["Art has several kinds", "Drop them on one of the kinds under it"]);
  });

  it("is not a drop of files when only folders are dragged", async () => {
    const { drag, tagdrop, yaePlace } = await started();
    drag.begin(press(), { files: [], dirs: [5], from: 4 });
    const over = press();
    tagdrop.overTag(over, yaePlace);
    expect(over.preventDefault).not.toHaveBeenCalled();
    expect(drag.hint.value).toBeNull();
  });
});

describe("Explorer's files dragged onto a tag", () => {
  it("tags only the library's, says how many are left out, and leaves the drop to Go", async () => {
    const { api, drag, tagdrop, tagLines, yae, yaePlace, photoPlace } = await started();
    expect(tagdrop.tagDrop(yaePlace).files).toBeUndefined();
    tagdrop.fromExplorer([201, 202, 203]);
    expect(tagdrop.tagDrop(yaePlace).files).toEqual({ "data-file-drop-target": "", "data-drop-tag": String(yae.id) });
    expect(tagdrop.tagDrop(photoPlace).files?.["data-drop-medium"]).toBe("1");
    const over = press({ dataTransfer: files(5) });
    tagdrop.overTag(over, yaePlace);
    expect(over.preventDefault).toHaveBeenCalled();
    const hint = drag.hint.value?.tag;
    expect(hint && tagLines(hint)).toEqual([
      "Tag 3 of 5 files Yae Miko",
      "2 are not in the library and are left as they are",
    ]);
    tagdrop.overTag(press({ dataTransfer: files(5) }), photoPlace);
    const medium = drag.hint.value?.tag;
    expect(medium && tagLines(medium)[0]).toBe("Mark 3 of 5 files as Photo");
    tagdrop.dropOnTag(press({ dataTransfer: files(5) }), yaePlace);
    expect(api.addTag).not.toHaveBeenCalled(); // Go tags Explorer's files, on the window's drop
    tagdrop.fromExplorer(null);
    expect(tagdrop.tagDrop(yaePlace).files).toBeUndefined();
  });

  it("takes none outside the library, says why, and is not a drop target for Wails", async () => {
    const { drag, tagdrop, tagLines, yaePlace } = await started();
    tagdrop.fromExplorer([]);
    expect(tagdrop.tagDrop(yaePlace).files).toBeUndefined();
    const over = press({ dataTransfer: files(2) });
    tagdrop.overTag(over, yaePlace);
    expect(over.preventDefault).not.toHaveBeenCalled();
    const hint = drag.hint.value?.tag;
    expect(hint && tagLines(hint)).toEqual([
      "These files are not in the library",
      "Copy them into a library folder first",
    ]);
    tagdrop.fromExplorer(null);
  });

  it("hears the library's files from Go's drag, and forgets them when it ends", async () => {
    const { fake, tagdrop } = await started();
    const filedrag = await import("./filedrag");
    filedrag.listen();
    const step = { paths: ["C:\\a.png"], types: ["image/png"], files: [201], x: 0, y: 0, shift: false, ctrl: false };
    fake.drag({ ...step, phase: "enter" });
    expect(tagdrop.libraryFiles.value).toEqual([201]);
    fake.drag({ ...step, phase: "leave", files: [] });
    expect(tagdrop.libraryFiles.value).toBeNull();
    filedrag.reset();
  });
});
