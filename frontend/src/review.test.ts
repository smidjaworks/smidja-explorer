// The review screen's state (board 4) over a fake API: the kinds and their
// groups, the files of a group with their ticks and "All N", the cursor, and
// reading again on counts.changed, tags.changed and a missed event.

import { describe, expect, it, vi } from "vitest";
import type { ReviewGroup } from "./api";
import { reviewFiles, reviewGroup } from "./test/fakeReview";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** A suggested tag on these files. */
const suggested = (tag: number, name: string, files: number): ReviewGroup =>
  reviewGroup("suggested", String(tag), { tags: [tag], name, type: "character", files });

/** The app started with a tag "miku" suggested on files 1 to 5 and "rin" on 6 and 7, one unsure item, and the review module. */
async function started() {
  const app = await startedApp();
  const r = app.fake.review;
  r.groups.set("suggested", [suggested(10, "miku", 5), suggested(11, "rin", 2)]);
  r.groups.set("unsure", [reviewGroup("unsure", "12", { tags: [12], name: "night", files: 2 })]);
  r.files.set("suggested:10", reviewFiles([1, 2, 3, 4, 5], 0.9));
  r.files.set("suggested:11", reviewFiles([6, 7]));
  r.files.set("unsure:12", reviewFiles([8, 9], 0.5));
  const review = await import("./review");
  const ticks = await import("./reviewTicks");
  return { ...app, review, ticks };
}

describe("the groups", () => {
  it("reads the counts and the first kind's groups when the tab opens, with the first group's files", async () => {
    const { review, api } = await started();
    await review.open();
    await vi.waitFor(() => expect(review.counts.value.total).toBe(9));
    expect(review.groups.value?.map((g) => g.key)).toEqual(["10", "11"]);
    expect(review.current()?.key).toBe("10");
    expect(review.fileIds()).toEqual([1, 2, 3, 4, 5]);
    expect(api.fileReview).toHaveBeenLastCalledWith(1);
  });

  it("shows another kind from its first group", async () => {
    const { review } = await started();
    await review.open();
    await review.setKind("unsure");
    expect(review.current()?.key).toBe("12");
    expect(review.fileIds()).toEqual([8, 9]);
  });

  it("steps to the next and the previous group, stopping at the ends (J and K)", async () => {
    const { review } = await started();
    await review.open();
    await review.step(1);
    expect(review.current()?.key).toBe("11");
    await review.step(1);
    expect(review.current()?.key).toBe("11");
    await review.step(-1);
    expect(review.current()?.key).toBe("10");
  });

  it("lists the groups by the kind of their tag, as board 4 does, and J steps in that order", async () => {
    const { review, fake } = await started();
    fake.review.groups.set("suggested", [
      reviewGroup("suggested", "20", { tags: [20], name: "portrait", type: "general", files: 9 }),
      reviewGroup("suggested", "21", { tags: [21], name: "alpha", type: "artist", files: 5 }),
      reviewGroup("suggested", "22", { tags: [22], name: "miku", type: "character", files: 3 }),
      reviewGroup("suggested", "23", { tags: [23], name: "night", type: "general", files: 2 }),
    ]);
    await review.open();
    expect(review.groups.value?.map((g) => g.key)).toEqual(["22", "21", "20", "23"]);
    expect(review.current()?.key).toBe("22");
    await review.step(1);
    expect(review.current()?.key).toBe("21");
  });

  it("opens on the first kind that has something when the kind shown has nothing", async () => {
    const { review, fake } = await started();
    fake.review.groups.set("suggested", []);
    await review.open();
    expect(review.kind.value).toBe("unsure");
    expect(review.current()?.key).toBe("12");
  });
});

