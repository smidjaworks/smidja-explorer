// The look-alike groups' state (board 11) over a fake API: the order,
// Tighter and Looser with their toast, the group chosen and its files,
// Not alike and Take out as steps of undo, Tag all with several tags as one
// call, the tags on some, why each file is here and the order of the files
// (board 64), the state without the model, and lookalikes.changed.

import { describe, expect, it, vi } from "vitest";
import type { LookalikeGroup, LookalikeMember } from "./api";
import type { FakeGroup } from "./test/fakeLookalikes";
import { dupRow } from "./test/fakeDuplicates";
import { rejection } from "./test/fakeApi";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** A group of n files from id, the first its medoid, alike as given; the files carry the tags given. */
function group(id: number, n: number, alike: number, tags: readonly number[][] = []): FakeGroup {
  const rows = Array.from({ length: n }, (_, i) => ({
    ...dupRow(id + i, `f${id + i}.png`),
    tags: [...(tags[i] ?? [])],
  }));
  return { id, alike, rows };
}

/** The app started with these groups, the look-alikes module listening, and their tab shown. */
async function started(groups: FakeGroup[]) {
  const app = await startedApp();
  app.fake.lookalikes.groups = groups;
  const lk = await import("./lookalikes");
  const notice = await import("./notice");
  const undo = await import("./undo");
  undo.listen();
  lk.listen();
  await lk.open();
  await vi.waitFor(() => expect(lk.files.value).not.toBeNull());
  return { ...app, lk, notice };
}

describe("the list", () => {
  it("lists the largest first, or the most alike first, with how many files in all", async () => {
    const { lk } = await started([group(10, 3, 0.95), group(20, 5, 0.86), group(30, 4, 0.9)]);
    expect(lk.groups.value?.map((g) => g.id)).toEqual([20, 30, 10]);
    expect(lk.total.value).toBe(3);
    expect(lk.filesInGroups.value).toBe(12);
    expect(lk.tau.value).toBe(0.85);
    await lk.setOrder("alike");
    expect(lk.groups.value?.map((g) => g.id)).toEqual([10, 30, 20]);
    expect(lk.current()?.id).toBe(10);
  });

  it("shows a group with two more of its files, and reads the files of the one chosen", async () => {
    const { lk } = await started([group(10, 4, 0.9), group(20, 3, 0.9)]);
    expect(lk.groups.value?.[0]?.others.map((r) => r.id)).toEqual([11, 12]);
    await lk.choose(20);
    expect(lk.files.value?.map((r) => r.id)).toEqual([20, 21, 22]);
  });

  it("reads 20 at a time", async () => {
    const many = Array.from({ length: 25 }, (_, i) => group(100 + i * 10, 3, 0.9));
    const { lk } = await started(many);
    expect(lk.groups.value).toHaveLength(20);
    await lk.more();
    expect(lk.groups.value).toHaveLength(25);
  });
});

describe("tighter and looser", () => {
  it("moves the likeness by 3 points and says what came of it", async () => {
    const { lk, notice } = await started([group(10, 3, 0.9)]);
    await lk.tighter();
    expect(lk.tau.value).toBe(0.88);
    expect(notice.notice.value).toEqual({ kind: "lookalikes", tighter: true, tau: 0.88, groups: 1, files: 3 });
    await lk.looser();
    await lk.looser();
    expect(lk.tau.value).toBe(0.82);
    expect(notice.notice.value).toMatchObject({ kind: "lookalikes", tighter: false });
  });
});

