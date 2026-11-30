// The Queue's lines (board 6) over a fake API: read whole, followed by
// jobs.progress and jobs.activity; grouped in the order the work flows;
// Upkeep folded while idle; the choices of the failures' list.

import { beforeEach, describe, expect, it, vi } from "vitest";
import { activityOf, controlsOf } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function started() {
  vi.resetModules();
  const api = vi.mocked(await import("./api"));
  const fake = controlsOf(api);
  fake.reset();
  const lines = await import("./queuelines");
  lines.reset();
  lines.start();
  return { api, fake, lines };
}

const upkeep = [
  { kind: "prune", lastMs: 3 },
  { kind: "search", lastMs: 9 },
  { kind: "check", lastMs: 5, reason: "passed" },
  { kind: "cleanup", lastMs: 7 },
];

describe("the Queue's lines", () => {
  beforeEach(() => vi.useRealTimers());

  it("groups the lines in the order the work flows, models by role", async () => {
    const { fake, lines } = await started();
    fake.lines(1, [
      { kind: "census" },
      { kind: "thumbnail" },
      { kind: "describe", model: "pixai", role: "tagger:image" },
      { kind: "scan" },
      { kind: "describe", model: "siglip", role: "embedder:image" },
      { kind: "merge" },
      { kind: "export" },
      ...upkeep,
    ]);
    const shown = lines.groups();
    expect(shown.map((g) => g.id)).toEqual(["files", "models", "found", "upkeep"]); // export idle: not shown
    expect(shown[0]?.lines.map((l) => l.kind)).toEqual(["scan", "thumbnail"]);
    expect(shown[1]?.lines.map((l) => l.model)).toEqual(["siglip", "pixai"]);
    expect(shown[2]?.lines.map((l) => l.kind)).toEqual(["merge", "census"]);
    expect(shown[3]?.folded).toBe(true);
    expect(lines.lastOf(shown[3]?.lines ?? [])).toBe(9);
  });

  it("unfolds Upkeep while a line of it runs or has failed, and shows work started elsewhere while it runs", async () => {
    const { fake, lines } = await started();
    fake.lines(1, [
      ...upkeep.slice(1),
      { kind: "prune", failed: 2 },
      { kind: "transfer", state: "working" },
      { kind: "compare", state: "held", reason: "gpu_busy" },
    ]);
    const shown = lines.groups();
    expect(shown.find((g) => g.id === "upkeep")?.folded).toBe(false);
    expect(shown.find((g) => g.id === "elsewhere")?.lines.map((l) => l.kind)).toEqual(["transfer", "compare"]);
  });

  it("keeps the newest lines when an older event comes late", async () => {
    const { fake, lines } = await started();
    fake.lines(5, [{ kind: "scan", state: "working" }]);
    fake.lines(4, [{ kind: "scan" }]);
    expect(lines.lines.value[0]?.state).toBe("working");
  });

  it("offers All, then each line with failures, by its key", async () => {
    const { fake, lines } = await started();
    fake.lines(1, [
      { kind: "thumbnail", failed: 9 },
      { kind: "describe", model: "pixai", role: "tagger:image", failed: 4 },
      { kind: "sources" },
    ]);
    expect(lines.failChoices().map((c) => [c.key, c.count])).toEqual([
      ["all", 13],
      ["thumbnail", 9],
      ["describe:pixai", 4],
    ]);
  });

  it("keeps the last 20 passes, newest first", async () => {
    const { api, fake, lines } = await started();
    await vi.waitFor(() => expect(api.activity).toHaveBeenCalled());
    for (let i = 0; i < 25; i++) fake.activity(activityOf({ kind: "scan", files: i }));
    expect(lines.passes.value).toHaveLength(20);
    expect(lines.passes.value[0]?.files).toBe(24);
  });
});
