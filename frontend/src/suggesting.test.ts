// "Suggest tags", the description model's checks of a tag and the
// whole-library switch over a fake API (ADR 0036; boards 91 and 93): the
// question over many files, the toasts, the pill's progress, the strip of
// Find images for this tag.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const files = (n: number): number[] => Array.from({ length: n }, (_, i) => 201 + i);

describe("Suggest tags", () => {
  it("asks first over many files with checks to make, and runs only on yes", async () => {
    const { api, fake } = await freshApi();
    fake.checks.plan = { files: 24, checks: 18, seconds: 15 * 60, ask: true, model: true, reason: "" };
    const suggesting = await import("./suggesting");
    const { notice } = await import("./notice");
    await suggesting.suggestTags(files(24));
    expect(suggesting.asking.value?.plan.checks).toBe(18);
    expect(api.runSuggest).not.toHaveBeenCalled();
    suggesting.cancel();
    expect(suggesting.asking.value).toBeNull();
    await suggesting.suggestTags(files(24));
    await suggesting.confirm();
    expect(api.runSuggest).toHaveBeenCalledWith(files(24));
    expect(notice.value).toEqual({ kind: "suggested", end: "checking", count: 24, checks: 18 });
  });

  it("runs at once without a description model, or when every picture was looked at", async () => {
    const { api, fake } = await freshApi();
    const suggesting = await import("./suggesting");
    const { notice } = await import("./notice");
    await suggesting.suggestTags(files(3));
    expect(api.runSuggest).toHaveBeenCalledTimes(1);
    expect(notice.value).toMatchObject({ kind: "suggested", end: "noModel", count: 3 });
    fake.checks.plan = { files: 30, checks: 0, seconds: 0, ask: true, model: true, reason: "" };
    await suggesting.suggestTags(files(30));
    expect(suggesting.asking.value).toBeNull();
    expect(notice.value).toMatchObject({ kind: "suggested", end: "allChecked", count: 30 });
  });

  it("follows the checks, and says once how they went when they run out", async () => {
    const { fake } = await freshApi();
    const suggesting = await import("./suggesting");
    const { notice } = await import("./notice");
    suggesting.listen();
    await vi.waitFor(() => expect(suggesting.progress.value?.state).toBe("idle"));
    fake.checkProgress({ state: "working", done: 3, total: 18, seconds: 600 });
    expect(suggesting.checking()).toBe(true);
    expect(notice.value).toBeNull();
    fake.checkProgress({ state: "held", reason: "battery" });
    expect(suggesting.checking()).toBe(true);
    fake.checkProgress({ state: "idle", reason: "", done: 18, failed: 2 });
    expect(suggesting.checking()).toBe(false);
    expect(notice.value).toEqual({ kind: "checked", count: 18, failed: 2 });
  });
});

describe("the check of a tag's best matches", () => {
  it("offers the check, starts it without a question, and shows the bar, then the Banner", async () => {
    const { api, fake } = await freshApi();
    fake.checks.tagPlan = { files: 214, checks: 214, seconds: 900, ask: false, model: true, reason: "" };
    const suggesting = await import("./suggesting");
    const tagcheck = await import("./tagcheck");
    suggesting.listen();
    await tagcheck.read(7);
    expect(tagcheck.shownFor(7)).toBe("offer");
    expect(tagcheck.shownFor(8)).toBe("none");
    fake.checks.progress = { state: "working", reason: "", done: 0, total: 214, failed: 0, seconds: 900 };
    await tagcheck.check(7);
    expect(api.runForTag).toHaveBeenCalledWith(7);
    expect(tagcheck.shownFor(7)).toBe("running");
    fake.checkProgress({ state: "idle", done: 214 });
    expect(tagcheck.shownFor(7)).toBe("done");
    expect(tagcheck.started.value).toEqual({ tag: 7, queued: 214 });
  });

  it("says why it cannot run: no description model, or a tag without a description", async () => {
    const { fake } = await freshApi();
    const tagcheck = await import("./tagcheck");
    await tagcheck.read(7);
    expect(tagcheck.plan.value).toEqual({ tag: 7, refusal: "noModel" });
    fake.checks.tagPlan = "tag_not_described";
    await tagcheck.read(7);
    expect(tagcheck.plan.value).toEqual({ tag: 7, refusal: "notDescribed" });
    expect(tagcheck.shownFor(7)).toBe("refused");
  });
});

describe("the whole-library switch", () => {
  it("reads the plan, and keeps what is switched", async () => {
    const { api, fake } = await freshApi();
    fake.checks.library = { on: false, checks: 4200, seconds: 3 * 3600, reason: "" };
    const suggesting = await import("./suggesting");
    await suggesting.readLibrary();
    expect(suggesting.library.value?.checks).toBe(4200);
    await suggesting.setLibrary(true);
    expect(api.setLibraryChecks).toHaveBeenCalledWith(true);
    expect(suggesting.library.value?.on).toBe(true);
  });
});
