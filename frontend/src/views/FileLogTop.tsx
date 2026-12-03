// The top of the File log tab (board 62): the heading with the days'
// count and Settings, which opens Settings › Files (board 98), the day with its arrows and the path field, the filters What,
// Result and By, the step the entries are narrowed to, and the days'
// summary by what was done and by how it ended.

import type { JSX } from "preact";
import * as fv from "../filelogview";
import { formatNumber, t, textFor } from "../i18n";
import { Badge, Button, Field, Heading, MenuButton, Status, type MenuEntry } from "../ui";
import { openSettingsAt } from "../tabs";
import * as undo from "../undo";
import { FileLogDays } from "./FileLogDays";
import { byText, isReadOp, opText } from "./fileLogText";
import { stepText } from "./stepText";

/** The heading, the day, the filters, the step and the summary. */
export function FileLogTop(): JSX.Element {
  return (
    <div class="filelog__top">
      <Heading
        level={1}
        title={t("filelog.title")}
        count={t("filelog.count", { count: fv.totalOf(fv.summary.value) })}
        end={
          <Button variant="plain" size="sm" onClick={() => openSettingsAt("files")}>
            {t("filelog.settings")}
          </Button>
        }
      >
        {t("filelog.lead")}
      </Heading>
      <div class="filelog__bar">
        <FileLogDays />
        <div class="filelog__path">
          <Field
            search
            value={fv.filters.value.path}
            placeholder={t("filelog.path")}
            aria-label={t("filelog.path")}
            spellcheck={false}
            onChange={fv.typePath}
          />
        </div>
      </div>
      <Filters />
      <StepLine />
      <Summary />
    </div>
  );
}

/** The items of the What menu: every change, each kind of change, then the reads and everything. */
const whatItems = (): MenuEntry<fv.What>[] => [
  { value: "changes", label: t("filelog.what.changes") },
  "-",
  ...fv.CHANGES.map((w) => ({ value: w, label: whatLabel(w) })),
  "-",
  { value: "reads", label: t("filelog.what.reads") },
  { value: "all", label: t("filelog.what.all") },
];

/** A choice of the What menu in words. */
function whatLabel(w: fv.What): string {
  if (w === "changes" || w === "reads" || w === "all" || w === "written") return t(`filelog.what.${w}`);
  return opText(w);
}

/** The items of the Result menu. */
const resultItems = (): MenuEntry<fv.ResultChoice>[] => [
  { value: "any", label: t("filelog.results.any") },
  "-",
  ...fv.RESULTS.map((r) => ({ value: r, label: t(`filelog.results.${r}`) })),
  "-",
  { value: "notOk", label: t("filelog.results.notOk") },
];

/** A caller of the By menu in words. */
const callerLabel = (c: fv.Caller): string =>
  c === "any" ? t("filelog.callers.any") : c === "scans" ? t("filelog.callers.scans") : byText(c);

/** The items of the By menu. */
const byItems = (): MenuEntry<fv.Caller>[] => [
  { value: "any", label: callerLabel("any") },
  "-",
  ...fv.CALLERS.map((c) => ({ value: c, label: callerLabel(c) })),
];

/** What, Result, By, and Clear the filters. */
function Filters(): JSX.Element {
  const f = fv.filters.value;
  const resultLabel = t(`filelog.results.${f.result}`);
  return (
    <div class="filelog__bar">
      <MenuButton
        label={t("filelog.what")}
        value={whatLabel(f.what)}
        items={whatItems()}
        onSelect={(v) => void fv.setFilter("what", v)}
      />
      <MenuButton
        label={t("filelog.result")}
        value={resultLabel}
        items={resultItems()}
        onSelect={(v) => void fv.setFilter("result", v)}
      />
      <MenuButton
        label={t("filelog.by")}
        value={callerLabel(f.by)}
        items={byItems()}
        onSelect={(v) => void fv.setFilter("by", v)}
      />
      <Button
        variant="plain"
        size="sm"
        disabled={!fv.filtered(f) && fv.step.value === 0}
        onClick={() => void fv.clearFilters()}
      >
        {t("filelog.clear")}
      </Button>
    </div>
  );
}

