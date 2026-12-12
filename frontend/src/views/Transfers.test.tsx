// Copying and moving as they are drawn (design board 23), over a fake API.
// Pictures is open: Art (5) and Empty (6), then the files 103, 102, 101.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import type { DragData, DragPress } from "../dragging";
import type { Transfer } from "../api";
import { rejection, transferOf } from "../test/fakeApi";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The app over a new fake disk, with the folder, the dialogs, the pill and the toast drawn. */
async function started() {
  const st = await startedApp();
  const act = await import("../actions");
  const sel = await import("../selection");
  const transfers = await import("../transfers");
  transfers.listen();
  const { Folder } = await import("./Folder");
  const { ClashDialog, TransferDialog, TransferPill } = await import("./Transfers");
  const { Notice } = await import("./Notice");
  render(
    <>
      <Folder />
      <TransferDialog />
      <ClashDialog />
      <TransferPill />
      <Notice />
    </>,
  );
  st.rows.need([101, 102, 103]);
  await vi.waitFor(() => expect(st.rows.row(103)).toBeDefined());
  return { ...st, act, sel, transfers };
}

const button = (name: string): HTMLElement => screen.getByRole("button", { name });

describe("cut, copy and paste", () => {
  it("dims what is cut, puts it on the system's clipboard, and pastes it once as a move", async () => {
    const { s, act, sel, api, fake } = await started();
    const notice = await import("../notice");
    s.selection.value = sel.extendTo(sel.only(2), 3); // 103 and 102
    act.run("cut");
    await vi.waitFor(() => expect(document.querySelectorAll(".entry.is-cut")).toHaveLength(2));
    expect(api.clipFiles).toHaveBeenCalledWith([103, 102], [], true);
    await vi.waitFor(() =>
      expect(notice.notice.value).toEqual({ kind: "filesClipped", count: 2, cut: true, appOnly: false }),
    );
    await s.openDir(5);
    act.run("paste");
    await vi.waitFor(() => expect(api.pasteFiles).toHaveBeenCalledWith(5));
    await vi.waitFor(() => expect(document.querySelector(".entry.is-cut")).toBeNull());
    expect(fake.clipboard.files).toBe(0); // a cut is pasted once
  });

  it("pastes a copy as often as wanted, into a folder from its menu", async () => {
    const { s, act, sel, api } = await started();
    s.selection.value = sel.only(4); // 101
    const clip = await import("../clipboard");
    act.run("copy");
    await vi.waitFor(() => expect(clip.held.value?.system).toBe(true));
    expect(api.clipFiles).toHaveBeenCalledWith([101], [], false);
    s.selection.value = sel.only(0); // Art
    expect(act.canPasteInto()).toBe(true);
    act.run("pasteInto");
    await vi.waitFor(() => expect(api.pasteFiles).toHaveBeenCalledWith(5));
    act.run("paste");
    await vi.waitFor(() => expect(api.pasteFiles).toHaveBeenCalledWith(4));
    expect(api.copyTo).not.toHaveBeenCalled();
  });

  it("pastes files copied in Explorer", async () => {
    const { act, api, fake } = await started();
    Object.assign(fake.clipboard, { files: 2, cut: false, own: false });
    act.run("paste");
    await vi.waitFor(() => expect(api.pasteFiles).toHaveBeenCalledWith(4));
  });

  it("keeps what was copied in the app when the system's clipboard takes nothing, and says so", async () => {
    const { s, act, sel, api, fake } = await started();
    const notice = await import("../notice");
    fake.clipboard.broken = true;
    s.selection.value = sel.only(4); // 101
    act.run("copy");
    await vi.waitFor(() =>
      expect(notice.notice.value).toEqual({ kind: "filesClipped", count: 1, cut: false, appOnly: true }),
    );
    await s.openDir(5);
    act.run("paste");
    await vi.waitFor(() => expect(api.copyTo).toHaveBeenCalledWith([101], [], 5));
    expect(api.pasteFiles).not.toHaveBeenCalled();
  });

  it("says what pastes when the clipboard holds no files and no picture", async () => {
    const { act, api } = await started();
    const notice = await import("../notice");
    act.run("paste");
    await vi.waitFor(() => expect(notice.notice.value).toEqual({ kind: "hint", hint: "nothingToPaste" }));
    expect(api.pasteImage).toHaveBeenCalled();
  });

  it("stops dimming a cut once another program put something else on the clipboard", async () => {
    const { s, act, sel, fake } = await started();
    const clip = await import("../clipboard");
    s.selection.value = sel.only(2);
    act.run("cut");
    await vi.waitFor(() => expect(clip.held.value?.system).toBe(true));
    Object.assign(fake.clipboard, { files: 3, cut: false, own: false });
    await clip.read();
    expect(clip.held.value).toBeNull();
    expect(clip.canPaste()).toBe(true);
  });

  it("shows a refused copy as the window's problem, never in place of the open folder", async () => {
    const { api, transfers } = await started();
    const problem = await import("../problem");
    api.copyTo.mockRejectedValueOnce(rejection("not_found", "folder_unknown"));
    await transfers.start("copy", { files: [101], dirs: [], from: 4 }, 99);
    expect(problem.problem.value?.reason).toBe("folder_unknown");
    expect(problem.failure.value).toBeNull();
    expect(document.querySelectorAll(".entry").length).toBeGreaterThan(0);
  });

  it("calls a cut off with Esc before it clears the selection", async () => {
    const { s, act, sel } = await started();
    s.selection.value = sel.only(2);
    act.run("cut");
    act.run("clearSelection");
    await vi.waitFor(() => expect(document.querySelector(".entry.is-cut")).toBeNull());
    expect(sel.size(s.selection.value)).toBe(1);
    act.run("clearSelection");
    expect(sel.size(s.selection.value)).toBe(0);
  });
});

