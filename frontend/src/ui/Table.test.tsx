import { fireEvent, render, screen, within } from "@testing-library/preact";
import { useState } from "preact/hooks";
import type { JSX } from "preact";
import { describe, expect, it, vi } from "vitest";
import type { Point } from "./place";
import { Table, TableHead, tableCells, type ChooseHow, type TableColumn } from "./Table";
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

/** The body row at a place. */
function row(place: number): HTMLElement {
  const found = screen.getAllByRole("row")[place + 1];
  if (!found) throw new Error(`no row ${place}`);
  return found;
}

/** Each body row's aria-selected, and its tabindex. */
const selected = (): (string | null)[] =>
  screen
    .getAllByRole("row")
    .slice(1)
    .map((r) => r.getAttribute("aria-selected"));
const stops = (): (string | null)[] =>
  screen
    .getAllByRole("row")
    .slice(1)
    .map((r) => r.getAttribute("tabindex"));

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

  it("moves the choice a page with Page Up and Page Down, held at both ends", () => {
    expect(stepTo("PageDown", 0, 20, 5)).toBe(5);
    expect(stepTo("PageDown", 17, 20, 5)).toBe(19);
    expect(stepTo("PageUp", 7, 20, 5)).toBe(2);
    expect(stepTo("PageUp", 3, 20, 5)).toBe(0);
    expect(stepTo("PageDown", -1, 20, 5)).toBe(0);
    expect(stepTo("PageDown", 2, 20, 0)).toBe(3);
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
    const choose = vi.fn<(t: Tag, extend: boolean, how: ChooseHow) => void>();
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} onChoose={choose} />);
    expect(screen.getByRole("grid", { name: "Tags" })).toBeTruthy();
    const rows = screen.getAllByRole("row").slice(1);
    expect(rows.map((r) => r.getAttribute("tabindex"))).toEqual(["0", "-1", "-1"]);
    rows[0]?.focus();
    fireEvent.keyDown(rows[0] ?? document.body, { key: "ArrowDown" });
    expect(choose).toHaveBeenLastCalledWith(tags[0], false, "key");
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "ArrowDown" });
    expect(choose).toHaveBeenLastCalledWith(tags[1], false, "key");
    expect(document.activeElement).toBe(screen.getAllByRole("row")[2]);
    expect(screen.getAllByRole("row")[2]?.getAttribute("aria-selected")).toBe("true");
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "End" });
    expect(choose).toHaveBeenLastCalledWith(tags[2], false, "key");
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "Home" });
    expect(choose).toHaveBeenLastCalledWith(tags[0], false, "key");
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "ArrowUp" });
    expect(choose).toHaveBeenLastCalledWith(tags[0], false, "key");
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

  it("holds the rows' places while they are on their way, never the empty state, at most ten (board 110)", () => {
    const empty = { title: "Every file was processed." };
    const { rerender } = render(
      <Table aria-label="Tags" columns={columns} rows={[]} draw={draw} empty={empty} loading={37} />,
    );
    const table = screen.getByRole("table");
    expect(table.getAttribute("aria-busy")).toBe("true");
    expect(table.querySelectorAll(".ap-table__ghost")).toHaveLength(10);
    expect(screen.queryByText("Every file was processed.")).toBeNull();
    rerender(<Table aria-label="Tags" columns={columns} rows={[]} draw={draw} empty={empty} loading={0} />);
    expect(table.querySelectorAll(".ap-table__ghost")).toHaveLength(0);
    expect(screen.queryByText("Every file was processed.")).toBeNull();
    rerender(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} empty={empty} loading={3} />);
    expect(table.getAttribute("aria-busy")).toBeNull();
    expect(table.querySelectorAll(".ap-table__ghost")).toHaveLength(0);
    rerender(<Table aria-label="Tags" columns={columns} rows={[]} draw={draw} empty={empty} />);
    expect(screen.getByText("Every file was processed.")).toBeTruthy();
  });

  it("scrolls in its own box under a sticky header", () => {
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} sticky maxHeight={296} />);
    const table = screen.getByRole("table");
    expect(table.className).toBe("ap-table ap-table--sticky ap-table--scroll");
    expect(table.style.maxHeight).toBe("296px");
  });

  it("picks a row beside the chosen one with Ctrl and a click or Ctrl+Space, and draws a picked row as chosen", () => {
    const choose = vi.fn<(t: Tag, extend: boolean, how: ChooseHow) => void>();
    const picked = (t: Tag): ReturnType<typeof draw> & { selected?: boolean } => ({
      ...draw(t),
      ...(t.name === "dusk" ? { selected: true } : {}),
    });
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={picked} chosen="aemeath" onChoose={choose} />);
    const rows = screen.getAllByRole("row").slice(1);
    expect(rows.map((r) => r.getAttribute("aria-selected"))).toEqual(["true", "false", "true"]);
    fireEvent.click(rows[1] ?? document.body, { ctrlKey: true });
    expect(choose).toHaveBeenLastCalledWith(tags[1], true, "press");
    fireEvent.click(rows[1] ?? document.body);
    expect(choose).toHaveBeenLastCalledWith(tags[1], false, "press");
    fireEvent.keyDown(rows[2] ?? document.body, { key: " ", ctrlKey: true });
    expect(choose).toHaveBeenLastCalledWith(tags[2], true, "key");
    fireEvent.keyDown(rows[0] ?? document.body, { key: " " });
    expect(choose).toHaveBeenLastCalledWith(tags[0], false, "key");
  });

  it("opens a row's menu on a right click at the pointer, and on the menu key or Shift+F10 at the row", () => {
    const menu = vi.fn<(t: Tag, at: Point, e: MouseEvent | KeyboardEvent) => void>();
    render(
      <Table aria-label="Tags" columns={columns} rows={tags} draw={draw} onChoose={() => {}} onContextMenu={menu} />,
    );
    fireEvent.contextMenu(row(1), { clientX: 5, clientY: 6 });
    expect(menu).toHaveBeenCalledTimes(1);
    expect(menu.mock.calls[0]?.[0]).toBe(tags[1]);
    expect(menu.mock.calls[0]?.[1]).toEqual({ x: 5, y: 6 });
    fireEvent.keyDown(row(2), { key: "ContextMenu" });
    expect(menu.mock.calls[1]?.[0]).toBe(tags[2]);
    expect(menu.mock.calls[1]?.[2].type).toBe("keydown");
    fireEvent.keyDown(row(0), { key: "F10", shiftKey: true });
    expect(menu.mock.calls[2]?.[0]).toBe(tags[0]);
    fireEvent.keyDown(row(0), { key: "F10" });
    expect(menu).toHaveBeenCalledTimes(3);
  });

  it("moves only the focus with Ctrl and the keys: the ring moves, nothing is chosen, Tab reaches the focused row", () => {
    const choose = vi.fn<(t: Tag, extend: boolean, how: ChooseHow) => void>();
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} chosen="aemeath" onChoose={choose} />);
    row(0).focus();
    fireEvent.keyDown(row(0), { key: "ArrowDown", ctrlKey: true });
    expect(choose).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(row(1));
    expect(selected()).toEqual(["true", "false", "false"]);
    expect(stops()).toEqual(["-1", "0", "-1"]);
    fireEvent.keyDown(row(1), { key: "End", ctrlKey: true });
    expect(document.activeElement).toBe(row(2));
    fireEvent.keyDown(row(2), { key: "Home", ctrlKey: true });
    expect(document.activeElement).toBe(row(0));
    fireEvent.keyDown(row(0), { key: "PageDown", ctrlKey: true });
    expect(document.activeElement).toBe(row(1));
    fireEvent.keyDown(row(1), { key: "PageUp", ctrlKey: true });
    expect(document.activeElement).toBe(row(0));
    fireEvent.keyDown(row(0), { key: "ArrowUp", ctrlKey: true });
    expect(choose).not.toHaveBeenCalled();
  });

  it("picks the focused row beside the others with Ctrl+Space, then chooses it alone with Space", () => {
    const choose = vi.fn<(t: Tag, extend: boolean, how: ChooseHow) => void>();
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} chosen="aemeath" onChoose={choose} />);
    fireEvent.keyDown(row(0), { key: "ArrowDown", ctrlKey: true });
    fireEvent.keyDown(row(1), { key: "ArrowDown", ctrlKey: true });
    fireEvent.keyDown(row(2), { key: " ", ctrlKey: true });
    expect(choose).toHaveBeenLastCalledWith(tags[2], true, "key");
    expect(stops()).toEqual(["-1", "-1", "0"]);
    fireEvent.keyDown(row(2), { key: " " });
    expect(choose).toHaveBeenLastCalledWith(tags[2], false, "key");
  });

  it("moves the choice and the focus a page with Page Up and Page Down: the rows that show, less one", () => {
    const many = Array.from({ length: 20 }, (_, i): Tag => ({ name: `t${i}`, files: i }));
    const choose = vi.fn<(t: Tag, extend: boolean, how: ChooseHow) => void>();
    const height = vi.spyOn(HTMLElement.prototype, "offsetHeight", "get").mockReturnValue(32);
    const seen = vi.spyOn(HTMLElement.prototype, "clientHeight", "get").mockReturnValue(192);
    const all = vi.spyOn(HTMLElement.prototype, "scrollHeight", "get").mockReturnValue(640);
    try {
      render(<Table aria-label="Tags" columns={columns} rows={many} draw={draw} chosen="t0" onChoose={choose} />);
      fireEvent.keyDown(row(0), { key: "PageDown" });
      expect(choose).toHaveBeenLastCalledWith(many[5], false, "key");
      expect(document.activeElement).toBe(row(5));
      fireEvent.keyDown(row(5), { key: "PageUp" });
      expect(choose).toHaveBeenLastCalledWith(many[0], false, "key");
    } finally {
      height.mockRestore();
      seen.mockRestore();
      all.mockRestore();
    }
  });

  it("picks a run of rows with Shift and the keys or Shift and a click, and every row with Ctrl+A", () => {
    const pick = vi.fn<(rows: readonly Tag[]) => void>();
    const choose = vi.fn<(t: Tag, extend: boolean, how: ChooseHow) => void>();
    render(
      <Table
        aria-label="Tags"
        columns={columns}
        rows={tags}
        draw={draw}
        chosen="aemeath"
        onChoose={choose}
        onPick={pick}
      />,
    );
    fireEvent.keyDown(row(0), { key: "ArrowDown", shiftKey: true });
    expect(pick).toHaveBeenLastCalledWith([tags[0], tags[1]]);
    expect(document.activeElement).toBe(row(1));
    fireEvent.keyDown(row(1), { key: "End", shiftKey: true });
    expect(pick).toHaveBeenLastCalledWith(tags);
    fireEvent.click(row(1), { shiftKey: true });
    expect(pick).toHaveBeenLastCalledWith([tags[0], tags[1]]);
    expect(choose).not.toHaveBeenCalled();
    const window = vi.fn<(e: KeyboardEvent) => void>();
    document.addEventListener("keydown", window);
    fireEvent.keyDown(row(1), { key: "a", ctrlKey: true });
    document.removeEventListener("keydown", window);
    expect(pick).toHaveBeenLastCalledWith(tags);
    expect(window).not.toHaveBeenCalled();
  });

  it("unpicks with Escape where the table picks several, and lets Escape through when nothing was picked", () => {
    let picked = true;
    const clear = vi.fn((): boolean => {
      const was = picked;
      picked = false;
      return was;
    });
    const pick = vi.fn<(rows: readonly Tag[]) => void>();
    render(
      <Table
        aria-label="Tags"
        columns={columns}
        rows={tags}
        draw={draw}
        chosen="aemeath"
        onPick={pick}
        onClear={clear}
      />,
    );
    const window = vi.fn<(e: KeyboardEvent) => void>();
    document.addEventListener("keydown", window);
    fireEvent.keyDown(row(0), { key: "Escape" });
    expect(clear).toHaveBeenCalledTimes(1);
    expect(window.mock.calls[0]?.[0].defaultPrevented).toBe(true);
    fireEvent.keyDown(row(0), { key: "Escape" });
    document.removeEventListener("keydown", window);
    expect(window.mock.calls[1]?.[0].defaultPrevented).toBe(false);
  });

  it("moves and chooses as usual with Shift where the table picks only one, and leaves Ctrl+A to the window", () => {
    const choose = vi.fn<(t: Tag, extend: boolean, how: ChooseHow) => void>();
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} chosen="aemeath" onChoose={choose} />);
    fireEvent.keyDown(row(0), { key: "ArrowDown", shiftKey: true });
    expect(choose).toHaveBeenLastCalledWith(tags[1], false, "key");
    fireEvent.click(row(2), { shiftKey: true });
    expect(choose).toHaveBeenLastCalledWith(tags[2], false, "press");
    const window = vi.fn<(e: KeyboardEvent) => void>();
    document.addEventListener("keydown", window);
    fireEvent.keyDown(row(2), { key: "a", ctrlKey: true });
    document.removeEventListener("keydown", window);
    expect(window).toHaveBeenCalledTimes(1);
  });

  it("opens the focused row with Enter, not with Ctrl+Enter", () => {
    const open = vi.fn<(t: Tag) => void>();
    render(<Table aria-label="Tags" columns={columns} rows={tags} draw={draw} chosen="armor" onOpen={open} />);
    fireEvent.keyDown(row(1), { key: "Enter", ctrlKey: true });
    expect(open).not.toHaveBeenCalled();
    fireEvent.keyDown(row(1), { key: "Enter" });
    expect(open).toHaveBeenCalledWith(tags[1]);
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
    const choose = vi.fn<(t: Tag, extend: boolean, how: ChooseHow) => void>();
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
    expect(choose).toHaveBeenLastCalledWith(tags[2], false, "key");
    expect(document.activeElement).toBe(within(groups[1] ?? document.body).getByRole("row"));
  });
});

