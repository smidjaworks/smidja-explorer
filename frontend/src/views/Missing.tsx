// The missing files (design board 18, ADR 0024): in place of the open
// folder's entries, the files a listing no longer found, with when each was
// last seen. A click chooses a file; the bar under the list looks again or
// removes the chosen files from the library. Above them, the files that came
// back matching more than one (board 36). The header and the rows are the
// Table's (board 68); the window of rows stays this list's own.

import type { JSX } from "preact";
import { useRef } from "preact/hooks";
import type { MissingFile } from "../api";
import { formatDate, formatSize, t } from "../i18n";
import * as missing from "../missing";
import { IdentityChoices } from "./IdentityChoice";
import {
  Banner,
  Button,
  Dialog,
  ListRow,
  SelectionBar,
  Status,
  TableHead,
  VirtualGrid,
  tableCells,
  tableTracks,
  type GridSection,
  type TableColumn,
} from "../ui";

type Column = "tick" | "name" | "where" | "seen" | "size";

/** The tick, name, folder, last seen and the size at the right; nothing sorts, last seen first. */
const columns = (): TableColumn<Column>[] => [
  { key: "tick", label: "", width: "20px" },
  { key: "name", label: t("missing.col.name"), width: "minmax(0, 2fr)" },
  { key: "where", label: t("missing.col.where"), width: "minmax(0, 3fr)", mono: true },
  { key: "seen", label: t("missing.col.seen"), width: "110px" },
  { key: "size", label: t("missing.col.size"), width: "90px", align: "end", mono: true },
];
const ROW = 32 + 2; // the `row` token and the space under it

export interface MissingRowProps {
  file: MissingFile;
  chosen: boolean;
  columns: readonly TableColumn<Column>[];
}

/** One missing file: a click or Space chooses it, or lets it go. */
function MissingRow({ file, chosen, columns: cols }: MissingRowProps): JSX.Element {
  const onKeyDown = (e: KeyboardEvent): void => {
    if (e.key !== " " && e.key !== "Enter") return;
    e.preventDefault();
    missing.flip(file.id);
  };
  const cells = [
    chosen ? "✓" : "",
    file.name,
    file.dir,
    file.seenMs > 0 ? formatDate(file.seenMs) : "",
    formatSize(file.size),
  ];
  return (
    <div
      class="missing__row ap-ring-inset"
      tabIndex={0}
      aria-label={t("missing.choose", { name: file.name })}
      onClick={() => missing.flip(file.id)}
      onKeyDown={onKeyDown}
    >
      <ListRow columns={tableTracks(cols)} cells={tableCells(cells, cols)} selected={chosen} />
    </div>
  );
}

export interface MissingTableProps {
  files: readonly MissingFile[];
}

/** The table of missing files, drawn a screen at a time. */
function MissingTable({ files }: MissingTableProps): JSX.Element {
  const cols = columns();
  const sections: GridSection<MissingFile>[] = [{ key: "missing", items: files, cellWidth: Infinity, rowHeight: ROW }];
  const chosen = missing.chosen.value;
  return (
    <div class="files grid-fill files--details" role="table" aria-label={t("missing.label")}>
      <div class="details-head" role="rowgroup">
        <TableHead columns={cols} />
      </div>
      <VirtualGrid
        sections={sections}
        itemKey={(f) => f.id}
        renderItem={(f) => <MissingRow file={f} chosen={chosen.has(f.id)} columns={cols} />}
        role="rowgroup"
      />
    </div>
  );
}

export interface MissingActionsProps {
  total: number;
}

/** What can be done with the missing files: choose them all, look again, remove the chosen ones. */
function MissingActions({ total }: MissingActionsProps): JSX.Element {
  const chosen = missing.chosen.value.size;
  return (
    <SelectionBar summary={t("missing.chosen", { count: chosen, total })} aria-label={t("missing.label")}>
      <Button size="sm" onClick={missing.chooseAll}>
        {t("missing.chooseAll", { count: total })}
      </Button>
      <Button size="sm" disabled={missing.looking.value} onClick={() => void missing.lookAgain()}>
        {t(missing.looking.value ? "missing.looking" : "missing.lookAgain")}
      </Button>
      <Button size="sm" disabled={chosen === 0} onClick={missing.askRemove}>
        {t("missing.removeChosen")}
      </Button>
      <Button size="sm" variant="primary" onClick={missing.clear}>
        {t("selection.clear")}
      </Button>
    </SelectionBar>
  );
}

/** The question before the chosen files are removed: it can't be undone (board 42); Cancel has the focus. */
function RemoveQuestion(): JSX.Element | null {
  if (!missing.asked.value) return null;
  const count = missing.chosen.value.size;
  return (
    <Dialog
      title={t("missing.ask.title", { count })}
      cancel={t("missing.ask.cancel")}
      confirm={t("missing.removeChosen")}
      onCancel={missing.cancelRemove}
      onConfirm={() => void missing.remove()}
    >
      {t("missing.ask.body", { count })}
    </Dialog>
  );
}

/** The list of missing files with what it is for above it and its actions below; a line when none is missing. It takes the focus when a question about a file that came back closes, so Tab goes on to its rows. */
export function MissingFiles(): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const files = missing.list.value;
  if (files === null) return <Status>{t("missing.loading")}</Status>;
  if (files.length === 0) return <Banner>{t("missing.none")}</Banner>;
  return (
    <div class="missing" ref={box} tabIndex={-1}>
      <IdentityChoices onClosed={() => box.current?.focus()} />
      <Banner tone="warn" title={t("missing.title", { count: files.length })}>
        {t("missing.body")}
      </Banner>
      <MissingTable files={files} />
      <MissingActions total={files.length} />
      <RemoveQuestion />
    </div>
  );
}
