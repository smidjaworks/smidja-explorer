// The order of the open folder over a fake API: stored with the folder,
// several keys, the default order and a folder that follows it.

import { afterEach, describe, expect, it, vi } from "vitest";
import type { SortBy } from "./api";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

afterEach(() => vi.useRealTimers());

describe("the order of a folder", () => {
  const kindThenName: SortBy[] = [
    { key: "kind", ascending: true },
    { key: "name", ascending: true },
  ];

  it("is stored with the folder and comes back when the folder is opened again", async () => {
    const { s, api, sorting } = await startedApp();
    sorting.pickOrder(kindThenName);
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ order: kindThenName })),
    );
    expect(api.setOrder).toHaveBeenLastCalledWith(4, kindThenName);
    expect(sorting.ownOrder.value).toBe(true);
    await s.openDir(5);
    expect(sorting.order.value).toEqual([{ key: "created", ascending: false }]);
    expect(sorting.ownOrder.value).toBe(false);
    s.goBack();
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
    await vi.waitFor(() => expect(sorting.order.value).toEqual(kindThenName));
    expect(sorting.ownOrder.value).toBe(true);
  });

  it("adds a key after the others with thenSort, and goes back to the default", async () => {
    const { api, sorting } = await startedApp();
    sorting.setSort("name");
    sorting.thenSort("size");
    expect(sorting.order.value).toEqual([
      { key: "name", ascending: true },
      { key: "size", ascending: false },
    ]);
    sorting.useDefaultOrder();
    expect(sorting.order.value).toEqual([{ key: "created", ascending: false }]);
    expect(sorting.ownOrder.value).toBe(false);
    expect(api.setOrder).toHaveBeenLastCalledWith(4, []);
  });

  it("follows a new default order, unless it has its own", async () => {
    const { boot, sorting } = await startedApp();
    const held = boot.info.value;
    if (!held) throw new Error("not booted");
    boot.info.value = { ...held, settings: { ...held.settings, defaultOrder: [{ key: "size", ascending: true }] } };
    sorting.followDefault();
    expect(sorting.order.value).toEqual([{ key: "size", ascending: true }]);
    sorting.setSort("name");
    boot.info.value = { ...held, settings: { ...held.settings, defaultOrder: [{ key: "ext", ascending: true }] } };
    sorting.followDefault();
    expect(sorting.order.value).toEqual([{ key: "name", ascending: true }]);
  });

  it("turns the order around when the chosen sort key is chosen again", async () => {
    const { api, sorting } = await startedApp();
    sorting.setSort("name");
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(
        4,
        expect.objectContaining({ order: [{ key: "name", ascending: true }] }),
      ),
    );
    sorting.setSort("name");
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(
        4,
        expect.objectContaining({ order: [{ key: "name", ascending: false }] }),
      ),
    );
    sorting.setSort("size");
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(
        4,
        expect.objectContaining({ order: [{ key: "size", ascending: false }] }),
      ),
    );
  });
});