/** The step of History the entries are narrowed to, by its words when History still lists it. */
export function stepName(id: number): string {
  const s = undo.history.value?.steps.find((x) => x.id === id);
  return s ? stepText(s) : t("filelog.step.number", { id });
}

/** The step the entries are narrowed to, and the way back to every step. */
function StepLine(): JSX.Element | null {
  const id = fv.step.value;
  if (id === 0) return null;
  return (
    <Status tone="idle" action={t("filelog.step.all")} onAction={() => void fv.onlyStep(0)}>
      {t("filelog.step.only", { step: stepName(id) })}
    </Status>
  );
}

/** One count of the summary by what was done. */
interface OpCount {
  key: string;
  label: string;
  n: number;
}

/** The days' ops in the order of the What menu: written together, the reads together, the rest by their word. */
export function opCounts(ops: Readonly<Record<string, number | undefined>>): OpCount[] {
  const n = (op: string): number => ops[op] ?? 0;
  const named = new Set<string>([...fv.CHANGES, "create", "commit"]);
  const out: OpCount[] = fv.CHANGES.map((w) =>
    w === "written"
      ? { key: w, label: t("filelog.op.commit"), n: n("create") + n("commit") }
      : { key: w, label: opText(w), n: n(w) },
  );
  const rest = Object.keys(ops).filter((op) => !named.has(op) && !isReadOp(op));
  out.push(...rest.map((op) => ({ key: op, label: opText(op), n: n(op) })));
  const reads = Object.keys(ops)
    .filter(isReadOp)
    .reduce((a, op) => a + n(op), 0);
  out.push({ key: "reads", label: t("filelog.reads"), n: reads });
  return out.filter((c) => c.n > 0);
}

/** The tone and icon of each result in the summary, as board 62 draws them. */
const RESULT_LOOK: Readonly<Record<fv.Result, { tone: "ok" | "warn" | "danger"; alert: boolean }>> = {
  ok: { tone: "ok", alert: false },
  failed: { tone: "danger", alert: true },
  refused: { tone: "warn", alert: false },
  stopped: { tone: "warn", alert: false },
  unfinished: { tone: "warn", alert: true },
};

/** The days' counts: by what was done, and by how it ended, each but Done with Show. */
function Summary(): JSX.Element | null {
  const sum = fv.summary.value;
  if (!sum) return null;
  const one = fv.days.value.preset === "day";
  const ops = opCounts(sum.ops ?? {});
  const results = sum.results ?? {};
  return (
    <div class="filelog__summary">
      <div class="filelog__sum filelog__sum--ops">
        <Heading level={3} flush title={t(one ? "filelog.summary.ops" : "filelog.summary.opsDays")} />
        <div class="filelog__counts">
          {ops.length === 0 ? <span class="filelog__mute">{t("filelog.summary.none")}</span> : null}
          {ops.map((o) => (
            <span key={o.key} class="filelog__count">
              {o.label} <Badge>{formatNumber(o.n)}</Badge>
            </span>
          ))}
        </div>
      </div>
      <div class="filelog__sum filelog__sum--results">
        <Heading level={3} flush title={t("filelog.summary.results")} />
        <div class="filelog__counts">
          {fv.RESULTS.filter((r) => (results[r] ?? 0) > 0).map((r) => (
            <ResultCount key={r} result={r} count={results[r] ?? 0} />
          ))}
        </div>
      </div>
    </div>
  );
}

export interface ResultCountProps {
  result: fv.Result;
  count: number;
}

/** How many ended one way; Show sets the Result filter to it. */
function ResultCount({ result, count }: ResultCountProps): JSX.Element {
  const look = RESULT_LOOK[result];
  return (
    <Status
      tone={look.tone}
      {...(look.alert ? { icon: "alert" } : {})}
      {...(result === "ok" ? {} : { action: t("filelog.summary.show") })}
      onAction={() => void fv.setFilter("result", result)}
    >
      {textFor(`filelog.summary.${result}`, { count }) ?? String(count)}
    </Status>
  );
}
