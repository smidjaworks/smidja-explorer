// The comparison of the taggers (board 47), a sub-page of Settings ›
// Models (board 98) under its Breadcrumbs, from "Compare taggers" in
// Models and the tag manager's Taggers: asked first, then its progress while the taggers
// read, then the report per kind with the groups where they differ, and
// Keep or Make the default. Until there is a report it says why there is
// none. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { ComparisonGroup, ComparisonProgress, ComparisonRow, Model, TaggerComparison } from "../api";
import { formatDateTime, formatNumber, formatPercent, t } from "../i18n";
import { TAGGER } from "../modelrows";
import * as models from "../models";
import * as set from "../settings";
import { openModels } from "../tabs";
import * as compare from "../taggercompare";
import { answered, MIN_ANSWERED, pairOf, progress, report, stateOf } from "../taggercompare";
import {
  Banner,
  Breadcrumbs,
  Button,
  Dialog,
  EmptyState,
  Heading,
  Progress,
  PropertyList,
  Status,
  Table,
  type ListCell,
  type TableColumn,
  type TableRow,
} from "../ui";
import { RefusedBanner } from "./RefusedBanner";

/** The share of confidence a suggestion needs (ADR 0045 §2). */
const SUGGEST = 0.6;

/** The two taggers of the screen. */
export interface PairProps {
  active: Model | undefined;
  other: Model | undefined;
}

/** Where the sub-page is: Settings › Models › Compare the taggers; a crumb before the last goes back to Models. */
function Crumbs(): JSX.Element {
  const items = [t("settings.title"), t("settings.section.models"), t("compare.tab")];
  return (
    <Breadcrumbs
      items={items}
      aria-label={t("settings.where")}
      onNavigate={(i) => (i < items.length - 1 ? set.back() : undefined)}
    />
  );
}

/** The sub-page: where it is, the two taggers, then the run, the report or why there is none. */
export function ComparePage(): JSX.Element {
  useEffect(() => {
    void models.load();
    void compare.load();
    return compare.listen();
  }, []);
  const pair = pairOf(models.list());
  const { active, other } = pair;
  const title = active && other ? t("compare.title", { active: active.name, other: other.name }) : t("compare.tab");
  const st = stateOf(answered.value, report.value, progress.value);
  return (
    <section class="settings__section models__page" aria-label={t("compare.tab")}>
      <Crumbs />
      {st.kind === "report" ? (
        <Report report={st.report} {...pair} />
      ) : (
        <Heading level={1} title={title}>
          {t("compare.lead")}
        </Heading>
      )}
      {st.kind === "running" ? <Running progress={st.progress} {...pair} /> : null}
      {st.kind === "few" ? <Few count={st.answered} /> : null}
      {st.kind === "none" ? <None {...pair} /> : null}
      <Refused />
      {compare.asking.value && active && other ? <Ask active={active} other={other} /> : null}
    </section>
  );
}

/** Why the last start, stop or choice was refused, or why the last run failed. */
function Refused(): JSX.Element | null {
  const err = compare.refused.value;
  if (err) return <RefusedBanner error={err} onDismiss={() => compare.ask(false)} />;
  if (progress.value?.state === "failed")
    return (
      <Banner tone="danger" action={t("action.openLogFolder")} onAction={() => void compare.openLog()}>
        {t("compare.failed")}
      </Banner>
    );
  return null;
}

/** The props of the screen while there are too few answers. */
export interface FewProps {
  count: number;
}

/** Too few answers for a comparison, with how many there are of those needed. */
function Few({ count }: FewProps): JSX.Element {
  const needed = formatNumber(MIN_ANSWERED);
  return (
    <EmptyState icon="tag" title={t("compare.few.title")} plain>
      <span class="models__dialog">
        <span>{t("compare.few.count", { count: formatNumber(count), needed })}</span>
        <span>{t("compare.few.body", { needed })}</span>
      </span>
    </EmptyState>
  );
}

/** No report yet: Compare when the other tagger is ready, else where to install one. */
function None({ active, other }: PairProps): JSX.Element {
  if (active && compare.ready(other)) {
    return (
      <EmptyState
        icon="tag"
        title={t("compare.none.title")}
        plain
        action={t("compare.start")}
        onAction={() => compare.ask(true)}
      >
        {t("compare.none.ready")}
      </EmptyState>
    );
  }
  const body = active ? t("compare.none.install", { active: active.name }) : t("compare.none.body");
  return (
    <EmptyState
      icon="tag"
      title={t("compare.none.title")}
      plain
      action={t("models.settings.open")}
      onAction={openModels}
    >
      {body}
    </EmptyState>
  );
}

