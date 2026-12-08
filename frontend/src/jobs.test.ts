// The pill's states of phase 4 (board 6) over a fake API: one reason, the
// first that holds; "Run now" and "Pause for an hour" call the governor.

import { describe, expect, it, vi } from "vitest";
import type { DescribeProgress } from "./api";
import { freshApi } from "./test/app";
import { rejection } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const done = { pending: 0, running: 0, failed: 0, done: 412, paused: false };
const tagging: DescribeProgress = {
  rev: 1,
  paused: false,
  models: [{ model: "pixai-v0.9", role: "tagger:image", pending: 300, running: 12, failed: 0, done: 100 }],
};
const idle = { light: "run", heavy: "run", heavyReason: "", override: "", untilMs: 0 };

/** The jobs and the backlog started, the thumbnails done. */
async function started() {
  const { api, fake } = await freshApi();
  const jobs = await import("./jobs");
  const work = await import("./modelwork");
  jobs.start();
  work.start();
  await vi.waitFor(() => expect(work.progress.value).not.toBeNull());
  fake.jobs(1, done);
  return { api, fake, jobs };
}

describe("the pill in phase 4", () => {
  it("shows how far the first model with work is, and nothing once none has", async () => {
    const { fake, jobs } = await started();
    expect(jobs.pill()).toBeNull();
    fake.describe(tagging);
    expect(jobs.pill()).toEqual({ kind: "models", role: "tagger:image", done: 100, total: 412 });
  });

  it("says why the models are held, with the program's name, and that the card check is no hold", async () => {
    const { fake, jobs } = await started();
    fake.describe(tagging);
    fake.heavy({ ...idle, heavy: "paused", heavyReason: "gpu_busy" });
    expect(jobs.pill()).toEqual({ kind: "heavyHeld", hold: "gpu_busy", program: "" });
    fake.heavy({ ...idle, heavy: "paused", heavyReason: "program:blender.exe" });
    expect(jobs.pill()).toEqual({ kind: "heavyHeld", hold: "program", program: "blender.exe" });
    fake.heavy({ ...idle, heavyReason: "gpu_check" });
    expect(jobs.pill()?.kind).toBe("models");
  });

  it("runs now and stops, pauses for an hour and resumes, through the governor", async () => {
    const { api, jobs, fake } = await started();
    fake.describe(tagging);
    await jobs.runNow();
    expect(api.runNow).toHaveBeenCalled();
    expect(jobs.pill()?.kind).toBe("runNow");
    expect(jobs.runningNow()).toBe(true);
    await jobs.stopRunNow();
    expect(api.endRunNow).toHaveBeenCalled();
    await jobs.pauseForAnHour();
    expect(api.pauseFor).toHaveBeenCalled();
    const p = jobs.pill();
    expect(p?.kind).toBe("pausedUntil");
    await jobs.endPause();
    expect(jobs.pill()?.kind).toBe("models");
  });

  it("shows a refused action as the window's problem, since no event follows it", async () => {
    const { api, jobs } = await started();
    const problem = await import("./problem");
    api.pauseKind.mockRejectedValueOnce(rejection("invalid", "kind_unknown"));
    await jobs.pauseKind("nonsense");
    expect(problem.problem.value?.reason).toBe("kind_unknown");
  });

  it("puts a pause for an hour before the thumbnails, and the thumbnails before the models", async () => {
    const { fake, jobs } = await started();
    fake.describe(tagging);
    fake.jobs(2, { pending: 10, running: 0, failed: 0, done: 402, paused: false });
    expect(jobs.pill()?.kind).toBe("progress");
    fake.heavy({ ...idle, light: "paused", heavy: "paused", override: "pause", untilMs: 1_764_510_000_000 });
    expect(jobs.pill()).toEqual({ kind: "pausedUntil", untilMs: 1_764_510_000_000 });
  });

  it("counts the minutes left, rounded up", async () => {
    const { jobs } = await started();
    expect(jobs.minutesLeft(10 * 60_000 + 1, 0)).toBe(11);
    expect(jobs.minutesLeft(-5, 0)).toBe(0);
  });

  it("counts a new override from the moment it comes, not from the clock's last tick", async () => {
    const { fake, jobs } = await started();
    jobs.clock.value = Date.now() - 25_000; // the half-minute tick is due soon
    fake.heavy({ ...idle, override: "run_now", untilMs: Date.now() + 120 * 60_000 });
    expect(jobs.minutesLeft(jobs.background.value?.untilMs ?? 0)).toBe(120);
  });
});

