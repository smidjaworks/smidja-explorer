// An import's result as its dialog says it (boards 54 and 63): of the
// import that ran last or read again from History, the folder it made by
// its last two names, Redo only while Ctrl+Y would do it, and the ways
// back to it (the toast, the pill, History).

import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "./api";
import * as fi from "./folderimport";
import { controlsOf } from "./test/fakeApi";
import { folderImportOf, importPlanOf, importResultOf } from "./test/fakeFileWork";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const fake = controlsOf(api);

const step = (p: Partial<api.Step>): api.Step => ({
  id: 7,
  action: "file.import",
  args: { from: "gallery-dl", count: "9" },
  files: 9,
  state: "done",
  undoable: true,
  reason: "",
  createdMs: 0,
  undoneMs: 0,
  hasResult: true,
  ...p,
});

beforeEach(() => {
  fake.reset();
  fi.now.value = null;
  fi.kept.value = null;
  fi.resultOpen.value = false;
  fi.donePill.value = false;
});

describe("the place of the folder made", () => {
  it("is the folder imported into and the folder made in it", () => {
    expect(fi.placeOf("D:\\Refs\\Artists\\gallery-dl")).toEqual({ intoName: "Artists", place: "Artists\\gallery-dl" });
    expect(fi.placeOf("D:/Refs/Artists/gallery-dl/")).toEqual({ intoName: "Artists", place: "Artists\\gallery-dl" });
    expect(fi.placeOf("gallery-dl")).toEqual({ intoName: "", place: "gallery-dl" });
  });
});

describe("a result read again", () => {
  it("reads where from and the library folder from what was kept", () => {
    const view = fi.keptView({ step: 7, result: importResultOf({}) }, step({}), null);
    expect(view).toMatchObject({
      intoName: "Artists",
      place: "Artists\\gallery-dl",
      from: "E:\\Downloads\\gallery-dl",
      library: "D:\\Refs",
      same: 0,
    });
  });

  it("names the folder by the step when the path was not kept", () => {
    const view = fi.keptView({ step: 7, result: importResultOf({ from: "" }) }, step({}), null);
    expect(view.from).toBe("gallery-dl");
  });

  it("lists the files already there only for the import that ran last", () => {
    const same = [{ path: "a.png", there: "D:\\Refs\\a.png", thereId: 3, size: 1, gets: 0 }];
    const result = importResultOf({});
    const last = folderImportOf({ phase: "done", plan: importPlanOf({ same }), result });
    expect(fi.keptView({ step: 7, result }, step({}), last).same).toBe(1);
    const other = importResultOf({ destPath: "D:\\Refs\\Poses\\x" });
    expect(fi.keptView({ step: 8, result: other }, step({ id: 8 }), last).same).toBe(0);
  });

  it("offers Redo only while the step is the one Ctrl+Y does again", () => {
    const undone = step({ state: "undone" });
    const h = (redo: api.Step): api.UndoHistory => ({ rev: 1, steps: [undone], undo: step({ id: 0 }), redo });
    expect(fi.redoable(h(undone), 7)).toBe(true);
    expect(fi.redoable(h(step({ id: 0 })), 7)).toBe(false);
    expect(fi.redoable(h(step({ id: 9, state: "undone" })), 7)).toBe(false);
    expect(fi.redoable(null, 7)).toBe(false);
  });

  it("opens from its step, and a step whose result is gone says so", async () => {
    fake.fileWork.results[7] = importResultOf({ copied: 20 });
    await fi.showKept(7);
    expect(api.folderImportResult).toHaveBeenCalledWith(7);
    expect(fi.kept.value?.result.copied).toBe(20);
    expect(fi.resultShown()).toBe(true);
    fi.closeKept();
    expect(fi.resultShown()).toBe(false);
    await fi.showKept(8);
    expect(fi.kept.value).toBeNull();
  });
});

describe("the import that ran last", () => {
  it("leaves its pill when its dialog was not open at the end, and Show opens the result", () => {
    const stop = fi.listen(() => false);
    const plan = importPlanOf({});
    fake.folderImported(folderImportOf({ rev: 2, phase: "copying", plan, transfer: 42 }));
    fake.folderImported(folderImportOf({ rev: 3, phase: "done", plan, transfer: 42, result: importResultOf({}) }));
    expect(fi.resultOpen.value).toBe(false);
    expect(fi.donePill.value).toBe(true);
    fi.showLast();
    expect(fi.resultOpen.value).toBe(true);
    expect(fi.donePill.value).toBe(false);
    stop();
  });

  it("says it as the dialog does", () => {
    const f = folderImportOf({ phase: "done", plan: importPlanOf({}) });
    const view = fi.lastView(f, importResultOf({ from: "", library: "" }));
    expect(view).toMatchObject({
      place: "Artists\\gallery-dl",
      from: "E:\\Downloads\\gallery-dl",
      library: "D:\\Refs",
    });
    expect(view.step).toBeNull();
  });
});

describe("the subfolders' names of From", () => {
  const drop = (from: string): api.FolderImportDrop => ({ from, into: "D:\\Refs" });
  const levels = (from: string, name: string): api.FolderImportLevels => ({
    from,
    levels: [{ names: [name], kind: "artist" }],
    byNames: true,
  });
  /** The next read waits for its answer, or its failure. */
  function held(): { answer: (got: api.FolderImportLevels) => void; fail: (err: Error) => void } {
    let answer: (got: api.FolderImportLevels) => void = () => undefined;
    let fail: (err: Error) => void = () => undefined;
    const read = new Promise<api.FolderImportLevels>((resolve, reject) => {
      answer = resolve;
      fail = reject;
    });
    vi.mocked(api.importLevels).mockReturnValueOnce(read);
    return { answer, fail };
  }

  it("are those of the From shown: a slow answer for an older one is not taken", async () => {
    const older = held();
    const first = fi.dropped(drop("E:\\old"));
    vi.mocked(api.importLevels).mockResolvedValueOnce(levels("E:\\new", "ixy"));
    await fi.dropped(drop("E:\\new"));
    older.answer(levels("E:\\old", "mori"));
    await first;
    expect(fi.choices.value).toMatchObject({ from: "E:\\new", levels: [{ names: ["ixy"] }] });
  });

  it("neither fill nor refuse a dialog opened after theirs was closed", async () => {
    const late = held();
    const failing = fi.dropped(drop("E:\\old"));
    fi.close();
    await fi.begin("", "From");
    late.fail(new Error("gone"));
    await failing;
    expect(fi.refused.value).toBeNull();
    fi.close();

    const slow = held();
    const answered = fi.dropped(drop("E:\\old"));
    fi.close();
    await fi.begin("", "From");
    slow.answer(levels("E:\\old", "mori"));
    await answered;
    expect(fi.choices.value).toMatchObject({ from: "", levels: [], byNames: false });
    fi.close();
  });
});

describe("the result's pictures", () => {
  it("are those of the newest read: a slow answer for an older key never overwrites them", async () => {
    fi.resultPictures.value = null;
    let older: (ids: number[]) => void = () => undefined;
    vi.mocked(api.folderFiles).mockImplementationOnce(() => new Promise((resolve) => (older = resolve)));
    vi.mocked(api.folderFiles).mockResolvedValueOnce([]);
    const first = fi.readResultPictures(5, "5/a");
    await fi.readResultPictures(6, "6/b");
    older([]);
    await first;
    expect(fi.resultPictures.peek()?.key).toBe("6/b");
  });
});
