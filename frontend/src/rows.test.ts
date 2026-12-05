// The rows held for a big folder, over a fake API: past ROWS_KEPT the least
// recently wanted go, and come back when they are wanted again.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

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
