// The look-alike groups' state (board 11) over a fake API: the order,
// Tighter and Looser with their toast, the group chosen and its files,
// Not alike and Take out as steps of undo, Tag all as one call, the tags on
// some, the state without the model, and lookalikes.changed.

import { describe, expect, it, vi } from "vitest";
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

  it("Take out takes one file out, never the file the group is named by", async () => {
    const { lk, api } = await started([group(10, 4, 0.9)]);
    expect(lk.canTakeOut(10)).toBe(false);
    expect(await lk.takeOut(10)).toBe(false);
    expect(api.takeOutOfGroup).not.toHaveBeenCalled();
    expect(await lk.takeOut(12)).toBe(true);
    expect(api.takeOutOfGroup).toHaveBeenCalledWith(10, 12);
    await vi.waitFor(() => expect(lk.files.value?.map((r) => r.id)).toEqual([10, 11, 13]));
  });

  it("Tag all puts an existing tag on every file in one call, by its name", async () => {
    const { lk, api, fake } = await started([group(10, 3, 0.9)]);
    const tagging = await import("./tagging");
    const known = await api.addNewTag([101], "rim light");
    await tagging.readVocabulary();
    api.addTag.mockClear();
    lk.tagText.value = ` ${known.name.toUpperCase()} `;
    expect(await lk.tagAll()).toBe(true);
    expect(api.addTag).toHaveBeenCalledTimes(1);
    expect(api.addTag).toHaveBeenCalledWith([10, 11, 12], known.id);
    expect(lk.tagText.value).toBe("");
    expect(fake.lookalikes.groups).toHaveLength(1);
  });

  it("Tag all makes a new tag for a new name, and does nothing without one", async () => {
    const { lk, api } = await started([group(10, 3, 0.9)]);
    expect(await lk.tagAll()).toBe(false);
    lk.tagText.value = "aemeath";
    expect(await lk.tagAll()).toBe(true);
    expect(api.addNewTag).toHaveBeenCalledWith([10, 11, 12], "aemeath");
  });

  it("counts the tags already on some files, the most common first", async () => {
    const { lk } = await started([group(10, 3, 0.9, [[5, 7], [7], []])]);
    expect(lk.tagsOnSome(lk.files.value ?? [])).toEqual([
      { tag: 7, count: 2 },
      { tag: 5, count: 1 },
    ]);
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
    expect(app.s.problem.value).toBeNull();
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
    expect(api.lookalikeGroups).toHaveBeenCalledWith(0, 1, "largest");
    expect(lk.groups.value).toHaveLength(2);
  });
});
