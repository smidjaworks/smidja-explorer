// The answers of the review screen (board 4, ADR 0045 §7) over a fake API:
// a bulk confirm or reject is one call, more than 100 files is asked first,
// a conflict is answered for its whole group, and new names are made tags,
// mapped or ignored.

import { describe, expect, it, vi } from "vitest";
import { reviewFiles, reviewGroup } from "./test/fakeReview";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const ids = (from: number, count: number): number[] => Array.from({ length: count }, (_, i) => from + i);

/** The app started with "portrait" suggested on `count` files and the review tab open. */
async function started(count = 5) {
  const app = await startedApp();
  const r = app.fake.review;
  r.groups.set("suggested", [reviewGroup("suggested", "30", { tags: [30], name: "portrait", files: count })]);
  r.files.set("suggested:30", reviewFiles(ids(1000, count)));
  r.groups.set("conflict", [
    reviewGroup("conflict", "40,41", { tags: [40, 41], name: "alpha or beta", type: "artist", files: 3 }),
  ]);
  r.files.set("conflict:40,41", reviewFiles([1, 2, 3]));
  r.groups.set("unresolved", [
    reviewGroup("unresolved", "初音ミク", { name: "初音ミク", type: "character", files: 64 }),
    reviewGroup("unresolved", "sitting", { name: "sitting", type: "general", files: 19 }),
  ]);
  const review = await import("./review");
  const answers = await import("./reviewAnswers");
  const notice = await import("./notice");
  await review.open();
  return { ...app, review, answers, notice };
}

describe("confirm and reject", () => {
  it("confirms the ticked files in one call, leaves the unticked suggested, and says so", async () => {
    const { review, answers, api, notice } = await started(5);
    review.toggleTick(1001);
    await answers.onTicked("confirm");
    expect(api.confirmTag).toHaveBeenCalledTimes(1);
    expect(api.confirmTag).toHaveBeenCalledWith([1000, 1002, 1003, 1004], 30);
    expect(review.fileIds()).toEqual([1001]);
    expect(notice.notice.value).toEqual({ kind: "confirmedTag", name: "portrait", count: 4 });
  });

  it("rejects the ticked files in one call, leaves the unticked suggested, and says so", async () => {
    const { review, answers, api, notice } = await started(5);
    review.toggleTick(1003);
    await answers.onTicked("reject");
    expect(api.rejectTag).toHaveBeenCalledTimes(1);
    expect(api.rejectTag).toHaveBeenCalledWith([1000, 1001, 1002, 1004], 30);
    expect(review.fileIds()).toEqual([1003]);
    expect(notice.notice.value).toEqual({ kind: "rejectedTag", name: "portrait", count: 4 });
  });

  it("says to tick first when A or R is pressed with nothing ticked, and answers nothing", async () => {
    const { review, answers, api, notice } = await started(5);
    review.tickAll(false);
    await answers.keyTicked("confirm");
    expect(api.confirmTag).not.toHaveBeenCalled();
    expect(notice.notice.value).toEqual({ kind: "hint", hint: "tickFirst" });
    review.toggleTick(1002);
    await answers.keyTicked("reject");
    expect(api.rejectTag).toHaveBeenCalledWith([1002], 30);
  });

  it("answers 300 files with one call, without asking first (ADR 0046 §9)", async () => {
    const { answers, api } = await started(300);
    await answers.onTicked("confirm");
    expect(api.confirmTag).toHaveBeenCalledTimes(1);
    expect(api.confirmTag.mock.calls[0]?.[0]).toHaveLength(300);
  });

  it("confirms every suggestion on the file under the cursor in one call, Not sure left out", async () => {
    const { review, answers, api, fake } = await started(5);
    const sure = (kind: "suggested" | "unsure", tag: number, score: number) => ({
      kind,
      key: String(tag),
      item: 0,
      type: "general",
      name: "",
      score,
      candidates: [{ tag, score, evidence: [] }],
      disagreed: [],
    });
    fake.review.onFile.set(1000, {
      file: 1000,
      entries: [sure("suggested", 30, 0.9), sure("unsure", 31, 0.5), sure("suggested", 32, 0.8)],
      due: false,
    });
    await review.open();
    await vi.waitFor(() => expect(review.fileReview.value?.file).toBe(1000));
    await answers.confirmFile();
    expect(api.confirmFile).toHaveBeenCalledTimes(1);
    expect(api.confirmFile).toHaveBeenCalledWith(1000, [30, 32]);
    expect(api.confirmTag).not.toHaveBeenCalled();
  });

  it("sends nothing while nothing is ticked", async () => {
    const { review, answers, api } = await started(5);
    review.tickAll(false);
    await answers.onTicked("reject");
    expect(api.rejectTag).not.toHaveBeenCalled();
  });
});

describe("many files", () => {
  it("sends an answer of 377 files at once: undo is the way back", async () => {
    const { answers, api, notice } = await started(377);
    await answers.onTicked("reject");
    expect(api.rejectTag).toHaveBeenCalledTimes(1);
    expect(api.rejectTag.mock.calls[0]?.[0]).toHaveLength(377);
    expect(notice.notice.value).toMatchObject({ kind: "rejectedTag", count: 377 });
  });
});