describe("a transfer under way", () => {
  it("gives a quick one only its toast, whose Show opens the folder", async () => {
    const { fake, api } = await started();
    fake.transfer(transferOf({ id: 1, phase: "running", files: 3 }));
    fake.transfer(transferOf({ id: 1, rev: 2, phase: "done", files: 3, filesDone: 3, done: 3 }));
    await screen.findByText("3 files copied to Art");
    expect(screen.queryByRole("dialog")).toBeNull();
    fireEvent.click(button("Show"));
    await vi.waitFor(() => expect(api.openDir).toHaveBeenCalledWith(5));
  });

  it("gives one that undoes a step no toast of its own: the undo toast speaks for it", async () => {
    const { fake, api } = await started();
    const before = api.filesIn.mock.calls.length;
    fake.transfer(transferOf({ id: 1, phase: "done", op: "move", files: 1, done: 1, undoing: true }));
    await vi.waitFor(() => expect(api.filesIn.mock.calls.length).toBeGreaterThan(before));
    expect(screen.queryByText(/moved to/)).toBeNull();
  });

  it("opens the dialog of a slow one; closing it leaves the pill, whose Show opens it again", async () => {
    const { fake, api } = await started();
    const slow = { id: 1, phase: "running", files: 10, filesDone: 2, bytes: 4000, bytesDone: 800 } as const;
    fake.transfer(transferOf({ ...slow, startedMs: Date.now() - 5000 }));
    await screen.findByRole("dialog", { name: "Copying 2 of 10 files to Art" });
    expect(screen.getByText(/about 2[01] seconds left/)).toBeDefined();
    fireEvent.click(button("Hide"));
    await screen.findByText("Copying 2 of 10");
    expect(screen.queryByRole("dialog")).toBeNull();
    fireEvent.click(button("Show"));
    await screen.findByRole("dialog", { name: "Copying 2 of 10 files to Art" });
    fireEvent.click(button("Stop"));
    await vi.waitFor(() => expect(api.cancelTransfer).toHaveBeenCalledWith(1));
  });
});

