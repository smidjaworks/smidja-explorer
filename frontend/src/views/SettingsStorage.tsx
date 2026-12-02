// The section "Storage" of the settings (board 70): the facts at the top,
// the free space of each drive, the app's own files in the data folder and
// the models folder (library.db by table filling in when its slow part is
// measured), the pictures by library folder and by format, and what can be
// won back. Each list is a Table, largest first, sorted by a press on a
// header (board 68); the rows come from storage.ts and storageRows.ts, and
// the only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { Storage } from "../api";
import { errorText, formatList, formatDateTime, formatNumber, formatSize, t, textFor } from "../i18n";
import * as models from "../models";
import * as storage from "../storage";
import { Banner, Button, Heading, Progress, Status, TabState, Table, useTableSort } from "../ui";
import { TabFailed } from "./ToolTab";
import type { ListCell, TableColumn, TableRow, TableSort } from "../ui";
import {
  dataRows,
  folderRows,
  formatRows,
  modelRows,
  sortRows,
  tableRows,
  winRows,
  type Cell,
  type Row,
} from "../storageRows";

type Column = TableColumn<string>;

/** A column; `more` sets its width, alignment and sorting. */
const col = (key: string, label: string, more: Partial<Column> = {}): Column => ({ key, label, ...more });
/** A number at the right in the count type, most first on its first press. */
const number = (key: string, label: string): Column =>
  col(key, label, { width: "96px", align: "end", mono: true, sortable: true, first: "descending" });
/** The column of the actions. */
const act = (): Column => col("act", "", { width: "220px" });

/** The app's own files: what, where, size, note, action. */
const itemColumns = (): readonly Column[] => [
  col("what", t("storage.col.what"), { sortable: true, width: "minmax(0, 1.4fr)" }),
  col("where", t("storage.col.where"), { mono: true, width: "minmax(0, 1.6fr)" }),
  number("size", t("storage.col.size")),
  col("note", t("storage.col.note"), { width: "minmax(0, 1.4fr)" }),
  act(),
];
/** library.db by table: the table and its size. */
const tableColumns = (): readonly Column[] => [
  col("table", t("storage.col.table"), { sortable: true, mono: true }),
  number("size", t("storage.col.size")),
];
/** The library folders: the folder, files, size and its largest formats. */
const folderColumns = (): readonly Column[] => [
  col("folder", t("storage.col.folder"), { sortable: true, mono: true, width: "minmax(0, 1.4fr)" }),
  number("files", t("storage.col.files")),
  number("size", t("storage.col.size")),
  col("formats", t("storage.col.formats"), { width: "minmax(0, 1.6fr)" }),
];
/** The formats: the format, files, size, and what a group holds. */
const formatColumns = (): readonly Column[] => [
  col("format", t("storage.col.format"), { sortable: true, width: "minmax(0, 1.4fr)" }),
  number("files", t("storage.col.files")),
  number("size", t("storage.col.size")),
  col("note", "", { width: "minmax(0, 1.6fr)" }),
];
/** What can be won back: what, size, how, action. */
const winColumns = (): readonly Column[] => [
  col("what", t("storage.col.what"), { width: "minmax(0, 1.4fr)" }),
  number("size", t("storage.col.size")),
  col("how", t("storage.col.how"), { width: "minmax(0, 1.6fr)" }),
  act(),
];

/** The page: its heading with "Measure again", then each part once it is measured. */
export function StorageSection(): JSX.Element {
  useEffect(() => {
    if (!models.state.value) void models.load();
    return storage.listen();
  }, []);
  const info = storage.info.value;
  const failed = storage.failed.value;
  const refused = storage.refused.value;
  return (
    <section class="settings__section settings__section--wide storage">
      <div class="settings__head">
        <Heading
          level={1}
          title={t("settings.section.storage")}
          meta={info ? t("storage.measured", { time: formatDateTime(info.measuredMs) }) : ""}
        >
          {t("storage.body")}
        </Heading>
        {info?.measuring ? <Status tone="idle">{t("storage.measuring")}</Status> : null}
        <Button onClick={() => void storage.measureAgain()}>{t("storage.measureAgain")}</Button>
      </div>
      {failed ? (
        <TabFailed
          title={t(info ? "storage.failedAgain" : "storage.failed")}
          error={failed}
          onRetry={() => void storage.load()}
        />
      ) : null}
      {refused ? <Banner tone="warn">{errorText(refused)}</Banner> : null}
      {info ? <StoragePage info={info} /> : failed ? null : <TabState title={t("storage.loading")} />}
    </section>
  );
}

