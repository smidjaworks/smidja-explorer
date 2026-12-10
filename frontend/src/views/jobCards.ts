// What a card of the Queue holds (board 61): one JobCard per kind of
// work, its state in one status style, since when, its count and bar, what
// it does now, and its own buttons: one pause toggle on a kind with a pause
// of its own (Pause, and a pressed Resume in its place while paused), Run
// now on a held card, a failure's way out, "N failed" and Open. The models share one pause, on their
// heading (Q1).

import * as api from "../api";
import * as copies from "../copies";
import * as exchange from "../exchange";
import { partsOf } from "../extensioncommands";
import * as extensionRuns from "../extensionruns";
import { stoppedText } from "../holds";
import { formatSize, formatTime, t, textFor } from "../i18n";
import * as jobs from "../jobs";
import * as queue from "../queue";
import * as rest from "../modelrest";
import * as lines from "../queuelines";
import * as resume from "../resumenow";
import * as boot from "../boot";
import { openCompare, openDescriptions, openModels, openSettingsAt } from "../tabs";
import * as transfers from "../transfers";
import * as updates from "../updates";
import type { UiAction, JobCardProps } from "../ui";
import { barOf, cardDetail, cardName, countText, nowText, sinceText, stateText } from "./linesText";

/** The description model's card shows what it wrote (board 96): "Show them" opens the Descriptions tab. */
const showThem = (l: api.JobStatus): UiAction | null =>
  l.role === "captioner:image" ? { label: t("toast.showThem"), onClick: () => openDescriptions() } : null;

/** The screen of work started elsewhere, for Open (rule 10 of board 6). */
function openerOf(kind: string): (() => void) | null {
  if (kind === "export" || kind === "import" || kind === "metadata") return exchange.show;
  if (kind === "download") return openModels;
  if (kind === "compare") return openCompare;
  if (kind === "update") return () => openSettingsAt("updates");
  if (kind === "transfer") return () => void (transfers.listOpen.value = true);
  return null;
}

/** Cancel on the line of an extension's command while it runs (board 195, 4); the line is named by the command's key. */
function cancelAction(l: api.JobStatus): UiAction | null {
  const run = l.kind === "extension" && l.state === "working" ? partsOf(l.model) : null;
  return run
    ? { label: t("ext.command.cancel"), onClick: () => extensionRuns.cancel(run.extension, run.command) }
    : null;
}

/** The state in words: the line's own, "Paused by you", or the stop's. */
function statusOf(l: api.JobStatus, state: lines.CardState): string {
  if (state === "paused") return t("hold.paused");
  if (lines.serverStopped(l))
    return t("stop.stopped", {
      why: t(`lines.server.${l.reason === api.REASON_NO_PROGRAM ? "no_program" : "ended_twice"}`),
    });
  const stop = state === "failed" ? lines.stopOf(l, boot.worker.value?.state) : null;
  if (stop) return stoppedText(stop);
  return stateText(l);
}

/** The Status's detail: since when a card is paused or held, until when the work runs now, or when it runs next. */
function reasonOf(l: api.JobStatus, state: lines.CardState): string {
  if (state === "paused" || state === "held") return sinceText(l.sinceMs);
  const bg = jobs.background.value;
  if (state === "working" && jobs.runningNow() && bg && bg.untilMs > 0 && lines.modelLine(l))
    return t("lines.since.runNow", { time: formatTime(bg.untilMs) });
  return "";
}

/** The way out of a failure: start the worker or the model server again, open Models for llama-server, or write again; none for a damaged library. */
function failAction(l: api.JobStatus): UiAction | null {
  if (l.reason === api.REASON_ENDED_TWICE && lines.serverStopped(l))
    return { label: t("lines.startAgain"), onClick: () => void lines.startServerAgain() };
  if (lines.serverStopped(l)) return { label: t("lines.openModels"), onClick: openModels };
  const stop = lines.stopOf(l, boot.worker.value?.state);
  if (stop === "worker") return { label: t("lines.startAgain"), onClick: () => void jobs.restartWorker() };
  if (stop === "disk_full" || stop === "write_failed")
    return { label: t("stop.tryAgain"), onClick: () => void jobs.tryAgain() };
  return null;
}

/** The pause toggle, one button in one place: Pause while the kind can run (working, waiting or up to date), a pressed Resume while paused, which ends that kind's pause; Run now on a held card; the models' Pause is on their heading. */
function pauseAction(l: api.JobStatus, state: lines.CardState): UiAction | null {
  if (!l.pausable || state === "failed") return null;
  if (state === "paused")
    return {
      label: t("jobs.resume"),
      icon: "play",
      pressed: true,
      title: t("lines.resume.title"),
      onClick: () => void resume.resumeNow(l.kind, cardName(l)),
    };
  if (state === "held") return { label: t("work.runNow"), onClick: () => void resume.runNow() };
  if (lines.modelLine(l)) return null;
  return {
    label: t("jobs.pause"),
    icon: "pause",
    pressed: false,
    title: t("lines.pause.title"),
    onClick: () => void jobs.pauseKind(l.kind),
  };
}

