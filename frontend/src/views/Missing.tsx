// The missing files (design board 18, ADR 0024): in place of the open
// folder's entries, the files a listing no longer found, with when each was
// last seen, in a virtual Table (board 100). A click chooses a file, Ctrl
// and a click or Ctrl+Space adds or lets one go, Shift a run, Ctrl+A all;
// the bar under the list looks again or removes the chosen files from the
// library. Above them, the files that came back matching more than one
// (board 36).

import type { JSX } from "preact";
import { useRef } from "preact/hooks";
import type { MissingFile } from "../api";
import { formatDate, formatSize, t } from "../i18n";
import * as missing from "../missing";
import { IdentityChoices } from "./IdentityChoice";
import { Banner, Button, Dialog, SelectionBar, Status, Table, type TableColumn, type TableRow } from "../ui";

type Column = "tick" | "name" | "where" | "seen" | "size";

/** The tick, name, folder, last seen and the size at the right; nothing sorts, last seen first. */
const columns = (): TableColumn<Column>[] => [
  { key: "tick", label: "", width: "20px" },
  { key: "name", label: t("missing.col.name"), width: "minmax(0, 2fr)" },
  { key: "where", label: t("missing.col.where"), width: "minmax(0, 3fr)", mono: true },
  { key: "seen", label: t("missing.col.seen"), width: "110px" },
  { key: "size", label: t("missing.col.size"), width: "90px", align: "end", mono: true },
];

/** One missing file as a row: the tick while chosen. */
function drawFile(file: MissingFile, chosen: ReadonlySet<number>): TableRow {
  const on = chosen.has(file.id);
  return {
    key: file.id,
    selected: on,
    cells: [
      on ? "✓" : "",
      file.name,
      file.dirPath,
      file.seenMs > 0 ? formatDate(file.seenMs) : "",
      formatSize(file.size),
    ],
  };
}

export interface MissingTableProps {
  files: readonly MissingFile[];
}

/** The table of missing files, drawn a screen at a time: a click chooses one, Ctrl and a click adds or lets it go. */
function MissingTable({ files }: MissingTableProps): JSX.Element {
  const chosen = missing.chosen.value;
  return (
    <Table
      aria-label={t("missing.label")}
      virtual
      columns={columns()}
      rows={files}
      draw={(f) => drawFile(f, chosen)}
      onChoose={(f, extend) => (extend ? missing.flip(f.id) : missing.only(f.id))}
      onPick={(picked) => missing.pick(picked.map((f) => f.id))}
      onClear={missing.unchoose}
    />
  );
}

export interface MissingActionsProps {
  total: number;
}

/** What can be done with the missing files: choose them all, look again, remove the chosen ones. */
function MissingActions({ total }: MissingActionsProps): JSX.Element {
  const chosen = missing.chosen.value.size;
  return (
    <SelectionBar
      moreLabel={t("selection.more")}
      summary={t("missing.chosen", { count: chosen, total })}
      aria-label={t("missing.label")}
    >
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
