// The ways into the import with tags (design board 90): the toolbar's
// Import… in a library folder, the empty library folder's button, Ctrl+I,
// the menus' one name with its key, Library folders' small menu, a folder
// dropped from Explorer, and the veil over a library folder while one may
// be dragged in. Pictures (folder 4) is open; it is made a library folder
// where the way in needs one.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { controlsOf } from "../test/fakeApi";
import type { DragData, DragPress } from "../dragging";
import type { MenuEntry } from "../ui";
import { layoutEachTest } from "../test/layout";
import { menuLine, openMenu } from "../test/toolbar";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const PICTURES = "C:\\Users\\me\\Pictures";
const FROM = "E:\\Downloads\\gallery-dl";

/** The app with Pictures open, in the library or not, the import listening and its dialogs drawn with what `load` gives, loaded once the modules are fresh. */
async function drawn(inLibrary: boolean, load: () => Promise<JSX.Element> = async () => <></>) {
  const app = await startedApp(async (api) => {
    if (inLibrary) controlsOf(api).libraryFolder(4);
  });
  app.fake.pick(FROM);
  const fi = await import("../folderimport");
  fi.listen(() => true);
  const { FolderImportDialogs } = await import("./FolderImport");
  const ui = await load();
  render(
    <>
      {ui}
      <FolderImportDialogs />
    </>,
  );
  return { ...app, fi };
}

/** The import's first dialog, once open. */
const importDialog = async (): Promise<HTMLElement> =>
  screen.findByRole("dialog", { name: "Import a folder, with tags" });

