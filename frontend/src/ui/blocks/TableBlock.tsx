// The table block (components §7): rows with columns, sorted by the app, a
// chosen row, Enter and Delete on the focused row, Escape unpicking the rows
// picked, a row's menu and its icon actions.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { compareText, formatList, t } from "../../i18n";
import { ROW } from "../gridTokens";
import { Floating } from "../Floating";
import { asksMenu } from "../keys";
import type { ListCell } from "../ListRow";
import { Menu } from "../Menu";
import type { Point } from "../place";
import { Table, type TableColumn, type TableRow } from "../Table";
import type { TableSort } from "../tableSort";
import type { BlockEnv, BlockProps } from "./env";
import { chooseItem, usePresser, type Presser } from "./parts/ActionButton";
import { RowActions } from "./parts/RowActions";
import { cellOf } from "./tablecells";
import { firstWay, keptSort, kindOf, sortRows, startSort } from "./tablesort";
import type { ActionItem, TableBlock, TableColumnSpec, TableRowSpec } from "./types";

/** Rows past this are windowed (components §7). */
const WINDOWED = 200;
/** The height a windowed table scrolls in: fifteen rows of the row token. */
const windowHeight = (): number => 15 * ROW;
/** The key of the icon actions' column. */
const ACTIONS = "_actions";

/** The design system's column widths by a column's width word. */
const WIDTHS: Readonly<Record<NonNullable<TableColumnSpec["width"]>, string | undefined>> = {
  short: "var(--column-short)",
  word: "var(--column-word)",
  sm: "var(--column-sm)",
  md: "var(--column-md)",
  fill: undefined,
};

/** A row's icon-only actions, drawn at its end; the others go into its menu. */
const iconActions = (row: TableRowSpec): ActionItem[] =>
  (row.actions ?? []).filter((a) => a.iconOnly === true && a.icon);

/** A row's menu: the table's menu, then its own actions that are not icons. */
const rowMenu = (block: TableBlock, row: TableRowSpec): ActionItem[] => [
  ...(block.menu ?? []),
  ...(row.actions ?? []).filter((a) => !iconActions(row).includes(a)),
];

/** Whether any row has icon actions: then the table has a last column for them. */
const hasIconActions = (block: TableBlock): boolean => block.rows.some((r) => iconActions(r).length > 0);

/** The table's columns as Table takes them, with a last column for icon actions when a row has some. */
function columnsOf(block: TableBlock, icons: boolean): TableColumn<string>[] {
  const cols: TableColumn<string>[] = block.columns.map((c) => {
    const width = WIDTHS[c.width ?? "fill"];
    const kind = kindOf(c);
    return {
      key: c.id,
      label: c.label,
      ...(width ? { width } : {}),
      ...(c.align ? { align: c.align } : kind === "number" ? { align: "end" as const } : {}),
      mono: kind === "number" || kind === "date",
      sortable: c.sort !== false,
      first: firstWay(c),
    };
  });
  if (icons) cols.push({ key: ACTIONS, label: "", width: "auto" });
  return cols;
}

/** A row's key. */
const idOf = (row: TableRowSpec): string => row.id;

/** Rows with columns, sortable, a chosen row; Enter and Delete press the actions that ask for them. */
export function TableBlockView({ block, env }: BlockProps<TableBlock>): JSX.Element {
  const [asked, setSort] = useState<TableSort<string>>(() => startSort(block));
  const sort = keptSort(block, asked);
  const [chosen, setChosen] = useState<string | undefined>(undefined);
  const [menu, setMenu] = useState<{ row: TableRowSpec; at: Point } | null>(null);
  const presser = usePresser(env);
  const nameOf = (ref: number): string => env.file(ref)?.name ?? "";
  const rows = sortRows(block, sort, nameOf, compareText);
  const many = block.select === "many";
  const keys = (event: KeyboardEvent): void => pressKeyed(event, block, rows, presser);
  const open = chooseItem(block);
  const drawn: RowDrawing = { block, env, presser, icons: hasIconActions(block) };
  return (
    <div class="xb-table" onKeyDown={keys}>
      <Table<TableRowSpec, string>
        aria-label={env.heading ?? formatList(block.columns.map((c) => c.label))}
        columns={columnsOf(block, drawn.icons)}
        rows={rows}
        rowKey={idOf}
        draw={(row) => drawRow(drawn, row, many && env.pickedItems.includes(row.id))}
        sort={sort}
        onSort={(key, dir) => setSort({ key, dir })}
        {...(chosen === undefined ? {} : { chosen })}
        onChoose={(row, extend) => chooseRow(row, extend, many, env, setChosen)}
        {...(many
          ? {
              onPick: (picked: readonly TableRowSpec[]) => env.pickItems(picked.map((r) => r.id)),
              onClear: () => unpickAll(env),
            }
          : {})}
        {...(open ? { onOpen: (row: TableRowSpec) => presser.pressItem(open, { item: row.id }, row.id) } : {})}
        onContextMenu={(row, at) => (rowMenu(block, row).length > 0 ? setMenu({ row, at }) : undefined)}
        wrap={block.rows.length <= WINDOWED}
        {...(block.rows.length > WINDOWED ? { virtual: true, maxHeight: windowHeight() } : {})}
      />
      {menu ? (
        <RowMenu block={block} row={menu.row} at={menu.at} presser={presser} onClose={() => setMenu(null)} />
      ) : null}
      {presser.dialog}
    </div>
  );
}

