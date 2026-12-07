// The File log tab's state (board 62) over a fake API: the days and their
// arrows, the query each filter makes, the pages, the summary, the step
// a History row narrows it to, and the bar of a slow read.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";
import { fileLogEntryOf } from "./test/fakeFileWork";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const NOW = new Date(2026, 11, 1, 15).getTime();
const day = (d: number, h = 12): number => new Date(2026, 10, d, h).getTime(); // a day of November

/** Fresh modules with `count` changes, one a minute back from 14:59 today, every fifth failed and every tenth of step 7. */
async function fresh(count: number) {
  const { api, fake } = await freshApi();
  fake.fileWork.entries = Array.from({ length: count }, (_, i) =>
    fileLogEntryOf({
      seq: 2 * (count - i),
      startMs: NOW - (i + 1) * 60_000,
      result: i % 5 === 0 ? "failed" : "ok",
      step: i % 10 === 0 ? 7 : 0,
      by: i % 2 === 0 ? "job.import" : "ui.rename",
    }),
  );
  const fv = await import("./filelogview");
  fv.openOn();
  fv.days.value = fv.dayOf(NOW);
  return { api, fake, fv };
}

describe("the days", () => {
  it("step a day, or a whole range, and never past today", async () => {
    const { fv } = await fresh(0);
    const today = fv.dayOf(NOW);
    expect(fv.canStepAfter(today, NOW)).toBe(false);
    expect(fv.stepDays(today, 1, NOW)).toEqual(today);
    const before = fv.stepDays(today, -1, NOW);
    expect(before.first).toBe(new Date(2026, 10, 30).getTime());
    expect(fv.canStepAfter(before, NOW)).toBe(true);
    const week = fv.presetDays("last7", NOW);
    expect([week.first, week.last]).toEqual([new Date(2026, 10, 25).getTime(), new Date(2026, 11, 1).getTime()]);
    const earlier = fv.stepDays(week, -1, NOW);
    expect([earlier.first, earlier.last, earlier.preset]).toEqual([
      new Date(2026, 10, 18).getTime(),
      new Date(2026, 10, 24).getTime(),
      "chosen",
    ]);
    const all = fv.presetDays("all", NOW);
    expect(fv.stepDays(all, -1, NOW)).toBe(all);
    expect(fv.canStepAfter(all, NOW)).toBe(false);
  });

  it("chosen in either order make a range, or one day", async () => {
    const { fv } = await fresh(0);
    expect(fv.chosenDays(day(24), day(20))).toEqual({
      first: new Date(2026, 10, 20).getTime(),
      last: new Date(2026, 10, 24).getTime(),
      preset: "chosen",
    });
    expect(fv.chosenDays(day(24, 9), day(24, 20)).preset).toBe("day");
  });
});

describe("the query", () => {
  it("asks for the changes of the day by default, a page at a time", async () => {
    const { fv } = await fresh(0);
    const d = fv.dayOf(NOW);
    expect(fv.queryOf(fv.NO_FILTERS, d, 0, 0)).toEqual({
      before: 0,
      limit: fv.PAGE,
      kind: "change",
      op: null,
      result: null,
      by: null,
      job: "",
      step: 0,
      from: d.first,
      to: new Date(2026, 11, 2).getTime(),
      path: "",
    });
  });

  it("turns each filter into what Go reads", async () => {
    const { fv } = await fresh(0);
    const all = fv.presetDays("all", NOW);
    const q = (f: Partial<typeof fv.NO_FILTERS>) => fv.queryOf({ ...fv.NO_FILTERS, ...f }, all, 0, 0);
    expect(q({ what: "written" })).toMatchObject({ kind: "change", op: ["create", "commit"] });
    expect(q({ what: "reads" })).toMatchObject({ kind: "read", op: null });
    expect(q({ what: "all" })).toMatchObject({ kind: "", op: null, from: 0, to: 0 });
    expect(q({ result: "notOk" }).result).toEqual(["failed", "refused", "stopped", "unfinished"]);
    expect(q({ by: "scans" }).by).toEqual(["job.scan", "job.watch"]);
    expect(q({ what: "outside" })).toMatchObject({ kind: "outside", op: null });
    expect(q({ what: "outside.gone" })).toMatchObject({ kind: "outside", op: ["outside.gone"] });
    expect(q({ by: "outside" }).by).toEqual(["outside"]);
    expect(fv.isOutside("outside.moved")).toBe(true);
    expect(fv.isOutside("changes")).toBe(false);
    expect(q({ path: "  Armor " }).path).toBe("Armor");
    expect(fv.filtered({ ...fv.NO_FILTERS, path: " " })).toBe(false);
    expect(fv.filtered({ ...fv.NO_FILTERS, by: "ui.undo" })).toBe(true);
  });
});

