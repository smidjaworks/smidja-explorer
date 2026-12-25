// The viewer over a fake API. The open folder is Art: the files 260 down to
// 201, so position 0 is file 260 and position 59 is file 201. Art has one
// subfolder, Poses, which comes before the files among the entries.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";
import { flush } from "./test/flush";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The app started, with Art open. */
async function started() {
  const { api, fake } = await freshApi();
  const s = await import("./state");
  const v = await import("./viewer");
  const act = await import("./actions");
  await s.openDir(5);
  const boot = await import("./boot");
  const problem = await import("./problem");
  const rows = await import("./rows");
  return { fake, api, s, v, act, boot, problem, rows };
}

const key = (name: string, held: Partial<KeyboardEventInit> = {}) => ({
  key: name,
  ctrlKey: false,
  altKey: false,
  shiftKey: false,
  ...held,
});

describe("opening and walking", () => {
  it("opens on a file of the folder and asks for the rows around it", async () => {
    const { api, v, rows } = await started();
    v.open(250);
    expect(v.at.value).toBe(10);
    expect(v.file()).toBe(250);
    await vi.waitFor(() => expect(rows.row(250)?.name).toBe("file_250.png"));
    expect(api.rows).toHaveBeenCalledWith(expect.arrayContaining([258, 250, 242]));
  });

  it("stays closed for a file that is not in the folder", async () => {
    const { v } = await started();
    v.open(999);
    expect(v.isOpen()).toBe(false);
  });

  it("steps to the next and the previous file and stops at the ends", async () => {
    const { v } = await started();
    v.open(259);
    v.step(-1);
    expect(v.file()).toBe(260);
    v.step(-1);
    expect(v.file()).toBe(260);
    v.goTo(59);
    v.step(1);
    expect(v.file()).toBe(201);
  });

  it("keeps Fit, Fill and 100% and the flips and grey on another file, and goes back to Fit from a stepped zoom", async () => {
    const { v } = await started();
    const vz = await import("./viewzoom");
    v.open(260);
    v.run("full");
    v.run("flipX");
    v.run("flipY");
    v.run("grey");
    v.measured({ width: 10, height: 20 });
    v.run("next");
    expect(vz.mode.value).toBe("full");
    expect(v.natural.value).toBeNull();
    expect([v.flipX.value, v.flipY.value, v.grey.value]).toEqual([true, true, true]);
    v.measured({ width: 1000, height: 2000 });
    v.run("zoomIn");
    expect(vz.mode.value).toBe("custom");
    expect(vz.custom.value).toBe(1.5);
    v.run("next");
    expect(vz.mode.value).toBe("fit");
  });

  it("turns the file shown and keeps the turn in the library, and Reset puts it back", async () => {
    const { api, v, rows } = await started();
    v.open(260);
    await vi.waitFor(() => expect(rows.row(260)).toBeDefined());
    v.run("turnRight");
    expect(v.turn()).toBe(1);
    expect(rows.row(260)?.turn).toBe(1);
    expect(api.setTurn).toHaveBeenLastCalledWith(260, 1);
    v.run("turnLeft");
    v.run("turnLeft");
    expect(v.turn()).toBe(3);
    expect(api.setTurn).toHaveBeenLastCalledWith(260, 3);
    v.measured({ width: 300, height: 200 });
    expect(v.picture()).toEqual({ width: 200, height: 300 });
    v.run("flipX");
    v.resetLook();
    expect([v.turn(), v.flipX.value]).toEqual([0, false]);
    expect(api.setTurn).toHaveBeenLastCalledWith(260, 0);
  });

  it("puts the turn back when the library refuses it", async () => {
    const { api, v, problem, rows } = await started();
    v.open(260);
    await vi.waitFor(() => expect(rows.row(260)).toBeDefined());
    vi.mocked(api.setTurn).mockRejectedValueOnce(new Error("disk full"));
    v.run("turnRight");
    await vi.waitFor(() => expect(rows.row(260)?.turn).toBe(0));
    expect(problem.problem.value).not.toBeNull();
  });

  it("goes full screen and out, Escape leaves full screen before the viewer, and closing leaves it too", async () => {
    const { api, v } = await started();
    v.open(260);
    v.run("fullScreen");
    expect(v.fullScreen.value).toBe(true);
    expect(api.fullScreen).toHaveBeenCalledTimes(1);
    v.run("back");
    expect(v.fullScreen.value).toBe(false);
    expect(api.leaveFullScreen).toHaveBeenCalledTimes(1);
    expect(v.isOpen()).toBe(true);
    v.run("fullScreen");
    v.close();
    expect(v.fullScreen.value).toBe(false);
    expect(api.leaveFullScreen).toHaveBeenCalledTimes(2);
  });

  it("hides and shows the navigator with N, and keeps the choice", async () => {
    const { api, v } = await started();
    const meta = await import("./metadata");
    v.open(260);
    v.run("navigator");
    expect(meta.panel.value.navigator).toBe(false);
    expect(api.savePanel).toHaveBeenLastCalledWith(expect.objectContaining({ file: true, navigator: false }));
    v.run("navigator");
    expect(meta.panel.value.navigator).toBe(true);
  });

  it("selects the file it showed when it closes", async () => {
    const { s, v } = await started();
    v.open(260);
    v.step(1);
    v.close();
    expect(v.isOpen()).toBe(false);
    expect(s.selection.value.ranges).toEqual([{ from: 2, to: 2 }]); // after the folder Poses
  });

  it("shows as much of the strip as the folder has on each side", async () => {
    const { v } = await started();
    expect(v.stripAround(0, 60)).toEqual({ from: 0, to: 8 });
    expect(v.stripAround(30, 60)).toEqual({ from: 22, to: 38 });
    expect(v.stripAround(59, 60)).toEqual({ from: 51, to: 59 });
    expect(v.stripAround(0, 1)).toEqual({ from: 0, to: 0 });
  });
});

