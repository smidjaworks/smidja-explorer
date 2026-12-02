import { fireEvent, render, screen, within } from "@testing-library/preact";
import { useState } from "preact/hooks";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import { Table, TableHead, tableCells, type TableColumn } from "./Table";
import { nextSort, stepTo, tableTracks, type TableSort } from "./tableSort";

interface Tag {
  name: string;
  files: number;
}

type Key = "tag" | "kind" | "files";

const columns: readonly TableColumn<Key>[] = [
  { key: "tag", label: "Tag", sortable: true },
  { key: "kind", label: "Kind", width: "110px" },
  { key: "files", label: "Files", width: "80px", align: "end", mono: true, sortable: true, first: "descending" },
];

const tags: readonly Tag[] = [
  { name: "aemeath", files: 1204 },
  { name: "armor", files: 3410 },
  { name: "dusk", files: 612 },
];

const draw = (t: Tag): { key: string; cells: (string | number)[] } => ({
  key: t.name,
  cells: [t.name, "General", t.files],
});

describe("tableSort", () => {
  it("sorts a first press the column's first way, and turns the column in use", () => {
    expect(nextSort({ key: "tag" }, undefined)).toBe("ascending");
    expect(nextSort({ key: "files", first: "descending" }, { key: "tag", dir: "ascending" })).toBe("descending");
    expect(nextSort({ key: "tag" }, { key: "tag", dir: "ascending" })).toBe("descending");
    expect(nextSort({ key: "files", first: "descending" }, { key: "files", dir: "descending" })).toBe("ascending");
  });

  it("gives each column its width, else the first twice the others", () => {
    expect(tableTracks([{ key: "a" }, { key: "b" }, { key: "c", width: "64px" }])).toBe(
      "minmax(0, 2fr) minmax(0, 1fr) 64px",
    );
  });

  it("moves the choice with Up, Down, Home and End, held at both ends", () => {
    expect(stepTo("ArrowDown", -1, 3)).toBe(0);
    expect(stepTo("ArrowDown", 2, 3)).toBe(2);
    expect(stepTo("ArrowUp", 0, 3)).toBe(0);
    expect(stepTo("End", 0, 3)).toBe(2);
    expect(stepTo("Home", 2, 3)).toBe(0);
    expect(stepTo("a", 0, 3)).toBeUndefined();
    expect(stepTo("Home", -1, 0)).toBeUndefined();
  });
});

/** A screen that keeps the sort and sorts the rows, as the Queue does. */
function Sorted(): JSX.Element {
  const [sort, setSort] = useState<TableSort<Key>>({ key: "tag", dir: "ascending" });
  const way = sort.dir === "ascending" ? 1 : -1;
  const rows = [...tags].sort((a, b) =>
    sort.key === "files" ? way * (a.files - b.files) : way * a.name.localeCompare(b.name),
  );
  return (
    <Table
      aria-label="Tags"
      columns={columns}
      rows={rows}
      draw={draw}
      sort={sort}
      onSort={(key, dir) => setSort({ key, dir })}
    />
  );
}

const names = (): string[] =>
  screen
    .getAllByRole("row")
    .slice(1)
    .map((r) => within(r).getAllByRole("cell")[0]?.textContent ?? "");

