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

  it("rejects the ticked files in one call", async () => {
    const { answers, api } = await started(5);
    await answers.onTicked("reject");
    expect(api.rejectTag).toHaveBeenCalledTimes(1);
    expect(api.rejectTag).toHaveBeenCalledWith(ids(1000, 5), 30);
  });

  it("answers 300 files with one call once the owner says yes", async () => {
    const { answers, api } = await started(300);
    await answers.onTicked("confirm");
    await answers.confirmAsked();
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

describe("more than 100 files", () => {
  it("does 100 files without asking", async () => {
    const { answers, api } = await started(100);
    await answers.onTicked("reject");
    expect(answers.asking.value).toBeNull();
    expect(api.rejectTag).toHaveBeenCalledTimes(1);
  });

  it("asks before 101, and sends nothing on Cancel", async () => {
    const { answers, api } = await started(101);
    await answers.onTicked("reject");
    expect(answers.asking.value).toMatchObject({ act: "reject", tag: 30 });
    expect(answers.asking.value?.files).toHaveLength(101);
    expect(api.rejectTag).not.toHaveBeenCalled();
    answers.cancel();
    expect(answers.asking.value).toBeNull();
    expect(api.rejectTag).not.toHaveBeenCalled();
  });

  it("sends the answer asked about on yes", async () => {
    const { answers, api } = await started(377);
    await answers.onTicked("reject");
    await answers.confirmAsked();
    expect(answers.asking.value).toBeNull();
    expect(api.rejectTag).toHaveBeenCalledTimes(1);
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

  it("says Neither rejected them", async () => {
    const { review, answers, api, notice } = await started();
    await review.setKind("conflict");
    await answers.pick(0, "alpha or beta");
    expect(api.pickTag).toHaveBeenCalledWith([1, 2, 3], "40,41", 0);
    expect(notice.notice.value).toEqual({ kind: "rejectedTag", name: "alpha or beta", count: 3 });
  });
});

describe("new names", () => {
  it("makes a tag of the name shown, with the name and kind settled on", async () => {
    const { review, answers, api } = await started();
    await review.setKind("unresolved");
    await answers.createTag("hatsune miku", "character");
    expect(api.createTags).toHaveBeenCalledWith([{ key: "初音ミク", name: "hatsune miku", kind: "character" }]);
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
      parent: 0,
      count: 3,
      suggested: 0,
      aliases: [],
      description: "",
    };
    await answers.mapTo(tag);
    expect(api.mapName).toHaveBeenCalledWith("初音ミク", 7);
    await answers.notATag();
    expect(api.notATag).toHaveBeenCalledWith(["sitting"]);
  });
});