describe("the note", () => {
  it("is folded on a file without a note as the owner left it, and open on one with a note until folded there", async () => {
    const { api, v } = await started();
    const meta = await import("./metadata");
    await api.setNote(259, "coat folds");
    v.open(260);
    await vi.waitFor(() => expect(v.note.value?.file).toBe(260));
    expect(v.noteOpen(260)).toBe(false);
    v.setNoteOpen(260, true);
    expect(meta.panel.value.note).toBe(true);
    v.step(1);
    await vi.waitFor(() => expect(v.note.value?.file).toBe(259));
    expect(v.noteOpen(259)).toBe(true);
    v.setNoteOpen(259, false);
    expect(v.noteOpen(259)).toBe(false);
    expect(meta.panel.value.note).toBe(true); // folding a file's note is not kept
    v.step(-1);
    v.step(1);
    await vi.waitFor(() => expect(v.note.value?.file).toBe(259));
    expect(v.noteOpen(259)).toBe(true);
  });

  it("reads the note of the file shown", async () => {
    const { api, v } = await started();
    await api.setNote(260, "coat folds");
    v.open(260);
    await vi.waitFor(() => expect(v.note.value).toEqual({ file: 260, text: "coat folds" }));
  });

  it("saves a moment after the last change, once", async () => {
    const { api, v } = await started();
    v.open(260);
    await vi.waitFor(() => expect(v.note.value).not.toBeNull());
    vi.useFakeTimers();
    v.setNote("a");
    v.setNote("ab");
    expect(api.setNote).not.toHaveBeenCalled();
    vi.advanceTimersByTime(v.NOTE_MS);
    expect(api.setNote).toHaveBeenCalledTimes(1);
    expect(api.setNote).toHaveBeenCalledWith(260, "ab");
  });

  it("saves at once when another file is shown, under the file it was written for", async () => {
    const { api, v } = await started();
    v.open(260);
    await vi.waitFor(() => expect(v.noteRead(260)).toBe(true));
    v.setNote("for 260");
    v.step(1);
    expect(api.setNote).toHaveBeenCalledWith(260, "for 260");
    expect(v.note.value).toBeNull();
  });

  it("saves on the way out and not again without a change", async () => {
    const { api, v } = await started();
    v.open(260);
    await vi.waitFor(() => expect(v.noteRead(260)).toBe(true));
    v.setNote("kept");
    v.close();
    v.open(260);
    v.close();
    expect(api.setNote).toHaveBeenCalledTimes(1);
  });

  it("takes no typing before the stored note has come, so it is never saved over it", async () => {
    const { api, v } = await started();
    await api.setNote(260, "stored");
    v.open(260);
    expect(v.noteRead(260)).toBe(false);
    v.setNote("typed");
    await vi.waitFor(() => expect(v.note.value).toEqual({ file: 260, text: "stored" }));
    expect(v.noteRead(260)).toBe(true);
    v.saveNote();
    expect(api.setNote).toHaveBeenCalledTimes(1); // the test's own
  });

  it("says Saved once the note was saved, until it is typed in again", async () => {
    const { v } = await started();
    v.open(260);
    await vi.waitFor(() => expect(v.noteRead(260)).toBe(true));
    v.setNote("kept");
    v.saveNote();
    await vi.waitFor(() => expect(v.noteSaved.value).toBe(260));
    v.setNote("kept, more");
    expect(v.noteSaved.value).toBeNull();
  });

  it("shows the note an undo brought back, but not over one being typed", async () => {
    const { api, v } = await started();
    const undo = await import("./undo");
    v.open(260);
    await vi.waitFor(() => expect(v.noteRead(260)).toBe(true));
    v.setNote("after");
    v.saveNote();
    await vi.waitFor(() => expect(v.noteSaved.value).toBe(260));
    await api.setNote(260, "before"); // what the undo writes in Go
    await undo.undoStep(9);
    await vi.waitFor(() => expect(v.note.value).toEqual({ file: 260, text: "before" }));
    expect(v.noteSaved.value).toBeNull();

    v.setNote("typed");
    const reads = api.detail.mock.calls.length;
    await undo.undoStep(9);
    expect(api.detail.mock.calls.length).toBe(reads + 1);
    await flush();
    expect(v.note.value?.text).toBe("typed");
  });

  it("reports a note that could not be saved", async () => {
    const { fake, v, problem } = await started();
    v.open(260);
    await vi.waitFor(() => expect(v.noteRead(260)).toBe(true));
    fake.refuse("busy");
    v.setNote("x");
    v.saveNote();
    await vi.waitFor(() => expect(problem.problem.value?.reason).toBe("busy"));
  });
});

