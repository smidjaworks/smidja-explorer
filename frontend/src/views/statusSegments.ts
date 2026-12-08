// What each segment of the status bar says (board 110): light work, the
// models with their hold, the worker, the model server, the files that
// failed, work started elsewhere; each in the Queue's words, each opening
// the Queue at its section. A segment with nothing to say is left out.

import * as api from "../api";
import { holdWhy, stopWhy } from "../holds";
import * as copies from "../copies";
import { formatList, formatShortDateTime, formatTime, t, textFor } from "../i18n";
import * as jobs from "../jobs";
import { nameOf } from "../modelnames";
import * as server from "../modelserver";
import * as rest from "../modelrest";
import * as lines from "../queuelines";
import type { Section } from "../queuenav";
import * as boot from "../boot";
import { openSettingsAt } from "../tabs";
import * as updates from "../updates";
import type { IconName, Tone } from "../ui";
import { workerTone } from "../workertone";
import { cardName } from "./linesText";

/** A segment before it is given its press: its words, its tone and the section it opens. */
export interface Segment {
  key: string;
  tone: Tone;
  icon?: IconName;
  label: string;
  detail?: string;
  title?: string;
  section: Section;
  /** Opens something other than the Queue: the restore that waits opens Settings › Data and thumbnails, an update its dialog. */
  open?: () => void;
}

/** "380 of 2,410", or nothing while the line has no total. */
const countOf = (l: api.JobStatus): string | undefined =>
  l.total > 0 ? t("lines.count.of", { done: l.done, total: l.total }) : undefined;

/** The first working line of the groups, in their order. */
function workingIn(ids: readonly lines.GroupId[]): api.JobStatus | null {
  const all = lines.groups().filter((g) => ids.includes(g.id));
  for (const g of all) {
    const line = g.lines.find((l) => l.state === "working");
    if (line) return line;
  }
  return null;
}

/** A line at work, by its card's name and how far. */
const working = (key: string, l: api.JobStatus, section: Section): Segment => {
  const detail = countOf(l);
  return { key, tone: "ok", label: cardName(l), ...(detail ? { detail } : {}), section };
};

/** The owner's pause of all work, with when it ends. */
function pausedAll(): Segment | null {
  const bg = jobs.background.value;
  if (bg?.override === api.OVERRIDE_PAUSE)
    return {
      key: "light",
      tone: "warn",
      icon: "pause",
      label: t("work.pausedHour"),
      detail: t("facts.until", { time: formatTime(bg.untilMs) }),
      section: "summary",
    };
  if (bg?.reason === api.REASON_USER_PAUSE)
    return { key: "light", tone: "warn", icon: "pause", label: t("hold.paused"), section: "summary" };
  return null;
}

/** Light work: stopped, paused by you, the line at work, held by the machine, or up to date and when it last finished. */
export function lightSegment(): Segment {
  const stop = jobs.stop(boot.worker.value?.state);
  if (stop && stop !== "worker")
    return {
      key: "light",
      tone: "danger",
      icon: "pause",
      label: t("bar.stopped"),
      detail: stopWhy(stop),
      section: "summary",
    };
  const paused = pausedAll();
  if (paused) return paused;
  const line = workingIn(["files", "found", "upkeep"]);
  if (line) return working("light", line, lines.modelLine(line) ? "models" : groupOf(line));
  const hold = jobs.heavyHold(jobs.background.value?.light === "paused" ? jobs.background.value.reason : undefined);
  if (hold)
    return {
      key: "light",
      tone: "warn",
      icon: "pause",
      label: t("bar.held"),
      detail: holdWhy(hold.hold, hold.program),
      section: "files",
    };
  const last = lines.lastOf(lines.lines.value);
  return {
    key: "light",
    tone: "idle",
    label: t("bar.upToDate"),
    ...(last > 0 ? { detail: t("bar.lastAt", { time: formatTime(last) }) } : {}),
    section: "files",
  };
}

