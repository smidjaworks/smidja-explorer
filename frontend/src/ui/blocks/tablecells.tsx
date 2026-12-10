// A table block's cells drawn by their column's kind (components §7): a
// number in the owner's language, a date, a file, tag chips, a state.

import { formatDate, formatNumber, t } from "../../i18n";
import type { ListCell } from "../ListRow";
import { Status } from "../Status";
import type { BlockEnv } from "./env";
import { FileRef } from "./parts/FileRef";
import { TagChips } from "./parts/TagChips";
import { statusTone } from "./StateBlocks";
import { kindOf } from "./tablesort";
import type { TableCellValue, TableColumnSpec } from "./types";

/** A number cell's words: the tool's text, else the number in the owner's language. */
export function numberText(cell: TableCellValue): string {
  if (typeof cell === "number") return formatNumber(cell);
  if (cell !== undefined && typeof cell === "object" && !Array.isArray(cell) && "value" in cell) {
    return cell.text ?? formatNumber(cell.value);
  }
  return typeof cell === "string" ? cell : "";
}

/** A cell drawn by its column's kind. */
export function cellOf(column: TableColumnSpec, cell: TableCellValue, env: BlockEnv): ListCell | string {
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
