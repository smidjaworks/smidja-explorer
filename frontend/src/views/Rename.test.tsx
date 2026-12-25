// Renaming in place and new folders as they are drawn (design board 15), over
// a fake API. Pictures is open: Art and Empty, then the files 103, 102, 101.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The app over a new fake disk, with the open folder, its dialog and its toast drawn. */
async function started() {
  const { api, fake, s } = await startedApp();
  const rows = await import("../rows");
  const act = await import("../actions");
  const rn = await import("../renaming");
  const sel = await import("../selection");
  const { Folder } = await import("./Folder");
  const { EndingDialog } = await import("./RenameNotices");
  const { Notice } = await import("./Notice");
  render(
    <>
      <Folder />
      <EndingDialog />
      <Notice />
    </>,
  );
  rows.need([101, 102, 103]);
  await vi.waitFor(() => expect(rows.row(103)).toBeDefined());
  return { api, fake, s, act, rn, sel, rows };
}

type Started = Awaited<ReturnType<typeof started>>;

/** Selects an entry by its place and presses F2 on it. */
async function renameAt({ s, act, sel }: Started, index: number): Promise<HTMLInputElement> {
  s.selection.value = sel.only(index);
  act.run("rename");
  const field = await screen.findByRole<HTMLInputElement>("textbox", { name: "New name" });
  return field;
}

const typeIn = (field: HTMLInputElement, text: string): boolean => fireEvent.input(field, { target: { value: text } });
const key = (field: HTMLInputElement, name: string): boolean => fireEvent.keyDown(field, { key: name });

