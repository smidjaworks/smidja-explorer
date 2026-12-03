// The queue (design boards 6, 61, 94 and 95): the summary strip with the
// first reason and four facts, the files each process has in hand now, one
// card per kind of background work, the files that could not be processed,
// the passes that ended, the files processed, and the worker. A tab of its
// own, opened from the pill. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type { JobFailure } from "../api";
import * as bg from "../bgrules";
import { heldText, stoppedText } from "../holds";
import { formatList, formatNumber, t, textFor } from "../i18n";
import * as jobs from "../jobs";
import * as queue from "../queue";
import * as lines from "../queuelines";
import * as s from "../state";
import { queueShown } from "../tabs";
import * as work from "../worknow";
import {
  Button,
  Heading,
  PropertyList,
  SegmentedControl,
  Status,
  Table,
  type PropertyItem,
  type TableColumn,
  type TableRow,
  type Tone,
  useWaited,
} from "../ui";
import { cardName, lastText, lineName, stateText, stepText } from "./linesText";
import { Problem } from "./Problem";
import { TabFailed } from "./ToolTab";
import { QueueActivity } from "./QueueActivity";
import { QueueLines } from "./QueueLines";
import { QueueNow } from "./QueueNow";
import { QueueProcessed } from "./QueueProcessed";
import { QueueServer } from "./QueueServer";
import { QueueFacts } from "./QueueFacts";
import { followScroll, QueueSections, useJump, useQueueKeys } from "./QueueSections";
import {
  HeadingText,
  HeavyHeading,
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
  const page = useRef<HTMLDivElement>(null);
  useJump(page);
  useQueueKeys(page);
  return (
    <div class="queue">
      <QueueSections />
      <div ref={page} class="queue__page" tabIndex={-1} onScroll={() => followScroll(page.current)}>
        <Problem />
        <QueueHeading />
        <QueueNow />
        <QueueLines />
        <div class="queue__body">
          <Failures />
          <div class="queue__side">
            <QueueActivity />
            <QueueProcessed />
            <div class="queue__part" data-section="worker">
              <Worker />
              <QueueServer />
            </div>
          </div>
        </div>
      </div>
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
          <HeadingText title={heldText(h.reason)} text={t(`work.text.${h.reason}`)} />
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

const workerTones: Readonly<Record<string, Tone>> = {
  ready: "ok",
  starting: "warn",
  restarting: "warn",
  failed: "danger",
};

/** The worker's facts: how often it was started again, why it last stopped, its priority, its models and the card's memory. */
function workerFacts(): PropertyItem[] {
  const w = s.worker.value;
  const stop = w?.stop ? textFor(`queue.worker.stop.${w.stop}`) : undefined;
  return [
    {
      label: t("queue.worker.restarts"),
      value: t("queue.worker.restartCount", { count: w?.restarts ?? 0 }),
    },
    ...(stop ? [{ label: t("queue.worker.lastStop"), value: stop }] : []),
    {
      label: t("queue.worker.priority"),
      value: w?.lowered ? t("queue.worker.priority.lowered") : t("queue.worker.priority.normal"),
    },
    ...workerModelFacts(),
  ];
}

/** The worker (board 29): a flush level 3 Heading with its state at the end, and its facts. */
function Worker(): JSX.Element {
  const state = s.worker.value?.state ?? "starting";
  return (
    <div class="panel queue__worker">
      <Heading
        level={3}
        flush
        title={t("queue.worker")}
        end={<Status tone={workerTones[state] ?? "idle"}>{textFor(`queue.worker.state.${state}`) ?? state}</Status>}
      />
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

/** The files that could not be processed, with the choice of line, Retry all and the log. */
function Failures(): JSX.Element {
  const list = queue.failures.value ?? [];
  const count = Math.max(failedShown(), list.length);
  return (
    <section class="panel queue__failures" aria-label={t("queue.failed")} data-section="failed">
      <div class="queue__failures-head">
        <div class="queue__failures-title">
          <Heading title={t("queue.failed")} count={formatNumber(count)} />
        </div>
        {list.length > 0 ? (
          <Button variant="quiet" size="sm" onClick={() => void queue.retryAll()}>
            {t("queue.failed.retryAll")}
          </Button>
        ) : null}
        <Button variant="plain" size="sm" onClick={() => void queue.showLog()}>
          {t("action.openLogFolder")}
        </Button>
      </div>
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
      <p class="queue__hint">{t("queue.failed.hint")}</p>
    </section>
  );
}

/** The failed files' columns (board 68): the file, its folder, the step, why, and the tries at the right. */
const failColumns = (): readonly TableColumn<queue.FailSort | "reason">[] => [
  { key: "file", label: t("queue.failed.file"), sortable: true },
  { key: "folder", label: t("queue.failed.folder"), sortable: true },
  { key: "step", label: t("queue.failed.step"), width: "140px", sortable: true },
  { key: "reason", label: t("queue.failed.reason"), width: "minmax(0, 1.6fr)" },
  {
    key: "tries",
    label: t("queue.failed.tries"),
    width: "64px",
    align: "end",
    mono: true,
    sortable: true,
    first: "descending",
  },
];

/** One failed file as a row: its reason in words. */
const failRow = (f: JobFailure): TableRow => ({
  key: f.file,
  cells: [
    f.name,
    f.dirPath,
    stepText(f.kind),
    textFor(`queue.reason.${f.code}`) ?? t("queue.reason.other"),
    queue.triesOf(f),
  ],
});

/** The height past which the failed files scroll under their header (board 68). */
const FAIL_HEIGHT = 296;

export interface FailureTableProps {
  /** How many failed, as the lines say, for the rows' places before the first read. */
  count: number;
}

/** The failed files, sorted by a press on a header; a double click or Enter on a row shows the file in its folder. Before the first read, past the wait, their places (board 110). */
function FailureTable({ count }: FailureTableProps): JSX.Element {
  const reading = queue.failures.value === null;
  const waited = useWaited(reading);
  return (
    <Table
      aria-label={t("queue.failed")}
      columns={failColumns()}
      rows={queue.sortedFailures(stepText)}
      draw={failRow}
      sort={queue.failList.sort.value}
      onSort={(key, dir) => {
        if (key !== "reason") queue.failList.press(key, dir);
      }}
      onOpen={(f) => void queue.showFile(f)}
      empty={{ title: t("queue.failed.none") }}
      {...(reading ? { loading: waited ? count : 0 } : {})}
      sticky
      maxHeight={FAIL_HEIGHT}
    />
  );
}