describe("when the list changes under the viewer", () => {
  it("keeps the file shown when a file arrives before it, and its note goes to it", async () => {
    const { api, fake, s, v } = await started();
    v.open(250);
    await vi.waitFor(() => expect(v.note.value).not.toBeNull());
    v.setNote("for 250");
    fake.addFile(5, 270); // the newest file: it sorts first
    s.changedOnDisk([5]);
    await vi.waitFor(() => expect(s.ids.value[0]).toBe(270));
    expect(v.at.value).toBe(11);
    expect(v.file()).toBe(250);
    v.setNote("for 250, again");
    v.saveNote();
    expect(api.setNote).toHaveBeenCalledWith(250, "for 250, again");
    expect(api.setNote).not.toHaveBeenCalledWith(249, expect.anything());
  });

  it("shows the file now at its place when the one shown left the disk", async () => {
    const { fake, s, v } = await started();
    v.open(250);
    fake.removeFile(250);
    s.changedOnDisk([5]);
    await vi.waitFor(() => expect(v.file()).toBe(249));
    expect(v.at.value).toBe(10);
  });

  it("saves what was typed under its own file when the stage shows another", async () => {
    const { api, s, v } = await started();
    v.open(250);
    await vi.waitFor(() => expect(v.noteRead(250)).toBe(true));
    v.setNote("for 250");
    s.ids.value = s.ids.value.filter((id) => id !== 250);
    await vi.waitFor(() => expect(v.noteRead(249)).toBe(true));
    v.setNote("for 249");
    v.saveNote();
    expect(api.setNote).toHaveBeenCalledWith(250, "for 250");
    expect(api.setNote).toHaveBeenCalledWith(249, "for 249");
  });
});