describe("the ticks", () => {
  it("ticks every file of a suggestion at first, and none of an unsure item", async () => {
    const { review, ticks } = await started();
    await review.open();
    expect(ticks.allState(review.ticked.value, review.fileIds())).toBe(true);
    await review.setKind("unsure");
    expect(ticks.allState(review.ticked.value, review.fileIds())).toBe(false);
  });

  it("makes All N mixed when one is unticked, and ticks all again from it", async () => {
    const { review, ticks } = await started();
    await review.open();
    review.toggleTick(2);
    expect(ticks.allState(review.ticked.value, review.fileIds())).toBe("mixed");
    expect(review.tickedFiles()).toEqual([1, 3, 4, 5]);
    review.tickAll(true);
    expect(review.tickedFiles()).toEqual([1, 2, 3, 4, 5]);
    review.tickAll(false);
    expect(review.tickedFiles()).toEqual([]);
  });

  it("ticks the file under the cursor with Space, and moves the cursor to read what waits on another file", async () => {
    const { review, api } = await started();
    await review.open();
    await review.moveTo(3);
    expect(review.cursorFile()).toBe(4);
    expect(api.fileReview).toHaveBeenLastCalledWith(4);
    review.tickCursor();
    expect(review.tickedFiles()).toEqual([1, 2, 3, 5]);
  });

  it("ticks a run from the file ticked last with Shift and a click, giving it that file's state and keeping the rest (board 109)", async () => {
    const { review } = await started();
    await review.setKind("unsure"); // 8 and 9, nothing ticked
    await review.setKind("suggested"); // 1 to 5, all ticked
    review.toggleTick(2); // unticked: the anchor
    await review.tickRun(3);
    expect(review.tickedFiles()).toEqual([1, 5]);
    expect(review.cursorFile()).toBe(4);
    await review.tickRun(0); // a run does not move the anchor: 1 to 2 take 2's state
    expect(review.tickedFiles()).toEqual([5]);
    review.tickCursor(); // Space on 1: ticked, and the next run starts there
    await review.tickRun(4);
    expect(review.tickedFiles()).toEqual([1, 2, 3, 4, 5]);
  });

  it("ticks every file the cursor passes with Shift and the keys, in the anchor's state; going back takes nothing back", async () => {
    const { review } = await started();
    await review.open();
    review.tickAll(false);
    review.toggleTick(1); // ticked: the anchor, the cursor still on 1
    await review.tickPassing(2);
    expect(review.tickedFiles()).toEqual([1, 2, 3]);
    await review.tickPassing(1);
    expect(review.tickedFiles()).toEqual([1, 2, 3]);
    expect(review.cursorFile()).toBe(2);
  });

  it("starts a run at the file under the cursor before any tick was set", async () => {
    const { review } = await started();
    await review.setKind("unsure");
    await review.tickRun(1); // 8 is not ticked: the run unticks, nothing changes
    expect(review.tickedFiles()).toEqual([]);
  });

  it("keeps the owner's ticks and the cursor's file when the group is read again, and leaves a new file unticked", async () => {
    const { review, fake } = await started();
    await review.open();
    review.toggleTick(2);
    await review.moveTo(2);
    fake.review.files.set("suggested:10", reviewFiles([1, 2, 3, 4, 5, 20]));
    await review.load();
    expect(review.tickedFiles()).toEqual([1, 3, 4, 5]);
    expect(review.cursorFile()).toBe(3);
  });
});