/** The section of a line's group. */
function groupOf(l: api.JobStatus): Section {
  return lines.groups().find((g) => g.lines.includes(l))?.id ?? "files";
}

/** The models' lines that stand for a model in a role. */
const modelLines = (): api.JobStatus[] => lines.lines.value.filter((l) => lines.modelLine(l) && !lines.notInUse(l));

/** The models: stopped, held and why, paused by you, at work, or up to date; nothing while no model holds a role. */
export function modelsSegment(): Segment | null {
  const mine = modelLines();
  if (mine.length === 0) return null;
  const base = { key: "models", section: "models" as const };
  if (jobs.stop(boot.worker.value?.state) === "worker" || mine.some(lines.serverStopped))
    return { ...base, tone: "danger", icon: "alert", label: t("bar.models.stopped") };
  const held = jobs.heavyHold(jobs.background.value?.heavyReason);
  if (held && mine.some((l) => l.state !== "idle"))
    return {
      ...base,
      tone: "warn",
      icon: "pause",
      label: t("bar.models.held"),
      detail: holdWhy(held.hold, held.program),
    };
  if (lines.modelsPaused()) return { ...base, tone: "idle", label: t("bar.models.paused") };
  const line = mine.find((l) => l.state === "working");
  if (line) return working("models", line, "models");
  return { ...base, tone: "idle", label: t("bar.models"), detail: t("bar.upToDate.lower") };
}

/** The models the worker holds, and those it gave up on; none before its first state. */
const loadedOf = (w: api.WorkerState | null): readonly string[] => w?.models ?? [];
const disabledOf = (w: api.WorkerState | null): readonly string[] => w?.disabled ?? [];

/** The worker's detail: model work at rest and until when, the models it gave up on, else how many it holds, else its state. */
function workerDetail(w: api.WorkerState | null): string {
  const state = w?.state ?? "starting";
  const until = rest.restUntil();
  if (until > 0) return t("bar.worker.modelsRest", { time: formatTime(until) });
  const gave = disabledOf(w).length;
  const loaded = loadedOf(w).length;
  if (gave > 0) return t("bar.worker.gaveUp", { count: gave });
  if (state === "ready" && loaded > 0) return t("bar.worker.models", { count: loaded });
  return textFor(`bar.worker.${state}`) ?? state;
}

/** The worker's facts, a line each, for its tooltip: its state, its models, those given up on, its restarts and its last stop. */
function workerTitle(w: api.WorkerState | null): string {
  const state = w?.state ?? "starting";
  const facts = [textFor(`queue.worker.state.${state}`) ?? state];
  const until = rest.restUntil();
  if (until > 0) facts.push(t("queue.rest.title", { time: formatTime(until) }));
  const loaded = loadedOf(w);
  const gave = disabledOf(w);
  if (loaded.length > 0) facts.push(t("bar.worker.loaded", { names: formatList(loaded.map(nameOf)) }));
  if (gave.length > 0) facts.push(t("bar.worker.disabled", { names: formatList(gave.map(nameOf)) }));
  facts.push(t("queue.worker.restartCount", { count: w?.restarts ?? 0 }));
  const stop = w?.stop ? textFor(`queue.worker.stop.${w.stop}`) : undefined;
  if (stop) facts.push(t("bar.worker.lastStop", { why: stop }));
  return facts.join("\n");
}

/** The worker's icon: alert when it failed or gave models up, pause while model work rests (board 184). */
function workerIcon(state: string, given: boolean, resting: boolean): IconName | undefined {
  if (state === "failed" || given) return "alert";
  return resting ? "pause" : undefined;
}

