// Import from a folder as it is drawn (design boards 54 and 116), over a fake API:
// the first dialog with the kinds of the levels, a refusal, the files already
// there asked about once, the preview that waits for every name's answer,
// the result, and the question before an undo.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import * as fi from "../folderimport";
import { controlsOf } from "../test/fakeApi";
import { folderImportOf, importPlanOf, importResultOf } from "../test/fakeFileWork";
import * as undo from "../undo";
import { FolderImportDialogs } from "./FolderImport";
import { ImportUndoDialog } from "./ImportResult";
import { Viewer } from "./Viewer";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const fake = controlsOf(api);
const button = (name: string): HTMLElement => screen.getByRole("button", { name });

const genshin: api.FolderName = {
  name: "Genshin",
  level: 1,
  kind: "character",
  files: 120,
  becomes: "other_kind",
  tag: 9,
  tagName: "Genshin",
  tagKind: "series",
  byAlias: false,
  sameGets: 0,
};
const ixy: api.FolderName = { ...genshin, name: "ixy", becomes: "tag", tag: 3, tagName: "ixy", tagKind: "character" };

function draw(): void {
  render(
    <>
      <FolderImportDialogs />
      <ImportUndoDialog />
    </>,
  );
}

beforeEach(() => {
  fake.reset();
  fi.choices.value = null;
  fi.now.value = null;
  fi.planOpen.value = false;
  fi.resultOpen.value = false;
  fi.skippedOpen.value = false;
  fi.resultPictures.value = null;
  fi.resultChosen.value = 0;
  fi.typing.value = null;
  fi.listen(() => true);
});

