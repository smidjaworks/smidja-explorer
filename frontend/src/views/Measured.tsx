// The card "Measured on this computer" of About and diagnostics (board 218,
// ADR 0075): the worker's calls, the databases' queries, the app's memory
// and threads, the background work and the thumbnails, each with the line
// of the last 24 hours. The rows come from measured.ts; the only markup
// written here is layout.

import type { ComponentChildren, JSX } from "preact";
import * as m from "../measured";
import type { CallLine, FigureLine, JobRowLine } from "../measured";
import type { Metrics } from "../api";
import { formatTime, t } from "../i18n";
import {
  Button,
  Card,
  EmptyState,
  Heading,
  InlineError,
  Sparkline,
  Status,
  Table,
  type TableColumn,
  type TableRow,
} from "../ui";

/** The columns of the worker's calls. */
const callColumns = (): TableColumn<"what" | "n" | "p50" | "p95" | "line">[] => [
  { key: "what", label: t("measured.head.call"), width: "minmax(0, 1.4fr)" },
  { key: "n", label: t("measured.head.calls"), width: "var(--column-short)", align: "end", mono: true },
  { key: "p50", label: t("measured.head.p50"), width: "var(--column-short)", align: "end", mono: true },
  { key: "p95", label: t("measured.head.p95"), width: "minmax(0, 1fr)", align: "end", mono: true },
  { key: "line", label: t("measured.head.day"), width: "var(--column-word)" },
];

/** The columns of the databases' queries. */
const storeColumns = (): TableColumn<"what" | "n" | "p50" | "p95" | "slow" | "line">[] => [
  { key: "what", label: t("measured.head.database"), width: "minmax(0, 1.4fr)" },
  { key: "n", label: t("measured.head.queries"), width: "var(--column-short)", align: "end", mono: true },
  { key: "p50", label: t("measured.head.p50"), width: "var(--column-short)", align: "end", mono: true },
  { key: "p95", label: t("measured.head.p95"), width: "minmax(0, 1fr)", align: "end", mono: true },
  { key: "slow", label: t("measured.head.slow"), width: "var(--column-count)", align: "end", mono: true },
  { key: "line", label: t("measured.head.perStep"), width: "var(--column-word)" },
];

/** The columns of the runtime's figures. */
const figureColumns = (): TableColumn<"what" | "now" | "most" | "line">[] => [
  { key: "what", label: t("measured.head.figure"), width: "minmax(0, 1.2fr)" },
  { key: "now", label: t("measured.head.now"), width: "var(--column-short)", align: "end", mono: true },
  { key: "most", label: t("measured.head.most"), width: "var(--column-short)", align: "end", mono: true },
  { key: "line", label: t("measured.head.day"), width: "var(--column-word)" },
];

/** The columns of the background work. */
const jobColumns = (): TableColumn<"what" | "n" | "files" | "last">[] => [
  { key: "what", label: t("measured.head.work"), width: "minmax(0, 1.3fr)" },
  { key: "n", label: t("measured.head.passes"), width: "var(--column-count)", align: "end", mono: true },
  { key: "files", label: t("measured.head.files"), width: "var(--column-short)", align: "end", mono: true },
  { key: "last", label: t("measured.head.last"), width: "minmax(0, 1fr)", align: "end", mono: true },
];

/** A row's line: past the limit in warn. */
function line(r: CallLine, bars: boolean): JSX.Element {
  return (
    <Sparkline
      values={r.series}
      {...(bars ? { kind: "bars" as const, min: 0 } : {})}
      {...(r.over ? { tone: "warn" as const } : {})}
      title={r.seriesLabel}
      aria-label={r.seriesLabel}
    />
  );
}

/** A call of the worker as a row. */
const callRow = (r: CallLine): TableRow => ({
  key: r.key,
  cells: [
    r.name,
    r.count,
    r.p50,
    { text: r.p95, ...(r.over ? { tone: "warn" as const } : {}) },
    { text: line(r, false) },
  ],
  ...(r.over ? { tone: "warn" as const } : {}),
});