/** The worker: drawn from the start as Starting, so the line never shifts when its first state comes; warn while models are given up or model work rests. */
export function workerSegment(): Segment {
  const w = boot.worker.value;
  const state = w?.state ?? "starting";
  const given = disabledOf(w).length > 0;
  const resting = state !== "failed" && rest.resting();
  const tone = (given && state === "ready") || resting ? "warn" : workerTone(state);
  const icon = workerIcon(state, given, resting);
  return {
    key: "worker",
    tone,
    ...(icon ? { icon } : {}),
    label: t("bar.worker"),
    detail: workerDetail(w),
    title: workerTitle(w),
    section: "worker",
  };
}

/** The app's server of the first model, as the Queue's Model server panel says it. */
function appServer(st: api.ServerStatus): Segment | null {
  const m = st.models[0];
  if (!m) return null;
  const base = { key: "server", label: t("bar.server"), section: "worker" as const };
  if (st.program === "") return { ...base, tone: "idle", detail: t("bar.server.none") };
  if (m.state === "failed") return { ...base, tone: "danger", icon: "alert", detail: t("bar.server.failed") };
  if (m.state === "starting") return { ...base, tone: "warn", detail: t("models.server.starting") };
  if (m.state === "running") return { ...base, tone: "ok", detail: nameOf(m.model) };
  const why = m.stopped ? textFor(`bar.server.stopped.${m.stopped}`) : undefined;
  return { ...base, tone: "idle", detail: why ?? t("bar.server.stopped") };
}

/** The model server: the owner's with its address, or the app's; nothing while no model runs on one. */
export function serverSegment(): Segment | null {
  const st = server.status.value;
  if (!st) return null;
  if (st.kind === "own") {
    const ok = st.reason === "";
    return {
      key: "server",
      tone: ok ? "ok" : "danger",
      ...(ok ? {} : { icon: "alert" as const }),
      label: t("bar.server.own"),
      detail: st.address,
      section: "worker",
    };
  }
  return appServer(st);
}

/** The files that could not be processed, while any did. */
export function failedSegment(): Segment | null {
  const count = lines.failedAll();
  if (count === 0) return null;
  return { key: "failed", tone: "danger", icon: "alert", label: t("bar.failed", { count }), section: "failed" };
}

/** Work started elsewhere while it runs: a copy, an export, a download. */
export function elsewhereSegment(): Segment | null {
  const line = workingIn(["elsewhere"]);
  return line ? working("elsewhere", line, "elsewhere") : null;
}

/** A version found by the daily check, or ready to install (board 120, 4, 7): a quiet segment that opens its dialog; a skipped version says nothing. */
export function updateSegment(): Segment | null {
  const st = updates.status.value;
  const found = st?.found;
  if (!st || !found) return null;
  const base = { key: "update", tone: "ok" as const, icon: "download" as const, section: "elsewhere" as const };
  if (st.download.state === "ready")
    return {
      ...base,
      label: t("updates.bar.ready", { version: found.version }),
      ...(st.atQuit ? { detail: t("updates.bar.atQuit") } : {}),
      open: () => updates.open("ready"),
    };
  if (!updates.offered(st)) return null;
  return { ...base, label: t("updates.bar.found", { version: found.version }), open: () => updates.open("found") };
}

/** A restore that waits for the next start (board 122, D10): it opens Settings › Data and thumbnails, where it can be cancelled. */
export function restoreSegment(): Segment | null {
  const waiting = copies.pending();
  if (!waiting) return null;
  return {
    key: "restore",
    tone: "warn",
    icon: "alert",
    label: t("bar.restore"),
    detail: formatShortDateTime(waiting.madeMs),
    section: "summary",
    open: () => openSettingsAt("data"),
  };
}

/** Every segment, in the bar's order, those with nothing to say left out. */
export function segments(): Segment[] {
  return [
    lightSegment(),
    modelsSegment(),
    workerSegment(),
    serverSegment(),
    failedSegment(),
    elsewhereSegment(),
    restoreSegment(),
    updateSegment(),
  ].filter((seg): seg is Segment => seg !== null);
}