describe("conflicts", () => {
  it("answers every file of the group in one call: the one picked, or Neither", async () => {
    const { review, answers, api } = await started();
    await review.setKind("conflict");
    await answers.pick(41, "beta");
    expect(api.pickTag).toHaveBeenCalledTimes(1);
    expect(api.pickTag).toHaveBeenCalledWith([1, 2, 3], "40,41", 41);
  });

  it("answers only the ticked files when any is ticked, and the rest stay open (board 152)", async () => {
    const { review, answers, api, notice } = await started();
    await review.setKind("conflict");
    expect(review.tickedFiles()).toEqual([]); // nothing ticked at first
    review.toggleTick(1);
    review.toggleTick(3);
    await answers.pick(41, "beta");
    expect(api.pickTag).toHaveBeenCalledWith([1, 3], "40,41", 41);
    expect(notice.notice.value).toEqual({ kind: "confirmedTag", name: "beta", count: 2, left: 1 });
    expect(review.kind.value).toBe("conflict");
    expect(review.fileIds()).toEqual([2]);
    expect(review.tickedFiles()).toEqual([]);
  });

  it("answers the first or the second candidate with 1 and 2 for the ticked files", async () => {
    const { review, answers, api } = await started();
    await review.setKind("conflict");
    review.toggleTick(2);
    await answers.pickNth(1);
    expect(api.pickTag).toHaveBeenCalledWith([2], "40,41", 41);
  });

  it("answers no file with 1 or 2 while nothing is ticked, and says to tick first", async () => {
    const { review, answers, api, notice } = await started();
    await review.setKind("conflict");
    await answers.pickNth(0);
    expect(api.pickTag).not.toHaveBeenCalled();
    expect(notice.notice.value).toEqual({ kind: "hint", hint: "tickFirst" });
  });

  it("says Neither rejected them", async () => {
    const { review, answers, api, notice } = await started();
    await review.setKind("conflict");
    await answers.pick(0, "alpha or beta");
    expect(api.pickTag).toHaveBeenCalledWith([1, 2, 3], "40,41", 0);
    expect(notice.notice.value).toEqual({ kind: "rejectedTag", name: "alpha or beta", count: 3 });
  });
});

describe("after the last group of a kind (#6)", () => {
  it("goes on to the first kind that has something", async () => {
    const { review, answers } = await started();
    await review.setKind("conflict");
    await answers.pick(0, "alpha or beta");
    expect(review.kind.value).toBe("suggested");
    expect(review.groups.value?.map((g) => g.key)).toEqual(["30"]);
  });

  it("goes back to the screen it was opened from on one group", async () => {
    const { review, answers, s } = await started();
    const tabs = await import("./tabs");
    tabs.start(null);
    await vi.waitFor(() => expect(s.ids.value.length).toBeGreaterThan(0));
    const folder = tabs.active.value;
    tabs.reviewGroup("conflict", "40,41");
    await vi.waitFor(() => expect(review.current()?.key).toBe("40,41"));
    await answers.pick(41, "beta");
    expect(tabs.active.value).toBe(folder);
  });

  it("stays on a kind with something left", async () => {
    const { review, answers } = await started(5);
    review.toggleTick(1001);
    await answers.onTicked("confirm");
    expect(review.kind.value).toBe("suggested");
    expect(review.fileIds()).toEqual([1001]);
  });
});

describe("new names", () => {
  it("makes a tag of the name shown, with the name and kind settled on", async () => {
    const { review, answers, api } = await started();
    await review.setKind("unresolved");
    await answers.createTag({ name: "hatsune miku", kind: "character", keepKey: true, series: [] });
    expect(api.createTags).toHaveBeenCalledWith([
      { key: "初音ミク", name: "hatsune miku", kind: "character", keepKey: true, series: [] },
    ]);
    expect(review.groups.value?.map((g) => g.key)).toEqual(["sitting"]);
  });

  it("makes several names picked together tags of their kinds in one call, or ignores them all", async () => {
    const { review, answers, api } = await started();
    await review.setKind("unresolved");
    await review.choose("sitting", true);
    expect(review.pickedGroups().map((g) => g.key)).toEqual(["初音ミク", "sitting"]);
    await answers.createPicked((type) => (type === "character" ? "character" : "general"));
    expect(api.createTags).toHaveBeenCalledTimes(1);
    expect(api.createTags).toHaveBeenCalledWith([
      { key: "初音ミク", name: "初音ミク", kind: "character" },
      { key: "sitting", name: "sitting", kind: "general" },
    ]);
  });

  it("maps the name to an existing tag, or says it is not a tag", async () => {
    const { review, answers, api } = await started();
    await review.setKind("unresolved");
    const tag = {
      id: 7,
      name: "hatsune miku",
      type: "character",
      series: [],
      characters: 0,
      otherNames: [],
      count: 3,
      suggested: 0,
      aliases: [],
      description: "",
      media: "any",
      byFace: false,
      foundByFace: 0,
      builtin: "",
      links: [],
    };
    await answers.mapTo(tag);
    expect(api.mapName).toHaveBeenCalledWith("初音ミク", 7);
    await answers.notATag();
    expect(api.notATag).toHaveBeenCalledWith(["sitting"]);
  });
});

describe("the counts after an answer (ADR 0051 §4)", () => {
  it("lowers the count at once, while Go's held count is older, and takes Go's once it is as of the answer", async () => {
    const { review, answers, api, fake } = await started(5);
    review.listen();
    (await import("./liveevents")).listenToTopics();
    await vi.waitFor(() => expect(review.counts.value.suggested).toBe(5));
    const before = await api.reviewCounts();
    api.reviewCounts.mockResolvedValue(before); // Go has not counted the answer yet
    await answers.onTicked("confirm");
    expect(review.counts.value.suggested).toBe(0);
    expect(review.counts.value.total).toBe(before.counts.total - 5);
    fake.review.groups.set("suggested", [reviewGroup("suggested", "30", { tags: [30], name: "portrait", files: 1 })]);
    fake.reviewCount(); // as of the answer: Go's number from now on
    expect(review.counts.value.suggested).toBe(1);
  });
});
