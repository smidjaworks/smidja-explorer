// The section "About and diagnostics" of the settings (board UiAbout):
// versions, the worker, the data folder, the library's counts, what the
// app measured on this computer (Measured.tsx, board 218) and the recent
// problems, with "Copy details", "Open the log folder" and the way
// to Settings › Storage (board 70, rule 1), then the
// licences of what the app is built from (Licences.tsx). The rows
// come from about.ts; the only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import * as about from "../about";
import * as set from "../settings";
import type { AboutRow, AboutSection } from "../about";
import type { Problem } from "../api";
import { t } from "../i18n";
import { GUIDE_START } from "../guidelinks";
import { openGuide } from "../tabs";
import { Button, Card, Status, Heading, TabState, Table, type TableColumn, type TableRow } from "../ui";
import { RefusedBanner } from "./RefusedBanner";
import { TabFailed } from "./ToolTab";
import { LicencesCard } from "./Licences";
import { MeasuredCard } from "./Measured";
import { measured } from "../measured";

/** The columns of the recent problems: when, what kind, what happened; nothing sorts, newest first. */
const problemColumns = (): TableColumn<"when" | "kind" | "what">[] => [
  { key: "when", label: t("about.problems.head.when"), width: "var(--column-xs)", mono: true },
  { key: "kind", label: t("about.problems.head.kind"), width: "var(--column-word)" },
  { key: "what", label: t("about.problems.head.what"), width: "minmax(0, 1fr)" },
];

/** A problem and its place in the list, which names its row. */
interface ProblemAt {
  problem: Problem;
  at: number;
}

/** A problem as a row: when, what kind, what happened. */
function problemRow({ problem, at }: ProblemAt): TableRow {
  return { key: at, cells: about.problemLine(problem) };
}

/** The page: its buttons, the four sections and the recent problems. */
export function AboutPage(): JSX.Element {
  useEffect(() => void about.load(), []);
  const info = about.info.value;
  const failed = about.failed.value;
  const now = Date.now();
  return (
    <section class="settings__section">
      <div class="settings__head">
        <Heading level={1} title={t("settings.section.about")} />
        <Button variant="primary" disabled={!info} onClick={() => void about.copyDetails()}>
          {t("about.copy")}
        </Button>
        <Button onClick={() => void about.openLogFolder()}>{t("action.openLogFolder")}</Button>
        <Button variant="quiet" onClick={() => set.goTo("storage")}>
          {t("about.storage")}
        </Button>
        <Button variant="quiet" icon="help" onClick={() => openGuide({ id: GUIDE_START })}>
          {t("about.guide")}
        </Button>
      </div>
      <p class="hint">{t("about.hint")}</p>
      {failed ? (
        <TabFailed
          title={t(info ? "about.failedAgain" : "about.failed")}
          error={failed}
          onRetry={() => void about.load()}
        />
      ) : null}
      <RefusedBanner error={about.refused.value} onDismiss={about.dismiss} />
      {info ? (
        <>
          <div class="about__grid">
            {about.sections(info, now).map((s) => (
              <AboutCard key={s.title} section={s} />
            ))}
          </div>
          <MeasuredCard metrics={measured.value ?? info.metrics} restarts={info.worker.restarts} />
          <Problems problems={info.problems ?? []} />
          <LicencesCard />
        </>
      ) : failed ? null : (
        <TabState title={t("about.loading")} />
      )}
    </section>
  );
}

export interface AboutCardProps {
  section: AboutSection;
}

/** One section: its title and its rows of a label and a value. */
function AboutCard({ section }: AboutCardProps): JSX.Element {
  return (
    <Card title={section.title}>
      {section.rows.map((r) => (
        <AboutLine key={r.label} line={r} />
      ))}
    </Card>
  );
}

export interface AboutLineProps {
  line: AboutRow;
}

/** A label and its value: plain, in the count type, or as a status. */
function AboutLine({ line }: AboutLineProps): JSX.Element {
  return (
    <div class="about__row">
      <span class="about__label">{line.label}</span>
      {line.tone ? (
        <Status tone={line.tone}>{line.value}</Status>
      ) : (
        <span class={line.mono ? "about__value about__value--mono" : "about__value"}>{line.value}</span>
      )}
    </div>
  );
}

export interface ProblemsProps {
  problems: readonly Problem[];
}

/** The recent problems, newest first; with none, the table says there were none. */
function Problems({ problems }: ProblemsProps): JSX.Element {
  return (
    <Card title={t("about.problems")}>
      <Table
        aria-label={t("about.problems")}
        columns={problemColumns()}
        rows={problems.map((problem, at) => ({ problem, at }))}
        draw={problemRow}
        empty={{ title: t("about.problems.none") }}
      />
    </Card>
  );
}
