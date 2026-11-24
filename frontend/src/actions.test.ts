// What is done with the entries of the open folder, over a fake API. The
// open folder is Pictures: the folders Art (0) and Empty (1), then the files
// 103 (2), 102 (3) and 101 (4).

import { afterEach, describe, expect, it, vi } from "vitest";
import { has, size } from "./selection";
import { controlsOf } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The app started, with Pictures open. */
async function started() {
  vi.resetModules();
  const api = vi.mocked(await import("./api"));
  const fake = controlsOf(api);
  fake.reset();
  const s = await import("./state");
  const act = await import("./actions");
  s.start();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  return { fake, api, s, act };
}

const plain = { ctrlKey: false, shiftKey: false };
const ctrl = { ctrlKey: true, shiftKey: false };
const shift = { ctrlKey: false, shiftKey: true };

afterEach(() => vi.useRealTimers());

describe("selecting", () => {
  it("counts folders and files together", async () => {
    const { act } = await started();
    expect(act.count()).toBe(5);
  });

  it("selects one entry on a click, another with Ctrl, a stretch with Shift", async () => {
    const { s, act } = await started();
    act.click(1, plain);
    expect(size(s.selection.value)).toBe(1);
    act.click(3, ctrl);
    expect([1, 2, 3].map((i) => has(s.selection.value, i))).toEqual([true, false, true]);
    act.click(4, shift);
    expect(s.selection.value.ranges).toEqual([{ from: 3, to: 4 }]);
    act.click(0, plain);
    expect(s.selection.value.ranges).toEqual([{ from: 0, to: 0 }]);
  });

  it("moves the cursor without selecting, and stretches with Shift", async () => {
    const { s, act } = await started();
    act.click(1, plain);
    act.move(2, false);
    expect(s.selection.value.cursor).toBe(2);
    expect(s.selection.value.ranges).toEqual([{ from: 1, to: 1 }]);
    act.move(4, true);
    expect(s.selection.value.ranges).toEqual([{ from: 2, to: 4 }]);
  });

  it("selects or clears the entry under the cursor with Space", async () => {
    const { s, act } = await started();
    act.toggleCursor();
    expect(size(s.selection.value)).toBe(0);
    act.move(2, false);
    act.toggleCursor();
    expect(has(s.selection.value, 2)).toBe(true);
    act.toggleCursor();
    expect(has(s.selection.value, 2)).toBe(false);
  });

  it("selects everything and clears it", async () => {
    const { s, act } = await started();
    act.run("selectAll");
    expect(size(s.selection.value)).toBe(5);
    act.run("clearSelection");
    expect(size(s.selection.value)).toBe(0);
  });
});

describe("opening", () => {
  it("opens a folder here", async () => {
    const { s, api, act } = await started();
    act.open(0);
    await vi.waitFor(() => expect(s.location.value?.dir.name).toBe("Art"));
    expect(api.openExternal).not.toHaveBeenCalled();
  });

  it("opens a file with its program", async () => {
    const { s, api, act } = await started();
    act.open(3);
    expect(api.openExternal).toHaveBeenCalledWith(102);
    expect(s.location.value?.dir.id).toBe(4);
  });

  it("does nothing for an index that is not an entry", async () => {
    const { api, act } = await started();
    api.openDir.mockClear();
    act.open(-1);
    act.open(5);
    expect(api.openDir).not.toHaveBeenCalled();
    expect(api.openExternal).not.toHaveBeenCalled();
  });

  it("opens only the entry under the cursor, however many are selected", async () => {
    const { api, act } = await started();
    act.run("selectAll");
    act.move(4, false);
    act.openTarget();
    expect(api.openExternal.mock.calls).toEqual([[101]]);
  });

  it("shows the system's refusal as the problem", async () => {
    const { s, fake, act } = await started();
    fake.refuse("open_failed");
    act.open(2);
    await vi.waitFor(() => expect(s.problem.value?.reason).toBe("open_failed"));
  });
});

describe("showing in Explorer", () => {
  it("shows the selected file, or the selected folder", async () => {
    const { api, act } = await started();
    act.click(2, plain);
    act.reveal();
    expect(api.reveal).toHaveBeenCalledWith(103);
    act.click(1, plain);
    act.reveal();
    expect(api.revealDir).toHaveBeenCalledWith(6);
  });

  it("shows the open folder when nothing is selected", async () => {
    const { api, act } = await started();
    act.reveal();
    expect(api.revealDir).toHaveBeenCalledWith(4);
    expect(api.reveal).not.toHaveBeenCalled();
  });
});

describe("copying paths", () => {
  it("copies every selected file and folder, and says how many", async () => {
    const { api, act } = await started();
    act.click(1, plain);
    act.click(3, shift);
    await act.copyPath();
    expect(api.copyPaths).toHaveBeenCalledWith([103, 102], [6]);
    expect(act.notice.value).toEqual({ kind: "copied", count: 3 });
  });

  it("copies the path of the open folder when nothing is selected", async () => {
    const { api, act } = await started();
    await act.copyPath();
    expect(api.copyPaths).toHaveBeenCalledWith([], [4]);
    expect(act.notice.value?.count).toBe(1);
  });

  it("says nothing when the clipboard refuses, and shows the problem", async () => {
    const { s, fake, act } = await started();
    fake.refuse("copy_failed");
    await act.copyPath();
    expect(act.notice.value).toBeNull();
    expect(s.problem.value?.reason).toBe("copy_failed");
  });

  it("takes the toast away after a while", async () => {
    const { act } = await started();
    vi.useFakeTimers();
    await act.copyPath();
    expect(act.notice.value).not.toBeNull();
    await vi.advanceTimersByTimeAsync(act.NOTICE_MS);
    expect(act.notice.value).toBeNull();
  });
});

describe("the context menu", () => {
  const at = { x: 10, y: 20 };

  it("selects the entry it is opened on when that entry is not selected", async () => {
    const { s, act } = await started();
    act.click(1, plain);
    act.openMenu(3, at);
    expect(s.selection.value.ranges).toEqual([{ from: 3, to: 3 }]);
    expect(act.menu.value).toEqual({ at, on: "entry" });
  });

  it("keeps the selection when opened on a selected entry, and puts the cursor there", async () => {
    const { s, act } = await started();
    act.click(1, plain);
    act.click(3, shift);
    act.openMenu(2, at);
    expect(s.selection.value.ranges).toEqual([{ from: 1, to: 3 }]);
    expect(s.selection.value.cursor).toBe(2);
  });

  it("clears the selection when opened on the empty part", async () => {
    const { s, act } = await started();
    act.click(1, plain);
    act.openMenu(-1, at);
    expect(size(s.selection.value)).toBe(0);
    expect(act.menu.value?.on).toBe("empty");
  });

  it("closes", async () => {
    const { act } = await started();
    act.openMenu(-1, at);
    act.closeMenu();
    expect(act.menu.value).toBeNull();
  });
});

describe("commands", () => {
  it("run what the key map names", async () => {
    const { s, act } = await started();
    await s.openDir(5);
    act.run("back");
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
    act.run("forward");
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(5));
    act.run("up");
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
    act.run("view.details");
    expect(s.view.value).toBe("details");
    act.run("view.grid");
    expect(s.view.value).toBe("grid");
  });
});
