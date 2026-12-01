// The queue (design boards 6 and 61): the summary strip with the first
// reason and four facts, one card per kind of background work, the files
// that could not be processed, the passes that ended, and the worker. A tab
// of its own, opened from the pill. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { JobFailure } from "../api";
import * as bg from "../bgrules";
import { formatList, t, textFor } from "../i18n";
import * as jobs from "../jobs";
import * as queue from "../queue";
import * as lines from "../queuelines";
import * as s from "../state";
import { queueShown } from "../tabs";
import { Button, SegmentedControl, Status, type Tone, Heading } from "../ui";
import { cardName, lastText, lineName, stateText, stepText } from "./linesText";
import { Problem } from "./Problem";
import { QueueActivity } from "./QueueActivity";
import { QueueLines } from "./QueueLines";
import { QueueFacts } from "./QueueFacts";
import {
  HeadingText,
  HeavyHeading,
  OverrideButtons,
  OverrideHeading,
  PausedUntilHeading,
  RunNowHeading,
  SettingsButton,
  WorkerModels,
} from "./QueueModels";
import * as resume from "../resumenow";
import { stopText } from "./StopBanner";

/** The queue over the browser while its tab is shown, or nothing. */
export function Queue(): JSX.Element | null {
  return queueShown() ? <OpenQueue /> : null;
}

/** The open screen; the list of failures is read again whenever their count changes. */
function OpenQueue(): JSX.Element {
  const failed = lines.failedAll();
  useEffect(() => void queue.load(), [failed]);
  useEffect(() => void lines.load(), []); // the whole state when opened (rule 16)
  useEffect(() => bg.watch(), []); // the card's reading, for why the models are held and its memory
  return (
    <div class="queue">
      <Problem />
      <QueueHeading />
      <QueueLines />
      <div class="queue__body">
        <Failures />
        <div class="queue__side">
          <QueueActivity />
          <Worker />
        </div>
      </div>
    </div>
  );
}

/** The summary strip: what the work is doing, in a sentence, with the one thing to do about it; then the four facts. */
function QueueHeading(): JSX.Element {
  return (
    <div class="panel queue__strip">
      <div class="queue__heading">{headingParts(queue.heading())}</div>
      <QueueFacts />
    </div>
  );
}

/** The running heading: the thumbnails while the pill counts them, else the models' backlog. */
function RunningText(): JSX.Element {
  return jobs.pill(s.worker.value?.state)?.kind === "progress" ? (
    <HeadingText title={t("queue.heading.running")} text={t("queue.text.running")} />
  ) : (
    <HeadingText title={t("work.heading.models")} text={t("work.text.models")} />
  );
}

/** The Queue's heading for the state of the work: its words and its buttons. */
function headingParts(h: queue.Heading): JSX.Element {
  switch (h.kind) {
    case "running":
      return (
        <>
          <RunningText />
          <OverrideButtons />
        </>
      );
    case "paused":
      return (
        <>
          <HeadingText title={t("jobs.paused")} text={t("queue.text.paused")} />
          <Button variant="primary" onClick={() => void jobs.resume()}>
            {t("jobs.resumeAll")}
          </Button>
          <SettingsButton />
        </>
      );
    case "held":
      return (
        <>
          <HeadingText title={t(`jobs.held.${h.reason}`)} text={t(`queue.text.held.${h.reason}`)} />
          <Button onClick={() => void resume.resumeNow("", "", "held")}>{t("lines.resumeNow")}</Button>
          <OverrideButtons />
        </>
      );
    case "override":
      return <OverrideHeading untilMs={h.untilMs} />;
    case "pausedUntil":
      return <PausedUntilHeading untilMs={h.untilMs} />;
    case "runNow":
      return <RunNowHeading untilMs={h.untilMs} />;
    case "heavyHeld":
      return <HeavyHeading hold={h.hold} program={h.program} />;
    case "stopped":
      return <StoppedHeading stop={h.stop} />;
    default:
      return <IdleHeading />;
  }
}

/** Everything is up to date, when the last of it finished, and the one Pause (rule 13). */
function IdleHeading(): JSX.Element {
  return (
    <>
      <IdleText />
      <OverrideButtons />
    </>
  );
}

/** The idle heading's words: work started elsewhere, a held line, the kinds you paused, or up to date. */
function IdleText(): JSX.Element {
  const busy = lines.busyLine();
  const held = lines.heldLine();
  const paused = lines.pausedLines();
  if (busy) return <HeadingText title={t("lines.busy.title", { line: lineName(busy) })} text={t("lines.busy.text")} />;
  if (held) return <HeadingText title={stateText(held)} text={t("lines.held.text", { line: lineName(held) })} />;
  if (paused.length > 0) {
    const names = formatList(paused.map(cardName));
    return (
      <HeadingText
        title={t("jobs.kindsPaused", { count: paused.length })}
        text={t("lines.paused.text", { names, count: paused.length })}
      />
    );
  }
  const last = lines.lastOf(lines.lines.value);
  const text = last > 0 ? t("lines.idle.text", { last: lastText(last) }) : t("queue.text.idle");
  return <HeadingText title={t("queue.heading.idle")} text={text} />;
}

export interface StoppedHeadingProps {
  stop: jobs.Stop;
}