interface Line {
  n: number;
  month: string;
}

const lines: readonly Line[] = Array.from({ length: 500 }, (_, n) => ({ n, month: n < 250 ? "May" : "April" }));
const lineColumns: readonly TableColumn<"n">[] = [{ key: "n", label: "N" }];
const drawLine = (l: Line): { key: number; cells: string[] } => ({ key: l.n, cells: [`row ${l.n}`] });
const drawGrouped = (l: Line): { key: number; cells: string[]; group: { key: string; title: string } } => ({
  ...drawLine(l),
  group: { key: l.month, title: l.month },
});

const lineKey = (l: Line): number => l.n;
const lineGroup = (l: Line): { key: string; title: string } => ({ key: l.month, title: l.month });

interface LinesToChooseProps {
  onChoose?: (l: Line) => void;
}

/** The lines as rows to choose, the table keeping the choice. */
function LinesToChoose({ onChoose = () => undefined }: LinesToChooseProps): JSX.Element {
  return (
    <Table
      aria-label="Lines"
      virtual
      maxHeight={160}
      columns={lineColumns}
      rows={lines}
      draw={drawLine}
      rowKey={lineKey}
      onChoose={onChoose}
    />
  );
}

/** The body rows drawn now, by their words. */
const drawn = (): string[] =>
  screen
    .getAllByRole("row")
    .slice(1)
    .map((r) => r.textContent ?? "");