describe("Table", () => {
  it("draws the header and a row per item, a number at the right in count type", () => {
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} />);
    expect(screen.getByRole("table", { name: "Tags" })).toBeTruthy();
    const [, , files] = screen.getAllByRole("columnheader");
    expect(files?.className).toContain("is-end");
    const cell = within(screen.getAllByRole("row")[1] ?? document.body).getAllByRole("cell")[2];
    expect(cell?.className).toBe("ap-mono is-end");
    expect(names()).toEqual(["aemeath", "armor", "dusk"]);
  });

  it("makes only the sortable headers buttons, and marks the column in use with aria-sort and the arrow", () => {
    render(<Sorted />);
    expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual(["Tag", "Files"]);
    const [tag, kind] = screen.getAllByRole("columnheader");
    expect(tag?.getAttribute("aria-sort")).toBe("ascending");
    expect(kind?.hasAttribute("aria-sort")).toBe(false);
    expect(tag?.querySelector(".ap-lrow__dir")).toBeTruthy();
    expect(tag?.querySelector(".is-down")).toBeNull();
  });

  it("sorts both ways: a second press on the column in use turns it", () => {
    render(<Sorted />);
    fireEvent.click(screen.getByRole("button", { name: "Tag" }));
    expect(names()).toEqual(["dusk", "armor", "aemeath"]);
    const [tag] = screen.getAllByRole("columnheader");
    expect(tag?.getAttribute("aria-sort")).toBe("descending");
    expect(tag?.querySelector(".ap-lrow__dir.is-down")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Tag" }));
    expect(names()).toEqual(["aemeath", "armor", "dusk"]);
  });

  it("sorts a count most first on its first press, the arrow before its words", () => {
    render(<Sorted />);
    fireEvent.click(screen.getByRole("button", { name: "Files" }));
    expect(names()).toEqual(["armor", "aemeath", "dusk"]);
    const files = screen.getAllByRole("columnheader")[2];
    expect(files?.getAttribute("aria-sort")).toBe("descending");
    expect(files?.querySelector("button")?.firstElementChild?.classList.contains("ap-lrow__dir")).toBe(true);
  });

  it("is a plain table with rows out of the tab order when nothing is chosen or opened", () => {
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} />);
    const rows = screen.getAllByRole("row").slice(1);
    expect(rows.every((r) => !r.hasAttribute("tabindex") && !r.hasAttribute("aria-selected"))).toBe(true);
  });

  it("is a grid with one row in the tab order, moved by the arrow keys, Home and End", () => {
    const choose = vi.fn<(t: Tag, extend: boolean) => void>();
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} onChoose={choose} />);
    expect(screen.getByRole("grid", { name: "Tags" })).toBeTruthy();
    const rows = screen.getAllByRole("row").slice(1);
    expect(rows.map((r) => r.getAttribute("tabindex"))).toEqual(["0", "-1", "-1"]);
    rows[0]?.focus();
    fireEvent.keyDown(rows[0] ?? document.body, { key: "ArrowDown" });
    expect(choose).toHaveBeenLastCalledWith(tags[0], false);
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "ArrowDown" });
    expect(choose).toHaveBeenLastCalledWith(tags[1], false);
    expect(document.activeElement).toBe(screen.getAllByRole("row")[2]);
    expect(screen.getAllByRole("row")[2]?.getAttribute("aria-selected")).toBe("true");
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "End" });
    expect(choose).toHaveBeenLastCalledWith(tags[2], false);
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "Home" });
    expect(choose).toHaveBeenLastCalledWith(tags[0], false);
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "ArrowUp" });
    expect(choose).toHaveBeenLastCalledWith(tags[0], false);
  });

  it("chooses a row on a click and opens it on Enter or a double click", () => {
    const open = vi.fn<(t: Tag) => void>();
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} onOpen={open} />);
    const armor = screen.getAllByRole("row")[2];
    if (!armor) throw new Error("no row");
    fireEvent.click(armor);
    expect(armor.className).toContain("is-selected");
    expect(armor.getAttribute("tabindex")).toBe("0");
    fireEvent.keyDown(armor, { key: "Enter" });
    expect(open).toHaveBeenLastCalledWith(tags[1]);
    const dusk = screen.getAllByRole("row")[3];
    if (!dusk) throw new Error("no row");
    fireEvent.dblClick(dusk);
    expect(open).toHaveBeenLastCalledWith(tags[2]);
  });

  it("follows the parent's chosen row", () => {
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} chosen="dusk" />);
    const rows = screen.getAllByRole("row").slice(1);
    expect(rows.map((r) => r.getAttribute("aria-selected"))).toEqual(["false", "false", "true"]);
  });

  it("keeps the header and says why with no rows; the action clears a find", () => {
    const clear = vi.fn<() => void>();
    render(
      <Table
        aria-label="Tags"
        columns={columns}
        rows={[]}
        draw={draw}
        empty={{ title: 'No tag matches "armour".', action: "Clear the find" }}
        onEmptyAction={clear}
      />,
    );
    expect(screen.getAllByRole("columnheader")).toHaveLength(3);
    expect(screen.getByText('No tag matches "armour".')).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Clear the find" }));
    expect(clear).toHaveBeenCalledTimes(1);
  });

  it("scrolls in its own box under a sticky header", () => {
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} sticky maxHeight={296} />);
    const table = screen.getByRole("table");
    expect(table.className).toBe("ap-table ap-table--sticky ap-table--scroll");
    expect(table.style.maxHeight).toBe("296px");
  });

  it("picks a row beside the chosen one with Ctrl and a click or Ctrl+Space, and draws a picked row as chosen", () => {
    const choose = vi.fn<(t: Tag, extend: boolean) => void>();
    const picked = (t: Tag): ReturnType<typeof draw> & { selected?: boolean } => ({
      ...draw(t),
      ...(t.name === "dusk" ? { selected: true } : {}),
    });
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={picked} chosen="aemeath" onChoose={choose} />);
    const rows = screen.getAllByRole("row").slice(1);
    expect(rows.map((r) => r.getAttribute("aria-selected"))).toEqual(["true", "false", "true"]);
    fireEvent.click(rows[1] ?? document.body, { ctrlKey: true });
    expect(choose).toHaveBeenLastCalledWith(tags[1], true);
    fireEvent.click(rows[1] ?? document.body);
    expect(choose).toHaveBeenLastCalledWith(tags[1], false);
    fireEvent.keyDown(rows[2] ?? document.body, { key: " ", ctrlKey: true });
    expect(choose).toHaveBeenLastCalledWith(tags[2], true);
    fireEvent.keyDown(rows[0] ?? document.body, { key: " " });
    expect(choose).toHaveBeenLastCalledWith(tags[0], false);
  });

  it("opens a row's menu on a right click", () => {
    const menu = vi.fn<(t: Tag, e: MouseEvent) => void>();
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} onChoose={() => {}} onMenu={menu} />);
    fireEvent.contextMenu(screen.getAllByRole("row")[2] ?? document.body, { clientX: 5, clientY: 6 });
    expect(menu).toHaveBeenCalledTimes(1);
    expect(menu.mock.calls[0]?.[0]).toBe(tags[1]);
    expect(menu.mock.calls[0]?.[1].clientX).toBe(5);
  });

  it("draws its header alone over rows a screen windows, with the same cells", () => {
    const sort = vi.fn<(key: Key, dir: "ascending" | "descending") => void>();
    render(
      <div role="table" aria-label="Tags">
        <TableHead columns={columns} sort={{ key: "files", dir: "descending" }} onSort={sort} />
      </div>,
    );
    const heads = screen.getAllByRole("columnheader");
    expect(heads[2]?.getAttribute("aria-sort")).toBe("descending");
    expect(heads[2]?.className).toContain("is-end");
    fireEvent.click(within(heads[2] ?? document.body).getByRole("button"));
    expect(sort).toHaveBeenCalledWith("files", "ascending");
    fireEvent.click(within(heads[0] ?? document.body).getByRole("button"));
    expect(sort).toHaveBeenLastCalledWith("tag", "ascending");
    const cells = tableCells(
      ["armor", "General", 3410, { text: "x", align: "start" }],
      [...columns, { key: "tag", label: "" }],
    );
    expect(cells[2]).toEqual({ text: 3410, align: "end", mono: true });
    expect(cells[3]).toEqual({ text: "x", align: "start" });
  });

  it("draws rows under group headings with their counts, the keys moving across the groups", () => {
    const choose = vi.fn<(t: Tag, extend: boolean) => void>();
    const grouped = (t: Tag): ReturnType<typeof draw> & { group: { key: string; title: string; count: string } } => ({
      ...draw(t),
      group: t.name === "dusk" ? { key: "b", title: "Later", count: "1" } : { key: "a", title: "First", count: "2" },
    });
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={grouped} chosen="armor" onChoose={choose} />);
    const groups = screen.getAllByRole("rowgroup");
    expect(groups.map((g) => g.getAttribute("aria-label"))).toEqual(["First", "Later"]);
    expect(within(groups[0] ?? document.body).getAllByRole("row")).toHaveLength(2);
    expect(groups[1]?.querySelector(".ap-heading")?.textContent).toContain("Later");
    const armor = within(groups[0] ?? document.body).getAllByRole("row")[1] ?? document.body;
    fireEvent.keyDown(armor, { key: "ArrowDown" });
    expect(choose).toHaveBeenLastCalledWith(tags[2], false);
    expect(document.activeElement).toBe(within(groups[1] ?? document.body).getByRole("row"));
  });
});
