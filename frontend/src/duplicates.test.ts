// The duplicates' state (board 12) over a fake API: the pages of groups, the
// copy kept and those that go, a chain whose far copy stays, the answers,
// the move with its toast or its results, and when the sidebar counts.

import { describe, expect, it, vi } from "vitest";
import type { DuplicateGroup } from "./api";
import { dupCopy, dupGroup, dupRow } from "./test/fakeDuplicates";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** Two exact copies of one file. */
const exact = (base: number): DuplicateGroup =>
  dupGroup(true, [dupCopy(dupRow(base, `same-${base}.png`)), dupCopy(dupRow(base + 1, `same-${base + 1}.png`))]);

/** A chain of near copies: 11 like 12, 12 like 13; 11 is kept, 13 is no pair of it. */
const chain = (): DuplicateGroup =>
  dupGroup(false, [
    dupCopy(dupRow(11, "a.jpg", 3000), { pairs: [12], note: "mine", siteName: "Pixiv" }),
    dupCopy(dupRow(12, "b.jpg", 2000), { pairs: [11, 13], note: "pose", siteName: "Pixiv" }),
    dupCopy(dupRow(13, "c.jpg", 1000), { pairs: [12], siteName: "Danbooru" }),
  ]);

/** The app started with these groups, deleting switched on or not, and the duplicates module. */
async function started(groups: DuplicateGroup[], allow = true) {
  const app = await startedApp();
  app.fake.duplicates.groups = groups;
  const set = await import("./settings");
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  if (allow) await set.setAllowDelete(true);
  const dupes = await import("./duplicates");
  const notice = await import("./notice");
  return { ...app, dupes, notice };
}

describe("the list", () => {
  it("reads a page of 20, then 20 more, and keeps the group shown when it is read again", async () => {
    const many = Array.from({ length: 45 }, (_, i) => exact(100 + i * 2));
    const { dupes } = await started(many);
    await dupes.lookAgain();
    expect(dupes.groups.value).toHaveLength(20);
    expect(dupes.total.value).toBe(45);
    expect(dupes.count.value).toBe(45);
    await dupes.more();
    await dupes.more();
    expect(dupes.groups.value).toHaveLength(45);
    dupes.choose(130);
    await dupes.load();
    expect(dupes.groups.value).toHaveLength(45);
    expect(dupes.current()?.copies[0]?.id).toBe(130);
  });

  it("shows nothing while it looks", async () => {
    const { dupes } = await started([exact(1)]);
    const looking = dupes.lookAgain();
    expect(dupes.groups.value).toBeNull();
    await looking;
    expect(dupes.groups.value).toHaveLength(1);
  });
});

describe("the copy kept", () => {
  it("is the one suggested until the owner keeps another; only its pairs go", async () => {
    const { dupes } = await started([chain()]);
    await dupes.load();
    const g = dupes.current();
    if (!g) throw new Error("no group");
    expect(dupes.keptOf(g)).toBe(11);
    expect(dupes.yourChoice(g)).toBe(false);
    expect(dupes.goes(g).map((c) => c.id)).toEqual([12]);
    dupes.keepInstead(12);
    expect(dupes.yourChoice(g)).toBe(true);
    expect(dupes.goes(g).map((c) => c.id)).toEqual([11, 13]);
    dupes.choose(dupes.keyOf(g));
    expect(dupes.keptOf(g)).toBe(11);
  });

  it("gets the tags it lacks, the others' notes after its own, and their sites", async () => {
    const { dupes } = await started([chain()]);
    await dupes.load();
    const g = dupes.current();
    if (!g) throw new Error("no group");
    const withTags: DuplicateGroup = {
      ...g,
      copies: g.copies.map((c) => ({ ...c, row: { ...c.row, tags: c.id === 11 ? [1] : [1, 2] } })),
    };
    dupes.keepInstead(12);
    expect(dupes.gains(withTags)).toEqual({ tags: [], notes: ["mine"], sites: ["Pixiv", "Danbooru"], ownNote: true });
    dupes.keepInstead(11);
    expect(dupes.gains(withTags)).toEqual({ tags: [2], notes: ["pose"], sites: ["Pixiv"], ownNote: true });
  });
});

