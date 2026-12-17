// The file groups (board 257) over a fake API. The open folder is Pictures:
// the files 103, 102 and 101, of which a test makes a film with its subtitles.

import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { FileGroup, GroupFile, GroupRole } from "./api";
import { startedApp } from "./test/app";
import { layoutEachTest } from "./test/layout";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

layoutEachTest();
afterEach(cleanup);

const part = (id: number, name: string, role: GroupRole, label = ""): GroupFile => ({
  id,
  name,
  kind: "other",
  size: 2048,
  role,
  label,
});

/** film.mp4 with its English subtitles, the files 103 and 102. */
const film = (): FileGroup => ({
  lead: 103,
  files: [part(103, "film.mp4", "lead"), part(102, "film.en.srt", "subtitle", "en")],
});

/** The app with Pictures open, its rows read and the folder drawn; `groups` are on the disk from the start. */
async function started(...groups: FileGroup[]) {
  const { controlsOf } = await import("./test/fakeApi");
  const app = await startedApp(async (api) => {
    controlsOf(api as never).fileGroups.groups = groups;
    await Promise.resolve();
  });
  const g = await import("./filegroups");
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  app.rows.need([103, 102, 101]);
  await vi.waitFor(() => expect(app.rows.row(101)).toBeDefined());
  return { ...app, g };
}

describe("the files that go along", () => {
  it("counts the files of a group with the file that shows it, each once", async () => {
    const { g } = await started(film());
    expect(g.filesWith([103])).toBe(2);
    expect(g.filesWith([103, 102])).toBe(2);
    expect(g.filesWith([102])).toBe(1);
    expect(g.filesWith([103, 101])).toBe(3);
  });

  it("is the number the question before a delete names", async () => {
    await started(film());
    const set = await import("./settings");
    const del = await import("./deleting");
    await set.setAllowDelete(true);
    del.ask([103]);
    expect(del.asking.value?.count).toBe(2);
    const { DeleteDialog } = await import("./views/DeleteDialog");
    render(<DeleteDialog />);
    expect(screen.getByRole("dialog").textContent).toContain("2 files");
  });
});

describe("files whose rows are not read", () => {
  it("are counted by Go for the question before a delete", async () => {
    const { rows } = await started(film());
    const set = await import("./settings");
    const del = await import("./deleting");
    await set.setAllowDelete(true);
    rows.forget();
    del.ask([103, 101]);
    await vi.waitFor(() => expect(del.asking.value?.count).toBe(3));
  });

  it("do not take Ungroup away, and files of two folders are no group", async () => {
    const { g, rows } = await started(film());
    expect(g.canUngroup([103, 9999])).toBe(true);
    expect(g.canUngroup([103, 101])).toBe(false);
    expect(g.canUngroup([9999])).toBe(false);
    const r = rows.row(101);
    if (!r) throw new Error("the row of 101 is not read");
    rows.rowChanged({ ...r, dir: r.dir + 1 });
    expect(g.offReason([103, 101])).toBe("folders");
  });
});

describe("the tile of a group", () => {
  it("shows the number on a picture that cannot be drawn too", async () => {
    const { rows } = await started(film());
    const { FileTile } = await import("./views/GridView");
    const r = rows.row(103);
    if (!r) throw new Error("the row of 103 is not read");
    rows.rowChanged({ ...r, thumbFailed: "damaged" });
    render(<FileTile id={103} selected={false} editing={false} cut={false} gone={false} />);
    expect(screen.getByRole("button", { name: "2 files in this group" })).toBeTruthy();
  });

  it("shows how many files it holds, which opens them, and Ungroup takes it apart", async () => {
    const { api } = await started(film());
    const { Folder } = await import("./views/Folder");
    const { GroupFiles } = await import("./views/FileGroups");
    render(
      <>
        <Folder />
        <GroupFiles />
      </>,
    );
    const count = await screen.findByRole("button", { name: "2 files in this group" });
    fireEvent.click(count);
    const open = await screen.findByRole("dialog", { name: "Files in this group" });
    await waitFor(() => expect(open.textContent).toContain("film.en.srt"));
    expect(open.textContent).toContain("Subtitles, English");
    fireEvent.click(within(open).getByRole("button", { name: "Ungroup" }));
    await waitFor(() => expect(api.ungroupFiles).toHaveBeenCalledWith([103]));
    expect(screen.queryByRole("dialog", { name: "Files in this group" })).toBeNull();
  });

  it("is a plain tile while groups do not show as one", async () => {
    const { g, rows } = await started(film());
    const mark = () => {
      const r = rows.row(103);
      return r ? g.foldedMark(r) : null;
    };
    expect(mark()).toEqual({ lead: 103, files: 2 });
    await g.setFoldShown(false);
    expect(mark()).toBeNull();
  });
});

