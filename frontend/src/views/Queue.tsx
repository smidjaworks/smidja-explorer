// The queue (design boards 6, 61, 94 and 95): the summary strip with the
// first reason and four facts, the files each process has in hand now, one
// card per kind of background work, and under them at the left the passes
// that ended, the files processed and the worker, at the right the files
// that could not be processed; Only what needs you leaves what waits on the
// owner (board 137). A tab of its
// own, opened from the pill. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import * as bg from "../bgrules";
import { heldText, stoppedText } from "../holds";
import { formatList, formatNumber, t, textFor } from "../i18n";
import { words as limitWords } from "../limits";
import * as jobs from "../jobs";
import * as rest from "../modelrest";
import * as queue from "../queue";
import * as nav from "../queuenav";
import * as picks from "../queuepicks";
import * as lines from "../queuelines";
import * as boot from "../boot";
import { queueShown } from "../tabs";
import * as work from "../worknow";
import {
  BREAK_WIDE,
  Button,
  Heading,
  PropertyList,
  SegmentedControl,
  Status,
  useNarrow,
  type PropertyItem,
} from "../ui";
import { workerTone } from "../workertone";
import { cardName, lastText, lineName, stateText } from "./linesText";
import { Problem } from "./Problem";
import { TabFailed } from "./ToolTab";
import { QueueActivity } from "./QueueActivity";
import { QueueLines } from "./QueueLines";
import { QueueNow } from "./QueueNow";
import { FailureTable } from "./QueueFailures";
import { QueueProcessed } from "./QueueProcessed";
import { QueueServer } from "./QueueServer";
import { QueueFacts } from "./QueueFacts";
import { RestBanner, restFacts } from "./QueueRest";
import { followScroll, QueueSections, useJump, useQueueKeys } from "./QueueSections";
import {
  HeadingText,
  HeavyHeading,
  ModelsWaitHeading,
  OverrideButtons,
  OverrideHeading,
  PausedUntilHeading,
  RunNowButton,
  RunNowHeading,
  SettingsButton,
  workerModelFacts,
} from "./QueueModels";
import { stopAdvice } from "./StopBanner";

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
  useEffect(() => queue.failList.restore(), []); // the failed files' sort, as kept
  useEffect(() => work.watch(), []); // the files in hand and processed, only while shown (board 95)
  useEffect(() => picks.resetAll, []); // nothing stays picked once the Queue closes (board 108)
  useEffect(() => () => void (nav.onlyNeeds.value = false), []); // off at the next opening (board 137)
  const page = useRef<HTMLDivElement>(null);
  useJump(page);
  useQueueKeys(page);
  return (
    <div class="queue">
      <QueueSections />
      <div
        ref={page}
        class="queue__page"
        role="region"
        aria-label={t("queue.title")}
        tabIndex={-1}
        onScroll={() => followScroll(page.current)}
      >
        <Problem />
        <RestBanner />
        <QueueHeading />
        {nav.onlyNeeds.value ? null : <QueueNow />}
        <QueueLines />
        <QueueBody />
      </div>
    </div>
  );
}

/** Under this width the two columns stand one under the other (board 95): the failed files' five columns need theirs. */
const STACKED_PX = BREAK_WIDE;

/** At the left what ended, what was processed and the worker, at the right the failed files; on a narrow page one column, the failed files first. With Only what needs you, only the failed files and a worker that failed (board 137). */
function QueueBody(): JSX.Element {
  const [body, narrow] = useNarrow<HTMLDivElement>(STACKED_PX);
  useEffect(() => void (nav.stacked.value = narrow), [narrow]);
  const side = <QueueSide key="side" />;
  const failed = nav.partShown("failed", boot.worker.value?.state) ? <Failures key="failed" /> : null;
  return (
    <div ref={body} class={`queue__body${narrow ? " queue__body--stacked" : ""}`}>
      {narrow ? [failed, side] : [side, failed]}
    </div>
  );
}

/** The left column: what ended, what was processed and the worker; with Only what needs you only a worker that failed, else no column at all. */
function QueueSide(): JSX.Element | null {
  const all = !nav.onlyNeeds.value;
  const worker = nav.partShown("worker", boot.worker.value?.state);
  if (!all && !worker) return null;
  return (
    <div class="queue__side">
      {all ? <QueueActivity /> : null}
      {all ? <QueueProcessed /> : null}
      {worker ? (
        <div class="queue__part" data-section="worker">
          <Worker />
          <QueueServer />
        </div>
      ) : null}
    </div>
  );
}

/** The summary strip: what the work is doing, in a sentence, with the one thing to do about it; then the four facts. */
function QueueHeading(): JSX.Element {
  return (
    <div class="panel queue__strip" data-section="summary">
      <div class="queue__heading">{headingParts(queue.heading())}</div>
      <QueueFacts />
    </div>
  );
}

