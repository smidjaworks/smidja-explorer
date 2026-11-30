// The models' backlog (board 6): a line per model in the roles' order,
// the first with work for the pill, and the estimate of the time left.

import { describe, expect, it, vi } from "vitest";
import type { DescribeProgress } from "./api";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const progress = (rev: number, tagged: number, embedded: number): DescribeProgress => ({
  rev,
  paused: false,
  models: [
    { model: "pixai-v0.9", role: "tagger:image", pending: 100 - tagged, running: 0, failed: 0, done: tagged },
    { model: "siglip2-so400m", role: "embedder:image", pending: 100 - embedded, running: 0, failed: 1, done: embedded },
    { model: "something", role: "captioner", pending: 5, running: 0, failed: 0, done: 0 },
  ],
});

describe("the models' backlog", () => {
  it("lists the models of the roles it knows, in the roles' order, and the first with work", async () => {
    await freshApi();
    const work = await import("./modelwork");
    const lines = work.lines(progress(1, 30, 100));
    expect(lines.map((l) => l.role)).toEqual(["embedder:image", "tagger:image"]);
    expect(lines[1]).toEqual({ role: "tagger:image", model: "pixai-v0.9", done: 30, total: 100, left: 70, failed: 0 });
    expect(work.working(progress(1, 30, 100))?.role).toBe("tagger:image");
    expect(work.working(progress(1, 100, 100))).toBeNull();
    expect(work.leftInAll(progress(1, 30, 40))).toBe(130);
  });

  it("estimates the time left from the last ten minutes, once a minute of them is known", async () => {
    await freshApi();
    const work = await import("./modelwork");
    let samples = work.addSample([], { at: 0, done: 0 });
    expect(work.leftMs(samples, 100)).toBeNull();
    samples = work.addSample(samples, { at: 30_000, done: 10 });
    expect(work.leftMs(samples, 100)).toBeNull(); // half a minute says too little
    samples = work.addSample(samples, { at: 60_000, done: 20 });
    expect(work.leftMs(samples, 100)).toBe(300_000); // 20 files a minute: 5 minutes
    samples = work.addSample(samples, { at: 11 * 60_000, done: 220 });
    expect(samples.map((s) => s.at)).toEqual([60_000, 11 * 60_000]);
    expect(work.addSample(samples, { at: 12 * 60_000, done: 5 })).toEqual([{ at: 12 * 60_000, done: 5 }]);
  });

  it("follows describe.progress, keeping the newest", async () => {
    const { fake } = await freshApi();
    const work = await import("./modelwork");
    work.start();
    await vi.waitFor(() => expect(work.progress.value).not.toBeNull()); // the first read
    fake.describe(progress(3, 50, 100));
    expect(work.working()?.done).toBe(50);
    fake.describe(progress(2, 10, 100)); // older: dropped
    expect(work.working()?.done).toBe(50);
  });
});
