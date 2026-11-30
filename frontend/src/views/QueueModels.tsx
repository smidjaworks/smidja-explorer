// The queue's parts of phase 4 (board 6): the heading while the models are
// held, while "Run now" or "Pause for an hour" is in force, with "Run now",
// "Pause for an hour" and the settings; the backlog of each model with an
// estimate of the time left; the models the worker has loaded and the
// card's memory. The only markup written here is layout.

import type { JSX } from "preact";
import * as bg from "../bgrules";
import { formatNumber, formatPercent, formatTime, t } from "../i18n";
import * as jobs from "../jobs";
import { nameOf } from "../modelnames";
import * as modelwork from "../modelwork";
import * as queue from "../queue";
import { section } from "../settings";
import * as s from "../state";
import { openSettings } from "../tabs";
import { Button, Progress } from "../ui";
import { heldText, hourText, leftText, roleWork } from "./workText";

export interface HeadingTextProps {
  title: string;
  text: string;
  /** Colours the title: warn while paused, danger while stopped. */
  tone?: "warn" | "danger";
}

/** The heading's two lines. */
export function HeadingText({ title, text, tone }: HeadingTextProps): JSX.Element {
  return (
    <div class="queue__lead">
      <h1 class={tone ? `queue__title queue__title--${tone}` : "queue__title"}>{title}</h1>
      <span class="queue__text">{text}</span>
    </div>
  );
}

/** Settings › Background work. */
function openBackground(): void {
  section.value = "background";
  openSettings();
}

/** "Pause for an hour" and the settings, beside the heading's own button. */
export function OverrideButtons(): JSX.Element {
  return (
    <>
      <Button onClick={() => void jobs.pauseForAnHour()}>{t("work.pauseHour")}</Button>
      <Button variant="plain" onClick={openBackground}>
        {t("work.settings")}
      </Button>
    </>
  );
}

export interface UntilProps {
  untilMs: number;
}

/** "Pause for an hour" in force: until when, and Resume. */
export function PausedUntilHeading({ untilMs }: UntilProps): JSX.Element {
  return (
    <>
      <HeadingText
        title={t("work.pausedUntil", { time: formatTime(untilMs) })}
        text={t("work.text.pausedUntil")}
        tone="warn"
      />
      <Button onClick={() => void jobs.endPause()}>{t("jobs.resume")}</Button>
    </>
  );
}

/** "Run now" in force: the time left, and Stop. */
export function RunNowHeading({ untilMs }: UntilProps): JSX.Element {
  return (
    <>
      <HeadingText
        title={t("work.runningNow", { left: leftText(jobs.minutesLeft(untilMs)) })}
        text={t("work.text.runNow")}
      />
      <Button onClick={() => void jobs.stopRunNow()}>{t("work.stop")}</Button>
      <OverrideButtons />
    </>
  );
}

export interface HeavyHeadingProps {
  hold: jobs.HeavyHold;
  program: string;
}

/** What the governor's hold means, in a sentence, with the card's use where it is read. */
function heldWhy(hold: jobs.HeavyHold, program: string): string {
  if (hold === "gpu_busy") {
    const r = bg.reading.value;
    return r?.readable && r.othersPct >= 0
      ? t("work.text.gpu_busy", { percent: formatPercent(r.othersPct / 100) })
      : t("work.text.gpu_busy.unread");
  }
  if (hold === "program") return t("work.text.program", { name: program });
  if (hold === "schedule") {
    const r = bg.rules();
    return t("work.text.schedule", { from: hourText(r.from), to: hourText(r.to) });
  }
  return t(`work.text.${hold}`);
}

/** The models held: why, in the pill's words and in a sentence, with "Run now" where it helps. */
export function HeavyHeading({ hold, program }: HeavyHeadingProps): JSX.Element {
  return (
    <>
      <HeadingText title={heldText(hold, program)} text={heldWhy(hold, program)} tone="warn" />
      {hold === "battery" ? null : (
        <Button variant="primary" onClick={() => void jobs.runNow()}>
          {t("work.runNow")}
        </Button>
      )}
      <OverrideButtons />
    </>
  );
}

/** The word of a line's state. */
const stateWord = (state: queue.LineState): string => t(`work.state.${state}`);

export interface ModelLineProps {
  line: modelwork.ModelLine;
}

/** One model's backlog: what it does, with which model, its state, how far; the photo tagger counts the photos found so far. */
function ModelLine({ line }: ModelLineProps): JSX.Element {
  const state = queue.modelState(line.left);
  const values = { work: roleWork(line.role), model: nameOf(line.model), state: stateWord(state) };
  const counted = { done: line.done, total: line.total };
  const label =
    line.role === "tagger:image:photo"
      ? t("work.line.photos", { ...values, ...counted })
      : t("work.line", { ...values, ...counted });
  return (
    <Progress
      value={line.done}
      max={line.total}
      tone={state === "held" || state === "paused" ? "warn" : "accent"}
      label={label}
    />
  );
}

/** Each model's backlog under the thumbnails, with the estimate of the time left on the card. */
export function BacklogLines(): JSX.Element | null {
  const lines = modelwork.lines();
  if (lines.length === 0) return null;
  const left = modelwork.estimate();
  return (
    <>
      <span class="queue__mute">
        {left === null ? t("work.backlog") : t("work.backlog.left", { left: leftText(Math.ceil(left / 60_000)) })}
      </span>
      {lines.map((l) => (
        <ModelLine key={l.role} line={l} />
      ))}
    </>
  );
}

/** What the worker has loaded, as words: the models by name, or none and why. */
function loadedText(): string {
  const w = s.worker.value;
  const loaded = w?.models ?? [];
  if (loaded.length > 0) return loaded.map(nameOf).join(", ");
  const held = jobs.heavyHold(jobs.background.value?.heavyReason);
  return held ? t("work.worker.unloaded") : t("work.worker.none");
}

/** The card's memory, as words; nothing while it cannot be read. */
function memoryText(): string | null {
  const r = bg.reading.value;
  const m = r?.readable ? bg.memory(r) : null;
  return m ? t("work.worker.memoryFree", { free: formatNumber(m.free), total: formatNumber(m.total) }) : null;
}

/** The worker's models and the card's memory, as rows of its list. */
export function WorkerModels(): JSX.Element {
  const memory = memoryText();
  return (
    <>
      <dt>{t("work.worker.models")}</dt>
      <dd>{loadedText()}</dd>
      {memory ? (
        <>
          <dt>{t("work.worker.memory")}</dt>
          <dd>{memory}</dd>
        </>
      ) : null}
    </>
  );
}
