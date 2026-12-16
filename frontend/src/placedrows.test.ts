// A long list read a page at a time: the pages a span of rows falls in,
// each asked for once, a failed one again when it comes back, and what a closed tab keeps.

import { describe, expect, it, vi } from "vitest";
import { firstPageAnd, pageAsks, pagesOf, placed } from "./placedrows";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("pagesOf", () => {
  it("is the pages a span of rows falls in", () => {
    expect(pagesOf(0, 0, 200)).toEqual([]);
    expect(pagesOf(190, 210, 200)).toEqual([0, 1]);
    expect(pagesOf(190, 410, 200)).toEqual([0, 1, 2]);
    expect(pagesOf(400, 401, 200)).toEqual([2]);
  });
});

describe("pageAsks", () => {
  it("asks for each page once, until the list is read again", () => {
    const asks = pageAsks(10);
    asks.reset([0]);
    expect(asks.want(0, 25)).toEqual([1, 2]);
    expect(asks.want(0, 25)).toEqual([]);
    asks.reset([0]);
    expect(asks.want(0, 25)).toEqual([1, 2]);
  });

  it("asks for a failed page again only once it was off the screen", () => {
    const asks = pageAsks(10);
    expect(asks.want(0, 5)).toEqual([0]);
    asks.failed(0);
    expect(asks.want(2, 7)).toEqual([]);
    expect(asks.want(10, 15)).toEqual([1]);
    expect(asks.want(0, 5)).toEqual([0]);
  });

  it("asks for a page that failed while off the screen as soon as it is back", () => {
    const asks = pageAsks(10);
    asks.want(0, 5);
    asks.want(10, 15);
    asks.failed(0);
    expect(asks.want(0, 5)).toEqual([0]);
  });
});

describe("firstPageAnd", () => {
  it("keeps the first page and the chosen row, the same map when nothing goes", () => {
    const rows = placed(new Map<number, string>(), 0, ["a", "b", "c", "d"]);
    expect([...firstPageAnd(rows, 2, 3).keys()]).toEqual([0, 1, 3]);
    expect(firstPageAnd(rows, 4, 0)).toBe(rows);
  });
});