describe("the pill and the kinds paused one by one (board 61)", () => {
  it("adds the kinds paused while the work goes on, and says them alone when nothing else has a word", async () => {
    const { fake, jobs } = await started();
    expect(jobs.pill()).toBeNull();
    await jobs.pauseKind("lookalike");
    await jobs.pauseKind("search");
    expect(jobs.pausedKinds()).toEqual(["lookalike", "search"]);
    expect(jobs.pill()).toEqual({ kind: "kindsPaused", count: 2, only: "" });
    fake.describe(tagging);
    expect(jobs.pill()?.kind).toBe("models"); // the work's own word comes first
  });

  it("asks before overriding the battery or a full-screen program, and says the override while it holds", async () => {
    const { api, fake, jobs } = await started();
    expect(jobs.overridable()).toBeNull();
    fake.governor("battery");
    expect(jobs.overridable()).toBe("battery");
    fake.governor("");
    fake.heavy({ ...idle, heavy: "paused", heavyReason: "game" });
    expect(jobs.overridable()).toBe("game");
    await jobs.resumeNow("describe", true);
    expect(api.resumeNow).toHaveBeenCalledWith("describe", true);
    expect(jobs.overriding()).toBe(true);
    expect(jobs.runningNow()).toBe(false); // Resume now runs nothing now
    expect(jobs.pill()?.kind).toBe("override");
  });

  it("resumes a kind now without running the models now", async () => {
    const { api, fake, jobs } = await started();
    fake.describe(tagging);
    await jobs.pauseKind("lookalike");
    await jobs.resumeNow("lookalike", false);
    expect(api.resumeNow).toHaveBeenCalledWith("lookalike", false);
    expect(jobs.pausedKinds()).toEqual([]);
    expect(jobs.runningNow()).toBe(false);
    expect(jobs.overriding()).toBe(false);
    expect(jobs.pill()?.kind).toBe("models");
  });

  it("runs now past the battery, saying the override while it holds", async () => {
    const { api, fake, jobs } = await started();
    fake.governor("battery");
    await jobs.runNowPastHolds();
    expect(api.runNowPastHolds).toHaveBeenCalled();
    expect(jobs.runningNow()).toBe(true);
    expect(jobs.overriding()).toBe(true);
  });

  it("runs now for the run-now limit", async () => {
    const { api, jobs } = await started();
    const limits = await import("./limits");
    await vi.waitFor(() => expect(limits.limits.value).not.toBeNull());
    await limits.set("runNowMinutes", "45");
    await jobs.runNow();
    expect(api.runNow).toHaveBeenLastCalledWith(45);
  });
});

describe("a kind paused one by one in the pill (board 61)", () => {
  it("leaves out the thumbnails' count and the models' while you paused them", async () => {
    const { fake, jobs } = await started();
    fake.jobs(2, { pending: 10, running: 0, failed: 0, done: 402, paused: false });
    expect(jobs.pill()?.kind).toBe("progress");
    await jobs.pauseKind("thumbnail");
    expect(jobs.pill()).toEqual({ kind: "kindsPaused", count: 1, only: "thumbnail" });
    fake.describe(tagging);
    expect(jobs.pill()?.kind).toBe("models");
    await jobs.pauseKind("describe");
    expect(jobs.pill()?.kind).toBe("modelsWait"); // board 174: the models wait for you, no pause
  });
});