describe("the answers", () => {
  it("Not alike takes the group out as a step of undo, and the next group is shown", async () => {
    const { lk, notice } = await started([group(10, 5, 0.9), group(20, 3, 0.9)]);
    expect(await lk.notAlike()).toBe(true);
    expect(lk.groups.value?.map((g) => g.id)).toEqual([20]);
    expect(lk.current()?.id).toBe(20);
    await vi.waitFor(() =>
      expect(notice.notice.value).toMatchObject({ kind: "step", step: { action: "lookalike.not_alike", files: 5 } }),
    );
  });

  it("Take out takes the files picked out in one step, never the file the group is named by (board 112, D4)", async () => {
    const { lk, api, notice } = await started([group(10, 5, 0.9)]);
    const rows = (ids: readonly number[]) => (lk.files.value ?? []).filter((r) => ids.includes(r.id));
    expect(lk.canTakeOut(10)).toBe(false);
    expect(await lk.takeOut(rows([10, 12]))).toBe(false);
    expect(await lk.takeOut([])).toBe(false);
    expect(api.takeOutOfGroup).not.toHaveBeenCalled();
    expect(await lk.takeOut(rows([12, 13]))).toBe(true);
    expect(api.takeOutOfGroup).toHaveBeenCalledTimes(1);
    expect(api.takeOutOfGroup).toHaveBeenCalledWith(10, [12, 13]);
    await vi.waitFor(() => expect(lk.files.value?.map((r) => r.id)).toEqual([10, 11, 14]));
    await vi.waitFor(() =>
      expect(notice.notice.value).toMatchObject({ kind: "step", step: { action: "lookalike.take_out", files: 2 } }),
    );
  });

  it("Space picks the file under the cursor or lets it go, and the bar's Clear picks none (board 113, D2)", async () => {
    const { lk } = await started([group(10, 4, 0.9)]);
    const sel = await import("./selection");
    lk.moveTo(2);
    lk.toggleCursor();
    expect(lk.selectedFiles().map((r) => r.id)).toEqual([12]);
    lk.moveTo(3);
    lk.toggleCursor();
    expect(lk.selectedFiles().map((r) => r.id)).toEqual([12, 13]);
    lk.toggleCursor();
    expect(lk.selectedFiles().map((r) => r.id)).toEqual([12]);
    expect(lk.clearSelection()).toBe(true);
    expect(sel.size(lk.selection.value)).toBe(0);
    expect(lk.selection.value.cursor).toBe(3);
    expect(lk.clearSelection()).toBe(false);
  });

  it("Tag all puts every tag taken on every file in one call, a name a tag has being that tag", async () => {
    const { lk, api, fake } = await started([group(10, 3, 0.9)]);
    const tagging = await import("./tagging");
    const rim = await api.addNewTag([101], "rim light");
    const hands = await api.addNewTag([101], "hands");
    await tagging.readVocabulary();
    lk.take(` ${rim.name.toUpperCase()} `);
    lk.take(hands);
    lk.take(rim);
    expect(lk.taken.value.map(lk.takenName)).toEqual(["rim light", "hands"]);
    expect(await lk.tagAll()).toBe(true);
    expect(api.addTags).toHaveBeenCalledTimes(1);
    expect(api.addTags).toHaveBeenCalledWith([10, 11, 12], [rim.id, hands.id]);
    expect(lk.taken.value).toEqual([]);
    expect(fake.lookalikes.groups).toHaveLength(1);
  });

  it("Tag all makes a tag of a new name first, and does nothing with no tag taken", async () => {
    const { lk, api } = await started([group(10, 3, 0.9)]);
    expect(await lk.tagAll()).toBe(false);
    lk.take("aemeath");
    lk.take("artist:someone");
    expect(await lk.tagAll()).toBe(true);
    expect(api.createTag).toHaveBeenCalledWith("general", "aemeath");
    expect(api.createTag).toHaveBeenCalledWith("general", "artist:someone");
    expect(api.addTags).toHaveBeenCalledWith([10, 11, 12], expect.arrayContaining([expect.any(Number)]));
  });

  it("takes a chip out by its place, or the last one", async () => {
    const { lk } = await started([group(10, 3, 0.9)]);
    ["a", "b", "c"].forEach(lk.take);
    lk.untake(0);
    expect(lk.taken.value).toEqual(["b", "c"]);
    lk.untake();
    expect(lk.taken.value).toEqual(["b"]);
    await lk.choose(10);
    expect(lk.taken.value).toEqual([]);
  });

  it("counts the tags already on some files, the most common first", async () => {
    const { lk } = await started([group(10, 3, 0.9, [[5, 7], [7], []])]);
    expect(lk.tagsOnSome(lk.files.value ?? [])).toEqual([
      { tag: 7, count: 2 },
      { tag: 5, count: 1 },
    ]);
  });
});