describe("what is kept of transfers", () => {
  it("lets an ended one go after its toast, and a late event of it stays away", async () => {
    const { fake, transfers } = await started();
    fake.transfer(transferOf({ id: 1, rev: 1, phase: "running", files: 3 }));
    fake.transfer(transferOf({ id: 1, rev: 3, phase: "done", files: 3, filesDone: 3, done: 3 }));
    await screen.findByText("3 files copied to Art");
    expect(transfers.all.value).toEqual([]);
    fake.transfer(transferOf({ id: 1, rev: 2, phase: "running", files: 3 }));
    expect(transfers.current.value).toBeUndefined();
  });

  it("keeps one with failures while its banner is open", async () => {
    const { fake, transfers } = await started();
    const failed = [{ name: "scan.psd", dirPath: "C:", code: "in_use" }];
    fake.transfer(transferOf({ id: 3, phase: "done", files: 3, filesDone: 3, done: 2, failed }));
    await vi.waitFor(() => expect(transfers.failed.value?.id).toBe(3));
    transfers.closeBanner();
    expect(transfers.all.value).toEqual([]);
  });

  it("reads the open folder once when a transfer into it ends", async () => {
    const { fake, api } = await started();
    const before = api.openDir.mock.calls.length;
    fake.transfer(transferOf({ id: 1, phase: "done", dest: 4, destName: "Pictures", files: 1, done: 1 }));
    await screen.findByText("1 file copied to Pictures");
    await vi.waitFor(() => expect(api.filesIn.mock.calls.length).toBeGreaterThan(0));
    await new Promise((done) => setTimeout(done, 20));
    expect(api.openDir.mock.calls.length - before).toBe(1);
  });

  it("keeps a newer event over the first list of transfers when the list answers late", async () => {
    const { api, fake } = await startedApp();
    let answer: (list: Transfer[]) => void = () => undefined;
    api.transfers.mockImplementationOnce(() => new Promise((done) => (answer = done)));
    const transfers = await import("../transfers");
    transfers.listen();
    fake.transfer(transferOf({ id: 1, rev: 3, phase: "running", filesDone: 5 }));
    answer([transferOf({ id: 1, rev: 1, phase: "running", filesDone: 1 })]);
    await vi.waitFor(() => expect(api.transfers).toHaveBeenCalled());
    await Promise.resolve();
    expect(transfers.current.value?.filesDone).toBe(5);
  });
});

describe("a name that is taken", () => {
  const clash = {
    seq: 3,
    name: "a.png",
    dirName: "Art",
    hereSize: 2_100_000,
    hereMs: Date.UTC(2026, 10, 8),
    arrivingSize: 2_400_000,
    arrivingMs: Date.UTC(2026, 10, 24),
    keepName: "a (2).png",
    hidden: false,
  };

  it("asks, with Keep both for the clashes after it too", async () => {
    const { fake, api } = await started();
    fake.transfer(transferOf({ id: 1, phase: "asking", files: 6, clash, clashesLeft: 5 }));
    await screen.findByRole("dialog", { name: "a.png is already in Art" });
    expect(screen.getByText(/Keeping both names the new one a \(2\)\.png/)).toBeDefined();
    expect(screen.getByRole("checkbox", { name: "Do the same for the other 5 clashes" })).toBeDefined();
    expect(screen.queryByRole("button", { name: "Replace" })).toBeNull(); // deleting is off
    fireEvent.click(button("Keep both"));
    await vi.waitFor(() => expect(api.answerClash).toHaveBeenCalledWith(1, 3, "keep_both", true));
  });

  it("answers a clash once, however often it is clicked, and the next one again", async () => {
    const { fake, api } = await started();
    fake.transfer(transferOf({ id: 1, phase: "asking", clash, clashesLeft: 1 }));
    await screen.findByRole("dialog", { name: "a.png is already in Art" });
    fireEvent.click(button("Skip"));
    fireEvent.click(button("Skip"));
    await vi.waitFor(() => expect(api.answerClash).toHaveBeenCalledTimes(1));
    fake.transfer(transferOf({ id: 1, rev: 2, phase: "asking", clash: { ...clash, seq: 4, name: "b.png" } }));
    await screen.findByRole("dialog", { name: "b.png is already in Art" });
    fireEvent.click(button("Skip"));
    await vi.waitFor(() => expect(api.answerClash).toHaveBeenLastCalledWith(1, 4, "skip", false));
    expect(api.answerClash).toHaveBeenCalledTimes(2);
  });

  it("offers Replace only while deleting is on, and asks for this file alone when unticked", async () => {
    const { fake, api } = await started();
    fake.transfer(transferOf({ id: 1, phase: "asking", clash, clashesLeft: 2, mayReplace: true }));
    await screen.findByRole("dialog", { name: "a.png is already in Art" });
    expect(
      screen.getByText(
        "Replace sends the one in the folder to the Windows recycle bin; put it back from there if you need it.",
      ),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("checkbox", { name: "Do the same for the other 2 clashes" }));
    fireEvent.click(button("Replace"));
    await vi.waitFor(() => expect(api.answerClash).toHaveBeenCalledWith(1, 3, "replace", false));
  });

  it("skips this file alone on Esc, though Do the same is ticked, and stops the copy from the question", async () => {
    const { fake, api } = await started();
    fake.transfer(transferOf({ id: 1, phase: "asking", clash, clashesLeft: 4 }));
    const dialog = await screen.findByRole("dialog", { name: "a.png is already in Art" });
    fireEvent(dialog, new Event("cancel", { cancelable: true }));
    await vi.waitFor(() => expect(api.answerClash).toHaveBeenCalledWith(1, 3, "skip", false));
    fake.transfer(transferOf({ id: 1, rev: 2, phase: "asking", clash: { ...clash, seq: 4, name: "b.png" } }));
    await screen.findByRole("dialog", { name: "b.png is already in Art" });
    fireEvent.click(button("Stop copying"));
    await vi.waitFor(() => expect(api.cancelTransfer).toHaveBeenCalledWith(1));
  });
});

