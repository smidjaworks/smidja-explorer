// The rows held for a big folder, over a fake API: past ROWS_KEPT the least
// recently wanted go, and come back when they are wanted again.

import { describe, expect, it, vi } from "vitest";
import { freshApi, startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the rows of a big folder", () => {
  it("lets the rows scrolled far away go, and fetches them again when wanted", async () => {
    const { api, fake } = await freshApi();
    const s = await import("./state");
    const rows = await import("./rows");
    const extra = rows.ROWS_KEPT + 500;
    for (let id = 10_000; id < 10_000 + extra; id++) fake.addFile(6, id);
    await s.openDir(6);
    const ids = s.ids.value;
    const top = ids.slice(0, 100);
    rows.need(top);
    await vi.waitFor(() => expect(rows.row(top[0] ?? 0)).toBeDefined());
    for (let from = 100; from < ids.length; from += 500) {
      const page = ids.slice(from, from + 500);
      rows.need(page);
      await vi.waitFor(() => expect(rows.row(page[0] ?? 0)).toBeDefined());
    }
    expect(rows.row(top[0] ?? 0)).toBeUndefined();
    expect(rows.row(ids.at(-1) ?? 0)).toBeDefined();
    api.rows.mockClear();
    rows.need(top);
    await vi.waitFor(() => expect(rows.row(top[0] ?? 0)).toBeDefined());
    expect(api.rows).toHaveBeenCalledWith(top);
  });

  it("keeps the rows wanted again lately", async () => {
    const { fake } = await freshApi();
    const s = await import("./state");
    const rows = await import("./rows");
    for (let id = 10_000; id < 10_000 + rows.ROWS_KEPT + 200; id++) fake.addFile(6, id);
    await s.openDir(6);
    const ids = s.ids.value;
    const first = ids.slice(0, rows.ROWS_KEPT);
    rows.need(first);
    await vi.waitFor(() => expect(rows.row(first.at(-1) ?? 0)).toBeDefined());
    rows.need([ids[0] ?? 0]); // wanted again: now the newest
    const rest = ids.slice(rows.ROWS_KEPT);
    rows.need(rest);
    await vi.waitFor(() => expect(rows.row(rest[0] ?? 0)).toBeDefined());
    expect(rows.row(ids[0] ?? 0)).toBeDefined();
    expect(rows.row(ids[1] ?? 0)).toBeUndefined();
  });
});

describe("the rows of the list on screen", () => {
  it("fetches the rows asked for once, and drops them with the list", async () => {
    const { s, api, rows } = await startedApp();
    rows.need([101, 102]);
    rows.need([102, 103]);
    await vi.waitFor(() => expect(rows.row(103)?.name).toBe("file_103.png"));
    expect(api.rows.mock.calls).toEqual([[[101, 102]], [[103]]]);
    await s.openDir(5);
    expect(rows.row(101)).toBeUndefined();
  });

  it("keeps the rows of files still there, and lets those of files that left go", async () => {
    const { fake, s, rows } = await startedApp();
    rows.need([103, 102, 101]);
    await vi.waitFor(() => expect(rows.row(101)).toBeDefined());
    fake.removeFile(101);
    s.changedOnDisk([4]);
    await vi.waitFor(() => expect(s.ids.value).toEqual([103, 102]));
    expect(rows.row(103)).toBeDefined(); // held until it is fetched again, so nothing blinks
    expect(rows.row(101)).toBeUndefined();
  });

  it("shows a changed row at once, and reads again only the rows it holds", async () => {
    const { api, rows } = await startedApp();
    rows.need([101]);
    await vi.waitFor(() => expect(rows.row(101)).toBeDefined());
    const held = rows.row(101);
    if (!held) throw new Error("no row");
    const version = rows.rowsVersion.value;
    rows.rowChanged({ ...held, name: "renamed.png" });
    expect(rows.row(101)?.name).toBe("renamed.png");
    expect(rows.rowsVersion.value).toBe(version + 1);
    api.rows.mockClear();
    rows.reread([101, 102]);
    expect(api.rows).toHaveBeenCalledWith([101]);
    await vi.waitFor(() => expect(rows.row(101)?.name).toBe("file_101.png"));
    api.rows.mockClear();
    rows.reread([102]);
    expect(api.rows).not.toHaveBeenCalled();
  });

  it("drops an answer that comes after the list was replaced", async () => {
    const { rows } = await startedApp();
    rows.need([101]);
    rows.forget();
    rows.listReplaced();
    await new Promise((done) => setTimeout(done, 0));
    expect(rows.row(101)).toBeUndefined();
  });

  it("reads again the rows whose thumbnail had failed, once thumbnails are stored", async () => {
    const { api, rows } = await startedApp();
    rows.need([101, 102]);
    await vi.waitFor(() => expect(rows.row(102)).toBeDefined());
    const held = rows.row(101);
    if (!held) throw new Error("no row");
    rows.rowChanged({ ...held, thumbFailed: "decode_failed" });
    api.rows.mockClear();
    rows.thumbsReady([101, 102], false);
    expect(api.rows).toHaveBeenCalledWith([101]);
    api.rows.mockClear();
    rows.rowChanged({ ...held, thumbFailed: "decode_failed" });
    rows.thumbsReady([], true);
    expect(api.rows).toHaveBeenCalledWith([101]);
  });
});

describe("the rows kept through a read again", () => {
  it("keeps at most ROWS_KEPT, those fetched first, and a row fetched again is no longer a stand-in", async () => {
    const { fake } = await freshApi();
    const s = await import("./state");
    const rows = await import("./rows");
    const extra = rows.ROWS_KEPT + 1000;
    for (let id = 10_000; id < 10_000 + extra; id++) fake.addFile(6, id);
    await s.openDir(6);
    const ids = s.ids.value;
    const all = new Set(ids);
    const first = ids.slice(0, rows.ROWS_KEPT);
    rows.need(first);
    await vi.waitFor(() => expect(rows.row(first.at(-1) ?? 0)).toBeDefined());
    rows.keepOnly(all); // every row now a stand-in
    const rest = ids.slice(rows.ROWS_KEPT);
    rows.need(rest);
    await vi.waitFor(() => expect(rows.row(rest.at(-1) ?? 0)).toBeDefined());
    rows.keepOnly(all);
    const held = ids.filter((id) => rows.row(id) !== undefined);
    expect(held.length).toBe(rows.ROWS_KEPT);
    expect(rest.every((id) => rows.row(id) !== undefined)).toBe(true); // fetched last: kept first
    expect(rows.row(first.at(-1) ?? 0)).toBeDefined(); // the stand-ins most recently wanted next
    expect(rows.row(first[0] ?? 0)).toBeUndefined();
  });
});
