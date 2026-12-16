// The one sort, find and choice of a row every list uses (board 50).

import { signal } from "@preact/signals";
import { describe, expect, it, vi } from "vitest";
import { compareValues, holds, relister, sortRows } from "./listview";
import type { TableSort } from "./ui/tableSort";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

interface Row {
  name: string;
  files: number;
}
const rows: readonly Row[] = [
  { name: "Saber", files: 3 },
  { name: "asuka", files: 10 },
  { name: "rin", files: 3 },
];
const columns = { name: (r: Row) => r.name, files: (r: Row) => r.files };

describe("a heading pressed", () => {
  it("orders names folded, counts as numbers, ties by name, and keeps the order without a key", () => {
    const names = (s: TableSort<"name" | "files">): string[] =>
      sortRows(rows, s, columns, (r) => r.name).map((r) => r.name);
    expect(names({ key: "name", dir: "ascending" })).toEqual(["asuka", "rin", "Saber"]);
    expect(names({ key: "files", dir: "descending" })).toEqual(["asuka", "rin", "Saber"]);
    expect(names({ key: "files", dir: "ascending" })).toEqual(["rin", "Saber", "asuka"]);
    expect(names({ key: "", dir: "ascending" })).toEqual(["Saber", "asuka", "rin"]);
    expect(compareValues(9, 10)).toBeLessThan(0);
  });
});

describe("the find", () => {
  it("holds any name with the text, folded as search folds (NFKC, lower case)", () => {
    expect(holds("", ["x"])).toBe(true);
    expect(holds(" SAB ", ["saber"])).toBe(true);
    expect(holds("ＡＢ", ["xaby"])).toBe(true);
    expect(holds("zz", ["saber", "artoria"])).toBe(false);
  });
});

describe("a list read again", () => {
  it("is read once the typing pauses, at once for a filter, and says which read was for that", () => {
    vi.useFakeTimers();
    const find = signal("");
    const load = vi.fn(async () => undefined);
    const list = relister(load, () => find);
    expect(list.took()).toBe(false);
    list.findText("sa");
    list.findText("sab");
    expect(find.value).toBe("sab");
    expect(load).not.toHaveBeenCalled();
    void list.relist(); // takes the wait's place
    vi.advanceTimersByTime(1000);
    expect(load).toHaveBeenCalledOnce();
    list.findText("sabe");
    vi.advanceTimersByTime(1000);
    expect(load).toHaveBeenCalledTimes(2);
    expect(list.took()).toBe(true);
    expect(list.took()).toBe(false);
  });
});

describe("a list's state", () => {
  it("keeps its sort and filters in the settings, not the find, and reads them back", async () => {
    const { api } = await startedApp();
    const boot = await import("./boot");
    await vi.waitFor(() => expect(boot.info.value).not.toBeNull());
    const { listState } = await import("./listview");
    const list = listState("test", ["name", "files"], { key: "files", dir: "descending" }, { kind: "" });
    list.find.value = "sab";
    list.press("name", "ascending");
    list.filter("kind", "character");
    await vi.waitFor(() =>
      expect(api.saveList).toHaveBeenLastCalledWith("test", {
        sort: "name",
        desc: false,
        filters: { kind: "character" },
      }),
    );
    await vi.waitFor(() => expect(boot.info.value?.settings.lists?.["test"]?.sort).toBe("name"));
    const again = listState("test", ["name", "files"], { key: "files", dir: "descending" }, { kind: "" });
    again.restore();
    expect(again.sort.value).toEqual({ key: "name", dir: "ascending" });
    expect(again.filters.value).toEqual({ kind: "character" });
    expect(again.find.value).toBe("");
  });
});

describe("the row chosen", () => {
  it("stays while it is listed after a change, else the first is chosen; the first drawing changes nothing", async () => {
    const { renderHook } = await import("@testing-library/preact");
    const { useKeepChosen } = await import("./listview");
    const choose = vi.fn();
    const { rerender } = renderHook(
      ({ list, chosen, find }: { list: readonly Row[]; chosen: string; find: string }) =>
        useKeepChosen(list, (r) => r.name === chosen, choose, [find]),
      { initialProps: { list: rows, chosen: "", find: "" } },
    );
    expect(choose).not.toHaveBeenCalled();
    rerender({ list: rows.slice(1), chosen: "asuka", find: "a" });
    expect(choose).not.toHaveBeenCalled();
    rerender({ list: rows.slice(2), chosen: "asuka", find: "ri" });
    expect(choose).toHaveBeenCalledWith(rows[2]);
  });
});
