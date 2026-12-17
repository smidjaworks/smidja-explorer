// Deleting over a fake API. The open folder is Pictures: the folders Art (0)
// and Empty (1), then the files 103 (2), 102 (3) and 101 (4).

import { describe, expect, it, vi } from "vitest";
import { startedApp } from "./test/app";
import { size } from "./selection";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The app started, with Pictures open and the rows of its files read. */
async function started() {
  const app = await startedApp();
  const { boot, rows } = app;
  const act = await import("./actions");
  const del = await import("./deleting");
  const set = await import("./settings");
  await vi.waitFor(() => expect(boot.info.value).not.toBeNull());
  rows.need([103, 102, 101]);
  await vi.waitFor(() => expect(rows.row(101)).toBeDefined());
  return { ...app, act, del, set };
}

/** The same, with deleting switched on. */
async function allowed() {
  const all = await started();
  await all.set.setAllowDelete(true);
  return all;
}

describe("the switch", () => {
  it("is off until the owner turns it on, and then nothing can be deleted", async () => {
    const { api, act, del, set } = await started();
    expect(set.allowDelete()).toBe(false);
    act.run("selectAll");
    act.run("delete");
    del.ask([101]);
    expect(del.asking.value).toBeNull();
    await del.confirm();
    expect(api.deleteFiles).not.toHaveBeenCalled();
  });

  it("is stored when it is turned on, and off again", async () => {
    const { api, set } = await started();
    await set.setAllowDelete(true);
    expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ allowDelete: true }));
    expect(set.allowDelete()).toBe(true);
    await set.setAllowDelete(false);
    expect(set.allowDelete()).toBe(false);
  });

  it("stays as it was when it could not be stored", async () => {
    const { fake, set } = await started();
    const problem = await import("./problem");
    fake.refuse("write_failed");
    await set.setAllowDelete(true);
    expect(set.allowDelete()).toBe(false);
    expect(problem.problem.value?.reason).toBe("write_failed");
  });
});

describe("the question", () => {
  it("asks about the selected files and leaves folders out", async () => {
    const { api, act, del } = await allowed();
    act.run("selectAll");
    act.run("delete");
    expect(del.asking.value?.ids).toEqual([103, 102, 101]);
    expect(del.asking.value?.names).toEqual(["file_103.png", "file_102.png", "file_101.png"]);
    expect(api.deleteFiles).not.toHaveBeenCalled();
  });

  it("names only the first few files", async () => {
    const { del } = await allowed();
    del.ask([103, 102, 101, 999, 998]);
    await vi.waitFor(() => expect(del.asking.value?.ids.length).toBe(5)); // Go counted the files with no row yet
    expect(del.asking.value?.names.length).toBe(del.NAMES_SHOWN);
  });

  it("asks nothing when only folders are selected, and says folders stay", async () => {
    const { act, del } = await allowed();
    const notice = await import("./notice");
    act.click(0, { ctrlKey: false, shiftKey: false });
    act.run("delete");
    expect(del.asking.value).toBeNull();
    expect(notice.notice.value).toEqual({ kind: "hint", hint: "foldersKept" });
  });

  it("deletes nothing on a no", async () => {
    const { api, s, del } = await allowed();
    del.ask([102]);
    del.cancel();
    await del.confirm();
    expect(api.deleteFiles).not.toHaveBeenCalled();
    expect(s.ids.value).toEqual([103, 102, 101]);
  });
});

describe("a yes", () => {
  it("moves the files, takes them from the list and says so", async () => {
    const { api, s, act, del } = await allowed();
    del.ask([103, 101]);
    await del.confirm();
    expect(api.deleteFiles.mock.calls).toEqual([[[103, 101]]]);
    expect(s.ids.value).toEqual([102]);
    expect(size(s.selection.value)).toBe(0);
    expect(del.asking.value).toBeNull();
    expect(act.notice.value).toEqual({ kind: "deleted", count: 2 });
  });

  it("keeps a file the Go side left alone, and says how many", async () => {
    const { fake, s, act, del } = await allowed();
    fake.changed.add(102);
    del.ask([103, 102]);
    await del.confirm();
    expect(s.ids.value).toEqual([102, 101]);
    expect(act.notice.value).toEqual({ kind: "skipped", count: 1 });
  });

  it("shows a refusal as the problem and reads the folder again", async () => {
    const { fake, api, s, act, del } = await allowed();
    const problem = await import("./problem");
    api.openDir.mockClear();
    fake.refuse("no_recycle_bin");
    del.ask([103]);
    await del.confirm();
    expect(problem.problem.value?.reason).toBe("no_recycle_bin");
    expect(act.notice.value).toBeNull();
    await vi.waitFor(() => expect(api.openDir).toHaveBeenCalledWith(4));
    expect(s.ids.value).toEqual([103, 102, 101]);
  });
});

describe("files that left another list", () => {
  it("leave the selection of the open folder alone when none of them is in it", async () => {
    const { s, act } = await started();
    act.click(2, { ctrlKey: false, shiftKey: false });
    const before = s.ids.value;
    s.removed([999]); // a delete asked in a folder left before Go answered
    expect(size(s.selection.value)).toBe(1);
    expect(s.ids.value).toBe(before);
  });
});
