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

  it("says how far the thumbnails and the models are, with Pause", () => {
    const thumbs = pillLook({ kind: "progress", done: 3, total: 10 });
    expect(thumbs.tone).toBe("ok");
    expect(thumbs.action?.label).toBe("Pause");
    const models = pillLook({ kind: "models", role: "tagger:image", done: 1, total: 4 });
    expect(models.action?.label).toBe("Pause");
  });

  it("stops Run now and the run past a hold with Stop", () => {
    expect(pillLook({ kind: "runNow", untilMs: Date.now() + 60_000 }).action?.label).toBe("Stop");
    const past = pillLook({ kind: "override", untilMs: 0 });
    expect([past.tone, past.icon, past.action?.label]).toEqual(["warn", "alert", "Stop"]);
  });

  it("resumes the owner's pauses", () => {
    expect(pillLook({ kind: "paused" }).action?.label).toBe("Resume");
    expect(pillLook({ kind: "pausedUntil", untilMs: 0 }).action?.label).toBe("Resume");
    expect(pillLook({ kind: "kindsPaused", count: 2 }).text).toBe("2 kinds paused by you");
  });
});