/** The copies of the library (board 122): Open Settings while they are off, Make a copy now while idle. */
function copyAction(l: api.JobStatus, state: lines.CardState): UiAction | null {
  if (l.kind !== "copy" || state !== "idle") return null;
  if (l.reason === api.JOB_OFF) return { label: t("lines.openSettings"), onClick: () => openSettingsAt("data") };
  return { label: t("copies.now"), onClick: () => void copies.copyNow() };
}

/** A card's own buttons, at most three: its pause or its way out, "N failed", Open. */
export function actionsOf(l: api.JobStatus, state: lines.CardState): UiAction[] {
  const own = copyAction(l, state) ?? (state === "failed" ? failAction(l) : pauseAction(l, state));
  const failed: UiAction | null =
    l.failed > 0
      ? {
          label: t("lines.failed", { count: l.failed }),
          variant: "danger",
          onClick: () => void queue.showFailures(lines.failKey(l)),
        }
      : null;
  const open = openerOf(l.kind);
  const opens: UiAction | null = open ? { label: t("lines.open"), onClick: open } : null;
  return [cancelAction(l) ?? own, failed, opens ?? showThem(l)].filter((a): a is UiAction => a !== null);
}

/** A role no model holds (board 94, rule 4): idle, "Not in use", what the files get without it, and Open Models. */
function unusedCard(l: api.JobStatus): JobCardProps {
  return {
    name: cardName(l),
    detail: t("lines.unused.detail"),
    state: "idle",
    status: t("lines.state.notInUse"),
    count: textFor(`lines.unused.${l.role}`) ?? "",
    actions: [{ label: t("lines.openModels"), onClick: openModels }],
  };
}

/** The buttons of an update's download (board 120, 5, 14): Pause or Resume, and Stop, which throws the part away. */
function updateActions(state: string): UiAction[] {
  const stop: UiAction = { label: t("updates.job.stop"), onClick: () => void updates.stop() };
  if (state === "paused" || state === "failed")
    return [{ label: t("updates.resume"), icon: "play", onClick: () => void updates.resume() }, stop];
  if (state === "checking") return [stop];
  return [{ label: t("jobs.pause"), icon: "pause", onClick: () => void updates.pause() }, stop];
}

/** The state of an update's card in the JobCard's words. */
const updateState = (state: string): lines.CardState =>
  state === "failed" ? "failed" : state === "paused" ? "paused" : "working";

/** How far an update's download is, in sizes, with its bar; nothing before its size is known. */
function updateCount(d: api.UpdateDownload | undefined): Partial<JobCardProps> {
  const total = d?.total ?? 0;
  if (!d || total <= 0) return {};
  return {
    count: t("updates.job.count", { done: formatSize(d.done), total: formatSize(total) }),
    value: d.done,
    max: total,
  };
}

/** The card of an update's download, from the updates' own state: how far, paused, checking, or why it stopped. */
function updateCard(l: api.JobStatus): JobCardProps {
  const st = updates.status.value;
  const state = st?.download.state || "downloading";
  const failed = st ? updates.downloadFailedText(st) : "";
  return {
    name: cardName(l),
    state: updateState(state),
    status: textFor(`updates.job.${state}`) ?? t("updates.job.downloading"),
    ...(failed ? { reason: failed } : {}),
    ...updateCount(st?.download),
    ...(state === "checking" ? { now: t("updates.job.checkingNow") } : {}),
    actions: updateActions(state),
  };
}

/** A model of the image engine while model work rests (board 184): Waiting in warn, until when, and no Run now, as nothing the owner runs past brings it sooner; Start again is the banner's. */
function restingCard(l: api.JobStatus): JobCardProps {
  const bar = barOf(l);
  return {
    name: cardName(l),
    detail: cardDetail(l),
    state: "held",
    status: t("lines.state.waiting"),
    reason: t("bar.worker.modelsRest", { time: formatTime(rest.restUntil()) }),
    count: countText(l),
    ...(bar ?? {}),
    actions: actionsOf(l, "idle"),
  };
}

/** Whether a card of a state is one of the engine's models waiting out the rest. */
const restingNow = (l: api.JobStatus, state: lines.CardState): boolean =>
  lines.modelLine(l) && state !== "failed" && state !== "paused" && rest.restsWith(l.model);

/** Everything one card shows. */
export function cardOf(l: api.JobStatus): JobCardProps {
  if (l.kind === "update") return updateCard(l);
  if (lines.notInUse(l)) return unusedCard(l);
  const state = lines.cardState(l, boot.worker.value?.state);
  if (restingNow(l, state)) return restingCard(l);
  const bar = barOf(l);
  const now = nowText(l);
  return {
    name: cardName(l),
    detail: cardDetail(l),
    state,
    status: statusOf(l, state),
    reason: reasonOf(l, state),
    count: countText(l),
    ...(bar ?? {}),
    ...(now ? { now } : {}),
    actions: actionsOf(l, state),
  };
}