describe("copies of one picture (board 64, round C)", () => {
  it("shows the copy kept as one tile for the others, while Tag all takes every copy", async () => {
    const copies = { ...group(10, 4, 0.9), copies: { 11: [13] } };
    const { lk, api } = await started([copies]);
    expect(lk.files.value?.map((f) => f.id)).toEqual([10, 11, 12]);
    expect(lk.everyFile.value?.map((f) => f.id).sort()).toEqual([10, 11, 12, 13]);
    const shown = lk.memberOf(11);
    if (!shown) throw new Error("no member");
    expect(lk.copiesOf(shown).map((f) => f.id)).toEqual([11, 13]);
    expect(lk.memberOf(13)?.copyOf).toBe(11);
    lk.take("aemeath");
    expect(await lk.tagAll()).toBe(true);
    expect(api.addTags).toHaveBeenCalledWith(expect.arrayContaining([10, 11, 12, 13]), expect.any(Array));
  });
});

describe("the selection in the group", () => {
  it("selects all, and stretches with Shift", async () => {
    const { lk } = await started([group(10, 4, 0.9)]);
    lk.selectAll();
    expect(lk.selectedFiles()).toHaveLength(4);
    lk.click(1, { ctrlKey: false, shiftKey: false });
    lk.moveTo(3, true);
    expect(lk.selectedFiles().map((r) => r.id)).toEqual([11, 12, 13]);
    lk.openMenu(0, { x: 1, y: 2 });
    expect(lk.selectedFiles().map((r) => r.id)).toEqual([10]);
  });
});

describe("without the model, and after a change", () => {
  it("shows no groups and counts none without the model, with no problem", async () => {
    const app = await startedApp();
    app.fake.lookalikes.groupsFail = rejection("unavailable", "no_embedder");
    const lk = await import("./lookalikes");
    await lk.open();
    expect(lk.groups.value).toEqual([]);
    expect(lk.failed.value).toBe("no_embedder");
    expect(lk.count.value).toBe(0);
    expect(app.problem.problem.value).toBeNull();
  });

  it("reads the list again on lookalikes.changed while shown, and only counts while hidden", async () => {
    const { lk, fake, api } = await started([group(10, 3, 0.9)]);
    fake.lookalikes.groups = [group(10, 3, 0.9), group(20, 3, 0.9)];
    fake.lookalikesChanged();
    await vi.waitFor(() => expect(lk.groups.value).toHaveLength(2));
    lk.hide();
    fake.lookalikes.groups = [];
    api.lookalikeGroups.mockClear();
    fake.lookalikesChanged();
    await vi.waitFor(() => expect(lk.count.value).toBe(0));
    expect(api.lookalikeGroups).toHaveBeenCalledWith("largest", 0, 1);
    expect(lk.groups.value).toHaveLength(2);
  });
});

