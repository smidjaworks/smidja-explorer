// The rows of the files a grid draws, over a fake API: read once drawn, the
// least recently drawn going first, read again while held, and gone for good once cleared.

import { describe, expect, it, vi } from "vitest";
import type { FileRow } from "./api";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** Rows held at most `max`, over a new fake disk. */
async function holding(max: number) {
  const { api } = await freshApi();
  const { drawnRows } = await import("./drawnrows");
  return { api, rows: drawnRows(max) };
}

const idsOf = (list: readonly FileRow[]): number[] => list.map((r) => r.id);

describe("drawnRows", () => {
  it("reads what is not held, and lets the least recently drawn go", async () => {
    const { api, rows } = await holding(3);
    await rows.need([101, 102, 103]);
    await rows.need([101, 104]);
    expect(api.rows).toHaveBeenLastCalledWith([104]);
    expect(idsOf(rows.all())).toEqual([103, 101, 104]);
    expect(rows.row(102)).toBeUndefined();
  });

  it("reads again only the rows it holds", async () => {
    const { api, rows } = await holding(10);
    await rows.need([101, 102]);
    await rows.reread([102, 103]);
    expect(api.rows).toHaveBeenLastCalledWith([102]);
    await rows.reread();
    expect(api.rows).toHaveBeenLastCalledWith([101, 102]);
    rows.keepOnly([102]);
    expect(idsOf(rows.all())).toEqual([102]);
  });

  it("takes no answer asked for before it was cleared, and tries a failed read again", async () => {
    const { api, rows } = await holding(10);
    const reading = rows.need([101]);
    rows.clear();
    await reading;
    expect(rows.all()).toEqual([]);
    api.rows.mockRejectedValueOnce(new Error("disk gone"));
    await rows.need([101]);
    expect(rows.row(101)).toBeUndefined();
    await rows.need([101]);
    expect(rows.row(101)?.id).toBe(101);
  });
});
