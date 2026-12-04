// Sequences (board 117) over a fake API, in the viewer of Art (the files
// 260 down to 201): the sequence of the file shown, Up and Down through its
// steps, the answers and the changes as steps of undo, sequences.changed,
// Make a sequence from the picked files, and the tile's mark.

import { describe, expect, it, vi } from "vitest";
import type { SequenceMark } from "./api";
import { fileRow } from "./test/fakeApi";
import { freshApi } from "./test/app";
import { sequenceOf } from "./test/fakeSequences";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** Art open, with a suggested sequence of 250, 252 and 255, and the viewer on 252. */
async function started() {
  const { api, fake } = await freshApi();
  fake.sequences.sequences = [sequenceOf(1, "knight", [250, 252, 255], fileRow, true)];
  const s = await import("./state");
  const v = await import("./viewer");
  const seq = await import("./sequences");
  const undo = await import("./undo");
  const notice = await import("./notice");
  undo.listen();
  seq.listen();
  await s.openDir(5);
  v.open(252);
  await vi.waitFor(() => expect(seq.shown.value?.name).toBe("knight"));
  return { api, fake, s, v, seq, notice };
}

describe("the sequence of the file shown", () => {
  it("is read for the file the viewer shows, and forgotten for one in none", async () => {
    const { v, seq } = await started();
    expect(seq.shown.value?.steps.map((st) => st.row.id)).toEqual([250, 252, 255]);
    v.open(240);
    await vi.waitFor(() => expect(seq.shown.value).toBeNull());
  });

  it("goes through its steps with Up and Down, and stops at its ends", async () => {
    const { v } = await started();
    v.run("stepDown");
    expect(v.file()).toBe(255);
    v.run("stepDown");
    expect(v.file()).toBe(255);
    v.run("stepUp");
    v.run("stepUp");
    expect(v.file()).toBe(250);
  });
});

describe("the answers", () => {
  it("confirms it as one step of undo, whose toast says so", async () => {
    const { api, seq, notice } = await started();
    await seq.confirm();
    expect(api.confirmSequence).toHaveBeenCalledWith(1);
    await vi.waitFor(() => expect(seq.shown.value?.state).toBe("confirmed"));
    await vi.waitFor(() =>
      expect(notice.notice.value).toMatchObject({ kind: "step", step: { action: "sequence.confirm" } }),
    );
  });

  it("takes it away with Not a sequence", async () => {
    const { api, seq } = await started();
    await seq.notSequence();
    expect(api.notSequence).toHaveBeenCalledWith(1);
    await vi.waitFor(() => expect(seq.shown.value).toBeNull());
  });

  it("moves a step, gives it a role, and takes one out", async () => {
    const { api, seq } = await started();
    expect(await seq.moveBy(250, -1)).toBe(false);
    await seq.moveBy(250, 1);
    expect(api.moveStep).toHaveBeenCalledWith(1, 250, 1);
    await seq.setRole(255, "final");
    await vi.waitFor(() =>
      expect(seq.shown.value?.steps.map((st) => [st.row.id, st.role])).toEqual([
        [252, ""],
        [250, ""],
        [255, "final"],
      ]),
    );
    await seq.notStep(250);
    expect(api.notStep).toHaveBeenCalledWith(1, 250);
    await vi.waitFor(() => expect(seq.shown.value?.steps).toHaveLength(2));
  });

  it("shows the window's problem when Go refuses", async () => {
    const { fake, s, seq } = await started();
    fake.sequences.sequences = [];
    expect(await seq.confirm()).toBe(false);
    expect(s.problem.value).not.toBeNull();
  });
});

describe("making one by hand", () => {
  it("makes a sequence of two or more picked files, in their order", async () => {
    const { api, seq } = await started();
    expect(await seq.make([240])).toBe(false);
    expect(await seq.make([241, 240])).toBe(true);
    expect(api.makeSequence).toHaveBeenCalledWith([241, 240]);
  });
});

describe("the tile's mark", () => {
  const mark = (state: string): SequenceMark => ({
    id: 1,
    name: "knight",
    step: 2,
    steps: 3,
    role: "",
    state,
    offered: false,
  });

  it("is a confirmed sequence's always, a suggested one's only while the switch is on", async () => {
    const { seq } = await started();
    expect(seq.tileMark(mark("confirmed"), false)?.step).toBe(2);
    expect(seq.tileMark(mark("suggested"), false)).toBeNull();
    expect(seq.tileMark(mark("suggested"), true)?.step).toBe(2);
    expect(seq.tileMark(null, true)).toBeNull();
  });
});
