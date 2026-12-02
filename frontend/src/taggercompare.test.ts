// What the comparison of the taggers shows before its report (board 47).

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";
import { answeredOf, foundOf, MIN_ANSWERED, pairOf, rightOf, stateOf } from "./taggercompare";
import { idle, noReport } from "./test/fakeCompare";
import { modelOf } from "./test/fakeModels";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the comparison", () => {
  it("has no report, or too few answers below the minimum", () => {
    expect(stateOf(null)).toEqual({ kind: "none" });
    expect(stateOf(64)).toEqual({ kind: "few", answered: 64 });
    expect(stateOf(MIN_ANSWERED)).toEqual({ kind: "none" });
  });

  it("waits on the kind with the most answered files", () => {
    expect(answeredOf({})).toBe(0);
    expect(answeredOf({ general: 37, character: 12, artist: 400 })).toBe(37);
  });

  it("reads the count from Go", async () => {
    const { fake } = await freshApi();
    fake.models.answered = { general: 37, character: 50 };
    const compare = await import("./taggercompare");
    await compare.load();
    expect(compare.answered.value).toBe(50);
    expect(compare.stateOf(compare.answered.value)).toEqual({ kind: "few", answered: 50 });
  });

  it("compares the active tagger with another, an installed one of its role first", () => {
    const pixai = modelOf({ id: "pixai", state: "ready", active: ["tagger:image"] });
    const offered = modelOf({ id: "offered" });
    const wd = modelOf({ id: "wd", state: "ready" });
    const photo = modelOf({ id: "joy", roles: ["tagger:image:photo"], state: "ready" });
    const pair = pairOf([pixai, offered, wd, photo]);
    expect([pair.active?.id, pair.other?.id]).toEqual(["pixai", "wd"]);
    expect(pairOf([pixai, offered]).other?.id).toBe("offered");
    expect(pairOf([pixai, offered, photo]).other?.id).toBe("joy");
  });

  it("shows a run before the report, and the report before the count", () => {
    const report = { ...noReport(), at: 1 };
    const running = { ...idle(), state: "held" as const };
    expect(stateOf(37, report, running)).toEqual({ kind: "running", progress: running });
    expect(stateOf(37, report, idle())).toEqual({ kind: "report", report });
    expect(stateOf(37, null, { ...idle(), state: "failed" })).toEqual({ kind: "few", answered: 37 });
  });

  it("gives right as precision and found as recall, nothing for nothing to share", () => {
    const row = {
      ...noReport().all,
      confirmed: 40,
      active: { right: 30, wrong: 10, given: true },
      candidate: { right: 0, wrong: 0, given: true },
    };
    expect([rightOf(row, "active"), foundOf(row, "active")]).toEqual([0.75, 0.75]);
    expect([rightOf(row, "candidate"), foundOf(row, "candidate")]).toEqual([null, 0]);
  });

  it("starts only through Go, follows its progress and reads the report once it ends", async () => {
    const { api, fake } = await freshApi();
    fake.models.answered = { general: 300 };
    const compare = await import("./taggercompare");
    await compare.load();
    const stop = compare.listen();
    expect(compare.report.value).toBeNull();
    await compare.start("wd");
    expect(api.compareTaggers).toHaveBeenCalledWith("wd");
    expect(compare.progress.value?.state).toBe("running");
    fake.compare.report = { ...noReport(), atMs: 5 };
    fake.compared({ ...idle(), rev: 9 });
    await vi.waitFor(() => expect(compare.report.value?.atMs).toBe(5));
    stop();
  });

  it("keeps a refusal to show, and Keep changes nothing", async () => {
    const { api, fake } = await freshApi();
    fake.compare.refuse = "compare_few";
    const compare = await import("./taggercompare");
    await compare.start("wd");
    expect(compare.refused.value?.reason).toBe("compare_few");
    compare.keep("PixAI");
    expect(api.selectModel).not.toHaveBeenCalled();
  });
});