describe("files that failed", () => {
  it("names how many, lists why, and tries them again", async () => {
    const { fake, api } = await started();
    const failed = [{ name: "scan.psd", dirPath: "C:\\Users\\me\\Pictures", code: "in_use" }];
    fake.transfer(transferOf({ id: 3, phase: "done", files: 3, filesDone: 3, done: 2, failed }));
    await screen.findByText("1 of 3 files could not be copied.");
    expect(screen.getByText("The other 2 are in Art.")).toBeDefined();
    fireEvent.click(button("Show them"));
    await screen.findByText("The file is open in another program");
    fireEvent.click(button("Copy the list"));
    await vi.waitFor(() =>
      expect(api.copyText).toHaveBeenCalledWith(
        "C:\\Users\\me\\Pictures\\scan.psd\tThe file is open in another program",
      ),
    );
    fireEvent.click(button("Try these again"));
    await vi.waitFor(() => expect(api.retryTransfer).toHaveBeenCalledWith(3));
    await vi.waitFor(() => expect(screen.queryByText("1 of 3 files could not be copied.")).toBeNull());
  });
});

describe("dragging onto a folder", () => {
  const press = (over: Partial<DragPress> = {}) => ({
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

  it("moves into another folder, copies with Ctrl, and never drops where the items are", async () => {
    const { api } = await started();
    const drag = await import("../dragging");
    drag.begin(press(), { files: [101], dirs: [6], from: 4 });
    const here = press();
    drag.over(here, { id: 4, name: "Pictures" });
    drag.over(here, { id: 6, name: "Empty" }); // a dragged folder
    expect(here.preventDefault).not.toHaveBeenCalled();
    const art = press();
    drag.over(art, { id: 5, name: "Art" });
    expect(art.preventDefault).toHaveBeenCalled();
    expect(drag.hint.value).toEqual({ x: 10, y: 20, op: "move", count: 2, dest: "Art", outside: false, whole: false });
    drag.drop(press({ ctrlKey: true }), { id: 5, name: "Art" });
    await vi.waitFor(() => expect(api.copyTo).toHaveBeenCalledWith([101], [6], 5));
    expect(drag.hint.value).toBeNull();
  });

  it("copies files from Explorer, moves them with Shift, and leaves the drop to Go", async () => {
    const { api } = await started();
    const drag = await import("../dragging");
    const place = document.createElement("div");
    const copy = press({ dataTransfer: files(3), currentTarget: place });
    drag.over(copy, { id: 5, name: "Art", whole: true });
    expect(copy.preventDefault).toHaveBeenCalled();
    expect(place.getAttribute("data-drop-move")).toBe("0");
    expect(drag.hint.value).toMatchObject({ op: "copy", count: 3, dest: "Art", outside: true, whole: true });
    drag.over(press({ dataTransfer: files(3), currentTarget: place, shiftKey: true }), { id: 5, name: "Art" });
    expect(place.getAttribute("data-drop-move")).toBe("1");
    expect(drag.hint.value).toMatchObject({ op: "move", whole: false });
    drag.drop(press({ dataTransfer: files(3) }), { id: 5, name: "Art" });
    expect(drag.hint.value).toBeNull();
    expect(api.copyTo).not.toHaveBeenCalled();
    expect(api.moveTo).not.toHaveBeenCalled();
  });

  it("lets an inner folder answer first, and keeps the hint while the pointer moves inside", async () => {
    const drag = await import("../dragging");
    const outer = document.createElement("div");
    const inner = outer.appendChild(document.createElement("div"));
    const event = press({ dataTransfer: files(1), defaultPrevented: true, currentTarget: outer });
    drag.over(event, { id: 4, name: "Pictures", whole: true });
    expect(event.preventDefault).not.toHaveBeenCalled();
    drag.over(press({ dataTransfer: files(1), currentTarget: outer }), { id: 4, name: "Pictures", whole: true });
    drag.leave({ currentTarget: outer, relatedTarget: inner });
    expect(drag.hint.value).not.toBeNull();
    drag.leave({ currentTarget: outer, relatedTarget: null });
    expect(drag.hint.value).toBeNull();
  });

  it("tells a leave for a place inside from one out", async () => {
    const drag = await import("../dragging");
    const outer = document.createElement("div");
    const inner = outer.appendChild(document.createElement("div"));
    expect(drag.leftForInside({ currentTarget: outer, relatedTarget: inner })).toBe(true);
    expect(drag.leftForInside({ currentTarget: outer, relatedTarget: document.body })).toBe(false);
    expect(drag.leftForInside({ currentTarget: outer, relatedTarget: null })).toBe(false);
  });

  it("lets a place of its own take the drag, with no folder's hint", async () => {
    const drag = await import("../dragging");
    drag.hint.value = { x: 0, y: 0, op: "move", count: 1, dest: "Art", outside: false, whole: false };
    const event = press({ dataTransfer: files(1) });
    drag.takeOver(event, "copy");
    expect(event.preventDefault).toHaveBeenCalled();
    expect(event.dataTransfer?.dropEffect).toBe("copy");
    expect(drag.hint.value).toBeNull();
  });

  it("veils the open folder while files are held over it, saying what the drop does (board 23)", async () => {
    await started();
    const drag = await import("../dragging");
    const main = screen.getByRole("main");
    expect(main.getAttribute("data-file-drop-target")).toBe("");
    expect(main.getAttribute("data-drop-dir")).toBe("4");
    drag.hint.value = { x: 0, y: 0, op: "copy", count: 3, dest: "Pictures", outside: true, whole: true };
    expect(await screen.findByText("Copy 3 items to Pictures")).toBeTruthy();
    expect(main.classList.contains("is-over")).toBe(true);
    expect(main.querySelector(".ap-drop__veil")).not.toBeNull();
    drag.hint.value = null;
    await vi.waitFor(() => expect(main.querySelector(".ap-drop__veil")).toBeNull());
    expect(main.classList.contains("is-over")).toBe(false);
  });

  it("marks a place that takes Explorer's files, by folder or by path", async () => {
    const drag = await import("../dragging");
    expect(drag.dropTarget({ id: 7 })).toEqual({ "data-file-drop-target": "", "data-drop-dir": "7" });
    expect(drag.dropTarget({ path: "C:\\Art" })).toEqual({ "data-file-drop-target": "", "data-drop-path": "C:\\Art" });
  });
});