describe("the answers", () => {
  it("keep all takes the group out and reads the list again", async () => {
    const { api, dupes } = await started([exact(1), chain()]);
    await dupes.load();
    expect(await dupes.keepAll()).toBe(true);
    expect(api.keepAllDuplicates).toHaveBeenCalledWith([1, 2]);
    expect(dupes.groups.value?.map(dupes.keyOf)).toEqual([11]);
    expect(dupes.count.value).toBe(1);
  });

  it("not a duplicate takes one copy out, never on the same file nor the copy marked to keep", async () => {
    const { api, dupes } = await started([exact(1), chain()]);
    await dupes.load();
    expect(await dupes.notDuplicate(2)).toBe(false);
    dupes.choose(11);
    expect(await dupes.notDuplicate(11)).toBe(false);
    expect(await dupes.notDuplicate(13)).toBe(true);
    expect(api.notADuplicate).toHaveBeenCalledWith(13);
    expect(dupes.current()?.copies.map((c) => c.id)).toEqual([11, 12]);
  });

  it("keep on a copy keeps it, and pressed again takes it back", async () => {
    const { api, dupes } = await started([chain()]);
    await dupes.load();
    expect(await dupes.keep(11)).toBe(false);
    expect(await dupes.keep(12)).toBe(true);
    expect(api.keepCopy).toHaveBeenCalledWith(12);
    expect(dupes.current()?.copies.find((c) => c.id === 12)?.kept).toBe(true);
    expect(await dupes.keep(12)).toBe(true);
    expect(api.unkeepCopy).toHaveBeenCalledWith(12);
  });

  it("the arrow keys choose a copy and another group", async () => {
    const { dupes } = await started([exact(1), chain()]);
    await dupes.load();
    dupes.moveCursor(1);
    expect(dupes.cursor.value).toBe(2);
    dupes.stepGroup(1);
    expect(dupes.current()?.keep).toBe(11);
    expect(dupes.cursor.value).toBe(0);
  });
});

/** Four near copies, each a pair of every other; 21 is marked to keep, 23 was kept before. */
const four = (): DuplicateGroup =>
  dupGroup(false, [
    dupCopy(dupRow(21, "a.jpg", 4000)),
    dupCopy(dupRow(22, "b.jpg", 3000)),
    dupCopy(dupRow(23, "c.jpg", 2000), { kept: true }),
    dupCopy(dupRow(24, "d.jpg", 1000)),
  ]);

describe("several copies picked (board 107)", () => {
  it("picks as the browse grid: a click alone, Ctrl joins, Shift runs from the last click, the keys, Ctrl+A, Escape", async () => {
    const { dupes } = await started([four()]);
    await dupes.load();
    const g = (): DuplicateGroup => dupes.current() ?? four();
    const ids = (): number[] => dupes.pickedCopies(g()).map((c) => c.id);
    dupes.clickCopy(22, { ctrlKey: false, shiftKey: false });
    dupes.clickCopy(24, { ctrlKey: false, shiftKey: true });
    expect(ids()).toEqual([22, 23, 24]);
    dupes.clickCopy(23, { ctrlKey: true, shiftKey: false });
    expect(ids()).toEqual([22, 24]);
    dupes.stepCopy(-1, "keys");
    expect(dupes.cursor.value).toBe(22);
    expect(ids()).toEqual([22, 24]);
    dupes.stepCopy(-1, "pick");
    expect(ids()).toEqual([21]);
    dupes.stepCopy(2, "stretch");
    expect(ids()).toEqual([21, 22, 23]);
    dupes.pickAll();
    expect(ids()).toEqual([21, 22, 23, 24]);
    expect(dupes.clearPicks()).toBe(true);
    expect(dupes.clearPicks()).toBe(false);
    expect(dupes.cursor.value).toBe(23);
  });

  it("greys each answer with its reason: the marked copy picked, every copy, deleting off, nothing else to go", async () => {
    const { dupes } = await started([four()]);
    await dupes.load();
    const g = dupes.current() ?? four();
    const by = (...want: number[]) => g.copies.filter((c) => want.includes(c.id));
    expect(dupes.pickedAnswers(g, by(22, 24))).toEqual({ keep: "", only: "", bin: "", notDuplicates: "" });
    expect(dupes.pickedAnswers(g, by(21, 22))).toMatchObject({ bin: "marked", notDuplicates: "marked" });
    expect(dupes.pickedAnswers(g, by(21, 22, 23, 24))).toMatchObject({ keep: "", only: "every", bin: "every" });
    expect(dupes.pickedAnswers(g, by(21, 23)).keep).toBe("kept");
    expect(dupes.pickedAnswers(g, by(21, 22, 24)).only).toBe("noneGo");
    expect(dupes.onlyMark(g, by(22, 24))).toBe(22);
    expect(dupes.onlyGoes(g, by(22, 24)).map((c) => c.id)).toEqual([21]);
  });

  it("keeps the picked in one call, and nothing stays picked after", async () => {
    const { api, dupes } = await started([four()]);
    await dupes.load();
    dupes.clickCopy(22, { ctrlKey: false, shiftKey: false });
    dupes.clickCopy(24, { ctrlKey: true, shiftKey: false });
    expect(await dupes.keepPicked()).toBe(true);
    expect(api.keepCopies).toHaveBeenCalledWith([22, 24]);
    expect(dupes.pickedCopies(dupes.current() ?? four())).toEqual([]);
  });

  it("asks before the picked go to the bin, then moves them beside the marked copy", async () => {
    const { api, dupes } = await started([four()]);
    await dupes.load();
    dupes.clickCopy(22, { ctrlKey: false, shiftKey: false });
    dupes.clickCopy(24, { ctrlKey: true, shiftKey: false });
    dupes.binPicked();
    expect(dupes.askingPicked.value).toBe("bin");
    await dupes.confirmPicked();
    expect(api.removeDuplicates).toHaveBeenCalledWith(21, [22, 24]);
    expect(dupes.current()?.copies.map((c) => c.id)).toEqual([21, 23]);
  });

  it("keeps only the picked: the mark goes to the first picked, the copy kept before stays", async () => {
    const { api, dupes } = await started([four()]);
    await dupes.load();
    dupes.clickCopy(22, { ctrlKey: false, shiftKey: false });
    dupes.clickCopy(24, { ctrlKey: true, shiftKey: false });
    dupes.keepOnlyPicked();
    expect(dupes.askingPicked.value).toBe("only");
    await dupes.confirmPicked();
    expect(api.keepOnlyCopies).toHaveBeenCalledWith(22, [22, 24]);
    expect(dupes.current()?.copies.map((c) => c.id)).toEqual([22, 23, 24]);
  });

  it("is dropped when another group is chosen", async () => {
    const { dupes } = await started([four(), exact(1)]);
    await dupes.load();
    dupes.pickAll();
    dupes.choose(1);
    expect(dupes.picks.value.ranges).toEqual([]);
  });
});