export interface StoragePageProps {
  info: Storage;
}

/** The parts of the page, in the board's order. */
function StoragePage({ info }: StoragePageProps): JSX.Element {
  const catalogue = models.list();
  const wins = storage.wins(info, catalogue);
  return (
    <>
      <Facts info={info} wins={wins} />
      <Drives info={info} />
      <OwnFiles info={info} />
      <Pictures info={info} />
      <WonBack info={info} wins={wins} />
    </>
  );
}

export interface FactsProps {
  info: Storage;
  wins: readonly storage.WinRow[];
}

/** The four facts at the top: the pictures, the app's files, what can be won back, the free space. */
function Facts({ info, wins }: FactsProps): JSX.Element {
  const pics = storage.pictures(info.folders);
  const data = storage.bytesOf(info.data);
  const own = storage.bytesOf(info.models);
  const won = storage.winTotals(wins);
  const drive = storage.dataDrive(info);
  return (
    <div class="storage__facts">
      <Fact
        label={t("storage.fact.pictures")}
        value={formatSize(pics.bytes)}
        detail={t("storage.fact.picturesDetail", { count: pics.files })}
      />
      <Fact
        label={t("storage.fact.own")}
        value={formatSize(data + own)}
        detail={t("storage.fact.ownDetail", { data: formatSize(data), models: formatSize(own) })}
      />
      <Fact
        label={t("storage.fact.won")}
        value={formatSize(won.bytes)}
        detail={t("storage.fact.wonDetail", { size: formatSize(won.today) })}
      />
      <Fact
        label={t("storage.fact.free", { drive: drive?.root ?? "" })}
        value={drive ? formatSize(drive.free) : t("storage.fact.noDrive")}
        detail={drive && storage.isLow(drive) ? t("storage.fact.freeLow") : t("storage.fact.freeDetail")}
      />
    </div>
  );
}

export interface FactProps {
  label: string;
  value: string;
  detail: string;
}

/** One fact: its name, the number in the count type, and a line under it. */
function Fact({ label, value, detail }: FactProps): JSX.Element {
  return (
    <div class="storage__fact">
      <Heading level={3} title={label} />
      <span class="storage__value">{value}</span>
      <span class="hint">{detail}</span>
    </div>
  );
}

/** Each drive with its bar, in warn under a tenth free (rule 6). */
function Drives({ info }: StoragePageProps): JSX.Element {
  return (
    <div class="storage__part">
      <Heading level={2} title={t("storage.drives")}>
        {t("storage.drives.body")}
      </Heading>
      {info.drives.map((d) => {
        const low = storage.isLow(d);
        const holds = d.holds.map((h) => textFor(`storage.holds.${h}`) ?? h);
        const sizes = { free: formatSize(d.free), total: formatSize(d.total) };
        return (
          <div key={d.root} class="storage__drive">
            <span>
              <span class="storage__root">{d.root}</span> <span class="hint">{formatList(holds)}</span>
            </span>
            <Progress value={d.total - d.free} max={d.total} tone={low ? "warn" : "accent"} aria-label={d.root} />
            {low ? (
              <Status tone="warn">{t("storage.drive.low", sizes)}</Status>
            ) : (
              <span class="storage__count">{t("storage.drive.free", sizes)}</span>
            )}
          </div>
        );
      })}
    </div>
  );
}

/** The data folder and the models folder, each a list largest first; library.db by table under them. */
function OwnFiles({ info }: StoragePageProps): JSX.Element {
  const data = storage.bytesOf(info.data);
  const own = storage.bytesOf(info.models);
  const body = info.modelsPath
    ? t("storage.own.body", { data: info.dataPath, models: info.modelsPath })
    : t("storage.own.bodyNoModels", { data: info.dataPath });
  return (
    <div class="storage__part">
      <Heading
        level={2}
        title={t("storage.own")}
        count={formatSize(data + own)}
        action={t("storage.action.openData")}
        onAction={storage.openData}
      >
        {body}
      </Heading>
      <Heading level={4} title={t("storage.dataFolder")} count={formatSize(data)} />
      <SortedTable label={t("storage.dataFolder")} columns={itemColumns()} rows={dataRows(info)} />
      <TableSizes info={info} />
      {info.modelsPath ? (
        <>
          <Heading
            level={4}
            title={t("storage.modelsFolder")}
            count={formatSize(own)}
            action={t("storage.openModelsFolder")}
            onAction={storage.openModelsFolder}
          />
          {info.models.length === 0 ? (
            <p class="hint">{t("storage.models.none")}</p>
          ) : (
            <SortedTable label={t("storage.modelsFolder")} columns={itemColumns()} rows={modelRows(info)} />
          )}
        </>
      ) : null}
    </div>
  );
}