describe("keys", () => {
  it("maps the keys of the board", async () => {
    const { v } = await started();
    expect(v.commandFor(key("ArrowLeft"))).toBe("previous");
    expect(v.commandFor(key("ArrowRight"))).toBe("next");
    expect(v.commandFor(key("f"))).toBe("fit");
    expect(v.commandFor(key("1"))).toBe("full");
    expect(v.commandFor(key("h"))).toBe("flipX");
    expect(v.commandFor(key("G", { shiftKey: true }))).toBe("grey");
    expect(v.commandFor(key("Escape"))).toBe("back");
  });

  it("leaves a key held with Ctrl or Alt alone", async () => {
    const { v } = await started();
    expect(v.commandFor(key("f", { ctrlKey: true }))).toBeUndefined();
    expect(v.commandFor(key("ArrowLeft", { altKey: true }))).toBeUndefined();
    expect(v.commandFor(key("x"))).toBeUndefined();
  });
});

describe("opening an entry", () => {
  it("opens an image in the viewer and not with its program", async () => {
    const { api, v, act, rows } = await started();
    rows.need([260]);
    await vi.waitFor(() => expect(rows.row(260)).toBeDefined());
    act.open(1);
    expect(v.file()).toBe(260);
    expect(api.openExternal).not.toHaveBeenCalled();
  });

  it("opens a file that is no image with its program", async () => {
    const { api, s, v, act, rows } = await started();
    await s.openDir(7);
    rows.need([301]);
    await vi.waitFor(() => expect(rows.row(301)?.kind).toBe("text"));
    act.open(0);
    expect(v.isOpen()).toBe(false);
    expect(api.openExternal).toHaveBeenCalledWith(301);
  });

  it("copies the path of the file shown and says so", async () => {
    const { api, act } = await started();
    await act.copyFile(260);
    expect(api.copyPaths).toHaveBeenCalledWith([260], []);
    expect(act.notice.value).toEqual({ kind: "copied", count: 1 });
  });
});

describe("after a delete", () => {
  /** Art open in the viewer at a position, with deleting switched on. */
  async function viewing(index: number) {
    const all = await started();
    const set = await import("./settings");
    const del = await import("./deleting");
    all.s.start();
    await vi.waitFor(() => expect(all.boot.info.value).not.toBeNull());
    await set.setAllowDelete(true);
    await all.s.openDir(5);
    all.v.open(260);
    all.v.goTo(index);
    return { ...all, del };
  }

  it("asks about the file shown, and not with Shift held", async () => {
    const { v, del } = await viewing(2);
    expect(v.commandFor(key("Delete"))).toBe("delete");
    expect(v.commandFor(key("t"))).toBe("tag");
    expect(v.commandFor(key("Delete", { shiftKey: true }))).toBeUndefined();
    v.run("delete");
    expect(del.asking.value?.ids).toEqual([258]);
  });

  it("shows the file that took the place of the deleted one", async () => {
    const { v, del } = await viewing(2);
    v.run("delete");
    await del.confirm();
    v.refill();
    expect(v.at.value).toBe(2);
    expect(v.file()).toBe(257);
  });

  it("steps back when the last file of the folder was deleted", async () => {
    const { v, del } = await viewing(59);
    v.run("delete");
    await del.confirm();
    v.refill();
    expect(v.at.value).toBe(58);
    expect(v.file()).toBe(202);
  });

  it("closes when the folder has no file left", async () => {
    const { s, v } = await viewing(0);
    s.removed(s.ids.value);
    v.refill();
    expect(v.isOpen()).toBe(false);
  });
});

describe("the tags of the file shown", () => {
  it("keep the newest read when an older one answers after it", async () => {
    const { api, v } = await started();
    v.open(250);
    await vi.waitFor(() => expect(v.fileTags.value?.file).toBe(250));
    const before = await api.detail(250);
    let answer: () => void = () => undefined;
    vi.mocked(api.detail).mockImplementationOnce(() => new Promise((yes) => (answer = () => yes(before))));
    v.tagsChanged([250], false); // an event: its read waits
    await v.tag("rim light"); // the tag goes on and the tags are read again
    await vi.waitFor(() => expect(v.fileTags.value?.tags.map((x) => x.name)).toEqual(["rim light"]));
    answer(); // the read of the event answers last, from before the tag
    await new Promise((done) => setTimeout(done, 0));
    expect(v.fileTags.value?.tags.map((x) => x.name)).toEqual(["rim light"]);
  });
});

