import { describe, expect, it, vi } from "vitest";
import type { Step, UndoHistory } from "./api";
import { startedApp } from "./test/app";
import { rejection } from "./test/fakeApi";
import * as undo from "./undo";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const step = (over: Partial<Step>): Step => ({
  id: 1,
  action: "tags.add",
  args: { tag: "rim light" },
  files: 500,
  state: "done",
  undoable: true,
  reason: "",
  createdMs: 0,
  undoneMs: 0,
  hasResult: false,
  ...over,
});

const historyOf = (...steps: Step[]): UndoHistory => ({
  rev: 1,
  steps,
  undo: steps[0] ?? step({ id: 0 }),
  redo: step({ id: 0 }),
});

/** The app started with the history read and listened to. */
async function started() {
  const app = await startedApp();
  const u = await import("./undo");
  const notice = await import("./notice");
  u.listen();
  await vi.waitFor(() => expect(u.history.value).not.toBeNull());
  return { ...app, u, notice };
}

describe("which step a toast announces", () => {
  it("is the newest step made since the last read, done and undoable", () => {
    const before = historyOf(step({ id: 1 }));
    expect(undo.madeSince(before, historyOf(step({ id: 2 }), step({ id: 1 })), 1)?.id).toBe(2);
    expect(undo.madeSince(before, before, 1)).toBeUndefined(); // nothing new
    expect(undo.madeSince(before, historyOf(step({ id: 2, undoable: false })), 1)).toBeUndefined();
    expect(undo.madeSince(before, historyOf(step({ id: 2, state: "undone" })), 1)).toBeUndefined();
  });

  it("is none on the first read, after a restart: the history is there, the toast is not", () => {
    expect(undo.madeSince(null, historyOf(step({ id: 7 })), 0)).toBeUndefined();
  });

  it("is none for a step whose caller says it: an add counts what was in already, a note says nothing", () => {
    const before = historyOf();
    for (const action of [
      "collection.add",
      "import",
      "file.note",
      "file.delete",
      "file.rename",
      "review.confirm",
      "extension.command",
    ]) {
      expect(undo.madeSince(before, historyOf(step({ id: 2, action })), 1)).toBeUndefined();
    }
  });

  it("finds the step Ctrl+Z and Ctrl+Y would take, and what Undo to here may take", () => {
    const h: UndoHistory = { rev: 1, steps: [], undo: step({ id: 3 }), redo: step({ id: 0 }) };
    expect(undo.next(h, true)?.id).toBe(3);
    expect(undo.next(h, false)).toBeUndefined();
    expect(undo.next(null, true)).toBeUndefined();
    expect(undo.canUndoTo(step({}))).toBe(true);
    expect(undo.canUndoTo(step({ state: "undone" }))).toBe(false);
    expect(undo.canUndoTo(step({ undoable: false, reason: "removed" }))).toBe(false);
  });
});