describe("why each file is here (board 64)", () => {
  const member = (
    id: number,
    similarity: number,
    reason: LookalikeMember["reason"],
    mutual = true,
  ): LookalikeMember => ({
    file: dupRow(id, `f${id}.png`),
    similarity,
    mutual,
    reason,
    copies: [],
    copyOf: 0,
    layout: -1,
  });

  it("words the reason: named, close with the mutual flag, through without it, split", async () => {
    const lk = await import("./lookalikes");
    expect(lk.whyOf(member(1, 1, "named"))).toBe("named");
    expect(lk.whyOf(member(2, 0.9, "mutual"))).toBe("close");
    expect(lk.whyOf(member(3, 0.8, "mutual", false))).toBe("through");
    expect(lk.whyOf(member(4, 0.9, "split", false))).toBe("split");
  });

  it("orders most alike first with the named file leading, or least alike first with it last", async () => {
    const lk = await import("./lookalikes");
    const list = [member(3, 0.8, "mutual"), member(1, 1, "named"), member(4, 0.95, "mutual"), member(2, 0.8, "mutual")];
    expect(lk.inOrder(list, "most").map((m) => m.file.id)).toEqual([1, 4, 2, 3]);
    expect(lk.inOrder(list, "least").map((m) => m.file.id)).toEqual([2, 3, 4, 1]);
  });

  it("finds the lowest and highest likeness without the named file, and tells a split group", async () => {
    const lk = await import("./lookalikes");
    expect(lk.spread([member(1, 1, "named"), member(2, 0.86, "mutual"), member(3, 0.97, "mutual")])).toEqual({
      low: 0.86,
      high: 0.97,
    });
    expect(lk.spread([member(1, 1, "named")])).toBeNull();
    const g = (tau: number): LookalikeGroup => ({
      id: 1,
      size: 3,
      alike: 0.9,
      show: dupRow(1, "f1.png"),
      others: [],
      model: "m",
      modelName: "M",
      tau,
    });
    expect(lk.isSplit(g(0.88), 0.85)).toBe(true);
    expect(lk.isSplit(g(0.85), 0.85)).toBe(false);
    expect(lk.isSplit(g(0.853), 0.85)).toBe(false);
  });

  it("reads each file's likeness and reason with the group, and orders them as chosen", async () => {
    const g = group(10, 4, 0.9);
    g.why = {
      11: { similarity: 0.8, mutual: false, reason: "mutual" },
      12: { similarity: 0.97, mutual: true, reason: "mutual" },
      13: { similarity: 0.9, mutual: true, reason: "mutual" },
    };
    const { lk, api } = await started([g]);
    expect(api.lookalikeGroupMembers).toHaveBeenCalledWith(10);
    expect(lk.files.value?.map((r) => r.id)).toEqual([10, 12, 13, 11]);
    expect(lk.memberOf(11)?.mutual).toBe(false);
    lk.selectAll();
    lk.setFileOrder("least");
    expect(lk.files.value?.map((r) => r.id)).toEqual([11, 13, 12, 10]);
    expect(lk.members.value?.map((m) => m.file.id)).toEqual([11, 13, 12, 10]);
    expect(lk.selectedFiles()).toEqual([]);
  });

  it("opens Why it is here only for a file of the group, and a new group closes it", async () => {
    const { lk } = await started([group(10, 3, 0.9), group(20, 3, 0.9)]);
    lk.openWhy(99, { x: 0, y: 0 });
    expect(lk.why.value).toBeNull();
    lk.openWhy(11, { x: 5, y: 6 });
    expect(lk.why.value).toEqual({ file: 11, at: { x: 5, y: 6 } });
    await lk.choose(20);
    expect(lk.why.value).toBeNull();
  });
});

describe("a closed tab", () => {
  it("keeps its first page and the groups up to the one shown with its files, so opened again it shows them at once", async () => {
    const { lk } = await started(Array.from({ length: 45 }, (_, i) => group(1000 + i * 10, 2, 0.9)));
    await lk.more();
    await lk.more();
    const far = lk.groups.value?.[25]?.id ?? 0;
    await lk.choose(far);
    lk.closed();
    expect(lk.groups.value).toHaveLength(26);
    const files = lk.files.value;
    const again = lk.open();
    expect(lk.groups.value).toHaveLength(26);
    expect(lk.current()?.id).toBe(far);
    expect(lk.files.value).toBe(files);
    await again;
    expect(lk.current()?.id).toBe(far);
    await lk.choose(lk.groups.value?.[0]?.id ?? 0);
    lk.closed();
    void lk.open();
    expect(lk.groups.value).toHaveLength(lk.PAGE);
  });
});
