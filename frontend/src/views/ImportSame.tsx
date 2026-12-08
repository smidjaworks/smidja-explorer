// Parts the dialogs of the import from a folder share (design boards 54 and
// 116): the table of the files already there, and a level's kind in words.
// FolderImport, ImportPreview and ImportResult each draw them.

import type { JSX } from "preact";
import type { FolderImport } from "../api";
import { formatSize, t } from "../i18n";
import { isKind } from "../kinds";
import { Button, Table, type TableColumn } from "../ui";

/** A kind's label, or Not a tag. */
export const kindLabel = (kind: string): string => (isKind(kind) ? t(`tags.kind.${kind}`) : t("folderImport.notATag"));

export interface SameRowsProps {
  now: FolderImport;
  limit?: number;
  onOpen?: (file: number) => void;
}

/** Where in From, where in the library folder, the size at the right; nothing sorts, the plan's order. */
const sameColumns = (from: string, library: string): TableColumn<"in" | "there" | "size">[] => [
  { key: "in", label: t("folderImport.same.in", { name: from }), width: "minmax(0, 1fr)", mono: true },
  { key: "there", label: t("folderImport.same.there", { path: library }), width: "minmax(0, 1fr)", mono: true },
  { key: "size", label: t("folderImport.same.size"), width: "var(--column-short)", align: "end", mono: true },
];

/** The files already there: where in From, where in the library folder, and the size. */
export function SameRows({ now, limit, onOpen }: SameRowsProps): JSX.Element | null {
  const plan = now.plan;
  if (!plan) return null;
  const rows = limit === undefined ? plan.same : plan.same.slice(0, limit);
  return (
    <Table
      aria-label={t("folderImport.same", { path: plan.library })}
      columns={sameColumns(plan.fromName, plan.library)}
      rows={rows}
      draw={(f) => ({
        key: f.path,
        cells: [
          f.path,
          { text: onOpen ? <SameLink there={f.there} id={f.thereId} onOpen={onOpen} /> : f.there },
          formatSize(f.size),
        ],
      })}
    />
  );
}

export interface SameLinkProps {
  there: string;
  id: number;
  onOpen: (file: number) => void;
}

/** The file in the library: a press opens it. */
function SameLink({ there, id, onOpen }: SameLinkProps): JSX.Element {
  return (
    <Button size="sm" variant="plain" onClick={() => onOpen(id)}>
      {there}
    </Button>
  );
}