describe("grouping by hand", () => {
  it("asks which file is shown, the first at first, and groups with the one picked", async () => {
    const { api, fake, g, s, rows } = await started();
    fake.libraryFolder(4);
    await s.openDir(4);
    await vi.waitFor(() => expect(g.offReason([103, 102])).toBeUndefined());
    rows.need([103, 102]);
    await vi.waitFor(() => expect(rows.row(103)).toBeDefined());
    g.ask([103, 102]);
    const { GroupDialog } = await import("./views/FileGroups");
    render(<GroupDialog />);
    const dialog = screen.getByRole("dialog", { name: "Group 2 files as one?" });
    expect(dialog.textContent).toContain("file_103.png");
    g.show(102);
    fireEvent.click(within(dialog).getByRole("button", { name: "Group" }));
    await waitFor(() => expect(api.groupFiles).toHaveBeenCalledWith(102, [103, 102]));
    expect(g.asking.value).toBeNull();
  });

  it("says why it is off, and then asks nothing", async () => {
    const { g, s, rows } = await started();
    const here = s.location.value?.dir.id ?? 0;
    expect(g.offReason([103, 102])).toBeUndefined(); // of another folder, as a search lists them: Go says
    for (const id of [103, 102]) {
      const r = rows.row(id);
      if (r) rows.rowChanged({ ...r, dir: here });
    }
    expect(g.offReason([103, 102])).toBe("outside");
    g.ask([103, 102]);
    expect(g.asking.value).toBeNull();
    expect(g.offReason(Array.from({ length: 101 }, (_, i) => i))).toBe("many");
  });

  it("offers Ungroup only when every file picked is in a group", async () => {
    const { g } = await started(film());
    expect(g.canUngroup([103])).toBe(true);
    expect(g.canUngroup([103, 101])).toBe(false);
    expect(g.canUngroup([])).toBe(false);
  });
});

describe("the labels of subtitles", () => {
  it("name a language, and keep what follows it and what is none", async () => {
    const { partName, languageOf } = await import("./grouptext");
    expect(partName("en")).toBe("English");
    expect(partName("cs.forced")).toBe("Czech forced");
    expect(partName("commentary")).toBe("commentary");
    expect(partName("sdh")).toBe("sdh");
    expect(["en.forced", "eng", "pt-BR", "sdh", "commentary", ""].map(languageOf)).toEqual([
      "en",
      "en",
      "pt-br",
      "",
      "",
      "",
    ]);
  });
});

describe("the switches", () => {
  it("say what is grouped by name, raws off at first, and are stored", async () => {
    const { settingsAt } = await import("./test/app");
    const { api } = await settingsAt("Files");
    const raws = await screen.findByRole("switch", { name: "Camera raw with its JPEG" });
    expect(raws.getAttribute("aria-checked")).toBe("false");
    expect(screen.getByRole("switch", { name: "Subtitles with their video" }).getAttribute("aria-checked")).toBe(
      "true",
    );
    fireEvent.click(raws);
    await waitFor(() => expect(api.saveSettings).toHaveBeenCalledWith(expect.objectContaining({ groupRaws: true })));
  });
});