/** A press or the keys on a row: it is chosen; with ticks, Ctrl picks it beside the others. */
function chooseRow(
  row: TableRowSpec,
  extend: boolean,
  many: boolean,
  env: BlockEnv,
  setChosen: (id: string) => void,
): void {
  setChosen(row.id);
  if (!many) return;
  const on = env.pickedItems.includes(row.id);
  if (!extend) env.pickItems([row.id]);
  else env.pickItems(on ? env.pickedItems.filter((id) => id !== row.id) : [...env.pickedItems, row.id]);
}

/** Escape in a table that picks several: every row unpicked; false when none was. */
function unpickAll(env: BlockEnv): boolean {
  if (env.pickedItems.length === 0) return false;
  env.pickItems([]);
  return true;
}

/** What every row of one table is drawn with: the block, the place, its presser, and whether rows have icon actions. */
interface RowDrawing {
  block: TableBlock;
  env: BlockEnv;
  presser: Presser;
  icons: boolean;
}

/** A row as Table draws it: its cells by kind, then its icon actions, their confirm asked outside the rows. */
function drawRow({ block, env, presser, icons }: RowDrawing, row: TableRowSpec, picked: boolean): TableRow {
  const cells: (ListCell | string)[] = block.columns.map((c) => cellOf(c, row.cells[c.id], env));
  if (icons) {
    const items = iconActions(row).map((a): ActionItem => ({ variant: "plain", ...a }));
    cells.push({ text: <RowActions items={items} env={env} on={row.id} presser={presser} size="xs" /> });
  }
  return { key: row.id, cells, selected: picked };
}

/** The row a key was pressed on, by its place as drawn; undefined when it was pressed on something inside a row. */
function keyedRow(event: KeyboardEvent, rows: readonly TableRowSpec[]): TableRowSpec | undefined {
  const target = event.target;
  if (!(target instanceof HTMLElement) || target.getAttribute("role") !== "row") return undefined;
  const place = target.dataset["row"];
  return place === undefined ? undefined : rows[Number(place)];
}

/** Enter or Delete on the focused row presses the action that names that key; the menu key opens nothing here (Table does). */
function pressKeyed(event: KeyboardEvent, block: TableBlock, rows: readonly TableRowSpec[], presser: Presser): void {
  if ((event.key !== "Enter" && event.key !== "Delete") || asksMenu(event)) return;
  const row = keyedRow(event, rows);
  if (!row) return;
  const item = [...(row.actions ?? []), ...(block.menu ?? [])].find((a) => a.keys === event.key);
  if (!item || (event.key === "Enter" && block.choose)) return;
  event.preventDefault();
  presser.pressItem(item, { item: row.id }, row.id);
}

export interface RowMenuProps {
  block: TableBlock;
  row: TableRowSpec;
  at: Point;
  presser: Presser;
  onClose: () => void;
}

/** A row's context menu: the table's menu and the row's actions, each sending {"item"}. */
function RowMenu({ block, row, at, presser, onClose }: RowMenuProps): JSX.Element {
  const items = rowMenu(block, row);
  return (
    <Floating at={at} onClose={onClose}>
      <Menu<string>
        autoFocus
        aria-label={t("ext.table.menu")}
        items={items.map((a) => ({
          value: a.id,
          label: a.label,
          danger: a.variant === "danger",
          disabled: a.disabled === true,
          ...(a.disabled === true && a.why ? { reason: a.why } : {}),
        }))}
        onSelect={(id) => {
          onClose();
          const item = items.find((a) => a.id === id);
          if (item) presser.pressItem(item, { item: row.id }, row.id);
        }}
        onClose={onClose}
      />
    </Floating>
  );
}