describe("undo and redo", () => {
  it("announces a step made with Undo, then says Undid and Redid", async () => {
    const { u, fake, notice } = await started();
    fake.made({ action: "tags.add", args: { tag: "rim light" }, files: 500 });
    await vi.waitFor(() => expect(notice.notice.value).toMatchObject({ kind: "step", step: { action: "tags.add" } }));
    await u.undo();
    expect(notice.notice.value).toMatchObject({ kind: "undone", step: { action: "tags.add", state: "undone" } });
    await u.redo();
    expect(notice.notice.value).toMatchObject({ kind: "redone", step: { action: "tags.add" } });
  });

  it("says there is nothing to undo, and asks Go nothing, with nothing to undo", async () => {
    const { u, api, notice } = await started();
    notice.notice.value = null;
    await u.undo();
    expect(api.undo).not.toHaveBeenCalled();
    expect(notice.notice.value).toEqual({ kind: "hint", hint: "nothingToUndo" });
  });

  it("says why an undo changed nothing, and keeps the files a file step left for Show them", async () => {
    const { u, fake, notice } = await started();
    fake.made({ action: "tags.add", args: { tag: "rim light" }, files: 5 });
    await vi.waitFor(() => expect(notice.notice.value?.kind).toBe("step"));
    fake.answerUndo({ reason: "changed" });
    await u.undo();
    expect(notice.notice.value).toMatchObject({ kind: "refused", reason: "changed" });
    fake.made({ action: "file.move", args: { dest: "Coats" }, files: 3 });
    await vi.waitFor(() => expect(u.history.value?.steps.length).toBe(2));
    const left = [{ path: "C:\\a.jpg", reason: "file_changed" }];
    fake.answerUndo({ done: 2, left });
    await u.undo();
    expect(notice.notice.value).toMatchObject({ kind: "partly", done: 2, left });
    expect(u.left.value?.files).toEqual(left);
  });

  it("undoes to a step: it and every done step above it, newest first", async () => {
    const { u, fake, api } = await started();
    fake.made({ action: "view.save", args: { name: "A" } });
    fake.made({ action: "view.save", args: { name: "B" } });
    fake.made({ action: "view.save", args: { name: "C" } });
    await vi.waitFor(() => expect(u.history.value?.steps.length).toBe(3));
    await u.undoTo(2);
    expect(api.undoTo).toHaveBeenCalledWith(2);
    await vi.waitFor(() => expect(u.history.value?.steps.map((s) => s.state)).toEqual(["undone", "undone", "done"]));
  });

  it("asks before undoing to a step that takes more than one, saying whether files change; the toast counts them", async () => {
    const { u, fake, api, notice } = await started();
    fake.made({ action: "view.save", args: { name: "A" } });
    fake.made({ action: "file.rename", args: { name: "a.jpg", newName: "b.jpg" }, files: 1 });
    fake.made({ action: "view.save", args: { name: "C" } });
    await vi.waitFor(() => expect(u.history.value?.steps.length).toBe(3));
    await u.askUndoTo(u.history.value?.steps[0]?.id ?? 0);
    expect(u.askingTo.value).toBeNull();
    await vi.waitFor(() => expect(u.history.value?.steps[0]?.state).toBe("undone"));
    const first = u.history.value?.steps[2]?.id ?? 0;
    await u.askUndoTo(first);
    expect(u.askingTo.value).toMatchObject({ count: 2, files: true });
    api.undoTo.mockClear();
    await u.confirmUndoTo();
    expect(api.undoTo).toHaveBeenCalledWith(first);
    expect(notice.notice.value).toEqual({ kind: "undoneSteps", count: 2 });
  });

  it("tells those listening after each undo, redo and undo to here, not when a step is made", async () => {
    const { u, fake } = await started();
    const heard = vi.fn<() => void>();
    const stop = u.onWalked(heard);
    fake.made({ action: "duplicates.keep_copy", files: 1 });
    await vi.waitFor(() => expect(u.history.value?.steps.length).toBe(1));
    expect(heard).not.toHaveBeenCalled();
    await u.undo();
    await u.redo();
    await u.undoTo(1);
    expect(heard).toHaveBeenCalledTimes(3);
    stop();
    await u.redo();
    expect(heard).toHaveBeenCalledTimes(3);
  });

  it("tells those listening after a step undone from a toast elsewhere, undone or not", async () => {
    const { u, fake, api } = await started();
    const heard = vi.fn<() => void>();
    const stop = u.onWalked(heard);
    fake.exchange.undoable = 9;
    expect(await u.undoStep(9)).toMatchObject({ step: { id: 9 }, reason: "" });
    expect(await u.undoStep(4)).toBeNull();
    expect(api.undoStep).toHaveBeenCalledTimes(2);
    expect(heard).toHaveBeenCalledTimes(2);
    stop();
  });

  it("says a step undone from a toast elsewhere as Ctrl+Z does, with Redo; nothing when it was not undone", async () => {
    const { u, fake, notice } = await started();
    fake.made({ action: "import", files: 3, args: { name: "library.reflib" } });
    await vi.waitFor(() => expect(u.history.value?.steps.length).toBe(1));
    const id = u.history.value?.steps[0]?.id ?? 0;
    notice.dismiss();
    await u.undoOne(4);
    expect(notice.notice.value).toBeNull();
    fake.exchange.undoable = id;
    await u.undoOne(id);
    expect(notice.notice.value).toMatchObject({ kind: "undone", step: { id, action: "import" } });
  });

  it("says why a step was not undone from a toast elsewhere, or what it left", async () => {
    const { u, fake, notice } = await started();
    fake.exchange.undoable = 9;
    fake.exchange.undone = { state: "done", reason: "changed", done: 0 };
    await u.undoOne(9);
    expect(notice.notice.value).toMatchObject({ kind: "refused", step: { id: 9 }, reason: "changed" });
    const left = [{ path: "C:\\a.jpg", reason: "file_changed" }];
    fake.exchange.undone = { done: 2, left };
    await u.undoOne(9);
    expect(notice.notice.value).toMatchObject({ kind: "partly", step: { id: 9 }, done: 2, left });
  });
});

describe("a read of the history that failed", () => {
  it("is kept to show with Try again, and goes once a read works", async () => {
    const { u, api } = await started();
    vi.mocked(api.undoHistory).mockRejectedValueOnce(rejection("internal", ""));
    await u.load();
    expect(u.loadFailed.error.value?.code).toBe("internal");
    await u.load();
    expect(u.loadFailed.error.value).toBeNull();
  });
});