describe("reading", () => {
  it("reads the newest page and the day's summary, and the next page on asking", async () => {
    const { api, fv } = await fresh(450);
    await fv.load();
    expect(fv.entries.value).toHaveLength(fv.PAGE);
    expect(fv.chosen.value).toBe(900);
    expect(fv.totalOf(fv.summary.value)).toBe(450);
    expect(fv.summary.value?.results).toEqual({ ok: 360, failed: 90 });
    await fv.more();
    await fv.more();
    expect(fv.entries.value).toHaveLength(450);
    expect(fv.next.value).toBe(0);
    await fv.more();
    expect(api.fileLogEntries).toHaveBeenCalledTimes(3);
  });

  it("reads again when a filter changes, keeping the chosen entry when it is still there", async () => {
    const { fv } = await fresh(20);
    await fv.load();
    fv.choose(5);
    expect(fv.chosen.value).toBe(30);
    await fv.setFilter("result", "failed");
    expect(fv.entries.value.map((e) => e.seq)).toEqual([40, 30, 20, 10]);
    expect(fv.chosen.value).toBe(30);
    await fv.setFilter("by", "app.start");
    expect(fv.entries.value).toHaveLength(0);
    expect(fv.chosen.value).toBe(0);
    await fv.clearFilters();
    expect(fv.entries.value).toHaveLength(20);
  });

  it("narrows to a step over all the log keeps, and Clear the filters widens it", async () => {
    const { fv } = await fresh(30);
    fv.openOn(7);
    await fv.load();
    expect(fv.days.value.preset).toBe("all");
    expect(fv.entries.value.map((e) => e.seq)).toEqual([60, 40, 20]);
    await fv.clearFilters();
    expect(fv.step.value).toBe(0);
    expect(fv.entries.value).toHaveLength(30);
  });

  it("shows the bar of a read only when it is slow, with how far it has gone", async () => {
    vi.useFakeTimers();
    try {
      const { api, fake, fv } = await fresh(3);
      let answer: (p: Awaited<ReturnType<typeof api.fileLogEntries>>) => void = () => undefined;
      api.fileLogEntries.mockImplementationOnce(() => new Promise((resolve) => (answer = resolve)));
      const reading = fv.load();
      fake.fileLogReading({ read: 1, of: 10 });
      expect(fv.reading.value).toBe(true);
      expect(fv.slow.value).toBe(false);
      vi.advanceTimersByTime(fv.SLOW_MS);
      expect(fv.slow.value).toBe(true);
      expect(fv.progress.value).toEqual({ read: 1, of: 10 });
      answer({ entries: [], next: 0 });
      await reading;
      expect(fv.slow.value).toBe(false);
      expect(fv.progress.value).toBeNull();
    } finally {
      vi.useRealTimers();
    }
  });

  it("keeps the bar while a newer read goes on after an older one ended", async () => {
    const { api, fv } = await fresh(3);
    let second: (p: Awaited<ReturnType<typeof api.fileLogEntries>>) => void = () => undefined;
    api.fileLogEntries.mockImplementationOnce(async () => ({ entries: [], next: 0 }));
    api.fileLogEntries.mockImplementationOnce(() => new Promise((resolve) => (second = resolve)));
    const older = fv.load();
    const newer = fv.load();
    await older;
    expect(fv.reading.value).toBe(true);
    second({ entries: [], next: 0 });
    await newer;
    expect(fv.reading.value).toBe(false);
  });

  it("shows the file of an entry in Explorer through Go", async () => {
    const { api, fv } = await fresh(1);
    fv.reveal(fileLogEntryOf({ seq: 41 }));
    expect(api.revealFileLogEntry).toHaveBeenCalledWith(41);
  });
});

describe("the popover's days and the path field", () => {
  it("reads a day written as a date or as words, and nothing else", async () => {
    const { fv } = await fresh(0);
    expect(fv.parseDay("2026-11-24")).toBe(new Date(2026, 10, 24).getTime());
    expect(fv.parseDay("24 November 2026")).toBe(new Date(2026, 10, 24).getTime());
    expect(fv.parseDay("2026-02-30")).toBeNull();
    expect(fv.parseDay("someday")).toBeNull();
  });

  it("reads again a moment after the last key", async () => {
    vi.useFakeTimers();
    try {
      const { api, fv } = await fresh(3);
      fv.typePath("arm");
      fv.typePath("armor");
      expect(fv.filters.value.path).toBe("armor");
      expect(api.fileLogEntries).not.toHaveBeenCalled();
      vi.advanceTimersByTime(fv.TYPE_MS);
      expect(api.fileLogEntries).toHaveBeenCalledTimes(1);
      expect(api.fileLogEntries.mock.calls[0]?.[0].path).toBe("armor");
    } finally {
      vi.useRealTimers();
    }
  });
});
