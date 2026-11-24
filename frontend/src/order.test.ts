import { describe, expect, it } from "vitest";
import type { SortBy } from "./api";
import * as ord from "./order";

const added: SortBy = { key: "created", ascending: false };
const name: SortBy = { key: "name", ascending: true };
const size: SortBy = { key: "size", ascending: false };

describe("one key", () => {
  it("starts in its natural direction: names A to Z, dates newest and sizes largest first", () => {
    expect(ord.only([added], "name")).toEqual([name]);
    expect(ord.only([name], "size")).toEqual([size]);
    expect(ord.only([name], "kind")).toEqual([{ key: "kind", ascending: true }]);
  });

  it("turns round when it is chosen again while alone, and stands alone when chosen among several", () => {
    expect(ord.only([name], "name")).toEqual([{ key: "name", ascending: false }]);
    expect(ord.only([name, size], "name")).toEqual([name]);
  });
});

describe("several keys", () => {
  it("adds a key after the others, turns one already there, and keeps to three", () => {
    expect(ord.after([name], "size")).toEqual([name, size]);
    expect(ord.after([name, size], "name")).toEqual([{ key: "name", ascending: false }, size]);
    expect(ord.after([name, size, added], "kind")).toEqual([name, size, added]);
  });

  it("swaps two rows when a row is given the key of another", () => {
    expect(ord.setKey([name, size], 0, "size")).toEqual([size, name]);
    expect(ord.setKey([name, size], 1, "ext")).toEqual([name, { key: "ext", ascending: true }]);
  });

  it("adds the first key not used, takes a row out but never the first, and goes back to one key", () => {
    expect(ord.addKey([added])).toEqual([added, { key: "modified", ascending: false }]);
    expect(ord.addKey([added, name, size])).toEqual([added, name, size]);
    expect(ord.remove([name, size], 1)).toEqual([name]);
    expect(ord.remove([name, size], 0)).toEqual([name, size]);
    expect(ord.firstOnly([name, size])).toEqual([name]);
    expect(ord.setDirection([name, size], 1, true)).toEqual([name, { key: "size", ascending: true }]);
  });

  it("says where a key is and which way it runs", () => {
    expect(ord.place([name, size], "size")).toEqual({ at: 2, ascending: false });
    expect(ord.place([name], "kind")).toBeUndefined();
  });
});

describe("an order from the Go side", () => {
  it("leaves out keys the UI does not know, a key used twice and a fourth key", () => {
    const sent = [
      { key: "kind", ascending: true },
      { key: "colour", ascending: true },
      { key: "kind", ascending: false },
      { key: "name", ascending: true },
      { key: "size", ascending: false },
      { key: "ext", ascending: true },
    ];
    expect(ord.valid(sent)).toEqual([{ key: "kind", ascending: true }, name, size]);
    expect(ord.valid(null)).toEqual([]);
  });
});