describe("Table, virtual", () => {
  it("draws only the rows that show, keeping the room of the others", () => {
    render(<Table aria-label="Lines" virtual maxHeight={160} columns={lineColumns} rows={lines} draw={drawLine} />);
    const table = screen.getByRole("table", { name: "Lines" });
    expect(table.className).toContain("ap-table--virtual");
    expect(drawn()).toHaveLength(10);
    expect(drawn()[0]).toBe("row 0");
    const body = table.querySelector<HTMLElement>(".ap-table__body--virtual");
    expect(body?.style.height).toBe(`${500 * 32}px`);
    expect(body?.style.paddingTop).toBe("0px");
  });

  it("says how many rows there are and where each drawn one is", () => {
    render(<Table aria-label="Lines" virtual maxHeight={160} columns={lineColumns} rows={lines} draw={drawLine} />);
    expect(screen.getByRole("table").getAttribute("aria-rowcount")).toBe("501");
    const rows = screen.getAllByRole("row");
    expect(rows[0]?.getAttribute("aria-rowindex")).toBe("1");
    expect(rows[1]?.getAttribute("aria-rowindex")).toBe("2");
    expect(rows[3]?.getAttribute("aria-rowindex")).toBe("4");
  });

  it("draws the rows scrolled to, with the space above them kept", () => {
    render(<Table aria-label="Lines" virtual maxHeight={160} columns={lineColumns} rows={lines} draw={drawLine} />);
    const table = screen.getByRole("table");
    fireEvent.scroll(table, { target: { scrollTop: 3200 } });
    expect(drawn()[0]).toBe("row 96");
    expect(table.querySelector<HTMLElement>(".ap-table__body")?.style.paddingTop).toBe(`${96 * 32}px`);
  });

  it("tells the screen which rows are drawn, to read what they need", () => {
    const onRange = vi.fn();
    render(
      <Table
        aria-label="Lines"
        virtual
        maxHeight={160}
        columns={lineColumns}
        rows={lines}
        draw={drawLine}
        onRange={onRange}
      />,
    );
    expect(onRange).toHaveBeenLastCalledWith(0, 10);
    fireEvent.scroll(screen.getByRole("table"), { target: { scrollTop: 3200 } });
    expect(onRange).toHaveBeenLastCalledWith(96, 110);
  });

  it("moves with End and Page Down to rows not drawn yet: draws them, then gives them the focus", () => {
    const onChoose = vi.fn();
    render(
      <Table
        aria-label="Lines"
        virtual
        maxHeight={160}
        columns={lineColumns}
        rows={lines}
        draw={drawLine}
        onChoose={onChoose}
      />,
    );
    const first = screen.getAllByRole("row")[1];
    if (!first) throw new Error("no row");
    first.focus();
    fireEvent.keyDown(first, { key: "End" });
    expect(onChoose).toHaveBeenLastCalledWith(lines[499], false, "key");
    expect(document.activeElement?.textContent).toBe("row 499");
    expect(document.activeElement?.getAttribute("aria-selected")).toBe("true");
    const last = document.activeElement;
    if (!(last instanceof HTMLElement)) throw new Error("no focus");
    fireEvent.keyDown(last, { key: "Home" });
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "PageDown" });
    expect(document.activeElement?.textContent).toBe("row 3");
  });

  it("keeps one row drawn in the tab order while the chosen one is scrolled away", () => {
    render(<LinesToChoose />);
    fireEvent.scroll(screen.getByRole("grid"), { target: { scrollTop: 3200 } });
    expect(drawn()[0]).toBe("row 96");
    expect(stops().filter((s) => s === "0")).toHaveLength(1);
  });

  it("keeps the keys while the row with the focus is scrolled away, and gives it the focus back", () => {
    const onChoose = vi.fn<(l: Line) => void>();
    render(<LinesToChoose onChoose={onChoose} />);
    const table = screen.getByRole("grid");
    row(2).focus();
    fireEvent.click(row(2));
    fireEvent.scroll(table, { target: { scrollTop: 3200 } });
    expect(document.activeElement).toBe(table);
    fireEvent.scroll(table, { target: { scrollTop: 0 } });
    expect(document.activeElement?.textContent).toBe("row 2");
    fireEvent.scroll(table, { target: { scrollTop: 3200 } });
    fireEvent.keyDown(table, { key: "ArrowDown" });
    expect(onChoose.mock.lastCall?.[0]).toBe(lines[3]);
    expect(document.activeElement?.textContent).toBe("row 3");
  });

  it("leaves the focus where the owner took it while the rows scroll", () => {
    render(
      <>
        <LinesToChoose />
        <button type="button">Elsewhere</button>
      </>,
    );
    row(2).focus();
    const elsewhere = screen.getByRole("button", { name: "Elsewhere" });
    elsewhere.focus();
    fireEvent.scroll(screen.getByRole("grid"), { target: { scrollTop: 3200 } });
    expect(document.activeElement).toBe(elsewhere);
  });

  it("draws, with the rows' keys known, only the rows that show, under their groups", () => {
    const drawOne = vi.fn(drawGrouped);
    render(
      <Table
        aria-label="Lines"
        virtual
        maxHeight={160}
        columns={lineColumns}
        rows={lines}
        draw={drawOne}
        rowKey={lineKey}
        groupOf={lineGroup}
      />,
    );
    drawOne.mockClear();
    fireEvent.scroll(screen.getByRole("table"), { target: { scrollTop: 36 * 2 + 400 * 32 } });
    expect(drawn()[0]).toBe("row 396");
    expect(screen.getAllByRole("heading").map((h) => h.textContent)).toEqual(["April"]);
    expect(Math.min(...drawOne.mock.calls.map(([l]) => l.n))).toBe(396);
    expect(drawOne.mock.calls.length).toBeLessThan(100);
  });

  it("keeps the heading of a group cut at the top over its rows", () => {
    render(<Table aria-label="Lines" virtual maxHeight={160} columns={lineColumns} rows={lines} draw={drawGrouped} />);
    const table = screen.getByRole("table");
    expect(screen.getAllByRole("heading").map((h) => h.textContent)).toEqual(["May"]);
    fireEvent.scroll(table, { target: { scrollTop: 36 + 100 * 32 } });
    expect(screen.getAllByRole("heading").map((h) => h.textContent)).toEqual(["May"]);
    expect(drawn()[0]).toBe("row 96");
    const body = table.querySelector<HTMLElement>(".ap-table__body");
    expect(body?.style.paddingTop).toBe(`${96 * 32}px`);
    fireEvent.scroll(table, { target: { scrollTop: 36 + 248 * 32 } });
    expect(screen.getAllByRole("heading").map((h) => h.textContent)).toEqual(["May", "April"]);
  });

  it("draws rows of two lines row-tall high, the header one line", () => {
    render(
      <Table aria-label="Lines" virtual lines={2} maxHeight={160} columns={lineColumns} rows={lines} draw={drawLine} />,
    );
    const [head, first] = screen.getAllByRole("row");
    expect(head?.className).not.toContain("ap-lrow--two");
    expect(first?.className).toContain("ap-lrow--two");
    const body = screen.getByRole("table").querySelector<HTMLElement>(".ap-table__body--virtual");
    expect(body?.style.height).toBe(`${500 * 56}px`);
  });

  it("draws every row of a table that is not virtual, rows wrapping when asked", () => {
    render(<Table aria-label="Lines" wrap columns={lineColumns} rows={lines.slice(0, 40)} draw={drawLine} />);
    expect(drawn()).toHaveLength(40);
    expect(screen.getByRole("table").hasAttribute("aria-rowcount")).toBe(false);
    expect(screen.getAllByRole("row")[1]?.className).toContain("ap-lrow--wrap");
  });
});