/** The running heading: the thumbnails while the pill counts them, else the models' backlog. */
function RunningText(): JSX.Element {
  return jobs.pill(boot.worker.value?.state)?.kind === "progress" ? (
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
          <HeadingText title={t("hold.paused")} text={t("queue.text.paused")} />
          <Button variant="primary" onClick={() => void jobs.resume()}>
            {t("jobs.resumeAll")}
          </Button>
          <SettingsButton />
        </>
      );
    case "held":
      return (
        <>
          <HeadingText
            title={heldText(h.reason)}
            text={h.reason === "game" ? t("work.text.game", limitWords()) : t(`work.text.${h.reason}`)}
          />
          <RunNowButton />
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
    case "modelsWait":
      return <ModelsWaitHeading />;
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
      <HeadingText title={stoppedText(stop)} text={stopAdvice(stop)} />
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

/** The worker's facts: how often it was started again, why it last stopped, its priority, its models and the card's memory. */
function workerFacts(): PropertyItem[] {
  const w = boot.worker.value;
  const stop = w?.stop ? textFor(`queue.worker.stop.${w.stop}`) : undefined;
  return [
    {
      label: t("queue.worker.restarts"),
      value: t("queue.worker.restartCount", { count: w?.restarts ?? 0 }),
    },
    ...(stop ? [{ label: t("queue.worker.lastStop"), value: stop }] : []),
    ...restFacts(),
    {
      label: t("queue.worker.priority"),
      value: w?.lowered ? t("queue.worker.priority.lowered") : t("queue.worker.priority.normal"),
    },
    ...workerModelFacts(),
  ];
}

/** The worker's state as a Status: its own, or Ready, model work resting, in warn (board 184). */
function WorkerStatus(): JSX.Element {
  const state = boot.worker.value?.state ?? "starting";
  if (state === "ready" && rest.resting()) return <Status tone="warn">{t("queue.worker.state.readyResting")}</Status>;
  return <Status tone={workerTone(state)}>{textFor(`queue.worker.state.${state}`) ?? state}</Status>;
}

/** The worker (board 95): a flush level 3 Heading with its state at the end, and its facts. */
function Worker(): JSX.Element {
  return (
    <div class="panel queue__worker">
      <Heading level={3} flush title={t("queue.worker")} end={<WorkerStatus />} />
      <PropertyList items={workerFacts()} />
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

/** The failures' own actions: Try these N again, Don't try these again for those that cannot work, and the log. */
function FailureActions({ count }: FailureActionsProps): JSX.Element {
  const listed = (queue.failures.value ?? []).length > 0;
  return (
    <>
      {listed ? (
        <Button variant="quiet" size="sm" onClick={() => void queue.retryAll()}>
          {t("queue.failed.retryAll", { count })}
        </Button>
      ) : null}
      {listed && queue.canSetAside() ? (
        <Button variant="plain" size="sm" title={t("queue.failed.setAsideTip")} onClick={() => void queue.setAside()}>
          {t("queue.failed.setAside")}
        </Button>
      ) : null}
      <Button variant="plain" size="sm" onClick={() => void queue.showLog()}>
        {t("action.openLogFolder")}
      </Button>
    </>
  );
}

export interface FailureActionsProps {
  /** How many failures the choice shown holds. */
  count: number;
}

/** The failures set aside, how many, with Try them again; nothing while none is. */
function SetAside(): JSX.Element | null {
  const count = queue.asideCount.value;
  if (count === 0) return null;
  return (
    <p class="queue__mute">
      {t("queue.failed.aside", { count })}{" "}
      <Button variant="plain" size="sm" onClick={() => void queue.retrySetAside()}>
        {t("queue.failed.asideRetry")}
      </Button>
    </p>
  );
}

/** The files that could not be processed, with the choice of line, Try these again, Don't try these again and the log. */
function Failures(): JSX.Element {
  const list = queue.failures.value ?? [];
  const count = Math.max(failedShown(), list.length);
  return (
    <section class="panel queue__failures" aria-label={t("queue.failed")} data-section="failed">
      <Heading title={t("queue.failed")} count={formatNumber(count)} end={<FailureActions count={count} />} />
      <FailChoice />
      {queue.loadFailed.error.value ? (
        <TabFailed
          title={t("queue.failed.loadFailed")}
          error={queue.loadFailed.error.value}
          onRetry={() => void queue.load()}
        />
      ) : (
        <FailureTable count={count} />
      )}
      {count > list.length ? <p class="queue__mute">{t("queue.failed.more", { shown: list.length, count })}</p> : null}
      <SetAside />
      <p class="queue__hint">{t("queue.failed.hint")}</p>
    </section>
  );
}
