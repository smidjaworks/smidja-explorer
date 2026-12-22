// A tag put on by itself in the tag manager's panel (board 262): the switch
// with the percentage under it, how sure it goes about it (board 263) and
// how many files that would tag, what the
// rule has done with Take back on each run, and the question before it tags
// files, with those it is least sure of. The only markup written here is
// layout.

import type { JSX } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import type { AutoRule, AutoRun, FileRow, Tag } from "../api";
import { formatNumber, formatPercent, formatShortDateTime, t } from "../i18n";
import { shownTagName } from "../shipped";
import * as tr from "../tagrules";
import * as scoring from "../tagscoring";
import {
  Button,
  Dialog,
  Field,
  FORM_WIDTH,
  GridTile,
  SegmentedControl,
  SettingRow,
  Switch,
  Table,
  type TableRow,
} from "../ui";
import { pictureProps } from "../picture";

export interface TagRuleProps {
  tag: Tag;
}

export interface PercentProps extends TagRuleProps {
  /** Told each percentage typed that a rule can ask for. */
  onType: (percent: number) => void;
}

/** How long the numbers wait after a change of the tag, so a run that tags files does not count them again each time. */
const SETTLE_MS = 400;

/** The rule of a tag the image model scores; nothing without an image model, or for a tag it cannot score yet that has no rule. */
export function TagRule({ tag }: TagRuleProps): JSX.Element | null {
  const scored = scoring.shown() && scoring.scoredOf(tag).how !== "none";
  const rule = tr.ruleOf(tag.id);
  const wanted = scored || rule.on;
  const typed = useRef(rule.percent); // the switch goes by the number typed, stored or not
  useEffect(() => void (typed.current = rule.percent), [rule.percent]);
  useEffect(() => {
    if (!wanted) return undefined;
    const wait = setTimeout(() => void tr.loadTag(tag.id), SETTLE_MS);
    return () => {
      clearTimeout(wait);
      tr.leaveTag();
    };
  }, [wanted, tag.id, tag.count, tag.suggested, rule.on, rule.sure, scoring.state.value]);
  if (!wanted) return null;
  const name = shownTagName(tag);
  return (
    <div class="tagman__rule">
      <SettingRow
        title={t("tagrule.title")}
        hint={t(rule.on ? "tagrule.hint.on" : "tagrule.hint.off")}
        controlId="tagrule-on"
        control={
          <Switch checked={rule.on} onChange={(on) => void tr.change({ ...rule, percent: typed.current, on }, name)} />
        }
      />
      <Percent
        key={`${rule.percent}:${tr.asking.value === null}`}
        tag={tag}
        onType={(percent) => (typed.current = percent)}
      />
      <Runs tag={tag} />
    </div>
  );
}

/** The percentage, stored on Enter and on leaving the field, and how many files it would tag now. */
function Percent({ tag, onType }: PercentProps): JSX.Element {
  const rule = tr.ruleOf(tag.id);
  const [text, setText] = useState(String(rule.percent));
  const typed = tr.percentOf(text);
  const save = (): void => {
    if (typed !== null && typed !== rule.percent) void tr.change({ ...rule, percent: typed }, shownTagName(tag));
  };
  const type = (next: string): void => {
    setText(next);
    onType(tr.percentOf(next) ?? rule.percent);
  };
  const submit = (event: Event): void => {
    event.preventDefault();
    save();
  };
  return (
    <form class="tagman__percent" onSubmit={submit} onFocusOut={save}>
      <Field
        numeric
        label={t("tagrule.from")}
        value={text}
        {...(typed === null ? { error: t("tagrule.range") } : { hint: t("tagrule.percent.hint") })}
        onChange={type}
      />
      {scoring.hasTwoScores(tag) ? (
        <Choice
          sure={rule.sure}
          onChange={(sure) => void tr.change({ ...rule, percent: typed ?? rule.percent, sure }, shownTagName(tag))}
        />
      ) : null}
      {typed === null ? null : <Would rule={rule} percent={typed} />}
    </form>
  );
}

export interface ChoiceProps {
  sure: boolean;
  onChange: (sure: boolean) => void;
}

