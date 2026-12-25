// The missing files (design board 18, ADR 0024): in place of the open
// folder's entries, the files a listing no longer found, with when each was
// last seen, in a virtual Table (board 100). A click chooses a file, Ctrl
// and a click or Ctrl+Space adds or lets one go, Shift a run, Ctrl+A all;
// the bar under the list looks again or removes the chosen files from the
// library. Above them, the files that came back matching more than one
// (board 36). The rows are grouped by folder (board 170); a folder whose
// drive or library folder cannot be reached is a muted group with its
// reason, never chosen, and a warn banner says so.

import type { JSX } from "preact";
import { useMemo, useRef } from "preact/hooks";
import type { MissingFile } from "../api";
import { formatDate, formatList, formatNumber, formatSize, t } from "../i18n";
import * as missing from "../missing";
import { IdentityChoices } from "./IdentityChoice";
import {
  Banner,
  Button,
  Dialog,
  SelectionBar,
  Status,
  Table,
  type TableColumn,
  type TableGroup,
  type TableRow,
} from "../ui";
import { takeFocus } from "../ui/focus";
import { TabFailed } from "./ToolTab";

type Column = "tick" | "name" | "where" | "seen" | "size";

/** The tick, name, folder, last seen and the size at the right; nothing sorts, by folder, last seen first. */
const columns = (): TableColumn<Column>[] => [
  { key: "tick", label: "", width: "var(--control-xs)" },
  { key: "name", label: t("missing.col.name"), width: "minmax(0, 2fr)" },
  { key: "where", label: t("missing.col.where"), width: "minmax(0, 3fr)", mono: true },
  { key: "seen", label: t("missing.col.seen"), width: "var(--column-word)" },
  { key: "size", label: t("missing.col.size"), width: "var(--column-short)", align: "end", mono: true },
];

/** Why a group of missing files is there: moved or deleted, or its drive or library folder away. */
function groupNote(file: MissingFile): string {
  if (file.away === "drive") return t("missing.group.drive", { drive: missing.driveOf(file.dirPath) });
  if (file.away === "folder") return t("missing.group.folder");
  return t("missing.group.gone");
}

/** One missing file as a row: the tick while chosen, muted while its folder is away. */
function drawFile(file: MissingFile, chosen: ReadonlySet<number>): TableRow {
  const on = chosen.has(file.id);
  return {
    key: file.id,
    selected: on,
    muted: missing.isAway(file),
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

/** The heading of each folder's files, with how many the list holds. */
function folderGroups(files: readonly MissingFile[]): Map<string, TableGroup> {
  const counts = new Map<string, number>();
  for (const f of files) counts.set(f.dirPath, (counts.get(f.dirPath) ?? 0) + 1);
  const out = new Map<string, TableGroup>();
  for (const f of files) {
    if (out.has(f.dirPath)) continue;
    const count = formatNumber(counts.get(f.dirPath) ?? 0);
    out.set(f.dirPath, { key: f.dirPath, title: f.dirPath, count, note: groupNote(f) });
  }
  return out;
}

/** A row's key. */
const idOf = (file: MissingFile): number => file.id;

/** The table of missing files by folder, drawn a screen at a time: a click chooses one, Ctrl and a click adds or lets it go. */
function MissingTable({ files }: MissingTableProps): JSX.Element {
  const chosen = missing.chosen.value;
  const rows = useMemo(() => missing.byFolder(files), [files]);
  const groups = folderGroups(rows);
  return (
    <Table
      aria-label={t("missing.label")}
      virtual
      columns={columns()}
      rows={rows}
      draw={(f) => drawFile(f, chosen)}
      rowKey={idOf}
      groupOf={(f) => groups.get(f.dirPath)}
      onChoose={(f, extend) => (extend ? missing.flip(f.id) : missing.only(f.id))}
      onPick={(picked) => missing.pick(picked.map((f) => f.id))}
      onClear={missing.unchoose}
    />
  );
}

export interface MissingActionsProps {
  total: number;
}

/** What can be done with the missing files: choose them all (not those away), look again, remove the chosen ones. */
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

export interface RemoveQuestionProps {
  /** How many files of the list are away: not in the removal. */
  away: number;
}

/** The question before the chosen files are removed: it names their folders, says those away are not in it, and that it can't be undone (board 170); Cancel has the focus. */
function RemoveQuestion({ away }: RemoveQuestionProps): JSX.Element | null {
  if (!missing.asked.value) return null;
  const count = missing.chosen.value.size;
  return (
    <Dialog
      title={t("missing.ask.title", { count })}
      cancel={t("missing.ask.cancel")}
      confirm={t("missing.ask.confirm", { count })}
      onCancel={missing.cancelRemove}
      onConfirm={() => void missing.remove()}
    >
      <p>{t("missing.ask.from", { count, folders: formatList(missing.chosenFolders()) })}</p>
      <p>{t("missing.ask.body", { count })}</p>
      {away > 0 ? <p>{t("missing.ask.away", { count: away })}</p> : null}
    </Dialog>
  );
}

export interface AwayBannersProps {
  files: readonly MissingFile[];
}

/** A warn banner for each drive or library folder that cannot be reached: its files are not missing; Look again. */
function AwayBanners({ files }: AwayBannersProps): JSX.Element {
  return (
    <>
      {missing.awayPlaces(files).map((p) => (
        <Banner
          key={p.why + p.where}
          tone="warn"
          action={t("missing.lookAgain")}
          onAction={() => void missing.lookAgain()}
        >
          {p.why === "drive"
            ? t("missing.away.drive", { drive: p.where, count: p.count })
            : t("missing.away.folder", { folder: p.where, count: p.count })}
        </Banner>
      ))}
    </>
  );
}

/** The list of missing files with what it is for above it and its actions below; a line when none is missing, and Try again when it could not be read. It takes the focus when a question about a file that came back closes, so Tab goes on to its rows. */
export function MissingFiles(): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const files = missing.list.value;
  const failed = missing.failed.value;
  if (files === null && failed)
    return <TabFailed title={t("missing.failed")} error={failed} onRetry={() => void missing.reload()} />;
  if (files === null) return <Status>{t("missing.loading")}</Status>;
  if (files.length === 0) return <Banner>{t("missing.none")}</Banner>;
  const gone = files.filter((f) => !missing.isAway(f)).length;
  return (
    <div class="missing" ref={box} tabIndex={-1}>
      <IdentityChoices onClosed={() => takeFocus(box.current)} />
      <AwayBanners files={files} />
      <Banner tone="warn" title={t("missing.title", { count: gone })}>
        {t("missing.body")}
      </Banner>
      <MissingTable files={files} />
      <MissingActions total={gone} />
      <RemoveQuestion away={files.length - gone} />
    </div>
  );
}
