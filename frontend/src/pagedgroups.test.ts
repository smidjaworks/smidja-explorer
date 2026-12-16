// Lists of groups read a page at a time: the calls a read makes, "Show
// more" either way, and a read a newer one supersedes, which is stopped.

import { describe, expect, it, vi } from "vitest";
import { pagedGroups, readGroups } from "./pagedgroups";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

interface Page {
  groups: readonly number[];
  total: number;
}

/** A list of `total` groups, numbered from 0, served in pages; each call is noted as [offset, n]. */
function served(total: number) {
  const calls: [number, number][] = [];
  const read = (offset: number, n: number): Promise<Page> => {
    calls.push([offset, n]);
    const groups = Array.from({ length: Math.max(0, Math.min(n, total - offset)) }, (_, i) => offset + i);
    return Promise.resolve({ groups, total });
  };
  return { calls, read };
}

/** A call that answers when the test says, and notes whether it was stopped. */
function held() {
  let answer: (page: Page) => void = () => undefined;
  const stopped = { value: false };
  const promise = Object.assign(new Promise<Page>((yes) => (answer = yes)), {
    cancel: () => (stopped.value = true),
  });
  return { promise, answer, stopped };
}

describe("readGroups", () => {
  it("reads in calls of at most callMax until it has as many as wanted or none is left", async () => {
    const list = served(250);
    expect((await readGroups(list.read, 0, 230, 100)).groups).toHaveLength(230);
    expect(list.calls).toEqual([
      [0, 100],
      [100, 100],
      [200, 30],
    ]);
    expect((await readGroups(list.read, 240, 20, 100)).groups).toEqual([
      240, 241, 242, 243, 244, 245, 246, 247, 248, 249,
    ]);
  });

  it("goes on past what it wanted until `until` holds", async () => {
    const list = served(1000);
    const page = await readGroups(list.read, 0, 100, 100, (got) => got.includes(420));
    expect(page.groups).toHaveLength(500);
  });

  it("stops the call under way and makes no other when stopped", async () => {
    const first = held();
    const read = vi.fn((): Promise<Page> => first.promise);
    const reading = readGroups(read, 0, 300, 100);
    reading.cancel();
    expect(first.stopped.value).toBe(true);
    first.answer({ groups: [1, 2, 3], total: 300 });
    await expect(reading).rejects.toThrow();
    expect(read).toHaveBeenCalledOnce();
  });
});

describe("pagedGroups", () => {
  const options = (read: (q: string, offset: number, n: number) => Promise<Page>, more: "after" | "again") => {
    const took = vi.fn();
    const paged = pagedGroups({
      query: () => "q",
      read,
      page: 20,
      callMax: 100,
      took: (page: Page) => {
        took(page);
        paged.groups.value = page.groups;
        paged.total.value = page.total;
      },
      more,
    });
    return { paged, took };
  };

  it("adds the page after those shown, or reads the list again a page longer", async () => {
    const list = served(45);
    const after = options((_q, offset, n) => list.read(offset, n), "after");
    await after.paged.load();
    await after.paged.more();
    expect(after.paged.groups.value).toHaveLength(40);
    expect(list.calls.at(-1)).toEqual([20, 20]);
    expect(after.took).toHaveBeenCalledOnce();

    const again = options((_q, offset, n) => list.read(offset, n), "again");
    await again.paged.load();
    await again.paged.more();
    expect(again.paged.groups.value).toHaveLength(40);
    expect(list.calls.at(-1)).toEqual([0, 40]);
    expect(again.took).toHaveBeenCalledTimes(2);
  });

  it("stops a read that a newer one supersedes, and takes only the newer", async () => {
    const older = held();
    const list = served(45);
    let first = true;
    const { paged, took } = options((_q, offset, n) => {
      if (!first) return list.read(offset, n);
      first = false;
      return older.promise;
    }, "after");
    const one = paged.load();
    await paged.load();
    expect(older.stopped.value).toBe(true);
    older.answer({ groups: [99], total: 1 });
    await one;
    expect(took).toHaveBeenCalledOnce();
    expect(paged.groups.value).toHaveLength(20);
  });

  it("never adds a page of a new query to the groups of the old one", async () => {
    const list = served(45);
    const other = held();
    let query = "old";
    let first = true;
    const paged = pagedGroups({
      query: () => query,
      read: (q: string, offset, n): Promise<Page> => {
        if (q === "old") return list.read(offset, n);
        if (first) {
          first = false;
          return other.promise;
        }
        const groups = Array.from({ length: n }, (_, i) => 1000 + offset + i);
        return Promise.resolve({ groups, total: 500 });
      },
      page: 20,
      callMax: 100,
      took: (page: Page) => {
        paged.groups.value = page.groups;
        paged.total.value = page.total;
      },
      more: "after",
    });
    await paged.load();
    query = "new";
    const loading = paged.load();
    await paged.more();
    other.answer({ groups: [], total: 0 });
    await loading;
    expect(paged.groups.value).toEqual(Array.from({ length: 40 }, (_, i) => 1000 + i));
  });

  it("keeps why a read failed until one works", async () => {
    const list = served(45);
    let fails = true;
    const { paged } = options(
      (_q, offset, n) => (fails ? Promise.reject(new Error("disk gone")) : list.read(offset, n)),
      "after",
    );
    await paged.load();
    expect(paged.failed.value?.message).toBe("disk gone");
    expect(paged.groups.value).toBeNull();
    fails = false;
    await paged.load();
    expect(paged.failed.value).toBeNull();
    expect(paged.groups.value).toHaveLength(20);
  });
});
