// The queue (design board 29): what the background work is doing and why,
// the worker, and the files that could not be processed. A tab of its own,
// opened from the pill. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { JobFailure } from "../api";
import * as bg from "../bgrules";
import { t, textFor } from "../i18n";
import * as jobs from "../jobs";
import * as queue from "../queue";
import * as s from "../state";
import { queueShown } from "../tabs";
import { Button, Progress, Status, type Tone } from "../ui";
import { Problem } from "./Problem";
import {
  BacklogLines,
  HeadingText,
  HeavyHeading,
  OverrideButtons,
  PausedUntilHeading,
  RunNowHeading,
  WorkerModels,
} from "./QueueModels";
import { stopText } from "./StopBanner";

/** The queue over the browser while its tab is shown, or nothing. */
export function Queue(): JSX.Element | null {
  return queueShown() ? <OpenQueue /> : null;
}

/** The open screen; the list of failures is read again whenever their count changes. */
function OpenQueue(): JSX.Element {
  const failed = jobs.thumbnails.value?.failed ?? 0;
  useEffect(() => void queue.load(), [failed]);
  useEffect(() => bg.watch(), []); // the card's reading, for why the models are held and its memory
  return (
    <div class="queue">
      <Problem />
      <Heading />
      <div class="queue__body">
        <section class="panel queue__work" aria-label={t("queue.work")}>
          <h2 class="queue__subheading">{t("queue.work")}</h2>
          <Work />
          <Worker />
        </section>
        <Failures />
      </div>
    </div>
  );
}

/** What the work is doing, in a sentence, with the one thing to do about it. */
function Heading(): JSX.Element {
  return <div class="panel queue__heading">{headingParts(queue.heading())}</div>;
}

/** The running heading: the thumbnails while there are some to make, else the models' backlog. */
function RunningText(): JSX.Element {
  const { done, total } = queue.progress();
  return done < total ? (
    <HeadingText title={t("queue.heading.running")} text={t("queue.text.running")} />
  ) : (
    <HeadingText title={t("work.heading.models")} text={t("work.text.models")} />
  );
}

function headingParts(h: queue.Heading): JSX.Element {
  switch (h.kind) {
    case "running":
      return (
        <>
          <RunningText />
          <Button onClick={() => void jobs.pause()}>{t("jobs.pause")}</Button>
          <OverrideButtons />
        </>
      );
    case "paused":
      return (
        <>
          <HeadingText title={t("jobs.paused")} text={t("queue.text.paused")} tone="warn" />
          <Button onClick={() => void jobs.resume()}>{t("jobs.resume")}</Button>
        </>
      );
    case "held":
      return <HeadingText title={t(`jobs.held.${h.reason}`)} text={t(`queue.text.held.${h.reason}`)} tone="warn" />;
    case "pausedUntil":
      return <PausedUntilHeading untilMs={h.untilMs} />;
    case "runNow":
      return <RunNowHeading untilMs={h.untilMs} />;
    case "heavyHeld":
      return <HeavyHeading hold={h.hold} program={h.program} />;
    case "stopped":
      return <StoppedHeading stop={h.stop} />;
    default:
      return <HeadingText title={t("queue.heading.idle")} text={t("queue.text.idle")} />;
  }
}

export interface StoppedHeadingProps {
  stop: jobs.Stop;
}

/** A stop says what the banner says, with the same way out. */
function StoppedHeading({ stop }: StoppedHeadingProps): JSX.Element {
  return (
    <>
      <HeadingText title={t(`jobs.stopped.${stop}`)} text={stopText(stop)} tone="danger" />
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

/** The word beside the kind of work. */
function workWord(): string {
  const h = queue.heading();
  if (h.kind === "stopped") return t("queue.work.stopped");
  if (h.kind === "paused" || h.kind === "held") return t("queue.work.paused");
  return h.kind === "running" ? t("queue.work.running") : t("queue.work.done");
}

/** The thumbnails: how far they are, with a bar while there are some to make. */
function Work(): JSX.Element {
  const { done, total } = queue.progress();
  return (
    <div class="queue__job">
      <div class="queue__job-line">
        <span class="queue__job-name">{t("queue.work.thumbnails")}</span>
        <span class="queue__mute">{workWord()}</span>
        {total > 0 ? <span class="queue__count">{t("queue.work.count", { done, total })}</span> : null}
      </div>
      {total > 0 ? <Progress value={done} max={total} aria-label={t("queue.work.thumbnails")} /> : null}
      <BacklogLines />
    </div>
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
    <div class="queue__worker">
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

/** The files that could not be processed, with Retry all and the log. */
function Failures(): JSX.Element {
  const list = queue.failures.value ?? [];
  const count = Math.max(jobs.thumbnails.value?.failed ?? 0, list.length);
  return (
    <section class="panel queue__failures" aria-label={t("queue.failed")}>
      <div class="queue__failures-head">
        <h2 class="queue__subheading">{t("queue.failed")}</h2>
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
      <td>{textFor(`queue.reason.${f.code}`) ?? t("queue.reason.other")}</td>
      <td class="queue__tries queue__count">{Math.max(f.attempts, 1)}</td>
    </tr>
  );
}
