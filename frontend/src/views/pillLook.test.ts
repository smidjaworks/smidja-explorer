// The pill's look in each state (boards 6 and 61): tone, sign, words and
// its one button.

import { describe, expect, it, vi } from "vitest";
import { pillLook } from "./pillLook";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("pillLook", () => {
  it("draws a worker that gave up with a dot, any other stop with the pause sign, and neither with a button", () => {
    const worker = pillLook({ kind: "stopped", stop: "worker" });
    expect(worker.tone).toBe("danger");
    expect(worker.icon).toBeUndefined();
    expect(worker.action).toBeUndefined();
    expect(pillLook({ kind: "stopped", stop: "disk_full" }).icon).toBe("pause");
  });

  it("offers Run now for a hold only on battery", () => {
    expect(pillLook({ kind: "held", reason: "battery" }).action?.label).toBe("Run now");
    expect(pillLook({ kind: "held", reason: "game" }).action).toBeUndefined();
  });

  it("says how far the thumbnails and the models are, with the Pause menu (board 174)", () => {
    const thumbs = pillLook({ kind: "progress", done: 3, total: 10 });
    expect(thumbs.tone).toBe("ok");
    expect([thumbs.action, thumbs.pause]).toEqual([undefined, true]);
    const models = pillLook({ kind: "models", role: "tagger:image", done: 1, total: 4 });
    expect(models.pause).toBe(true);
  });

  it("names the pause in force and its end, and the models waiting as no pause (board 174)", () => {
    expect(pillLook({ kind: "paused" }).text).toBe("Paused until you resume");
    const hour = pillLook({ kind: "pausedUntil", untilMs: new Date(2026, 11, 8, 15, 40).getTime() });
    expect(hour.text).toMatch(/^Paused for an hour · until /);
    const wait = pillLook({ kind: "modelsWait", count: 312 });
    expect([wait.tone, wait.icon, wait.text, wait.action?.label]).toEqual([
      "idle",
      undefined,
      "Models wait for you · 312 pictures",
      "Run now",
    ]);
  });

  it("stops Run now and the run past a hold with Stop", () => {
    expect(pillLook({ kind: "runNow", untilMs: Date.now() + 60_000 }).action?.label).toBe("Stop");
    const past = pillLook({ kind: "override", untilMs: 0 });
    expect([past.tone, past.icon, past.action?.label]).toEqual(["warn", "alert", "Stop"]);
  });

  it("resumes the owner's pauses", () => {
    expect(pillLook({ kind: "paused" }).action?.label).toBe("Resume");
    expect(pillLook({ kind: "pausedUntil", untilMs: 0 }).action?.label).toBe("Resume");
    expect(pillLook({ kind: "kindsPaused", count: 2, only: "" }).text).toBe("2 kinds paused by you");
  });
});