/** The props of the question before a run. */
export interface AskProps {
  active: Model;
  other: Model;
}

/** The question before a run (rule 1): what it reads and what it needs. */
function Ask({ active, other }: AskProps): JSX.Element {
  const items = [
    { label: t("compare.ask.sample"), value: t("compare.ask.sampleValue", { count: compare.SAMPLE }) },
    { label: t("compare.ask.needs"), value: t("compare.ask.needsValue", { name: other.name }) },
  ];
  return (
    <Dialog
      title={t("compare.ask.title")}
      confirm={t("compare.ask.confirm")}
      cancel={t("compare.ask.cancel")}
      onConfirm={() => void compare.start(other.id)}
      onCancel={() => compare.ask(false)}
    >
      <span class="models__dialog">
        <span>{t("compare.ask.body", { active: active.name, other: other.name })}</span>
        <PropertyList items={items} />
      </span>
    </Dialog>
  );
}

/** The props of the run. */
export interface RunningProps extends PairProps {
  progress: ComparisonProgress;
}

/** The run: each tagger's files read, and Stop (board 47, "While it runs"). */
function Running({ progress: p, active, other }: RunningProps): JSX.Element {
  const { done, total } = compare.doneOf(p);
  const held = p.state === "held";
  const label = t("compare.run.label", {
    active: active?.name ?? p.active,
    other: other?.name ?? p.candidate,
    activeRead: p.activeRead,
    otherRead: p.candidateRead,
    files: p.files,
  });
  return (
    <div class="compare__run">
      <Progress value={done} max={Math.max(total, 1)} tone={held ? "warn" : "accent"} label={label} />
      <Status
        shape="pill"
        tone={held ? "warn" : "ok"}
        action={t("compare.run.stop")}
        ground="raised"
        onAction={() => void compare.stop()}
      >
        {t(held ? "compare.run.heldPill" : "compare.run.pill", { done, total })}
      </Status>
      <span class="compare__note">{t("compare.run.body")}</span>
    </div>
  );
}

/** The props of the report. */
export interface ReportProps extends PairProps {
  report: TaggerComparison;
}

export interface ReportActionsProps {
  report: TaggerComparison;
  active: Model | undefined;
  other: Model | undefined;
  candidate: Model | undefined;
}

/** Keep, Make the default and Compare again, at the right of the report's heading. */
function ReportActions({ report: r, active, other, candidate }: ReportActionsProps): JSX.Element {
  return (
    <>
      <Button variant="primary" onClick={() => compare.keep(active?.name ?? r.active.name)}>
        {t("compare.report.keep", { name: active?.name ?? r.active.name })}
      </Button>
      {candidate && compare.canBeDefault(candidate) && !candidate.active.includes(TAGGER) ? (
        <Button onClick={() => void compare.makeDefault(candidate)}>
          {t("compare.report.make", { name: candidate.name })}
        </Button>
      ) : null}
      {compare.ready(other) ? <Button onClick={() => compare.ask(true)}>{t("compare.again")}</Button> : null}
    </>
  );
}

/** The report: the heading with Keep and Make the default, the table, the notes and the groups. */
function Report({ report: r, active, other }: ReportProps): JSX.Element {
  const answers = r.all.confirmed + r.all.rejected;
  const files = t("compare.report.files", { count: r.files });
  const candidate = models.byId(r.candidate.id) ?? other;
  return (
    <>
      <Heading
        level={1}
        title={t("compare.title", { active: r.active.name, other: r.candidate.name })}
        meta={formatDateTime(r.atMs)}
        count={files}
        end={<ReportActions active={active} other={other} candidate={candidate} report={r} />}
      >
        {t("compare.report.lead", { files: r.files, count: answers })}
      </Heading>
      <Banner title={t("compare.report.legendTitle")}>{t("compare.report.legend")}</Banner>
      <ReportTable report={r} />
      <Notes report={r} />
      <Groups report={r} />
    </>
  );
}

