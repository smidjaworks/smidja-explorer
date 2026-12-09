// The Sequences tab's state (board 125) over a fake API: the suggestions a
// page at a time, the one chosen and the step under the keys, the answers
// through the film's calls and the next one shown after each, the find and
// the folder, and the sidebar's count.

import { describe, expect, it, vi } from "vitest";
import { fileRow } from "./test/fakeApi";
import { startedApp } from "./test/app";
import { sequenceOf } from "./test/fakeSequences";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** The app started with three suggestions (1: knight, 2: elf, 3: wolf) and a confirmed sequence, and the module. */
async function started() {
  const app = await startedApp();
  const data = app.fake.sequences;
  data.sequences = [
    sequenceOf(1, "knight", [250, 252, 255], fileRow, true),
    sequenceOf(2, "elf", [240, 241], fileRow, true),
    sequenceOf(3, "wolf", [230, 231, 232, 233], fileRow, true),
    sequenceOf(4, "mine", [220, 221], fileRow),
  ];
  data.folders = { 1: "C:\\lib\\Armor", 2: "C:\\lib\\Faces", 3: "C:\\lib\\Armor" };
  data.sure = { 2: "likely" };
  const sl = await import("./seqlist");
  await sl.load();
  return { ...app, sl };
}

describe("the list", () => {
  it("lists the suggestions with their folder and how sure, the first chosen, and the folders that have one", async () => {
    const { sl } = await started();
    expect(sl.groups.value?.map((g) => [g.sequence.name, g.folder, g.sure])).toEqual([
      ["knight", "C:\\lib\\Armor", "almost"],
      ["elf", "C:\\lib\\Faces", "likely"],
      ["wolf", "C:\\lib\\Armor", "almost"],
    ]);
    expect(sl.current()?.sequence.id).toBe(1);
    expect(sl.count.value).toBe(3);
    expect(sl.folders.value).toEqual([
      { path: "C:\\lib\\Armor", count: 2 },
      { path: "C:\\lib\\Faces", count: 1 },
    ]);
  });

  it("chooses with the keys between sequences and steps, the ends stopping them", async () => {
    const { sl } = await started();
    sl.stepSequence(-1);
    expect(sl.current()?.sequence.id).toBe(1);
    sl.stepSequence(1);
    expect(sl.current()?.sequence.id).toBe(2);
    sl.moveCursor(1);
    sl.moveCursor(1);
    const g = sl.current();
    expect(g && sl.cursorStep(g)).toBe(241);
    sl.choose(3);
    const w = sl.current();
    expect(w && sl.cursorStep(w)).toBe(230);
  });

  it("keeps one folder, and finds by the name or the folder", async () => {
    const { sl } = await started();
    await sl.setFolder("C:\\lib\\Armor");
    expect(sl.groups.value?.map((g) => g.sequence.name)).toEqual(["knight", "wolf"]);
    expect(sl.narrowed()).toBe(true);
    await sl.setFolder("");
    sl.list.find.value = "faces";
    await sl.relist();
    expect(sl.groups.value?.map((g) => g.sequence.name)).toEqual(["elf"]);
    expect(sl.count.value).toBe(3);
  });
});

describe("the answers", () => {
  it("confirms through the film's call and shows the next at its place", async () => {
    const { api, sl } = await started();
    sl.choose(2);
    expect(await sl.confirm()).toBe(true);
    expect(api.confirmSequence).toHaveBeenCalledWith(2);
    expect(sl.groups.value?.map((g) => g.sequence.id)).toEqual([1, 3]);
    expect(sl.current()?.sequence.id).toBe(3);
    expect(sl.count.value).toBe(2);
  });

  it("says Not a sequence through the film's call, the last one leaving the one before chosen", async () => {
    const { api, sl } = await started();
    sl.choose(3);
    await sl.reject();
    expect(api.notSequence).toHaveBeenCalledWith(3);
    expect(sl.current()?.sequence.id).toBe(2);
  });

  it("takes the step under the keys out, the keys moving to the next step", async () => {
    const { api, sl } = await started();
    sl.moveCursor(1);
    await sl.notStep();
    expect(api.notStep).toHaveBeenCalledWith(1, 252);
    const g = sl.current();
    expect(g?.sequence.steps.map((st) => st.row.id)).toEqual([250, 255]);
    expect(g && sl.cursorStep(g)).toBe(255);
  });

  it("takes a step out by its ×; with one step left the sequence goes and the next is shown", async () => {
    const { sl } = await started();
    sl.choose(2);
    await sl.notStep(240);
    expect(sl.groups.value?.map((g) => g.sequence.id)).toEqual([1, 3]);
    expect(sl.current()?.sequence.id).toBe(3);
  });
});

describe("the count", () => {
  it("is read on listening, and again a moment after sequences.changed", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      const { fake, sl } = await started();
      sl.listen(() => false);
      await vi.waitFor(() => expect(sl.count.value).toBe(3));
      fake.sequences.sequences = fake.sequences.sequences.filter((s) => s.id !== 1);
      fake.sequencesChanged([250]);
      await vi.advanceTimersByTimeAsync(sl.CHANGED_WAIT_MS);
      await vi.waitFor(() => expect(sl.count.value).toBe(2));
    } finally {
      vi.useRealTimers();
    }
  });
});

describe("a closed tab", () => {
  it("keeps its first page and the suggestions up to the one shown, so opened again it shows them at once", async () => {
    const { sl, fake } = await started();
    fake.sequences.sequences = Array.from({ length: 45 }, (_, i) =>
      sequenceOf(100 + i, `s${100 + i}`, [5000 + i * 2, 5001 + i * 2], fileRow, true),
    );
    await sl.load();
    await sl.more();
    await sl.more();
    expect(sl.groups.value).toHaveLength(45);
    const far = sl.groups.value?.[30]?.sequence.id ?? 0;
    sl.choose(far);
    sl.closed();
    expect(sl.groups.value).toHaveLength(31);
    const again = sl.open();
    expect(sl.groups.value).toHaveLength(31);
    expect(sl.current()?.sequence.id).toBe(far);
    await again;
    expect(sl.current()?.sequence.id).toBe(far);
    sl.choose(sl.groups.value?.[0]?.sequence.id ?? 0);
    sl.closed();
    void sl.open();
    expect(sl.groups.value).toHaveLength(sl.PAGE);
  });
});
