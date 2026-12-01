// The one sort, find and choice of a row every list uses (board 50).

import { describe, expect, it, vi } from "vitest";
import { compareValues, holds, moveIn, onListKey, press, sortRows, type Sort } from "./listview";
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
  it("sorts by its column the first way, and turns the order when pressed again", () => {
    const none: Sort<"name" | "files"> = { key: "", dir: "ascending" };
    const byFiles = press(none, "files", "descending");
    expect(byFiles).toEqual({ key: "files", dir: "descending" });
    expect(press(byFiles, "files", "descending")).toEqual({ key: "files", dir: "ascending" });
    expect(press(byFiles, "name", "ascending")).toEqual({ key: "name", dir: "ascending" });
  });

  it("orders names folded, counts as numbers, ties by name, and keeps the order without a key", () => {
    const names = (s: Sort<"name" | "files">): string[] => sortRows(rows, s, columns, (r) => r.name).map((r) => r.name);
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

describe("the keys of a list", () => {
  it("move the choice with Up, Down, Home and End, stopping at the ends", () => {
    expect(moveIn("ArrowDown", 0, 3)).toBe(1);
    expect(moveIn("ArrowDown", 2, 3)).toBe(2);
    expect(moveIn("ArrowUp", 0, 3)).toBe(0);
    expect(moveIn("ArrowDown", -1, 3)).toBe(0);
    expect(moveIn("End", 0, 3)).toBe(2);
    expect(moveIn("Home", 2, 3)).toBe(0);
    expect(moveIn("a", 0, 3)).toBeUndefined();
    expect(moveIn("ArrowDown", 0, 0)).toBeUndefined();
  });

  it("choose a row, open it with Enter, and leave Ctrl alone", () => {
    const choose = vi.fn();
    const open = vi.fn();
    const key = (k: string, ctrlKey = false): boolean =>
      onListKey(new KeyboardEvent("keydown", { key: k, ctrlKey, cancelable: true }), rows, 1, choose, open);
    expect(key("ArrowDown")).toBe(true);
    expect(choose).toHaveBeenLastCalledWith(rows[2]);
    expect(key("Enter")).toBe(true);
    expect(open).toHaveBeenLastCalledWith(rows[1]);
    expect(key("ArrowDown", true)).toBe(false);
  });
});

describe("a list's state", () => {
  it("keeps its sort and filters in the settings, not the find, and reads them back", async () => {
    const { api, s } = await startedApp();
    await vi.waitFor(() => expect(s.info.value).not.toBeNull());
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
    await vi.waitFor(() => expect(s.info.value?.settings.lists?.["test"]?.sort).toBe("name"));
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
