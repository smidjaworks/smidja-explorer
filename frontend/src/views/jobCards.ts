// What a card of the Queue holds (board 61): one JobCard per kind of
// work, its state in one status style, since when, its count and bar, what
// it does now, and its own buttons: one pause toggle on a kind with a pause
// of its own (Pause, and a pressed Resume in its place while paused), Run
// now on a held card, a failure's way out, "N failed" and Open. The models share one pause, on their
// heading (Q1).

import * as api from "../api";
import * as copies from "../copies";
import * as exchange from "../exchange";
import { stoppedText } from "../holds";
import { formatTime, t, textFor } from "../i18n";
import * as jobs from "../jobs";
import * as queue from "../queue";
import * as lines from "../queuelines";
import * as resume from "../resumenow";
import * as s from "../state";
import { openCompare, openDescriptions, openModels, openSettingsAt } from "../tabs";
import * as transfers from "../transfers";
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
  if (kind === "transfer") return () => void (transfers.listOpen.value = true);
  return null;
}

/** The state in words: the line's own, "Paused by you", or the stop's. */
function statusOf(l: api.JobStatus, state: lines.CardState): string {
  if (state === "paused") return t("hold.paused");
  if (lines.serverStopped(l))
    return t("stop.stopped", {
      why: t(`lines.server.${l.reason === api.REASON_NO_PROGRAM ? "no_program" : "ended_twice"}`),
    });
  const stop = state === "failed" ? lines.stopOf(l, s.worker.value?.state) : null;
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
    return { label: t("lines.startAgain"), onClick: () => void s.attempt(() => api.startServerAgain()) };
  if (lines.serverStopped(l)) return { label: t("lines.openModels"), onClick: openModels };
  const stop = lines.stopOf(l, s.worker.value?.state);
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
  return [own, failed, opens ?? showThem(l)].filter((a): a is UiAction => a !== null);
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

/** Everything one card shows. */
export function cardOf(l: api.JobStatus): JobCardProps {
  if (lines.notInUse(l)) return unusedCard(l);
  const state = lines.cardState(l, s.worker.value?.state);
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