describe("one copy to the bin", () => {
  it("is asked first, then the copy stays greyed until the group is left", async () => {
    const four = dupGroup(
      true,
      [1, 2, 3].map((id) => dupCopy(dupRow(id, `f${id}.png`))),
    );
    const { api, dupes } = await started([four, exact(10)]);
    await dupes.load();
    dupes.askBin(1);
    expect(dupes.binning.value).toBe(0);
    dupes.askBin(2);
    expect(dupes.binning.value).toBe(2);
    await dupes.confirmBin();
    expect(api.removeDuplicates).toHaveBeenCalledWith(1, [2]);
    const g = dupes.current();
    expect(g?.copies.map((c) => c.id)).toEqual([1, 3]);
    expect(g ? dupes.cards(g).map((c) => c.id) : []).toEqual([1, 3, 2]);
    expect(dupes.isBinned(2)).toBe(true);
    dupes.choose(10);
    expect(dupes.binned.value).toEqual([]);
  });

  it("is not offered while deleting is off", async () => {
    const { dupes } = await started([exact(1)], false);
    await dupes.load();
    dupes.askBin(2);
    expect(dupes.binning.value).toBe(0);
  });
});

describe("the query", () => {
  it("reads only the kind chosen, and keeps it as the list's filter", async () => {
    const { api, dupes } = await started([exact(1), chain()]);
    await dupes.load();
    await dupes.setFilter("kind", "near");
    expect(dupes.groups.value?.map(dupes.keyOf)).toEqual([11]);
    expect(dupes.count.value).toBe(2);
    expect(api.saveList).toHaveBeenCalledWith("duplicates", {
      sort: "",
      desc: false,
      filters: { kind: "near", folder: "" },
    });
  });
});

describe("moving the others", () => {
  it("is asked only while deleting is on", async () => {
    const { dupes } = await started([exact(1)], false);
    await dupes.load();
    dupes.ask();
    expect(dupes.asking.value).toBe(false);
  });

  it("sends the pairs of the copy kept, and leaves the toast to the step when all went well", async () => {
    const { api, dupes } = await started([chain(), exact(1)]);
    await dupes.load();
    dupes.choose(11);
    dupes.ask();
    expect(dupes.asking.value).toBe(true);
    await dupes.confirm();
    expect(api.removeDuplicates).toHaveBeenCalledWith(11, [12]);
    expect(dupes.results.value).toBeNull();
    expect(dupes.asking.value).toBe(false);
  });

  it("shows the result of each copy when one was not moved", async () => {
    const three = dupGroup(
      true,
      [1, 2, 3].map((id) => dupCopy(dupRow(id, `f${id}.png`))),
    );
    const { dupes, fake, notice } = await started([three]);
    fake.duplicates.refusals.set(3, "changed_on_disk");
    await dupes.load();
    dupes.ask();
    await dupes.confirm();
    expect(dupes.results.value).toEqual([
      { id: 2, name: "f2.png", recycled: true, reason: "" },
      { id: 3, name: "f3.png", recycled: false, reason: "changed_on_disk" },
    ]);
    expect(notice.notice.value).toBeNull();
    expect(dupes.current()?.copies.map((c) => c.id)).toEqual([1, 3]);
    dupes.choose(1);
    expect(dupes.results.value).toBeNull();
  });
});