describe("import from a folder", () => {
  it("asks for From first, reads its levels, and looks with the kinds chosen", async () => {
    fake.pick("E:\\Downloads\\gallery-dl");
    fake.fileWork.levels = {
      from: "",
      levels: [{ names: ["ixy", "mori_k", "sakimichan", "wlop", "krenz", "ruan_jia", "a", "b"], kind: "artist" }],
      byNames: true,
    };
    draw();
    await fi.begin("D:\\Refs\\Artists", "pick");
    await vi.waitFor(() =>
      expect(screen.getByText("ixy, mori_k, sakimichan, wlop, krenz, ruan_jia and 2 more")).toBeDefined(),
    );
    fireEvent.submit(screen.getByRole("textbox", { name: "Tags for every file" }).closest("form") ?? document.body);
    fireEvent.input(screen.getByRole("textbox", { name: "Tags for every file" }), {
      target: { value: "series:Genshin Impact" },
    });
    fireEvent.submit(screen.getByRole("textbox", { name: "Tags for every file" }).closest("form") ?? document.body);
    expect(screen.getByText("Genshin Impact")).toBeDefined();
    fireEvent.click(button("Look through the folder"));
    await vi.waitFor(() =>
      expect(api.planFolderImport).toHaveBeenCalledWith({
        from: "E:\\Downloads\\gallery-dl",
        into: "D:\\Refs\\Artists",
        askSame: false,
        tags: ["series:Genshin Impact"],
        byNames: true,
        kinds: ["artist"],
      }),
    );
    expect(fi.choices.value).toBeNull();
  });

  it("takes a tag typed but not yet added with Enter when it looks", async () => {
    fake.pick("E:\\Downloads\\gallery-dl");
    draw();
    await fi.begin("D:\\Refs\\Artists", "pick");
    fireEvent.input(screen.getByRole("textbox", { name: "Tags for every file" }), { target: { value: " reference " } });
    fireEvent.click(button("Look through the folder"));
    await vi.waitFor(() =>
      expect(api.planFolderImport).toHaveBeenCalledWith(expect.objectContaining({ tags: ["reference"] })),
    );
    await fi.begin("D:\\Refs\\Artists", "pick");
    expect(screen.getByRole<HTMLInputElement>("textbox", { name: "Tags for every file" }).value).toBe("");
  });

  it("says why Into was refused, and keeps the dialog", async () => {
    fake.pick("E:\\Downloads\\gallery-dl");
    fake.fileWork.planRefusal = "import_into_outside";
    draw();
    await fi.begin("E:\\Sorted", "pick");
    fireEvent.click(button("Look through the folder"));
    await vi.waitFor(() =>
      expect(
        screen.getByText("Choose a folder in the library. Files imported elsewhere would not be tagged."),
      ).toBeDefined(),
    );
    expect(fi.choices.value).not.toBeNull();
    // Under Into, the picker it is about (board 116, D4)
    const error = screen.getByText("Choose a folder in the library. Files imported elsewhere would not be tagged.");
    expect(error.closest(".ap-inline-error, [role='alert']")?.previousElementSibling?.textContent).toContain("Into");
  });

  it("says why From was refused under From, in a dialog at the measure in two groups a side (board 116)", async () => {
    fake.pick("E:\\Downloads\\gallery-dl");
    fake.fileWork.planRefusal = "import_from_into";
    draw();
    await fi.begin("E:\\Sorted", "pick");
    const dialog = screen.getByRole("dialog", { name: "Import a folder, with tags" });
    expect(dialog.style.width).toBe("820px");
    const headings = [...dialog.querySelectorAll(".folder-import__column")].map((c) => c.textContent);
    expect(headings[0]).toContain("From and into");
    expect(headings[1]).toContain("Tags for every file");
    fireEvent.click(button("Look through the folder"));
    const error = await screen.findByText("This folder is inside Into, or holds it. Choose another.");
    expect(error.closest(".ap-inline-error, [role='alert']")?.previousElementSibling?.textContent).toContain("From");
  });

  it("asks once about the files already there, then waits for every name's answer", async () => {
    draw();
    const same = [{ path: "ixy\\1.png", there: "Artists\\ixy\\1.png", thereId: 5, size: 2048, gets: 0 }];
    const plan = importPlanOf({ askSame: true, same, names: [ixy, genshin] });
    fake.folderImported(folderImportOf({ rev: 2, phase: "ready", plan }));
    await vi.waitFor(() => expect(screen.getByText("1 of these files is already in D:\\Refs")).toBeDefined());
    const sameTable = screen.getByRole("table", { name: "Files already in D:\\Refs" });
    expect(within(sameTable).getAllByRole("columnheader")[2]?.className).toContain("is-end");
    fireEvent.click(button("Import them too"));
    await vi.waitFor(() => expect(screen.getByText("Import 10 files into Artists?")).toBeDefined());
    // The four counts lead as Facts, the names beside the folders made (board 116, D5)
    const preview = screen.getByRole("dialog", { name: "Import 10 files into Artists?" });
    expect(preview.style.width).toBe("820px");
    const facts = [...preview.querySelectorAll(".ap-fact dt")].map((d) => d.textContent);
    expect(facts).toEqual(["Found", "Skipped", "Copied", "Free on D:"]);
    expect(preview.querySelector(".folder-import__side .folder-import__scroll [role='table']")).not.toBeNull();
    expect(screen.getByText("ixy, a character tag")).toBeDefined();
    expect(screen.getByText("Needs your answer: a series tag has this name")).toBeDefined();
    expect(button("Import 10 files").hasAttribute("disabled")).toBe(true);
    fireEvent.click(button("More for Genshin"));
    fireEvent.click(screen.getByRole("menuitem", { name: "Not a tag" }));
    await vi.waitFor(() => expect(screen.getByText("Not a tag, as you chose")).toBeDefined());
    const names = screen.getByRole("table", { name: "Tags from subfolder names" });
    const off = within(names).getByText("Not a tag, as you chose").closest('[role="row"]');
    expect(off?.className).toContain("is-muted");
    fireEvent.click(button("Import 10 files"));
    await vi.waitFor(() =>
      expect(api.startFolderImport).toHaveBeenCalledWith(
        1,
        true,
        false,
        [{ level: 1, name: "Genshin", answer: "none", tag: 0, text: "" }],
        "Imported from gallery-dl",
      ),
    );
  });

  it("shows the result when it was watched, and the files skipped with their tags", async () => {
    draw();
    const same = [{ path: "ixy\\1.png", there: "Artists\\ixy\\1.png", thereId: 5, size: 2048, gets: 0 }];
    const plan = importPlanOf({ same });
    fake.folderImported(folderImportOf({ rev: 2, phase: "copying", plan, transfer: 42 }));
    const result = importResultOf({ skipped: 1, tags: 3, forAll: 1, fromNames: 2, newTags: ["mori_k", "x"] });
    fake.folderImported(folderImportOf({ rev: 3, phase: "done", plan, transfer: 42, result }));
    await vi.waitFor(() => expect(screen.getByText("9 files imported into Artists")).toBeDefined());
    expect(screen.getByText("3 on the files: 1 for all, 2 from folder names")).toBeDefined();
    expect(screen.getByText("2: mori_k and 1 more")).toBeDefined();
    fireEvent.click(button("Show them"));
    await vi.waitFor(() => expect(screen.getByText("Already in the library: 1 file")).toBeDefined());
    fireEvent.click(button("Add the tags to these too"));
    await vi.waitFor(() => expect(api.tagSkipped).toHaveBeenCalled());
  });

  it("shows the first pictures of the folder it made, and a double-click looks at them over the dialog's place", async () => {
    render(
      <>
        <FolderImportDialogs />
        <Viewer />
      </>,
    );
    const v = await import("../viewer");
    const plan = importPlanOf({});
    const result = importResultOf({ copied: 60, dest: 5 });
    fake.folderImported(folderImportOf({ rev: 3, phase: "done", plan, transfer: 42, result }));
    const pictures = await screen.findByRole("group", { name: "Pictures of the folder it made" });
    const tiles = pictures.querySelectorAll(".ap-tile");
    expect(tiles).toHaveLength(16);
    const second = tiles[1];
    if (!second) throw new Error("no second picture");
    fireEvent.dblClick(second);
    await screen.findByText("Look only");
    expect(screen.queryByRole("group", { name: "Pictures of the folder it made" })).toBeNull();
    expect(v.ids()).toHaveLength(61); // its own 60 and those of its subfolder
    expect(screen.getByRole("button", { name: "Import result" })).toBeTruthy();
    await vi.waitFor(() => {
      fireEvent.keyDown(window, { key: "Escape" }); // once the viewer listens to the keys
      expect(v.isOpen()).toBe(false);
    });
    const again = await screen.findByRole("group", { name: "Pictures of the folder it made" });
    expect(again.querySelectorAll(".ap-tile--selected")).toHaveLength(1);
  });

  it("asks before an import is undone", async () => {
    draw();
    const step: api.Step = {
      id: 7,
      action: "file.import",
      args: { from: "gallery-dl", count: "9" },
      files: 9,
      state: "done",
      undoable: true,
      reason: "",
      createdMs: 0,
      undoneMs: 0,
      hasResult: false,
    };
    undo.history.value = { rev: 1, steps: [step], undo: step, redo: { ...step, id: 0 } };
    await undo.undo();
    expect(api.undo).not.toHaveBeenCalled();
    await vi.waitFor(() => expect(screen.getByText("Undo the import of 9 files?")).toBeDefined());
    fireEvent.click(button("Move them to the recycle bin"));
    await vi.waitFor(() => expect(api.undo).toHaveBeenCalled());
  });
});