describe("renaming a file", () => {
  it("opens with the name selected without its ending, and Escape keeps the name", async () => {
    const st = await started();
    const field = await renameAt(st, 2);
    expect(field.value).toBe("file_103.png");
    expect(document.activeElement).toBe(field);
    expect([field.selectionStart, field.selectionEnd]).toEqual([0, "file_103".length]);
    key(field, "Escape");
    await vi.waitFor(() => expect(screen.queryByRole("textbox", { name: "New name" })).toBeNull());
    expect(st.api.rename).not.toHaveBeenCalled();
  });

  it("saves on Enter, keeps the row, and says so", async () => {
    const st = await started();
    const field = await renameAt(st, 2);
    typeIn(field, "pose.png");
    key(field, "Enter");
    await screen.findByText('Renamed to "pose.png"');
    expect(st.api.rename).toHaveBeenCalledWith(103, "pose.png");
    expect(st.rows.row(103)?.name).toBe("pose.png");
    expect(st.s.ids.value).toEqual([103, 102, 101]);
  });

  it("leaves the Enter that takes an input method's conversion to it", async () => {
    const st = await started();
    const field = await renameAt(st, 2);
    typeIn(field, "絵.png");
    fireEvent.keyDown(field, { key: "Enter", isComposing: true });
    expect(st.api.rename).not.toHaveBeenCalled();
    key(field, "Enter");
    await vi.waitFor(() => expect(st.api.rename).toHaveBeenCalledWith(103, "絵.png"));
  });

  it("says which files of its group are renamed too, under the field and in the toast (board 257)", async () => {
    const st = await started();
    st.fake.fileGroups.renames = [{ from: "file_103.en.srt", to: "pose.en.srt" }];
    const shown = st.rows.row(103);
    if (!shown) throw new Error("the row of 103 is not read");
    st.rows.rowChanged({ ...shown, group: { lead: 103, files: 2 } });
    const field = await renameAt(st, 2);
    typeIn(field, "pose.png");
    await screen.findByText("file_103.en.srt", { exact: false });
    key(field, "Enter");
    await screen.findByText(/^Renamed to "pose.png".*1/);
  });

  it("says when a file of its group kept its name", async () => {
    const st = await started();
    st.fake.fileGroups.kept = ["file_103.en.srt"];
    const field = await renameAt(st, 2);
    typeIn(field, "pose.png");
    key(field, "Enter");
    await screen.findByText(/^Renamed to "pose.png"\. 1 file that goes with it kept its name/);
  });

  it("shows what is wrong while typing, and Enter does nothing until it is right", async () => {
    const st = await started();
    const field = await renameAt(st, 2);
    typeIn(field, "ref:final?.png");
    await screen.findByText("A name cannot contain : or ?");
    key(field, "Enter");
    await vi.waitFor(() => expect(st.api.checkName).toHaveBeenCalledTimes(2));
    expect(st.api.rename).not.toHaveBeenCalled();
    typeIn(field, "file_102.PNG");
    await screen.findByText("A file with this name is already in this folder");
    typeIn(field, "con.png");
    await screen.findByText("Windows keeps this name for itself");
  });

  it("asks before the ending changes, and Keep puts the old one back", async () => {
    const st = await started();
    const field = await renameAt(st, 2);
    typeIn(field, "sheet.jpg");
    key(field, "Enter");
    await screen.findByRole("dialog", { name: "Change the ending from .png to .jpg?" });
    fireEvent.click(screen.getByRole("button", { name: "Keep .png" }));
    await vi.waitFor(() => expect(st.api.rename).toHaveBeenCalledWith(103, "sheet.png"));
  });

  it("changes the ending when told to", async () => {
    const st = await started();
    const field = await renameAt(st, 2);
    typeIn(field, "sheet.jpg");
    key(field, "Enter");
    fireEvent.click(await screen.findByRole("button", { name: "Change it" }));
    await vi.waitFor(() => expect(st.api.rename).toHaveBeenCalledWith(103, "sheet.jpg"));
  });

  it("goes on to the next file on Tab", async () => {
    const st = await started();
    const field = await renameAt(st, 2);
    typeIn(field, "first.png");
    key(field, "Tab");
    await vi.waitFor(() => expect(st.rn.target.value?.id).toBe(102));
    expect(st.s.selection.value.cursor).toBe(3);
    const next = await screen.findByRole<HTMLInputElement>("textbox", { name: "New name" });
    expect(next.value).toBe("file_102.png");
  });

  it("shows a banner when the disk refuses, and Try again renames it", async () => {
    const st = await started();
    const field = await renameAt(st, 2);
    st.fake.refuse("in_use");
    typeIn(field, "busy.png");
    key(field, "Enter");
    await screen.findByText("is open in another program", { exact: false });
    expect(screen.queryByRole("textbox", { name: "New name" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await screen.findByText('Renamed to "busy.png"');
    expect(screen.queryByText("is open in another program", { exact: false })).toBeNull();
  });

  it("says a rename was made though the library could not record it, with nothing to try again", async () => {
    const st = await started();
    const field = await renameAt(st, 2);
    st.fake.refuse("rename_unrecorded");
    typeIn(field, "new.png");
    key(field, "Enter");
    await screen.findByText("was renamed, but the library could not record it", { exact: false });
    expect(screen.queryByRole("button", { name: "Try again" })).toBeNull();
  });
});

describe("renaming a folder", () => {
  it("renames it among the entries and reads the folder again", async () => {
    const st = await started();
    const field = await renameAt(st, 0);
    expect(field.value).toBe("Art");
    expect([field.selectionStart, field.selectionEnd]).toEqual([0, 3]); // a folder's whole name
    typeIn(field, "Sketches");
    key(field, "Enter");
    await vi.waitFor(() => expect(st.s.dirs().find((d) => d.id === 5)?.name).toBe("Sketches"));
    expect(st.api.renameDir).toHaveBeenCalledWith(5, "Sketches");
  });

  it("never asks about an ending", async () => {
    const st = await started();
    const field = await renameAt(st, 1);
    typeIn(field, "Empty.old");
    key(field, "Enter");
    await vi.waitFor(() => expect(st.api.renameDir).toHaveBeenCalledWith(6, "Empty.old"));
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});

describe("a new folder", () => {
  it("takes a free name and opens its name field", async () => {
    const st = await started();
    await st.act.newFolder();
    const field = await screen.findByRole<HTMLInputElement>("textbox", { name: "New name" });
    expect(field.value).toBe("New folder");
    key(field, "Escape");
    await st.act.newFolder();
    await vi.waitFor(() => expect(st.rn.target.value?.name).toBe("New folder (2)"));
    expect(st.s.dirs().map((d) => d.name)).toContain("New folder (2)");
  });
});

describe("renaming in the tree", () => {
  it("opens the field on F2 in the folder's row, but not on a drive", async () => {
    const st = await started();
    const { FolderTree } = await import("./FolderTree");
    const tree = await import("../treeState");
    const roots = [await st.api.openDir(1).then((l) => l.dir)];
    const box = render(<FolderTree roots={roots} />).container;
    if (!(box instanceof HTMLElement)) throw new Error("the tree is not drawn in an HTML element");
    const inTree = within(box);
    tree.toggle(1);
    const users = await inTree.findByRole("treeitem", { name: "Users" });
    fireEvent.keyDown(inTree.getByRole("treeitem", { name: "C:" }), { key: "F2" });
    expect(st.rn.target.value).toBeNull();
    fireEvent.keyDown(users, { key: "F2" });
    const field = await screen.findByRole<HTMLInputElement>("textbox", { name: "New name" });
    expect(st.rn.target.value).toMatchObject({ kind: "dir", id: 2, parent: 1, where: "tree" });
    typeIn(field, "People");
    key(field, "Enter");
    await vi.waitFor(() => expect(st.api.renameDir).toHaveBeenCalledWith(2, "People"));
  });
});

describe("after the field", () => {
  it("gives the focus back to the grid, so the keys work there again", async () => {
    const st = await started();
    const field = await renameAt(st, 2);
    key(field, "Escape");
    await vi.waitFor(() => expect(document.activeElement?.classList.contains("ap-vgrid")).toBe(true));
  });
});