/** library.db by table: the largest ones and the rest in one line, or a line while it is measured. */
function TableSizes({ info }: StoragePageProps): JSX.Element {
  const rows = tableRows(info.tables);
  return (
    <>
      <Heading level={4} title={t("storage.tables")} />
      {rows.length === 0 ? (
        <p class="hint">{info.measuring ? t("storage.tables.measuring") : t("storage.tables.none")}</p>
      ) : (
        <SortedTable label={t("storage.tables")} columns={tableColumns()} rows={rows} />
      )}
    </>
  );
}

/** The pictures by library folder and by format, from library.db's sums. */
function Pictures({ info }: StoragePageProps): JSX.Element {
  const pics = storage.pictures(info.folders);
  return (
    <div class="storage__part">
      <Heading level={2} title={t("storage.pictures")} count={formatSize(pics.bytes)}>
        {t("storage.pictures.body")}
      </Heading>
      {info.folders.length === 0 ? (
        <p class="hint">{t("storage.pictures.none")}</p>
      ) : (
        <>
          <SortedTable label={t("storage.byFolder")} columns={folderColumns()} rows={folderRows(info.folders)} />
          <SortedTable label={t("storage.byFormat")} columns={formatColumns()} rows={formatRows(info.folders)} />
        </>
      )}
    </div>
  );
}

/** What can be won back, each row with its action today or marked proposed (rule 5). */
function WonBack({ info, wins }: FactsProps): JSX.Element {
  const rows = winRows(wins);
  return (
    <div class="storage__part">
      <Heading level={2} title={t("storage.win")} count={formatSize(storage.winTotals(wins).bytes)}>
        {t("storage.win.body")}
      </Heading>
      {rows.length === 0 ? (
        <p class="hint">{info.measuring ? t("storage.win.measuring") : t("storage.win.none")}</p>
      ) : (
        <SortedTable label={t("storage.win")} columns={winColumns()} rows={rows} />
      )}
    </div>
  );
}

/** The keys of the columns that sort. */
const sortable = (columns: readonly Column[]): string[] => columns.filter((c) => c.sortable).map((c) => c.key);

/** Every list starts largest first (rule 4). */
const BY_SIZE: TableSort<string> = { key: "size", dir: "descending" };

export interface SortedTableProps {
  label: string;
  columns: readonly Column[];
  rows: readonly Row[];
}

/** A list as a Table, largest first, sorted again by a press on a sortable header. */
function SortedTable({ label, columns, rows }: SortedTableProps): JSX.Element {
  const [sort, onSort] = useTableSort(BY_SIZE, sortable(columns));
  const at = columns.findIndex((c) => c.key === sort.key);
  return (
    <Table
      aria-label={label}
      columns={columns}
      rows={at < 0 ? rows : sortRows(rows, at, sort.dir)}
      draw={drawRow}
      sort={sort}
      onSort={onSort}
    />
  );
}

/** A row as the Table draws it. */
const drawRow = (r: Row): TableRow => ({ key: r.key, cells: r.cells.map(cellOf) });

/** A cell of a row as the Table draws it: a size in the count type with its bytes as the tooltip, an action as its button, a proposed one as a status. */
function cellOf(cell: Cell): string | ListCell {
  if (typeof cell === "string") return cell;
  switch (cell.kind) {
    case "mono":
      return { text: cell.text, mono: true };
    case "bytes":
      return {
        text: <span title={t("storage.bytes", { count: cell.bytes })}>{formatSize(cell.bytes)}</span>,
        mono: true,
      };
    case "count":
      return { text: formatNumber(cell.count), mono: true };
    case "ok":
      return { text: cell.text, tone: "ok" };
    case "action":
      return { text: cell.run ? <ActionCell label={cell.label} run={cell.run} /> : <ActionCell label={cell.label} /> };
  }
}

export interface ActionCellProps {
  label: string;
  /** What the button does; without it the action is proposed, not built. */
  run?: () => void;
}

/** The action of a row: a small button, or the action marked proposed. */
function ActionCell({ label, run }: ActionCellProps): JSX.Element {
  if (!run) {
    return (
      <Status tone="idle" detail={t("storage.proposed")}>
        {label}
      </Status>
    );
  }
  return (
    <Button size="xs" variant="plain" onClick={run}>
      {label}
    </Button>
  );
}
