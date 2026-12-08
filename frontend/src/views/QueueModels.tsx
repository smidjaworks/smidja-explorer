// The summary strip's heading parts (boards 6, 61 and 174): the heading's two
// lines; the one Pause menu, as in the pill, and Settings;
// "Pause for an hour" in force; "Run now", also past the battery and a
// full-screen program; work held, with "Run now", which on battery and
// before a full-screen program asks first; the worker's models and the card's
// memory. The only markup written here is layout.

import type { JSX } from "preact";
import * as bg from "../bgrules";
import { formatList, formatNumber, formatPercent, formatTime, t } from "../i18n";
import * as jobs from "../jobs";
import { runNowMinutes, words as limitWords } from "../limits";
import { nameOf } from "../modelnames";
import * as resume from "../resumenow";
import * as boot from "../boot";
import { openSettingsAt } from "../tabs";
import { modelsHeldText, pastText } from "../holds";
import { Button, Heading, type PropertyItem } from "../ui";
import { PauseMenu } from "./PauseMenu";
import { hourText, leftText } from "./workText";

export interface HeadingTextProps {
  title: string;
  text: string;
}

/** The heading's two lines: the first reason, and what it means. */
export function HeadingText({ title, text }: HeadingTextProps): JSX.Element {
  return (
    <div class="queue__lead">
      <Heading level={1} title={title}>
        {text}
      </Heading>
    </div>
  );
}

/** Settings › Background work. */
function openBackground(): void {
  openSettingsAt("background");
}

/** The one Pause menu, as in the pill (board 174); then Settings. */
export function OverrideButtons(): JSX.Element {
  return (
    <>
      <PauseMenu />
      <SettingsButton />
    </>
  );
}

/** Settings › Background work, from the strip. */
export function SettingsButton(): JSX.Element {
  return (
    <Button variant="plain" onClick={openBackground}>
      {t("work.settings")}
    </Button>
  );
}

export interface UntilProps {
  untilMs: number;
}

/** "Pause for an hour" in force: until when, and Resume, the one thing to do. */
export function PausedUntilHeading({ untilMs }: UntilProps): JSX.Element {
  return (
    <>
      <HeadingText title={t("work.pausedUntil", { time: formatTime(untilMs) })} text={t("work.text.pausedUntil")} />
      <Button variant="primary" onClick={() => void jobs.endPause()}>
        {t("jobs.resume")}
      </Button>
      <SettingsButton />
    </>
  );
}

/** "Run now" in force: the time left, and Stop. */
export function RunNowHeading({ untilMs }: UntilProps): JSX.Element {
  return (
    <>
      <HeadingText
        title={t("work.runningNow", { left: leftText(jobs.minutesLeft(untilMs)) })}
        text={t("work.text.runNow", { limit: leftText(runNowMinutes()) })}
      />
      <Button onClick={() => void jobs.stopRunNow()}>{t("work.stop")}</Button>
      <OverrideButtons />
    </>
  );
}

/** The work run past the battery or a full-screen program, after "Resume now" or "Run now" asked, naming the hold it runs past now: until when, and Stop (board 61). */
export function OverrideHeading({ untilMs }: UntilProps): JSX.Element {
  const title = pastText(jobs.background.value?.overriddenReason);
  return (
    <>
      <HeadingText title={title} text={t("work.text.override", { time: formatTime(untilMs) })} />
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
      ? t("work.text.gpu_busy", { percent: formatPercent(r.othersPct / 100), ...limitWords() })
      : t("work.text.gpu_busy.unread", limitWords());
  }
  if (hold === "program") return t("work.text.program", { name: program });
  if (hold === "schedule") {
    const r = bg.rules();
    return t("work.text.schedule", { from: hourText(r.from), to: hourText(r.to) });
  }
  return hold === "game" ? t("work.text.game.models", limitWords()) : t(`work.text.${hold}`);
}

/** The one primary button while work is held: Run now, which asks first on battery and before a full-screen program. */
export function RunNowButton(): JSX.Element {
  return (
    <Button variant="primary" onClick={() => void resume.runNow()}>
      {t("work.runNow")}
    </Button>
  );
}

/** The models held: why, in the pill's words and in a sentence, with the one way to run them now. */
export function HeavyHeading({ hold, program }: HeavyHeadingProps): JSX.Element {
  return (
    <>
      <HeadingText title={modelsHeldText(hold, program)} text={heldWhy(hold, program)} />
      <RunNowButton />
      <OverrideButtons />
    </>
  );
}

/** The models run only when the owner says (board 174, Q3): not a pause; Run now, and the one Pause menu. */
export function ModelsWaitHeading(): JSX.Element {
  return (
    <>
      <HeadingText title={t("work.modelsWait")} text={t("work.text.modelsWait")} />
      <RunNowButton />
      <OverrideButtons />
    </>
  );
}

/** What the worker has loaded, as words: the models by name, or none and why. */
function loadedText(): string {
  const w = boot.worker.value;
  const loaded = w?.models ?? [];
  if (loaded.length > 0) return formatList(loaded.map(nameOf));
  const held = jobs.heavyHold(jobs.background.value?.heavyReason);
  return held ? t("work.worker.unloaded") : t("work.worker.none");
}

/** The card's memory, as words; nothing while it cannot be read. */
function memoryText(): string | null {
  const r = bg.reading.value;
  const m = r?.readable ? bg.memory(r) : null;
  return m ? t("work.worker.memoryFree", { free: formatNumber(m.free), total: formatNumber(m.total) }) : null;
}

/** The worker's models and the card's memory, as rows of its PropertyList. */
export function workerModelFacts(): PropertyItem[] {
  const memory = memoryText();
  const models = { label: t("work.worker.models"), value: loadedText() };
  return memory ? [models, { label: t("work.worker.memory"), value: memory }] : [models];
}