describe("reading again on events", () => {
  it("takes the review counts of counts.changed without reading the lists again, and reads them at the next group", async () => {
    const { review, fake, api } = await started();
    review.listen();
    (await import("./liveevents")).listenToTopics();
    await review.open();
    const before = review.groups.value?.map((g) => g.key);
    api.reviewGroups.mockClear();
    api.reviewGroupFiles.mockClear();
    fake.review.groups.set("suggested", [suggested(10, "miku", 5), suggested(11, "rin", 2)]);
    fake.reviewCount();
    expect(review.counts.value.suggested).toBe(7);
    await Promise.resolve();
    expect(api.reviewGroups).not.toHaveBeenCalled();
    expect(api.reviewGroupFiles).not.toHaveBeenCalled();
    expect(review.groups.value?.map((g) => g.key)).toEqual(before);
    await review.choose("11");
    expect(api.reviewGroups).toHaveBeenCalledWith(
      "suggested",
      0,
      100,
      expect.objectContaining({ fromSites: false, find: "" }),
    );
    expect(review.groups.value?.map((g) => g.key)).toEqual(["10", "11"]);
  });

  it("reads the models Found from names when the tab opens, and reads the groups by a tagger or a rule (board 60)", async () => {
    const { review, fake, api } = await started();
    fake.review.sources = { taggers: ["pixai-v0.9"], embedder: "siglip2-v1", describer: "", recogniser: "" };
    await review.open();
    expect(review.sources.value).toEqual({
      taggers: ["pixai-v0.9"],
      embedder: "siglip2-v1",
      describer: "",
      recogniser: "",
    });
    await review.setFilter("from", "tagger:pixai-v0.9");
    expect(api.reviewGroups).toHaveBeenLastCalledWith(
      "suggested",
      0,
      100,
      expect.objectContaining({ from: "tagger:pixai-v0.9" }),
    );
    await review.setFilter("from", "description");
    expect(api.reviewGroups).toHaveBeenLastCalledWith(
      "suggested",
      0,
      100,
      expect.objectContaining({ from: "description" }),
    );
  });

  it("reads the groups with the find, a filter and the sort, and keeps the group shown while it is listed (board 50)", async () => {
    const { review, fake, api } = await started();
    fake.review.groups.set("suggested", [suggested(10, "miku", 5), suggested(11, "rin", 3)]);
    await review.open();
    await review.choose("11");
    await review.setFilter("type", "character");
    expect(api.reviewGroups).toHaveBeenLastCalledWith(
      "suggested",
      0,
      100,
      expect.objectContaining({ type: "character" }),
    );
    review.tagList.press("name", "ascending");
    await review.relist();
    expect(api.reviewGroups).toHaveBeenLastCalledWith(
      "suggested",
      0,
      100,
      expect.objectContaining({ sort: "name", desc: false }),
    );
    expect(review.current()?.key).toBe("11");
    vi.useFakeTimers();
    try {
      review.findText("miku");
      await vi.advanceTimersByTimeAsync(300);
    } finally {
      vi.useRealTimers();
    }
    await vi.waitFor(() => expect(review.groups.value?.map((g) => g.key)).toEqual(["10"]));
    expect(review.current()?.key).toBe("10");
  });

  it("only counts while the tab is closed", async () => {
    const { review, fake, api } = await started();
    review.listen();
    (await import("./liveevents")).listenToTopics();
    await review.open();
    review.hide();
    api.reviewGroups.mockClear();
    fake.reviewCount();
    await vi.waitFor(() => expect(review.counts.value.total).toBe(9));
    expect(api.reviewGroups).not.toHaveBeenCalled();
  });

  it("reads the group again on tags.changed of a file it shows, and not for another file", async () => {
    const { review, fake, api } = await started();
    (await import("./app")).listenToChanges();
    await review.open();
    api.reviewGroupFiles.mockClear();
    fake.tagsChanged([99]);
    expect(api.reviewGroupFiles).not.toHaveBeenCalled();
    fake.tagsChanged([3]);
    await vi.waitFor(() => expect(api.reviewGroupFiles).toHaveBeenCalledWith("suggested", "10"));
  });

  it("on tags.changed takes out only the files that left the group: nothing added, nothing moved, the cursor on its file", async () => {
    const { review, fake } = await started();
    (await import("./app")).listenToChanges();
    await review.open();
    await review.moveTo(3); // file 4
    // The merge took 2 out, added 30 and put 5 first.
    fake.review.files.set("suggested:10", reviewFiles([5, 30, 1, 3, 4]));
    fake.tagsChanged([2]);
    await vi.waitFor(() => expect(review.fileIds()).toEqual([1, 3, 4, 5]));
    expect(review.cursorFile()).toBe(4);
    expect(review.tickedFiles()).toEqual([1, 3, 4, 5]);
  });

  it("keeps the group shown when all its files left, instead of opening another one", async () => {
    const { review, fake } = await started();
    (await import("./app")).listenToChanges();
    await review.open();
    const shownKey = review.current()?.key;
    fake.review.files.set("suggested:10", reviewFiles([]));
    fake.tagsChanged([1, 2, 3, 4, 5]);
    await vi.waitFor(() => expect(review.fileIds()).toEqual([]));
    expect(review.current()?.key).toBe(shownKey);
  });

  it("reads the counts and the groups again after a missed event", async () => {
    const { review, fake, api } = await started();
    (await import("./app")).listenToChanges();
    await review.open();
    api.reviewCounts.mockClear();
    api.reviewGroups.mockClear();
    fake.missedEvent();
    await vi.waitFor(() => expect(api.reviewGroups).toHaveBeenCalled());
    expect(api.reviewCounts).toHaveBeenCalled();
  });
});