/** A database as a row. */
const storeRow = (r: CallLine): TableRow => ({
  key: r.key,
  cells: [
    r.name,
    r.count,
    r.p50,
    { text: r.p95, ...(r.over ? { tone: "warn" as const } : {}) },
    r.slow ?? "",
    { text: line(r, true) },
  ],
  ...(r.over ? { tone: "warn" as const } : {}),
});

/** A runtime figure as a row. */
const figureRow = (r: FigureLine): TableRow => ({
  key: r.key,
  cells: [
    r.name,
    r.now,
    r.most,
    { text: <Sparkline values={r.series} title={r.seriesLabel} aria-label={r.seriesLabel} /> },
  ],
});

/** A kind of background work as a row. */
const jobRow = (r: JobRowLine): TableRow => ({ key: r.key, cells: [r.name, r.passes, r.files, r.last] });

export interface MeasuredCardProps {
  /** What Go measured, as the page last read it. */
  metrics: Metrics;
  /** How often the worker restarted since the app started, from the diagnostics. */
  restarts: number;
}

/** The card: its first line, then the four tables, or the empty state before anything was measured. */
export function MeasuredCard({ metrics, restarts }: MeasuredCardProps): JSX.Element {
  const failed = m.failed.value;
  const end = (
    <span class="measured__end">
      {t("measured.read", { time: formatTime(metrics.readMs) })}
      <Button size="sm" variant="plain" icon="refresh" onClick={() => void m.refresh()}>
        {t("measured.refresh")}
      </Button>
    </span>
  );
  return (
    <Card title={t("measured.title")} end={end}>
      <div class="measured">
        <p class="hint">{t("measured.lead", { time: formatTime(metrics.sinceMs) })}</p>
        {failed ? <InlineError>{t("measured.refreshFailed")}</InlineError> : null}
        {m.isEmpty(metrics) ? (
          <EmptyState plain icon="info" title={t("measured.empty.title")}>
            {t("measured.empty.body")}
          </EmptyState>
        ) : (
          <MeasuredTables metrics={metrics} restarts={restarts} />
        )}
      </div>
    </Card>
  );
}

export interface PartProps<T> {
  /** The part's title, which also names its table. */
  title: string;
  /** One line under the title: what the part counts. */
  hint: string;
  columns: readonly TableColumn<string>[];
  rows: readonly T[];
  draw: (row: T) => TableRow;
  /** Under the table, such as the worker's restarts. */
  children?: ComponentChildren;
}

/** One part of the card: its title and line, then its table. */
function Part<T>({ title, hint, columns, rows, draw, children }: PartProps<T>): JSX.Element {
  return (
    <div class="measured__part">
      <Heading level={3} flush title={title}>
        {hint}
      </Heading>
      <Table aria-label={title} columns={columns} rows={rows} draw={draw} empty={{ title: t("measured.notYet") }} />
      {children}
    </div>
  );
}

/** The four tables: the worker, the databases, then the runtime and the background work side by side. */
function MeasuredTables({ metrics, restarts }: MeasuredCardProps): JSX.Element {
  return (
    <>
      <Part
        title={t("measured.worker")}
        hint={t("measured.worker.hint")}
        columns={callColumns()}
        rows={m.workerLines(metrics)}
        draw={callRow}
      >
        {restarts > 0 ? (
          <Status tone="idle" detail={t("measured.restarted.detail")}>
            {t("measured.restarted", { count: restarts })}
          </Status>
        ) : null}
      </Part>
      <Part
        title={t("measured.stores")}
        hint={t("measured.stores.hint", { limit: m.timeText(metrics.slowMs) })}
        columns={storeColumns()}
        rows={m.storeLines(metrics)}
        draw={storeRow}
      />
      <div class="measured__pair">
        <Part
          title={t("measured.runtime")}
          hint={t("measured.runtime.hint", { time: formatTime(metrics.sinceMs) })}
          columns={figureColumns()}
          rows={m.figureLines(metrics)}
          draw={figureRow}
        />
        <Part
          title={t("measured.jobs")}
          hint={t("measured.jobs.hint")}
          columns={jobColumns()}
          rows={m.jobLines(metrics)}
          draw={jobRow}
        />
      </div>
    </>
  );
}
