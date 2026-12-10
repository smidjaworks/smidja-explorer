// The table block (components §7): rows with columns, sorted by the app, a
// chosen row, Enter and Delete on it, a row's menu and its icon actions.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { compareText, formatDate, formatList, formatNumber, t } from "../../i18n";
import { Floating } from "../Floating";
import { asksMenu } from "../keys";
import type { ListCell } from "../ListRow";
import { Menu } from "../Menu";
import type { Point } from "../place";
import { Status } from "../Status";
import { Table, type TableColumn, type TableRow } from "../Table";
import type { TableSort } from "../tableSort";
import type { BlockEnv, BlockProps } from "./env";
import { ActionButton, usePresser, type Presser } from "./parts/ActionButton";
import { FileRef } from "./parts/FileRef";
import { TagChips } from "./parts/TagChips";
import { statusTone } from "./StateBlocks";
import { firstWay, kindOf, sortRows, startSort } from "./tablesort";
import type { ActionItem, TableBlock, TableCellValue, TableColumnSpec, TableRowSpec } from "./types";

/** Rows past this are windowed (components §7). */
const WINDOWED = 200;
/** The height a windowed table scrolls in: fifteen rows of the row token. */
const WINDOW_HEIGHT = 15 * 32;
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

/** The table's columns as Table takes them, with a last column for icon actions when a row has some. */
function columnsOf(block: TableBlock): TableColumn<string>[] {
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
  if (block.rows.some((r) => iconActions(r).length > 0)) cols.push({ key: ACTIONS, label: "", width: "auto" });
  return cols;
}

/** A number cell's words: the tool's text, else the number in the owner's language. */
function numberText(cell: TableCellValue): string {
  if (typeof cell === "number") return formatNumber(cell);
  if (cell !== undefined && typeof cell === "object" && !Array.isArray(cell) && "value" in cell) {
    return cell.text ?? formatNumber(cell.value);
  }
  return typeof cell === "string" ? cell : "";
}

/** A cell drawn by its column's kind. */
function cellOf(column: TableColumnSpec, cell: TableCellValue, env: BlockEnv): ListCell | string {
  switch (kindOf(column)) {
    case "number":
      return { text: numberText(cell), mono: true, align: column.align ?? "end" };
    case "date":
      return { text: typeof cell === "number" ? formatDate(cell) : "", mono: true };
    case "ref":
      return refCell(cell, env);
    case "tags":
      return { text: <TagChips names={Array.isArray(cell) ? cell : []} env={env} truncate /> };
    case "status":
      return statusCell(cell);
    default:
      return typeof cell === "string" ? cell : numberText(cell);
  }
}

/** A status cell: a Status in its tone; nothing for a value of another shape. */
function statusCell(cell: TableCellValue): ListCell | string {
  if (cell === undefined || typeof cell !== "object" || Array.isArray(cell) || !("text" in cell)) return "";
  if ("value" in cell) return cell.text ?? "";
  return { text: <Status tone={statusTone(cell.tone)}>{cell.text}</Status> };
}

/** A ref cell: the file's thumbnail and name, a press of its own that opens the viewer; nothing for a file not shown. */
function refCell(cell: TableCellValue, env: BlockEnv): ListCell | string {
  const file = typeof cell === "number" ? env.file(cell) : undefined;
  if (typeof cell !== "number" || !file) return "";
  return {
    text: <FileRef file={file} />,
    onClick: () => env.openFile(cell),
    pressLabel: t("ext.file.open", { name: file.name }),
  };
}

/** Rows with columns, sortable, a chosen row; Enter and Delete press the actions that ask for them. */
export function TableBlockView({ block, env }: BlockProps<TableBlock>): JSX.Element {
  const [sort, setSort] = useState<TableSort<string>>(() => startSort(block));
  const [chosen, setChosen] = useState<string | undefined>(undefined);
  const [menu, setMenu] = useState<{ row: TableRowSpec; at: Point } | null>(null);
  const presser = usePresser(env);
  const nameOf = (ref: number): string => env.file(ref)?.name ?? "";
  const rows = sortRows(block, sort, nameOf, compareText);
  const many = block.select === "many";
  const keys = (event: KeyboardEvent): void => pressKeyed(event, block, rows, chosen, presser);
  const open = block.choose;
  return (
    <div class="xb-table" onKeyDown={keys}>
      <Table<TableRowSpec, string>
        aria-label={formatList(block.columns.map((c) => c.label))}
        columns={columnsOf(block)}
        rows={rows}
        draw={(row) => drawRow(block, row, env, many && env.pickedItems.includes(row.id))}
        sort={sort}
        onSort={(key, dir) => setSort({ key, dir })}
        {...(chosen === undefined ? {} : { chosen })}
        onChoose={(row, extend) => chooseRow(row, extend, many, env, setChosen)}
        {...(many ? { onPick: (picked: readonly TableRowSpec[]) => env.pickItems(picked.map((r) => r.id)) } : {})}
        {...(open
          ? { onOpen: (row: TableRowSpec) => presser.pressItem({ id: open, label: "" }, { item: row.id }, row.id) }
          : {})}
        onContextMenu={(row, at) => (rowMenu(block, row).length > 0 ? setMenu({ row, at }) : undefined)}
        wrap={block.rows.length <= WINDOWED}
        {...(block.rows.length > WINDOWED ? { virtual: true, maxHeight: WINDOW_HEIGHT } : {})}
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

/** A row as Table draws it: its cells by kind, then its icon actions. */
function drawRow(block: TableBlock, row: TableRowSpec, env: BlockEnv, picked: boolean): TableRow {
  const cells: (ListCell | string)[] = block.columns.map((c) => cellOf(c, row.cells[c.id], env));
  const icons = iconActions(row);
  if (block.rows.some((r) => iconActions(r).length > 0)) {
    cells.push({
      text: (
        <span class="xb-row">
          {icons.map((a) => (
            <ActionButton
              key={a.id}
              item={{ variant: "plain", ...a }}
              env={env}
              values={{ item: row.id }}
              on={row.id}
              size="xs"
            />
          ))}
        </span>
      ),
    });
  }
  return { key: row.id, cells, selected: picked };
}

/** Enter or Delete on the chosen row presses the action that names that key; the menu key opens nothing here (Table does). */
function pressKeyed(
  event: KeyboardEvent,
  block: TableBlock,
  rows: readonly TableRowSpec[],
  chosen: string | undefined,
  presser: Presser,
): void {
  if ((event.key !== "Enter" && event.key !== "Delete") || asksMenu(event)) return;
  const row = rows.find((r) => r.id === chosen);
  if (!row || !(event.target instanceof HTMLElement) || event.target.getAttribute("role") !== "row") return;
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