describe("the ways into the import with tags", () => {
  it("has Import a folder… in the toolbar's More in a library folder: Into is the open folder, From asked for first", async () => {
    const { api } = await drawn(true, async () => {
      const { Toolbar } = await import("./Toolbar");
      return <Toolbar />;
    });
    const line = menuLine(await openMenu("More actions"), "Import a folder…");
    expect(line.getAttribute("title")).toBe("Import a folder here, with tags");
    expect(line.textContent).toContain("Ctrl I");
    fireEvent.click(line);
    const dialog = within(await importDialog());
    expect(api.pickFolder).toHaveBeenCalled();
    await vi.waitFor(() => expect(api.importLevels).toHaveBeenCalledWith(FROM));
    expect(dialog.getByText(PICTURES)).toBeTruthy();
    expect(dialog.getByText(FROM)).toBeTruthy();
  });

  it("shows no Import a folder… outside the library, and Ctrl+I does nothing there", async () => {
    const { api, fi } = await drawn(false, async () => {
      const { Toolbar } = await import("./Toolbar");
      return <Toolbar />;
    });
    const more = await openMenu("More actions");
    expect(menuLine(more, "New folder")).toBeTruthy();
    expect(() => menuLine(more, "Import a folder…")).toThrow();
    const act = await import("../actions");
    act.run("importHere");
    expect(api.pickFolder).not.toHaveBeenCalled();
    expect(fi.choices.value).toBeNull();
  });

  it("opens the import into the open library folder with Ctrl+I", async () => {
    const { api, fi } = await drawn(true);
    const act = await import("../actions");
    act.run("importHere");
    await importDialog();
    expect(api.pickFolder).toHaveBeenCalled();
    expect(fi.choices.value?.into).toBe(PICTURES);
  });

  it("offers the import as an empty library folder's button", async () => {
    const { s, fi } = await drawn(true, async () => {
      const { Folder } = await import("./Folder");
      return <Folder />;
    });
    await s.openDir(6);
    fireEvent.click(await screen.findByRole("button", { name: "Import a folder here, with tags…" }));
    expect(screen.getByText(/Or copy in a folder of pictures, with tags you choose/)).toBeTruthy();
    await importDialog();
    expect(fi.choices.value?.into).toBe(`${PICTURES}\\Empty`);
  });

  it("keeps the empty folder without a button outside the library", async () => {
    const { s } = await drawn(false, async () => {
      const { Folder } = await import("./Folder");
      return <Folder />;
    });
    await s.openDir(6);
    expect(
      await screen.findByText(
        "Files you add here appear by themselves. Drop files here from Explorer to copy them in; hold Shift to move them.",
      ),
    ).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Import a folder here, with tags…" })).toBeNull();
  });

  it("names it the same in a library folder's menus, with Ctrl I, before copying from subfolders", async () => {
    await drawn(true);
    const { folderCommandItems } = await import("./folderCommands");
    const s = await import("../state");
    const here = s.location.value?.dir;
    if (!here) throw new Error("no folder open");
    const named = <V extends string | number>(i: MenuEntry<V>): unknown =>
      typeof i === "string" || "items" in i ? i : [i.label, i.hint];
    const valued = <V extends string | number>(i: MenuEntry<V>): unknown =>
      typeof i === "string" || "items" in i ? i : i.value;
    // The key is written where the folder is the one Ctrl+I imports into: the open one here.
    expect(folderCommandItems(here, true).map(named)).toEqual([
      ["Import a folder here, with tags…", "Ctrl I"],
      ["Copy files from subfolders here…", undefined],
      ["Look for sequences here", undefined],
      ["Write metadata files…", undefined],
    ]);
    // On another folder (the tree's) the key would import somewhere else: none is written.
    expect(folderCommandItems(here).map(named)[0]).toEqual(["Import a folder here, with tags…", undefined]);
    expect(folderCommandItems({ ...here, library: false }).map(valued)).toEqual(["copyUp", "metadataDir"]);
  });

  it("has Library folders' menu: the import, adding a library folder, and the library folders in Settings", async () => {
    const { fi } = await drawn(true, async () => {
      const { LibraryMenu } = await import("./LibraryMenu");
      return <LibraryMenu />;
    });
    fireEvent.click(screen.getByRole("button", { name: "More for library folders" }));
    const menu = within(await screen.findByRole("menu"));
    expect(menu.getByText("Add a library folder…")).toBeTruthy();
    expect(menu.getByText("Library folders in Settings")).toBeTruthy();
    fireEvent.click(menu.getByText("Import a folder, with tags…"));
    await importDialog();
    expect(fi.choices.value?.into).toBe(PICTURES);
  });

  it("opens the import with From and Into filled when Go says a folder was dropped", async () => {
    const { api, fake, fi } = await drawn(true);
    fake.folderDropped({ from: FROM, into: `${PICTURES}\\Art` });
    const dialog = within(await importDialog());
    await vi.waitFor(() => expect(api.importLevels).toHaveBeenCalledWith(FROM));
    expect(api.pickFolder).not.toHaveBeenCalled();
    expect(dialog.getByText(`${PICTURES}\\Art`)).toBeTruthy();
    expect(fi.choices.value?.from).toBe(FROM);
  });
});

describe("dragging one thing from Explorer over a library folder", () => {
  it("says it is imported with tags when it may be a folder, and copied otherwise", async () => {
    const drag = await import("../dragging");
    const { dropLines } = await import("./DragHint");
    const data = (types: readonly string[]): DragData => ({
      types: ["Files"],
      items: Object.assign(
        types.map((type) => ({ kind: "file", type })),
        { length: types.length },
      ),
      dropEffect: "none",
      effectAllowed: "all",
      setData: () => undefined,
    });
    const press = (types: readonly string[], shiftKey = false): DragPress => ({
      ctrlKey: false,
      shiftKey,
      clientX: 0,
      clientY: 0,
      dataTransfer: data(types),
      currentTarget: null,
      defaultPrevented: false,
      preventDefault: () => undefined,
    });
    const art = { id: 5, name: "Art", library: true };
    drag.over(press([""]), art);
    expect(drag.hint.value && dropLines(drag.hint.value)).toEqual([
      "Import a folder into Art, with tags",
      "The files are copied; you choose the tags first",
    ]);
    drag.over(press(["image/png"]), art);
    expect(drag.hint.value?.import).toBeUndefined();
    drag.over(press(["", ""]), art);
    expect(drag.hint.value?.import).toBeUndefined();
    drag.over(press([""], true), art);
    expect(drag.hint.value?.import).toBeUndefined();
    drag.over(press([""]), { ...art, library: false });
    expect(drag.hint.value?.import).toBeUndefined();
  });
});
