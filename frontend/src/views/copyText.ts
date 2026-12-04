// The words of a copy of the library (board 122), shared by the restore
// dialog in Settings and the start-up window: its kind, and the columns and
// row of the list of copies.

import type { LibraryCopy } from "../api";
import { formatDateTime, formatSize, t, textFor } from "../i18n";
import type { TableColumn, TableRow } from "../ui";

/** The kind of a copy in words. */
export const kindText = (c: LibraryCopy): string => textFor(`copies.kind.${c.kind}`) ?? c.kind;

export type CopyColumn = "made" | "kind" | "size";

/** The list's columns: made, kind, size. */
export const copyColumns = (): readonly TableColumn<CopyColumn>[] => [
  { key: "made", label: t("copies.col.made"), width: "minmax(0, 1fr)" },
  { key: "kind", label: t("copies.col.kind"), width: "minmax(0, 1.3fr)" },
  { key: "size", label: t("copies.col.size"), width: "90px", align: "end", mono: true },
];

/** One copy as a row, keyed by its path. */
export const copyRow = (c: LibraryCopy): TableRow => ({
  key: c.path,
  cells: [formatDateTime(c.madeMs), kindText(c), formatSize(c.bytes)],
});
