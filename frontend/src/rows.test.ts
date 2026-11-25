// The rows held for a big folder, over a fake API: past ROWS_KEPT the least
// recently wanted go, and come back when they are wanted again.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the rows of a big folder", () => {
  it("lets the rows scrolled far away go, and fetches them again when wanted", async () => {
    const { api, fake } = await freshApi();
    const s = await import("./state");
    const extra = s.ROWS_KEPT + 500;
    for (let id = 10_000; id < 10_000 + extra; id++) fake.addFile(6, id);
    await s.openDir(6);
    const ids = s.ids.value;
    const top = ids.slice(0, 100);
    s.need(top);
    await vi.waitFor(() => expect(s.row(top[0] ?? 0)).toBeDefined());
    for (let from = 100; from < ids.length; from += 500) {
      const page = ids.slice(from, from + 500);
      s.need(page);
      await vi.waitFor(() => expect(s.row(page[0] ?? 0)).toBeDefined());
    }
    expect(s.row(top[0] ?? 0)).toBeUndefined();
    expect(s.row(ids.at(-1) ?? 0)).toBeDefined();
    api.rows.mockClear();
    s.need(top);
    await vi.waitFor(() => expect(s.row(top[0] ?? 0)).toBeDefined());
    expect(api.rows).toHaveBeenCalledWith(top);
  });

  it("keeps the rows wanted again lately", async () => {
    const { fake } = await freshApi();
    const s = await import("./state");
    for (let id = 10_000; id < 10_000 + s.ROWS_KEPT + 200; id++) fake.addFile(6, id);
    await s.openDir(6);
    const ids = s.ids.value;
    const first = ids.slice(0, s.ROWS_KEPT);
    s.need(first);
    await vi.waitFor(() => expect(s.row(first.at(-1) ?? 0)).toBeDefined());
    s.need([ids[0] ?? 0]); // wanted again: now the newest
    const rest = ids.slice(s.ROWS_KEPT);
    s.need(rest);
    await vi.waitFor(() => expect(s.row(rest[0] ?? 0)).toBeDefined());
    expect(s.row(ids[0] ?? 0)).toBeDefined();
    expect(s.row(ids[1] ?? 0)).toBeUndefined();
  });
});