/** A stop says what the banner says, with the same way out. */
function StoppedHeading({ stop }: StoppedHeadingProps): JSX.Element {
  return (
    <>
      <HeadingText title={t(`jobs.stopped.${stop}`)} text={stopText(stop)} />
      {stop === "library_damaged" ? null : stop === "worker" ? (
        <Button variant="primary" onClick={() => void jobs.restartWorker()}>
          {t("stop.restart")}
        </Button>
      ) : (
        <Button onClick={() => void jobs.tryAgain()}>{t("stop.tryAgain")}</Button>
      )}
    </>
  );
}

const workerTones: Readonly<Record<string, Tone>> = {
  ready: "ok",
  starting: "warn",
  restarting: "warn",
  failed: "danger",
};

/** The worker: its state, how often it was started again, why it last stopped, its priority. */
function Worker(): JSX.Element {
  const w = s.worker.value;
  const state = w?.state ?? "starting";
  const stop = w?.stop ? textFor(`queue.worker.stop.${w.stop}`) : undefined;
  return (
    <div class="panel queue__worker">
      <div class="queue__worker-head">
        <span class="queue__job-name">{t("queue.worker")}</span>
        <Status tone={workerTones[state] ?? "idle"}>{textFor(`queue.worker.state.${state}`) ?? state}</Status>
      </div>
      <dl class="queue__facts">
        <dt>{t("queue.worker.restarts")}</dt>
        <dd class="queue__count">{t("queue.worker.restartCount", { count: w?.restarts ?? 0 })}</dd>
        {stop ? (
          <>
            <dt>{t("queue.worker.lastStop")}</dt>
            <dd>{stop}</dd>
          </>
        ) : null}
        <dt>{t("queue.worker.priority")}</dt>
        <dd>{w?.lowered ? t("queue.worker.priority.lowered") : t("queue.worker.priority.normal")}</dd>
        <WorkerModels />
      </dl>
    </div>
  );
}

/** The choices above the failures: All, then each line with failures (rule 9). */
function FailChoice(): JSX.Element | null {
  const choices = lines.failChoices();
  if (choices.length < 3) return null; // one line with failures: All says the same
  const options = choices.map((c) => ({
    value: c.key,
    label: c.line
      ? t("lines.fail.line", { name: lineName(c.line), count: c.count })
      : t("lines.fail.all", { count: c.count }),
  }));
  return (
    <SegmentedControl
      options={options}
      value={queue.failKind.value}
      onChange={(kind) => void queue.showFailures(kind)}
      aria-label={t("lines.fail.which")}
    />
  );
}

/** The failed count of the choice shown. */
function failedShown(): number {
  const kind = queue.failKind.value;
  const choice = lines.failChoices().find((c) => c.key === kind);
  return choice?.count ?? 0;
}

/** The files that could not be processed, with the choice of line, Retry all and the log. */
function Failures(): JSX.Element {
  const list = queue.failures.value ?? [];
  const count = Math.max(failedShown(), list.length);
  return (
    <section class="panel queue__failures" aria-label={t("queue.failed")}>
      <div class="queue__failures-head">
        <Heading title={t("queue.failed")} />
        <span class="queue__count queue__count--danger">{count}</span>
        <span class="queue__spacer" />
        {list.length > 0 ? (
          <Button variant="quiet" size="sm" onClick={() => void queue.retryAll()}>
            {t("queue.failed.retryAll")}
          </Button>
        ) : null}
        <Button variant="quiet" size="sm" onClick={() => void queue.showLog()}>
          {t("action.openLogFolder")}
        </Button>
      </div>
      <FailChoice />
      {list.length > 0 ? <FailureTable rows={list} /> : <p class="queue__mute">{t("queue.failed.none")}</p>}
      {count > list.length ? <p class="queue__mute">{t("queue.failed.more", { shown: list.length, count })}</p> : null}
      <p class="queue__hint">{t("queue.failed.hint")}</p>
    </section>
  );
}

export interface FailureTableProps {
  rows: readonly JobFailure[];
}

/** The failed files; a double-click or Enter on a row shows the file in its folder. */
function FailureTable({ rows }: FailureTableProps): JSX.Element {
  return (
    <table class="queue__table">
      <thead>
        <tr>
          <th>{t("queue.failed.file")}</th>
          <th>{t("queue.failed.folder")}</th>
          <th>{t("queue.failed.step")}</th>
          <th>{t("queue.failed.reason")}</th>
          <th class="queue__tries">{t("queue.failed.tries")}</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((f) => (
          <FailureRow key={f.file} failure={f} />
        ))}
      </tbody>
    </table>
  );
}

export interface FailureRowProps {
  failure: JobFailure;
}

/** One failed file. */
function FailureRow({ failure: f }: FailureRowProps): JSX.Element {
  const show = (): void => void queue.showFile(f);
  return (
    <tr
      tabIndex={0}
      onDblClick={show}
      onKeyDown={(e) => {
        if (e.key === "Enter") show();
      }}
    >
      <td class="queue__cell">{f.name}</td>
      <td class="queue__cell queue__path">{f.dir}</td>
      <td class="queue__cell">{stepText(f.kind)}</td>
      <td>{textFor(`queue.reason.${f.code}`) ?? t("queue.reason.other")}</td>
      <td class="queue__tries queue__count">{Math.max(f.attempts, 1)}</td>
    </tr>
  );
}