/** The props of a part of the report. */
export interface ReportPartProps {
  report: TaggerComparison;
}

/** The report's columns: the kind, the owner's answers, and each tagger's right and found; nothing sorts. */
type ReportColumn = "kind" | "answers" | "activeRight" | "activeFound" | "candidateRight" | "candidateFound";

/** The columns of the report, named by the two taggers. */
function reportColumns(r: TaggerComparison): TableColumn<ReportColumn>[] {
  return [
    { key: "kind", label: t("compare.col.kind"), width: "minmax(0, 1fr)" },
    { key: "answers", label: t("compare.col.answers"), width: "var(--column-word)" },
    { key: "activeRight", label: t("compare.col.right", { name: r.active.name }), width: "var(--column-xs)" },
    { key: "activeFound", label: t("compare.col.found", { name: r.active.name }), width: "var(--column-xs)" },
    { key: "candidateRight", label: t("compare.col.right", { name: r.candidate.name }), width: "var(--column-xs)" },
    { key: "candidateFound", label: t("compare.col.found", { name: r.candidate.name }), width: "var(--column-xs)" },
  ];
}

/** The table: per kind, the owner's answers and each tagger's right and found. */
function ReportTable({ report: r }: ReportPartProps): JSX.Element {
  const rows: ComparisonRow[] = [...r.kinds, { ...r.all, kind: "all" }];
  return (
    <Table
      aria-label={t("compare.report.table")}
      columns={reportColumns(r)}
      rows={rows}
      draw={(row): TableRow => ({ key: row.kind, cells: cellsOf(row) })}
    />
  );
}

/** A row's cells: its kind, its answers, and each tagger's two shares. */
function cellsOf(row: ComparisonRow): readonly (string | ListCell)[] {
  return [
    rowName(row.kind),
    { text: formatNumber(row.confirmed + row.rejected), mono: true },
    ...shares(row, "active"),
    ...shares(row, "candidate"),
  ];
}

/** A kind's name in the table. */
function rowName(kind: string): string {
  if (kind === "character") return t("compare.row.character");
  if (kind === "series") return t("compare.row.series");
  if (kind === "general") return t("compare.row.general");
  return t("compare.row.all");
}

/** A tagger's right and found in a row, or "Not given" for a kind it names nothing of. */
function shares(row: ComparisonRow, who: "active" | "candidate"): ListCell[] {
  if (!row[who].given) return [{ text: t("compare.cell.notGiven") }, { text: t("compare.cell.notGiven") }];
  const cell = (share: number | null): ListCell => ({
    text: share === null ? t("compare.cell.empty") : formatPercent(share),
    mono: true,
  });
  return [cell(compare.rightOf(row, who)), cell(compare.foundOf(row, who))];
}

/** The notes under the table: the merge's threshold, the tags neither knows, the files left out. */
function Notes({ report: r }: ReportPartProps): JSX.Element {
  return (
    <span class="models__dialog compare__note">
      <span>{t("compare.report.note", { suggest: formatPercent(SUGGEST) })}</span>
      {r.all.unknown > 0 ? <span>{t("compare.report.unknown", { count: r.all.unknown })}</span> : null}
      {r.skipped > 0 ? <span>{t("compare.report.skipped", { count: r.skipped })}</span> : null}
    </span>
  );
}

/** The groups where the two differ, each opening its files as a view (rule 6). */
function Groups({ report: r }: ReportPartProps): JSX.Element | null {
  if (r.groups.length === 0) return null;
  return (
    <div class="compare__groups">
      {r.groups.map((g) => (
        <Heading
          level={4}
          key={`${g.kind}-${g.what}-${g.tagger}`}
          title={groupName(g, r)}
          count={formatNumber(g.count)}
          note={t("compare.group.open")}
          onClick={() => void compare.openGroup(g, groupName(g, r))}
        />
      ))}
    </div>
  );
}

/** "Characters only PixAI found", "General tags WD gave and you rejected". */
function groupName(g: ComparisonGroup, r: TaggerComparison): string {
  const name = g.tagger === "active" ? r.active.name : r.candidate.name;
  const kind =
    g.kind === "character"
      ? t("compare.group.character")
      : g.kind === "series"
        ? t("compare.group.series")
        : t("compare.group.general");
  return t(g.what === "found" ? "compare.group.found" : "compare.group.wrong", { kind, name });
}