describe("the look-only viewer over a screen's own list (board 57)", () => {
  /** A screen's list of three files of another folder, with the row of the first, opened on the second. */
  async function looking(tick?: (id: number) => void) {
    const ctx = await started();
    const fake = await import("./test/fakeApi");
    const closed = vi.fn();
    const shown = vi.fn();
    const files = [101, 150, 120];
    const row = { ...fake.fileRow(101), name: "given by the screen.png" };
    ctx.v.openOver(
      {
        ids: () => files,
        mode: "look",
        from: "review",
        name: "hatsune miku",
        rows: [row],
        shown,
        closed,
        ...(tick ? { tick } : {}),
      },
      150,
    );
    return { ...ctx, closed, shown, files };
  }

  it("walks the screen's list, not the folder, and stops at its ends", async () => {
    const { v, shown } = await looking();
    expect(v.looking()).toBe(true);
    expect(v.file()).toBe(150);
    expect(v.ids()).toEqual([101, 150, 120]);
    expect(shown).toHaveBeenLastCalledWith(150, 1);
    v.step(1);
    v.step(1);
    expect(v.file()).toBe(120);
    expect(shown).toHaveBeenLastCalledWith(120, 2);
    v.goTo(0);
    v.step(-1);
    expect(v.file()).toBe(101);
  });

  it("takes the rows the screen gave and reads only the others", async () => {
    const { api, v } = await looking();
    expect(v.row(101)?.name).toBe("given by the screen.png");
    await vi.waitFor(() => expect(api.rows).toHaveBeenCalledWith([150, 120]));
  });

  it("goes back to the screen with the file ended on, and the browser's list is the viewer's again", async () => {
    const { s, v, closed } = await looking();
    const selection = s.selection.value;
    v.step(1);
    v.run("back");
    expect(v.isOpen()).toBe(false);
    expect(closed).toHaveBeenCalledWith(120, 2);
    expect(s.selection.value).toBe(selection); // the folder underneath is not touched
    expect(v.list.value.mode).toBe("full");
    v.open(250);
    expect(v.ids()).toBe(s.ids.value);
  });

  it("does nothing on the keys that would change the file", async () => {
    const { api, v } = await looking();
    const del = await import("./deleting");
    const tagging = await import("./tagging");
    const field = tagging.fieldWanted.value;
    for (const command of ["delete", "tag", "confirmAll", "favourite", "similar"] as const) v.run(command);
    expect(del.asking.value).toBeNull();
    expect(tagging.fieldWanted.value).toBe(field);
    expect(api.addToCollection).not.toHaveBeenCalled();
    expect(v.isOpen()).toBe(true);
    v.run("flipX");
    expect(v.flipX.value).toBe(true);
    v.run("flipX");
  });

  it("ticks the file shown with Space only where the screen ticks files", async () => {
    const tick = vi.fn();
    const { v } = await looking(tick);
    expect(v.tickShown()).toBe(true);
    expect(tick).toHaveBeenCalledWith(150);
    v.close();
    const plain = await looking();
    expect(plain.v.tickShown()).toBe(false);
  });

  it("follows the list when the screen's list changes, and closes when it empties", async () => {
    const ctx = await started();
    const { signal } = await import("@preact/signals");
    const list = signal([1, 2, 3]);
    const closed = vi.fn();
    ctx.v.openOver({ ids: () => list.value, mode: "look", from: "lookalikes", closed }, 2);
    list.value = [5, 2, 3];
    expect(ctx.v.at.value).toBe(1);
    list.value = [3, 2];
    expect(ctx.v.at.value).toBe(1);
    list.value = [];
    expect(ctx.v.isOpen()).toBe(false);
  });

  it("stays closed for a file not in the screen's list", async () => {
    const { v } = await started();
    v.openOver({ ids: () => [1, 2], mode: "look", from: "similar", closed: () => undefined }, 9);
    expect(v.isOpen()).toBe(false);
  });

  it("opens the file in its folder in the full viewer with Open in its folder", async () => {
    const { v } = await started();
    const tabs = await import("./tabs");
    tabs.start(null);
    const closed = vi.fn();
    v.openOver({ ids: () => [260, 250], mode: "look", from: "similar", closed }, 250);
    v.openInFolder();
    expect(closed).toHaveBeenCalledWith(250, 1);
    await vi.waitFor(() => expect(v.file()).toBe(250));
    expect(v.list.value.mode).toBe("full");
    expect(v.looking()).toBe(false);
  });
});
