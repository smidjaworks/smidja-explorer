// The Batches tab's state (board 52) over a fake API: month runs, pages
// read as they come on screen, the sort's first way and its turn, and what
// the tab keeps between runs.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";
import { batchOf } from "./test/fakeSources";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** A fake library with `count` batches a day apart, the newest on 1 Dec 2026. */
async function fresh(count: number) {
  const { api, fake } = await freshApi();
  const day = 24 * 3600 * 1000;
  const newest = new Date(2026, 11, 1, 12).getTime();
  fake.sources.batches = Array.from({ length: count }, (_, i) => batchOf({ id: i + 1, startMs: newest - i * day }));
  const bl = await import("./batchlist");
  bl.query.value = bl.DEFAULT;
  return { api, fake, bl };
}

describe("the runs of the list", () => {
  it("are a month each by date, in order, else one flat run", async () => {
    const { bl } = await fresh(0);
    const sum = {
      total: 5,
      all: 9,
      sites: [],
      months: [
        { startMs: 2, batches: 2 },
        { startMs: 1, batches: 3 },
      ],
    };
    expect(bl.runsOf(sum).map((r) => [r.startMs, r.places])).toEqual([
      [2, [0, 1]],
      [1, [2, 3, 4]],
    ]);
    expect(bl.runsOf({ ...sum, months: [] })).toEqual([{ key: "all", startMs: undefined, places: [0, 1, 2, 3, 4] }]);
  });

  it("read their pages only as they come on screen, once each", async () => {
    const { api, bl } = await fresh(450);
    await bl.load();
    expect(bl.summary.value?.total).toBe(450);
    const months = bl.summary.value?.months.map((m) => m.batches) ?? [];
    expect(months.slice(0, 3)).toEqual([1, 30, 31]);
    expect(months.reduce((a, b) => a + b, 0)).toBe(450);
    expect(bl.rows.value.size).toBe(bl.PAGE);
    bl.want(190, 410);
    bl.want(300, 320);
    await vi.waitFor(() => expect(bl.rows.value.size).toBe(450));
    expect(api.batchList).toHaveBeenCalledTimes(3);
    expect(api.batchList).toHaveBeenLastCalledWith(bl.query.value, 400, bl.PAGE);
  });
});

describe("the list read again", () => {
  it("in place keeps the rows on screen far down, and the batch chosen", async () => {
    const { bl } = await fresh(700);
    await bl.load();
    bl.want(500, 520);
    await vi.waitFor(() => expect(bl.rows.value.has(500)).toBe(true));
    bl.choose(510);
    await bl.reload();
    expect([0, 500, 519].map((place) => bl.rows.value.get(place)?.id)).toEqual([1, 501, 520]);
    expect(bl.chosen()?.id).toBe(511);
  });

  it("is not read again by a filter picked that is on already", async () => {
    const { api, bl } = await fresh(700);
    await bl.load();
    bl.want(500, 520);
    await vi.waitFor(() => expect(bl.rows.value.has(500)).toBe(true));
    await bl.setSite(bl.query.value.site);
    expect(api.batchList).toHaveBeenCalledTimes(2);
    expect(bl.rows.value.has(500)).toBe(true);
  });

  it("asks again for a page that came on screen while it was read", async () => {
    const { api, bl } = await fresh(450);
    await bl.load();
    const sum = await api.batchSummary(bl.query.value);
    let answer: () => void = () => undefined;
    api.batchSummary.mockImplementationOnce(() => new Promise((done) => (answer = () => done(sum))));
    const read = bl.load();
    bl.want(200, 220);
    await vi.waitFor(() => expect(bl.rows.value.has(210)).toBe(true));
    answer();
    await read;
    await vi.waitFor(() => expect(bl.rows.value.has(210)).toBe(true));
  });
});

describe("a page whose read failed", () => {
  it("is asked again when it next comes on screen, not while it stays there", async () => {
    const { api, bl } = await fresh(450);
    await bl.load();
    api.batchList.mockRejectedValueOnce(new Error("disk gone"));
    bl.want(190, 210);
    const problem = await import("./problem");
    await vi.waitFor(() => expect(problem.problem.value).not.toBeNull());
    bl.want(195, 215);
    expect(api.batchList).toHaveBeenCalledTimes(2);
    bl.want(0, 20);
    bl.want(190, 210);
    await vi.waitFor(() => expect(bl.rows.value.size).toBe(400));
    expect(api.batchList).toHaveBeenCalledTimes(3);
  });
});

describe("the sort", () => {
  it("sorts names A to Z and counts most first, and a second press turns it", async () => {
    const { bl } = await fresh(0);
    const byFiles = bl.sortedBy(bl.DEFAULT, "files");
    expect(byFiles).toMatchObject({ sort: "files", ascending: false });
    expect(bl.sortedBy(byFiles, "files").ascending).toBe(true);
    expect(bl.sortedBy(byFiles, "name")).toMatchObject({ sort: "name", ascending: true });
    expect(bl.sortedBy(bl.DEFAULT, "date").ascending).toBe(true);
  });

  it("drops the month groups once the list is sorted by anything but the date", async () => {
    const { bl } = await fresh(40);
    await bl.load();
    expect(bl.runs.value.length).toBeGreaterThan(1);
    await bl.sortBy("files");
    expect(bl.runs.value).toHaveLength(1);
    expect(bl.runs.value[0]?.startMs).toBeUndefined();
  });

  it("keeps the chosen batch chosen when it is still near the top", async () => {
    const { bl } = await fresh(10);
    await bl.load();
    bl.choose(3);
    const chosen = bl.chosen()?.id;
    await bl.sortBy("date");
    expect(bl.chosen()?.id).toBe(chosen);
    expect(bl.cursor.value).toBe(6);
    await bl.setFind("no such batch");
    expect(bl.cursor.value).toBe(0);
  });
});

describe("what the tab keeps", () => {
  it("keeps the sort and the filters, not the find", async () => {
    const { bl } = await fresh(0);
    bl.query.value = { find: "armor", site: "pixiv", when: "month", sort: "files", ascending: true };
    const kept = bl.kept();
    bl.query.value = bl.DEFAULT;
    bl.restore(kept);
    expect(bl.query.value).toEqual({ find: "", site: "pixiv", when: "month", sort: "files", ascending: true });
  });

  it("takes back the defaults for what does not read", async () => {
    const { bl } = await fresh(0);
    bl.restore('{"site": 3, "when": "someday", "sort": "colour", "ascending": "yes"}');
    expect(bl.query.value).toEqual(bl.DEFAULT);
    bl.restore("not json");
    expect(bl.query.value).toEqual(bl.DEFAULT);
  });
});

describe("a closed tab", () => {
  it("keeps its first page and the chosen row, so opened again it shows them at once", async () => {
    const { bl } = await fresh(450);
    await bl.load();
    bl.want(0, 450);
    await vi.waitFor(() => expect(bl.rows.value.size).toBe(450));
    bl.choose(300);
    bl.closed();
    expect(bl.rows.value.size).toBe(bl.PAGE + 1);
    expect(bl.chosen()?.id).toBe(301);
    const first = [...bl.rows.value.values()].slice(0, 3);
    const again = bl.load();
    expect([...bl.rows.value.values()].slice(0, 3)).toEqual(first);
    await again;
    expect(bl.rows.value.size).toBe(bl.PAGE);
    expect(bl.rows.value.get(0)).toEqual(first[0]);
  });
});
