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
  const problem = await import("./problem");
  return { api, fake, s, v, seq, notice, problem };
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
    const { fake, seq, problem } = await started();
    fake.sequences.sequences = [];
    expect(await seq.confirm()).toBe(false);
    expect(problem.problem.value?.reason).toBe("sequence_unknown");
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

describe("the film (board 124)", () => {
  it("walks the sequence alone, Left and Right through its steps, and says so in the counter", async () => {
    const { v, seq } = await started();
    await v.openFilm(1);
    expect(v.filming()).toBe(true);
    expect(v.ids()).toEqual([250, 252, 255]);
    expect(v.file()).toBe(250);
    expect(v.list.value.name).toBe("knight");
    v.run("next");
    expect(v.file()).toBe(252);
    v.close();
    expect(seq.film.value).toBeNull();
    expect(v.filming()).toBe(false);
  });

  it("shows the next step when one is taken out, and closes when it is not a sequence", async () => {
    const { api, v, seq } = await started();
    await v.openFilm(1, 252);
    await seq.notStepOf(1, 252);
    expect(api.notStep).toHaveBeenCalledWith(1, 252);
    await vi.waitFor(() => expect(v.ids()).toEqual([250, 255]));
    expect(v.file()).toBe(255);
    await seq.notSequenceOf(1);
    await vi.waitFor(() => expect(v.isOpen()).toBe(false));
  });

  it("adds the pictures picked, in the order picked", async () => {
    const { api, fake, v, seq } = await started();
    fake.sequences.pickable = [240, 241, 252];
    await v.openFilm(1);
    seq.askPick(1, "knight");
    await vi.waitFor(() => expect(seq.picking.value?.rows?.map((r) => r.id)).toEqual([240, 241]));
    seq.togglePick(241);
    seq.togglePick(240);
    seq.togglePick(241);
    seq.togglePick(241);
    expect(seq.picking.value?.picked).toEqual([240, 241]);
    await seq.confirmPick();
    expect(api.addToSequence).toHaveBeenCalledWith(1, [240, 241]);
    expect(seq.picking.value).toBeNull();
    await vi.waitFor(() => expect(v.ids()).toEqual([250, 252, 255, 240, 241]));
  });

  it("opens on a step the viewer's list leaves out", async () => {
    const { fake, s, v, seq } = await started();
    fake.sequences.sequences = [sequenceOf(2, "far", [252, 9001], fileRow, true)];
    seq.changed([252], false);
    await vi.waitFor(() => expect(seq.shown.value?.name).toBe("far"));
    expect(s.ids.value).not.toContain(9001);
    v.run("stepDown");
    await vi.waitFor(() => expect(v.file()).toBe(9001));
    expect(v.filming()).toBe(true);
  });
});

describe("Up and Down", () => {
  it("are left to the panel for a picture in no sequence", async () => {
    const { v, seq } = await started();
    const up = { key: "ArrowUp", ctrlKey: false, shiftKey: false, altKey: false, metaKey: false };
    expect(v.commandFor(up)).toBe("stepUp");
    v.open(240);
    await vi.waitFor(() => expect(seq.shown.value).toBeNull());
    expect(v.commandFor(up)).toBeUndefined();
  });
});

describe("what the rules learned", () => {
  it("is read, and read again after a change", async () => {
    const { api } = await freshApi();
    const seq = await import("./sequences");
    seq.readLearning();
    await vi.waitFor(() => expect(seq.learning.value).not.toBeNull());
    expect(seq.learning.value?.use).toBe(true);
    seq.setLearned(false);
    await vi.waitFor(() => expect(seq.learning.value?.use).toBe(false));
    expect(api.setSequenceLearning).toHaveBeenCalledWith(false);
  });
});

describe("the questions filled by a later answer", () => {
  it("stay open when what an earlier one read fails late", async () => {
    const { api } = await freshApi();
    const seq = await import("./sequences");
    const { problem } = await import("./problem");
    let fail: (err: unknown) => void = () => undefined;
    const never = (): Promise<never> => new Promise((_resolve, reject) => (fail = reject));
    api.pickableFor.mockImplementationOnce(never);
    seq.askPick(1, "knight");
    seq.cancelPick();
    seq.askPick(2, "castle");
    fail(new Error("too late"));
    await vi.waitFor(() => expect(seq.picking.value?.rows).not.toBeNull());
    expect(seq.picking.value?.id).toBe(2);
    api.sequencesInFolder.mockImplementationOnce(never);
    seq.askAdd([101]);
    seq.cancelAdd();
    seq.askAdd([102]);
    fail(new Error("too late"));
    await vi.waitFor(() => expect(seq.adding.value?.list).not.toBeNull());
    expect(seq.adding.value?.files).toEqual([102]);
    expect(problem.value).toBeNull();
  });
});
