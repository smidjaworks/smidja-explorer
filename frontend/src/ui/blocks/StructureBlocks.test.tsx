import { act, fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { drawBlocks, testHost, expectSystemLook, type LookCase } from "../../test/blockhost";
import { compareText } from "../../i18n";
import { keptSort, sortRows, startSort } from "./tablesort";
import type { Block, TableBlock } from "./types";
import { ViewBlocks, withPicks } from "./ViewBlocks";

const LIST: Block = {
  type: "list",
  id: "matches",
  choose: "open",
  items: [
    {
      id: "m1",
      title: "Sleeping cat study",
      detail: "example_artist · 91 %",
      ref: 101,
      status: { tone: "success", text: "Likely" },
      actions: [
        { id: "use", label: "Use this source", variant: "primary", keys: "Enter" },
        { id: "drop", label: "Not this one", keys: "Delete" },
      ],
    },
    { id: "m2", title: "twitter post", icon: "image" },
  ],
};

describe("list", () => {
  it("draws each row's file, title, detail, state and actions; a row action sends its item", () => {
    const host = testHost();
    const { container } = drawBlocks([LIST], host);
    expect(screen.getByRole("grid", { name: "Items" })).toBeTruthy();
    expect(container.textContent).toContain("example_artist · 91 %");
    expect(container.querySelector(".ap-status--ok")?.textContent).toBe("Likely");
    fireEvent.click(screen.getByRole("button", { name: "Use this source" }));
    expect(host.press).toHaveBeenCalledWith({ action: "use", values: { item: "m1" }, key: "use@m1" });
    fireEvent.click(screen.getByRole("button", { name: "Open knight_01.jpg" }));
    expect(host.openFile).toHaveBeenCalledWith(101);
  });

  it("moves between rows with Up and Down; Enter sends choose, Delete the action that asks for it", () => {
    const host = testHost();
    drawBlocks([LIST], host);
    const rows = screen.getAllByRole("row");
    rows[0]!.focus();
    fireEvent.keyDown(rows[0]!, { key: "ArrowDown" });
    expect(document.activeElement).toBe(rows[1]);
    fireEvent.keyDown(rows[0]!, { key: "Enter" });
    expect(host.press).toHaveBeenLastCalledWith({ action: "open", values: { item: "m1" }, key: "open@m1" });
    fireEvent.keyDown(rows[0]!, { key: "Delete" });
    expect(host.press).toHaveBeenLastCalledWith({ action: "drop", values: { item: "m1" }, key: "drop@m1" });
  });

  it("keeps a row action's click and its confirm out of the row: the row's choose is not sent", () => {
    const host = testHost();
    const confirmed: Block = {
      ...LIST,
      items: [{ id: "m1", title: "One", actions: [{ id: "drop", label: "Not this one", confirm: "Forget it?" }] }],
    };
    drawBlocks([confirmed], host);
    fireEvent.click(screen.getByRole("button", { name: "Not this one" }));
    const dialog = screen.getByText("Forget it?").closest("dialog")!;
    expect(dialog.closest('[role="grid"]')).toBeNull();
    fireEvent.click(within(dialog).getByRole("button", { name: "Not this one" }));
    expect(host.press).toHaveBeenCalledTimes(1);
    expect(host.press).toHaveBeenCalledWith({ action: "drop", values: { item: "m1" }, key: "drop@m1" });
  });

  it("comes back to the row focused last with Tab, and is named by the heading over it", () => {
    drawBlocks([{ type: "heading", text: "Matches" }, LIST]);
    const rows = screen.getAllByRole("row");
    expect(rows.map((r) => r.tabIndex)).toEqual([0, -1]);
    act(() => rows[1]!.focus());
    expect(screen.getAllByRole("row").map((r) => r.tabIndex)).toEqual([-1, 0]);
    expect(screen.getByRole("grid", { name: "Matches" })).toBeTruthy();
  });
});

const TABLE: TableBlock = {
  type: "table",
  id: "found",
  columns: [
    { id: "file", label: "Picture", kind: "ref", width: "sm" },
    { id: "site", label: "Site", width: "word" },
    { id: "tags", label: "Tags", kind: "tags", sort: false },
    { id: "score", label: "Similarity", kind: "number", align: "end", width: "short" },
    { id: "state", label: "State", kind: "status" },
  ],
  rows: [
    {
      id: "r1",
      cells: {
        file: 101,
        site: "pixiv",
        tags: ["cat"],
        score: { value: 0.91, text: "91 %" },
        state: { tone: "success", text: "Kept" },
      },
    },
    {
      id: "r2",
      cells: { file: 102, site: "danbooru", tags: ["dog"], score: 0.5 },
      actions: [{ id: "forget", label: "Forget", icon: "trash", iconOnly: true, keys: "Delete" }],
    },
    { id: "r3", cells: { file: 103, site: "artstation", score: 0.75 } },
  ],
  sortBy: { column: "score", descending: true },
  choose: "use",
  menu: [{ id: "use", label: "Use this source" }],
};

describe("table", () => {
  it("sorts by sortBy, numbers by size and refs by the files' names, keeping ties in order", () => {
    const names = (ref: number): string => testHost().file(ref)?.name ?? "";
    expect(sortRows(TABLE, startSort(TABLE), names, compareText).map((r) => r.id)).toEqual(["r1", "r3", "r2"]);
    expect(sortRows(TABLE, { key: "file", dir: "descending" }, names, compareText).map((r) => r.id)).toEqual([
      "r3",
      "r2",
      "r1",
    ]);
    expect(startSort({ type: "table", columns: TABLE.columns, rows: TABLE.rows }).key).toBe("file");
    const tagsFirst: TableBlock["columns"] = [TABLE.columns[2]!, TABLE.columns[1]!];
    expect(startSort({ type: "table", columns: tagsFirst, rows: [] }).key).toBe("site");
  });

  it("drops the sort when a patch removes its column, back to the starting one", () => {
    const sort = { key: "site", dir: "ascending" } as const;
    expect(keptSort(TABLE, sort)).toBe(sort);
    const [file, , ...rest] = TABLE.columns;
    const patched: TableBlock = { ...TABLE, columns: [file, ...rest] };
    expect(keptSort(patched, sort)).toEqual({ key: "score", dir: "descending" });
  });

  it("unpicks every row with Escape in a table that picks several", () => {
    const many: TableBlock = { ...TABLE, select: "many" };
    render(<ViewBlocks blocks={[many]} host={testHost("tab")} />);
    const rows = screen.getAllByRole("row");
    fireEvent.click(rows[1]!);
    fireEvent.click(rows[3]!, { ctrlKey: true });
    expect(screen.getAllByRole("row")[1]!.getAttribute("aria-selected")).toBe("true");
    fireEvent.keyDown(screen.getAllByRole("row")[3]!, { key: "Escape" });
    // The choice stays; the rows picked beside it are unpicked.
    expect(screen.getAllByRole("row")[1]!.getAttribute("aria-selected")).not.toBe("true");
  });

  it("draws the cells by kind: a ref's name, chips, the tool's number text, a state", () => {
    const { container } = drawBlocks([TABLE], testHost("tab"));
    const rows = screen.getAllByRole("row");
    expect(rows).toHaveLength(4);
    expect(rows[0]!.querySelector('[aria-sort="descending"]')?.textContent).toContain("Similarity");
    expect(within(rows[1]!).getByText("knight_01.jpg")).toBeTruthy();
    expect(within(rows[1]!).getByText("91 %")).toBeTruthy();
    expect(within(rows[1]!).getByText("Kept").closest(".ap-status--ok")).not.toBeNull();
    expect(container.querySelector(".ap-chip")?.textContent).toContain("cat");
  });

  it("sorts on a header's press without calling the tool", () => {
    const host = testHost("tab");
    drawBlocks([TABLE], host);
    fireEvent.click(screen.getByRole("button", { name: /Site/ }));
    const firstRow = screen.getAllByRole("row")[1]!;
    expect(firstRow.textContent).toContain("artstation");
    expect(host.press).not.toHaveBeenCalled();
  });

  it("opens a row with a double click, presses an icon action and Delete on the chosen row", () => {
    const host = testHost("tab");
    drawBlocks([TABLE], host);
    const row = screen.getAllByRole("row")[3]!;
    fireEvent.dblClick(row);
    expect(host.press).toHaveBeenLastCalledWith({ action: "use", values: { item: "r2" }, key: "use@r2" });
    fireEvent.click(screen.getByRole("button", { name: "Forget" }));
    expect(host.press).toHaveBeenLastCalledWith({ action: "forget", values: { item: "r2" }, key: "forget@r2" });
    fireEvent.click(row);
    fireEvent.keyDown(row, { key: "Delete" });
    expect(host.press).toHaveBeenCalledTimes(3);
  });

  it("presses Delete on the focused row, not the chosen one", () => {
    const host = testHost("tab");
    drawBlocks([TABLE], host);
    const rows = screen.getAllByRole("row");
    fireEvent.click(rows[1]!);
    fireEvent.keyDown(rows[3]!, { key: "Delete" });
    expect(host.press).toHaveBeenCalledWith({ action: "forget", values: { item: "r2" }, key: "forget@r2" });
    fireEvent.keyDown(rows[1]!, { key: "Delete" });
    expect(host.press).toHaveBeenCalledTimes(1);
  });

  it("keeps an icon action's click out of the row: the row is not chosen or opened", () => {
    const host = testHost("tab");
    drawBlocks([TABLE], host);
    fireEvent.dblClick(screen.getByRole("button", { name: "Forget" }));
    expect(host.press).not.toHaveBeenCalledWith(expect.objectContaining({ action: "use" }));
    expect(screen.getAllByRole("row")[3]!.getAttribute("aria-selected")).not.toBe("true");
  });

  it("says in a row's menu why an action is disabled", () => {
    const table: TableBlock = {
      type: "table",
      id: "t",
      columns: [{ id: "name", label: "Name" }],
      rows: [
        {
          id: "r1",
          cells: { name: "One" },
          actions: [{ id: "use", label: "Use it", disabled: true, why: "Already used" }],
        },
      ],
    };
    drawBlocks([table], testHost());
    fireEvent.contextMenu(screen.getAllByRole("row")[1]!);
    const item = screen.getByRole("menuitem", { name: /Use it/ });
    expect(item).toHaveProperty("disabled", true);
    expect(item.textContent).toContain("Already used");
  });

  it("opens a row's menu with a right click, its entries sending the row", () => {
    const host = testHost("tab");
    drawBlocks([TABLE], host);
    fireEvent.contextMenu(screen.getAllByRole("row")[1]!);
    fireEvent.click(screen.getByRole("menuitem", { name: "Use this source" }));
    expect(host.press).toHaveBeenLastCalledWith({ action: "use", values: { item: "r1" }, key: "use@r1" });
  });
});

describe("section", () => {
  it("folds, keeps the owner's fold by id across a patch, and draws an inner group as its blocks", () => {
    const host = testHost();
    const section = (text: string): Block => ({
      type: "section",
      id: "more",
      title: "Other matches",
      count: "4",
      open: false,
      blocks: [
        { type: "text", text },
        { type: "card", title: "inner", blocks: [{ type: "text", text: "in a card" }] },
      ],
    });
    const { container, rerender } = render(<ViewBlocks blocks={[section("first")]} host={host} />);
    expect(container.textContent).not.toContain("first");
    fireEvent.click(screen.getByRole("button", { name: /Other matches/ }));
    expect(container.textContent).toContain("first");
    expect(container.querySelector(".ap-card")).toBeNull();
    expect(container.textContent).toContain("in a card");
    rerender(<ViewBlocks blocks={[section("patched")]} host={host} />);
    expect(container.textContent).toContain("patched");
  });

  it("folds at level 2 in a tab and at level 3 in a panel, never with the sidebar's indent", () => {
    const block: Block = { type: "section", id: "s", title: "S", blocks: [{ type: "text", text: "x" }] };
    const tab = render(<ViewBlocks blocks={[block]} host={testHost("tab")} />);
    expect(tab.container.querySelector("h2")?.textContent).toBe("S");
    tab.unmount();
    const panel = render(<ViewBlocks blocks={[block]} host={testHost("viewer")} />);
    expect(panel.container.querySelector("h3")?.textContent).toBe("S");
    expect(panel.container.querySelector(".ap-disclosure--l3")).toBeNull();
  });
});

/** A card titled so, with a note, fields and an action. */
const card = (title: string): Block => ({
  type: "card",
  title,
  note: "91 %",
  blocks: [{ type: "fields", items: [{ label: "Artist", value: "example_artist" }] }],
  actions: [{ id: "use", label: "Use this source", variant: "primary" }],
});

describe("card", () => {
  it("draws its title, note, blocks and the actions at its foot", () => {
    const host = testHost();
    const { container } = drawBlocks([card("pixiv")], host);
    expect(container.querySelector(".ap-card")?.textContent).toContain("pixiv");
    expect(container.textContent).toContain("91 %");
    fireEvent.click(screen.getByRole("button", { name: "Use this source" }));
    expect(host.press).toHaveBeenCalledWith({ action: "use", values: {}, key: "use" });
  });

  it("stays one under another in the viewer and wraps into columns in a tab", () => {
    expect(drawBlocks([card("a"), card("b")]).container.querySelector(".xb-cards")).toBeNull();
    expect(
      drawBlocks([card("a"), card("b")], testHost("tab")).container.querySelectorAll(".xb-cards > .ap-card"),
    ).toHaveLength(2);
  });
});

describe("actions", () => {
  it("puts the primary first at the start and last at the end; a disabled one says why; busy waits", () => {
    const host = testHost("dialog", { busy: new Set(["save"]) });
    const { container } = drawBlocks(
      [
        {
          type: "actions",
          align: "end",
          items: [
            { id: "save", label: "Save rule", variant: "primary" },
            { id: "cancel", label: "Cancel", variant: "plain" },
            { id: "check", label: "Check", disabled: true, why: "Name the rule first." },
          ],
        },
      ],
      host,
    );
    const labels = [...container.querySelectorAll("button")].map((b) => b.textContent);
    expect(labels.at(-1)).toBe("Save rule");
    expect(container.querySelector(".xb-row--end")).not.toBeNull();
    expect(screen.getByRole("button", { name: "Save rule" }).getAttribute("aria-busy")).toBe("true");
    expect(screen.getByRole("button", { name: /Check/ }).getAttribute("aria-disabled")).toBe("true");
    fireEvent.click(screen.getByRole("button", { name: "Save rule" }));
    expect(host.press).not.toHaveBeenCalled();
  });

  it("sends the view's ticked rows with a press", () => {
    const host = testHost("tab");
    drawBlocks(
      [
        { ...TABLE, select: "many" },
        { type: "actions", items: [{ id: "go", label: "Go" }] },
      ],
      host,
    );
    fireEvent.click(screen.getAllByRole("row")[1]!);
    fireEvent.click(screen.getByRole("button", { name: "Go" }));
    expect(host.press).toHaveBeenCalledWith({ action: "go", values: { items: ["r1"] }, key: "go" });
  });

  it("drops a ticked row a patch took away, and keeps a value of the press named items", () => {
    const host = testHost("tab");
    const go: Block = { type: "actions", items: [{ id: "go", label: "Go" }] };
    const { rerender } = render(<ViewBlocks blocks={[{ ...TABLE, select: "many" }, go]} host={host} />);
    fireEvent.click(screen.getAllByRole("row")[1]!);
    rerender(<ViewBlocks blocks={[{ ...TABLE, select: "many", rows: TABLE.rows.slice(1) }, go]} host={host} />);
    fireEvent.click(screen.getByRole("button", { name: "Go" }));
    expect(host.press).toHaveBeenLastCalledWith({ action: "go", values: {}, key: "go" });
    expect(withPicks({ action: "a", values: { items: "mine" }, key: "a" }, [1], ["r1"]).values).toEqual({
      items: "mine",
      files: [1],
    });
  });
});

describe("the system's look", () => {
  it.each<LookCase>([
    { name: "list", block: LIST, want: "ap-lrow" },
    { name: "table", block: TABLE, want: "ap-table" },
    {
      name: "section",
      block: { type: "section", id: "s", title: "S", blocks: [{ type: "text", text: "x" }] },
      want: /^ap-(disclosure|heading)/,
    },
    { name: "card", block: card("a"), want: "ap-card" },
    {
      name: "actions",
      block: { type: "actions", items: [{ id: "a", label: "A", variant: "danger" }] },
      want: "ap-btn--danger",
    },
  ])("$name draws with the system's classes and types no colour of its own", (look) => {
    expectSystemLook(look);
  });
});
