// The card "Measured on this computer" (board 218): its rows and the
// lines Copy details adds, from what Go measured.

import { describe, expect, it, vi } from "vitest";
import { figureLines, isEmpty, jobLines, measuredText, storeLines, timeText, workerLines } from "./measured";
import { metricRowOf, metricsOf } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** A day's figures: thumbnails and a slow decode, two databases, a job and thumbnails served. */
const busy = metricsOf({
  steps: 3,
  worker: [
    metricRowOf({ name: "thumbnail", count: 41882, p50Ms: 14, p95Ms: 38, series: [12, 14, 31] }),
    metricRowOf({ name: "header", count: 1204, p50Ms: 62, p95Ms: 310, series: [] }),
  ],
  stores: [metricRowOf({ name: "library", count: 48210, p50Ms: 0.42, p95Ms: 412, slow: 3, series: [800, 0, 12] })],
  jobs: [metricRowOf({ name: "palette", count: 40, files: 9600, lastMs: 31_000 })],
  thumbs: metricRowOf({ name: "", count: 41882, p50Ms: 3 }),
});

describe("measured", () => {
  it("writes times in the unit that reads best", () => {
    expect([0.42, 14, 310, 1800, 125_000].map(timeText)).toEqual(["0.4 ms", "14 ms", "310 ms", "1.8 s", "2 min"]);
  });

  it("names each call and says in words when its slow ones pass the limit", () => {
    const [thumb, header] = workerLines(busy);
    expect(thumb).toMatchObject({ name: "Thumbnail", count: "41,882", p50: "14 ms", p95: "38 ms", over: false });
    expect(thumb?.seriesLabel).toMatch(/^Thumbnail: 12 ms to 31 ms since /);
    expect(header).toMatchObject({ name: "File header", p95: "310 ms, over 250 ms", over: true });
    expect(header?.seriesLabel).toBe("Not measured yet");
  });

  it("gives the databases their file and their slow queries, the line the queries of each step", () => {
    const [library] = storeLines(busy);
    expect(library).toMatchObject({ name: "Database (library.db)", p50: "0.4 ms", slow: "3", over: true });
    expect(library?.seriesLabel).toBe("Database (library.db): 0 to 800 queries each five minutes");
  });

  it("lists the background work, then the thumbnails served", () => {
    expect(jobLines(busy)).toEqual([
      { key: "palette", name: "Colour palettes", passes: "40", files: "9,600", last: "31 s" },
      { key: "thumbs-served", name: "Thumbnails served", passes: "—", files: "41,882", last: "most 3 ms" },
    ]);
  });

  it("writes memory as a size and counts as numbers", () => {
    const [heap, goroutines] = figureLines(busy);
    expect(heap).toMatchObject({ name: "Memory in use", now: "240 MB", most: "252 MB" });
    expect(goroutines).toMatchObject({ name: "Goroutines", now: "64", most: "212" });
  });

  it("is empty until a call, a query, a pass or a thumbnail was measured", () => {
    expect(isEmpty(metricsOf())).toBe(true);
    expect(isEmpty(busy)).toBe(false);
    expect(measuredText(metricsOf()).slice(1)).toEqual(["Nothing measured yet"]);
  });

  it("copies the figures since the start, a line a row", () => {
    const text = measuredText(busy);
    expect(text[0]).toMatch(/^Measured on this computer \(since .+, read .+\)$/);
    expect(text).toContain("Thumbnail: 41,882 calls, most take 14 ms, slow ones take 38 ms");
    expect(text).toContain(
      "Database (library.db): 48,210 queries, most take 0.4 ms, slow ones take 412 ms, over 250 ms, slow 3",
    );
    expect(text).toContain("Colour palettes: passes 40, files 9,600, last took 31 s");
    expect(text).toContain("Memory in use: 240 MB (most today 252 MB)");
  });
});