/** How a tag with two scores is decided: by the two made into one, or by each of them too. */
function Choice({ sure, onChange }: ChoiceProps): JSX.Element {
  const control = (
    <SegmentedControl<"balanced" | "sure">
      aria-label={t("tagrule.how")}
      options={[
        { value: "balanced", label: t("tagrule.how.balanced") },
        { value: "sure", label: t("tagrule.how.sure") },
      ]}
      value={sure ? "sure" : "balanced"}
      onChange={(v) => onChange(v === "sure")}
    />
  );
  return (
    <Field
      label={t("tagrule.how")}
      hint={t(sure ? "tagrule.how.sure.hint" : "tagrule.how.balanced.hint")}
      control={control}
    />
  );
}

export interface WouldProps {
  rule: AutoRule;
  percent: number;
}

/** How many files the percentage would tag now; with the rule on, only when it is more than none. */
function Would({ rule, percent }: WouldProps): JSX.Element | null {
  const count = tr.countFrom(rule.tag, percent, rule.sure);
  if (rule.on && !count) return null;
  return (
    <span class="tagman__note" role="status">
      {count === null ? t("tagrule.counting") : t("tagrule.would", { count })}
    </span>
  );
}

/** What the rule has done: each run with the files that still have the tag from it, and Take back. */
function Runs({ tag }: TagRuleProps): JSX.Element | null {
  const runs = tr.runsOf(tag.id);
  if (runs.length === 0) return null;
  const row = (run: AutoRun): TableRow => ({
    key: run.atMs,
    cells: [
      formatShortDateTime(run.atMs),
      formatNumber(run.files),
      {
        text: (
          <Button size="xs" variant="quiet" onClick={() => void tr.takeBack(tag.id, run)}>
            {t("tagrule.takeBack")}
          </Button>
        ),
      },
    ],
  });
  return (
    <>
      <span class="tagman__note">{t("tagrule.done")}</span>
      <Table
        aria-label={t("tagrule.done")}
        columns={[
          { key: "when", label: t("tagrule.head.when"), width: "minmax(0, 1fr)" },
          { key: "files", label: t("tagman.head.files"), width: "8ch", align: "end", mono: true },
          { key: "back", label: "", width: "max-content" },
        ]}
        rows={runs}
        draw={row}
      />
      <span class="tagman__note">{t("tagrule.done.hint")}</span>
    </>
  );
}

/** The question before a rule tags files, or nothing. */
export function TagRuleDialog(): JSX.Element | null {
  const open = tr.asking.value;
  if (!open) return null;
  const { name, count, rule } = open;
  const percent = formatPercent(rule.percent / 100);
  const all = { title: t("tagrule.view.title", { name }), body: t("tagrule.view.body", { percent }) };
  return (
    <Dialog
      title={t("tagrule.ask.title", { name, count })}
      confirm={t("tagrule.ask.confirm", { count })}
      cancel={t("tagrule.ask.cancel")}
      secondary={t("tagrule.ask.showAll")}
      width={FORM_WIDTH}
      onConfirm={() => void tr.confirm()}
      onCancel={tr.cancel}
      onSecondary={() => void tr.showAll(all)}
    >
      <div class="tagman__rule">
        <span>{t("tagrule.ask.body", { percent })}</span>
        <span class="tagman__note">{t("tagrule.ask.first")}</span>
        <div class="tagman__samples">
          {open.files.map((file, i) => (
            <Sample key={file.id} file={file} score={open.scores[i] ?? 0} />
          ))}
        </div>
        <span class="tagman__note">{t("tagrule.ask.shown", { shown: formatNumber(open.files.length), count })}</span>
      </div>
    </Dialog>
  );
}

export interface SampleProps {
  file: FileRow;
  score: number;
}

/** A file the rule would tag, with how sure the image model is of it. */
function Sample({ file, score }: SampleProps): JSX.Element {
  return (
    <div class="tagman__sample">
      <GridTile ratio="4 / 3" name={file.name} title={file.name} alt={file.name} {...pictureProps(file)} />
      <span class="tagman__note">{formatPercent(score)}</span>
    </div>
  );
}
