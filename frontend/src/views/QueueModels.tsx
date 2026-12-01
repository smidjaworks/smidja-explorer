// The summary strip's heading parts (boards 6 and 61): the heading's two
// lines; Pause all, a menu of an hour or until you resume, and Settings;
// "Pause for an hour" in force; "Run now", also past the battery and a
// full-screen program; the models held, with "Run now" or, on battery,
// "Resume now", which asks first; the worker's models and the card's
// memory. The only markup written here is layout.

import type { JSX } from "preact";
import * as bg from "../bgrules";
import { formatNumber, formatPercent, formatTime, t } from "../i18n";
import * as jobs from "../jobs";
import { runNowMinutes } from "../limits";
import { nameOf } from "../modelnames";
import * as resume from "../resumenow";
import { section } from "../settings";
import * as s from "../state";
import { openSettings } from "../tabs";
import { Button, Heading, MenuButton } from "../ui";
import { heldText, hourText, leftText } from "./workText";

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
  section.value = "background";
  openSettings();
}

/** The choices of Pause all (board 61, rule 8). */
type PauseChoice = "hour" | "untilResumed";

/** "Pause all", a menu: for an hour, or until you resume; then Settings. */
export function OverrideButtons(): JSX.Element {
  const items = [
    { value: "hour" as const, label: t("work.pauseAll.hour") },
    { value: "untilResumed" as const, label: t("work.pauseAll.untilResumed") },
  ];
  return (
    <>
      <MenuButton<PauseChoice>
        label={t("work.pauseAll")}
        icon="pause"
        items={items}
        onSelect={(v) => void (v === "hour" ? jobs.pauseForAnHour() : jobs.pause())}
      />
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

/** "Resume now" past the battery or a full-screen program in force: until when, and Stop (board 61). */
export function OverrideHeading({ untilMs }: UntilProps): JSX.Element {
  const hold = resume.overrode.value ?? "battery";
  return (
    <>
      <HeadingText title={t(`work.override.${hold}`)} text={t("work.text.override", { time: formatTime(untilMs) })} />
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

export interface HeldButtonProps {
  hold: jobs.HeavyHold;
}

/** The one primary button while the models are held: Run now, or on battery and before a full-screen program Resume now, which asks first. */
function HeldButton({ hold }: HeldButtonProps): JSX.Element {
  if (hold === "battery" || hold === "game") {
    return (
      <Button variant="primary" onClick={() => void resume.resumeNow("", "", "held")}>
        {t("lines.resumeNow")}
      </Button>
    );
  }
  return (
    <Button variant="primary" onClick={() => void jobs.runNow()}>
      {t("work.runNow")}
    </Button>
  );
}

/** The models held: why, in the pill's words and in a sentence, with the one way to run them now. */
export function HeavyHeading({ hold, program }: HeavyHeadingProps): JSX.Element {
  return (
    <>
      <HeadingText title={heldText(hold, program)} text={heldWhy(hold, program)} />
      <HeldButton hold={hold} />
      <OverrideButtons />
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