describe("a question while the list is read again", () => {
  it("goes with the group it was about, so a yes never moves another group's files", async () => {
    const { api, dupes, fake } = await started([exact(1), chain()]);
    await dupes.load();
    dupes.ask();
    expect(dupes.asking.value).toBe(true);
    fake.duplicates.groups = [chain()];
    await dupes.load();
    expect(dupes.current()?.copies[0]?.id).toBe(11);
    expect(dupes.asking.value).toBe(false);
    await dupes.confirm();
    expect(api.removeDuplicates).not.toHaveBeenCalled();
  });

  it("goes when the group has other copies, and stays when it is as it was", async () => {
    const three = (ids: number[]): DuplicateGroup =>
      dupGroup(
        true,
        ids.map((id) => dupCopy(dupRow(id, `f${id}.png`))),
      );
    const { dupes, fake } = await started([three([1, 2, 3])]);
    await dupes.load();
    dupes.ask();
    await dupes.load();
    expect(dupes.asking.value).toBe(true);
    dupes.clickCopy(1, { ctrlKey: false, shiftKey: false });
    dupes.keepOnlyPicked();
    expect(dupes.askingPicked.value).toBe("only");
    fake.duplicates.groups = [three([1, 2])];
    await dupes.load();
    expect(dupes.asking.value).toBe(false);
    expect(dupes.askingPicked.value).toBe("");
  });

  it("lets the results of the move before go once the others are moved again", async () => {
    const { dupes, fake } = await started([exact(1), chain()]);
    fake.duplicates.refusals.set(2, "changed_on_disk");
    await dupes.load();
    dupes.ask();
    await dupes.confirm();
    expect(dupes.results.value).toHaveLength(1);
    fake.duplicates.refusals.clear();
    dupes.ask();
    await dupes.confirm();
    expect(dupes.results.value).toBeNull();
    expect(dupes.current()?.copies[0]?.id).toBe(11);
  });
});

describe("the count for the sidebar", () => {
  it("is read at the start, after the walks end and once a minute while thumbnails come", async () => {
    const { api, dupes, fake } = await started([exact(1)]);
    vi.useFakeTimers();
    dupes.listen(() => true);
    (await import("./liveevents")).listenToTopics();
    await vi.waitFor(() => expect(dupes.count.value).toBe(1));
    api.duplicateCount.mockClear();
    fake.duplicates.groups = [];
    fake.scan({ rev: 1, path: "C:\\lib", state: "watching", folders: 1, files: 2 });
    fake.scan({ rev: 2, path: "C:\\lib2", state: "watching", folders: 1, files: 2 });
    expect(api.duplicateCount).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(dupes.SCAN_WAIT_MS);
    expect(api.duplicateCount).toHaveBeenCalledTimes(1);
    expect(dupes.count.value).toBe(0);
    fake.thumbsReady([5]);
    fake.thumbsReady([6]);
    await vi.advanceTimersByTimeAsync(dupes.THUMBS_EVERY_MS);
    expect(api.duplicateCount).toHaveBeenCalledTimes(2);
  });
});

describe("a closed tab", () => {
  it("keeps its first page and the groups up to the one shown, so opened again it shows them at once", async () => {
    const many = Array.from({ length: 45 }, (_, i) => exact(100 + i * 2));
    const { dupes } = await started(many);
    await dupes.lookAgain();
    await dupes.more();
    await dupes.more();
    dupes.choose(150); // the group at place 25
    dupes.closed();
    expect(dupes.groups.value).toHaveLength(26);
    const again = dupes.lookAgain();
    expect(dupes.groups.value).toHaveLength(26);
    expect(dupes.current()?.copies[0]?.id).toBe(150);
    await again;
    expect(dupes.groups.value).toHaveLength(26);
    expect(dupes.current()?.copies[0]?.id).toBe(150);
    dupes.choose(100);
    dupes.closed();
    const first = dupes.lookAgain();
    expect(dupes.groups.value?.map(dupes.keyOf)).toEqual(many.slice(0, dupes.PAGE).map(dupes.keyOf));
    await first;
    expect(dupes.groups.value).toHaveLength(dupes.PAGE);
  });
});