describe("opened from the tag manager (board 38)", () => {
  it("opens on a tag's group, reading on past the first page until it is there", async () => {
    const { review, fake } = await started();
    const many = Array.from({ length: 150 }, (_, i) => suggested(100 + i, `tag ${i}`, 200 - i));
    fake.review.files.set("suggested:,240,", reviewFiles([1, 2]));
    const wanted = { ...suggested(240, "far", 1), key: ",240," };
    fake.review.groups.set("suggested", [...many, wanted]);
    review.openOn("suggested", review.tagKey(240));
    await review.open();
    expect(review.current()?.key).toBe(",240,");
    expect(review.fileIds()).toEqual([1, 2]);
  });

  it("opens on a group with a file under the cursor, from the viewer (board 39)", async () => {
    const { review, api } = await started();
    review.openOn("suggested", "10", false, 4);
    await review.open();
    expect(review.current()?.key).toBe("10");
    expect(review.cursorFile()).toBe(4);
    expect(api.fileReview).toHaveBeenLastCalledWith(4);
    await review.setKind("unsure");
    expect(review.cursorFile()).toBe(8); // only once
  });

  it("filters New names to those from sites, counts them, and the chip takes the filter off", async () => {
    const { review, fake } = await started();
    fake.review.groups.set("unresolved", [
      reviewGroup("unresolved", "初音ミク", { name: "初音ミク", files: 64, site: "pixiv", siteName: "Pixiv" }),
      reviewGroup("unresolved", "sitting", { name: "sitting", files: 3 }),
    ]);
    review.openOn("unresolved", "", true);
    await review.recount();
    await review.open();
    expect(review.groups.value?.map((g) => g.key)).toEqual(["初音ミク"]);
    expect(review.countOf("unresolved")).toBe(1);
    await review.setFromSites(false);
    expect(review.fromSites.value).toBe(false);
    expect(review.groups.value?.map((g) => g.key)).toEqual(["初音ミク", "sitting"]);
    expect(review.countOf("unresolved")).toBe(2);
  });

  it("drops the filter when another kind is chosen", async () => {
    const { review } = await started();
    review.openOn("unresolved", "", true);
    await review.setKind("suggested");
    expect(review.fromSites.value).toBe(false);
    review.openOn("suggested", "", true);
    expect(review.fromSites.value).toBe(false); // the filter is for new names only
  });
});

describe("the rows of the files drawn", () => {
  it("are held up to ROWS_KEPT, the least recently drawn going first, and each arrival is told", async () => {
    const { review } = await started();
    const rows = await import("./rows");
    const ids = Array.from({ length: rows.ROWS_KEPT + 300 }, (_, i) => 100_000 + i);
    const before = review.rowsVersion.value;
    await review.needRows(ids.slice(0, 1000));
    expect(review.rowsVersion.value).toBeGreaterThan(before);
    await review.needRows(ids.slice(1000, rows.ROWS_KEPT));
    await review.needRows([ids[0] ?? 0]); // drawn again: now the newest
    await review.needRows(ids.slice(rows.ROWS_KEPT));
    expect(review.heldRows()).toHaveLength(rows.ROWS_KEPT);
    expect(review.rowOf(ids[0] ?? 0)).toBeDefined();
    expect(review.rowOf(ids[1] ?? 0)).toBeUndefined();
    expect(review.rowOf(ids.at(-1) ?? 0)?.id).toBe(ids.at(-1));
  });

  it("closed, keeps those of the group shown, so opened again its tiles draw at once", async () => {
    const { review, api } = await started();
    await review.open();
    await review.needRows([1, 2, 3, 4, 5, 6, 7]);
    review.closed();
    expect(review.heldRows().map((r) => r.id)).toEqual([1, 2, 3, 4, 5]);
    api.rows.mockClear();
    await review.open();
    expect(review.fileIds()).toEqual([1, 2, 3, 4, 5]);
    expect(review.rowOf(1)?.id).toBe(1);
    await review.needRows([1, 2, 3, 4, 5]);
    expect(api.rows).not.toHaveBeenCalled();
  });
});

describe("opened on another group while it is on screen", () => {
  it("reads the groups again, on the one asked for; opened on nothing, it stays", async () => {
    const { review, api } = await started();
    const tabs = await import("./tabs");
    tabs.openReview();
    await vi.waitFor(() => expect(review.current()?.key).toBe("10"));
    tabs.reviewGroup("suggested", "11");
    await vi.waitFor(() => expect(review.fileIds()).toEqual([6, 7]));
    expect(review.current()?.key).toBe("11");
    const reads = api.reviewGroups.mock.calls.length;
    tabs.openReview();
    expect(api.reviewGroups.mock.calls.length).toBe(reads);
    expect(review.current()?.key).toBe("11");
  });
});
