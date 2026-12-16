// What a line of the Queue says (board 6): its name, its state with the
// reason, its count, what it is doing now, its bar; and a pass that ended,
// in words, for Recent activity.

import * as api from "../api";
import { fullName } from "../extensioncommands";
import { nameById } from "../extensionlist";
import { dayFrom, midnight } from "../days";
import { formatShortDateTime, formatSize, formatTime, t, textFor } from "../i18n";
import { heldFor, stoppedWhy, waitOf } from "../holds";
import { nameOf } from "../modelnames";
import { ROLES, type Role } from "../modelwork";
import { kindOf } from "../queuelines";
import type { Tone } from "../ui";
import { roleWork } from "./workText";

/** A model's role, when it is one the app knows. */
const roleOf = (l: api.JobStatus): Role | undefined => ROLES.find((r) => r === l.role);

/** The line's name: "Tags with PixAI tagger v0.9", "Folder scans". */
export function lineName(l: api.JobStatus): string {
  const kind = kindOf(l);
  if (kind === "describe") {
    const role = roleOf(l);
    return role ? t("lines.name.describe", { work: roleWork(role), model: nameOf(l.model) }) : nameOf(l.model);
  }
  if (kind === "download") return t("lines.name.download", { model: nameOf(l.model) });
  if (kind === "update") return t("lines.name.update", { version: l.model });
  if (kind === "extension") return fullName(l.model);
  if (kind === "extension_find") return t("lines.name.extension_find", { name: nameById(l.model) });
  if (kind === "extension_preview") return t("lines.name.extension_preview", { name: nameById(l.model) });
  if (kind === "pull") return t("lines.name.pull", { name: l.model });
  return t(`lines.name.${kind}`);
}

/** Whether a line is one of the description model's tasks: Tag checks or New names (board 93). */
const describerTask = (l: api.JobStatus): boolean => l.kind === "match" || l.kind === "resolve";

/** A card's name (board 61): a model's work, such as "Tags", with the model beside it in its detail. */
export function cardName(l: api.JobStatus): string {
  const role = kindOf(l) === "describe" ? roleOf(l) : undefined;
  return role ? roleWork(role) : lineName(l);
}

/** The words beside a card's name: the model of a model's card; "" for none. */
export const cardDetail = (l: api.JobStatus): string =>
  (kindOf(l) === "describe" && roleOf(l)) || describerTask(l) ? nameOf(l.model) : "";

/** "since 09:40" today, else "since" a short date and time; "" for not known (board 61, Q2). */
export function sinceText(ms: number, now = Date.now()): string {
  if (ms <= 0) return "";
  return ms >= midnight(now)
    ? t("lines.since.today", { time: formatTime(ms) })
    : t("lines.since.date", { date: formatShortDateTime(ms) });
}

/** What a model's line waits for on its server (board 85): to start, or to answer; null for another reason. */
function serverWaitWords(reason: string): string | null {
  if (reason === api.REASON_SERVER_STARTS) return t("lines.state.serverStarts");
  return reason === api.REASON_SERVER_DOWN ? t("lines.state.serverDown") : null;
}

/** What a waiting line waits for, in words (rule 7). */
function waitingWords(l: api.JobStatus): string {
  const w = waitOf(l.reason);
  switch (w?.wait) {
    case "line":
      return t("lines.state.waitsFor", { line: textFor(`lines.waits.${w.line}`) ?? t("lines.waits.other") });
    case "more_tags":
      return t("lines.state.moreTags");
    case "quiet":
      return t("lines.state.waitsFor", { line: t("lines.waits.describe") });
    case "watching":
      return t("lines.state.watching", { count: l.now.count });
    default:
      if (l.reason === api.JOB_WAIT_FACES) return t("lines.state.faces");
      return serverWaitWords(l.reason) ?? t("lines.state.waiting");
  }
}

/** The line's one state (rule 4). */
export function stateText(l: api.JobStatus): string {
  switch (l.state) {
    case "working":
      return l.reason === api.JOB_ASKING ? t("lines.state.asking") : t("lines.state.working");
    case "waiting":
      return waitingWords(l);
    case "held":
      return heldFor(l.reason);
    case "paused":
      return l.reason === "" ? t("hold.paused") : heldFor(l.reason);
    default:
      return idleWords(l);
  }
}

/** An idle line: up to date, passed, or watching the folders. */
function idleWords(l: api.JobStatus): string {
  if (l.reason === api.JOB_CHECK_PASSED) return t("lines.state.passed");
  if (l.reason === api.JOB_NOT_ASKED) return t("lines.state.notAsked");
  if (l.reason === api.JOB_OFF) return t("lines.state.off");
  if (l.reason === api.JOB_WAIT_FACE_TAG) return t("lines.state.faceTag");
  if (l.reason === api.JOB_WAIT_WATCHING) return t("lines.state.watching", { count: l.now.count });
  return t("lines.state.idle");
}

/** The state's tone: working, held or paused, up to date. */
export function stateTone(l: api.JobStatus): Tone {
  if (l.state === "working") return "ok";
  return l.state === "idle" || l.reason === api.JOB_WAIT_WATCHING ? "idle" : "warn"; // watching the folders is no hold
}

/** "Last finished 12:40", "yesterday 21:10" or a date; "" for never (rule 5). */
export function lastText(ms: number, now = Date.now()): string {
  if (ms <= 0) return "";
  const day = dayFrom(ms, now);
  if (day === "today") return t("lines.last.today", { time: formatTime(ms) });
  if (day === "yesterday") return t("lines.last.yesterday", { time: formatTime(ms) });
  return t("lines.last.date", { date: formatShortDateTime(ms) });
}

/** How far a line with a total is: "380 of 412", a download in sizes. */
export function ofText(l: api.JobStatus): string {
  return kindOf(l) === "download"
    ? t("models.progress.bytes", { done: formatSize(l.done), total: formatSize(l.total) })
    : t("lines.count.of", { done: l.done, total: l.total });
}

/** The count: what is due, "x of y", the count so far, or when it last finished (rule 5). */
export function countText(l: api.JobStatus, now = Date.now()): string {
  const kind = kindOf(l);
  if ((kind === "merge" || kind === "classify") && l.pending > 0)
    return t(`lines.count.due.${kind}`, { count: l.pending });
  if (l.state === "idle") return lastText(l.lastMs, now);
  if (l.role === "tagger:image:photo" && l.total > 0) return t("lines.count.photos", { done: l.done, total: l.total });
  if (l.total > 0) return ofText(l);
  if (l.done === 0) return lastText(l.lastMs, now);
  if (kind === "search" && l.fromMs > 0)
    return t("lines.count.search.since", { count: l.done, time: formatTime(l.fromMs) });
  return kind === "scan" ? t("lines.count.found", { count: l.done }) : t("lines.did.files", { count: l.done });
}

/** The bar, only where Go knows the total and the line is not idle (rule 5). */
export function barOf(l: api.JobStatus): { value: number; max: number } | null {
  return l.total > 0 && l.state !== "idle" ? { value: Math.min(l.done, l.total), max: l.total } : null;
}

type Now = api.JobStatus["now"];

/** What the description model describes for the asks (board 97): the first, and how many more wait. */
function askedWords(first: string, count: number): string {
  const what = first === "" ? t("lines.now.asked.picked") : first;
  return count > 1 ? t("lines.now.asked.more", { what, count: count - 1 }) : t("lines.now.asked", { what });
}

/** What each code Go sends says of the line's work now (rule 6). */
const nowSays: Readonly<Record<string, (l: api.JobStatus, now: Now) => string>> = {
  listing: (_, { path, count }) => t("lines.now.listing", { path, count }),
  folder: (l, { path }) => textFor(`lines.now.folder.${l.kind}`, { path }) ?? t("lines.now.folder", { path }),
  readLater: (_, { count }) => t("lines.now.readLater", { count }),
  fromModel: (_, { model, path }) => t("lines.now.fromModel", { model: nameOf(model), path }),
  fitting: (_, { count }) => t("lines.now.fitting", { count }),
  batch: (_, { count }) => t("lines.now.batch", { count }),
  picked: (l, { count, done }) =>
    l.kind === "match" ? t("lines.now.match.picked", { count }) : t("lines.now.picked", { count, done: done ?? 0 }),
  tag: (_, { path, count }) => t("lines.now.tag", { path, count }),
  asked: (_, { path, count }) => askedWords(path, count),
  library: (_, { count }) => t("lines.now.library", { count }),
  compare: (_, { path, count }) =>
    count === 0 ? t("lines.now.compare.active") : t("lines.now.compare.candidate", { model: nameOf(path) }),
  file: (_, { path }) => t("lines.now.file", { path }),
  copying: (_, { path }) => t("lines.now.copying", { path }),
  moving: (_, { path }) => t("lines.now.moving", { path }),
  remade: () => t("lines.now.remade"),
  // an extension's command: the tool's own words as it streamed them, else its count (board 195, 4)
  extension: (_, { path, count, done }) =>
    path !== "" ? path : count > 0 ? t("lines.count.of", { done: done ?? 0, total: count }) : "",
};

/** What Go says the line is doing now (rule 6); null for a code it does not know. */
function nowWords(l: api.JobStatus): string | null {
  const say = Object.hasOwn(nowSays, l.now.code) ? nowSays[l.now.code] : undefined;
  return say ? say(l, l.now) : null;
}

/** When a line says how it works, and with which text, in order; the first that holds wins. */
const aboutRules = [
  [(l) => l.role === "tagger:image:photo" && l.state !== "idle", "lines.about.photo"],
  [(l, kind) => kind === "resolve" && l.state !== "idle", "lines.about.resolve"],
  [(l, kind) => kind === "describe" && l.role === "captioner:image" && l.state !== "idle", "lines.about.captioner"],
  [(l, kind) => kind === "classify" && l.state === "waiting", "lines.about.classify"],
  [(l, kind) => kind === "caption_match" && l.state !== "idle", "lines.about.captionMatch"],
  [(l) => l.reason === api.JOB_WAIT_MORE_TAGS, "lines.about.census"],
  [(l) => l.reason === api.JOB_WAIT_QUIET, "lines.about.quiet"],
  [(_, kind) => kind === "prune", "lines.about.prune"],
  [(l, kind) => kind === "palette" && l.state === "working", "lines.about.palette"],
  [(l, kind) => kind === "layout" && l.state === "working", "lines.about.layout"],
  [(l, kind) => kind === "search" && l.state === "working", "lines.about.search"],
  [(l, kind) => kind === "sequences" && l.state === "working", "lines.about.sequences"],
] as const satisfies readonly (readonly [(l: api.JobStatus, kind: string) => boolean, string])[];

/** What a line says of itself when Go has nothing at hand: how it works, or when it runs next. */
function aboutWords(l: api.JobStatus): string | null {
  const kind = kindOf(l);
  const rule = aboutRules.find(([holds]) => holds(l, kind));
  if (rule) return t(rule[1]);
  return l.nextMs > 0 ? t("lines.about.next", { date: formatShortDateTime(l.nextMs) }) : null;
}

/** The second line: what the work is doing now, or how it works; null for none. */
export const nowText = (l: api.JobStatus): string | null => nowWords(l) ?? aboutWords(l);

// ---- a pass that ended ----

/** The name of a pass's line: the model's name for a model's. */
export function passName(a: api.Activity): string {
  if (a.kind === "describe") return nameOf(a.model);
  if (a.kind === "match" || a.kind === "resolve") return t(`lines.name.${a.kind}`);
  return lineName({ ...blankLine, kind: a.kind, model: a.model });
}

const blankLine: api.JobStatus = {
  kind: "",
  model: "",
  role: "",
  state: "idle",
  reason: "",
  done: 0,
  total: 0,
  pending: 0,
  running: 0,
  failed: 0,
  later: 0,
  now: { code: "", path: "", count: 0, model: "" },
  lastMs: 0,
  nextMs: 0,
  sinceMs: 0,
  fromMs: 0,
  paused: false,
  pausable: false,
  refill: false,
};

/** What a pass did, for its kind. */
function didWords(a: api.Activity): string {
  const files = t("lines.did.files", { count: a.files });
  switch (a.kind) {
    case "scan":
      return t("lines.did.scan", { path: a.path, count: a.files });
    case "merge":
      return a.made > 0 ? t("lines.did.merge", { files, count: a.made }) : files;
    case "lookalike":
    case "description_groups":
      return t("lines.did.lookalike", { count: a.made });
    case "sequences":
      return t("lines.did.sequences", { count: a.files });
    case "classify":
      if (a.made === 0) return t("lines.did.scored", { count: a.files });
      return a.files > 0 ? t("lines.did.classify", { files, count: a.made }) : t("lines.did.fitted", { count: a.made });
    case "census":
      return t("lines.did.census", { count: a.made });
    case "search":
      return t("lines.did.search", { count: a.files });
    case "check":
      return t("lines.did.check");
    case "copy":
      return t("lines.did.copy");
    case "match":
      return t("lines.did.match", { count: a.files });
    default:
      return files;
  }
}

/** A pass in words: what it did with its failures and the files read again later, or why it stopped (rule 12). */
export function passText(a: api.Activity): string {
  if (a.result === "stopped") {
    const why = stoppedWhy(a.reason);
    return why ? t("lines.did.stopped", { why }) : t("lines.did.stoppedByYou");
  }
  if (a.result === "failed") return t("lines.did.failed");
  let text = didWords(a);
  if (a.failed > 0) text = t("lines.did.withFailed", { text, count: a.failed });
  if (a.later > 0) text = t("lines.did.withLater", { text, count: a.later });
  if (a.passes > 1) text = t("lines.did.inPasses", { text, count: a.passes, time: formatTime(a.startMs) });
  return text;
}

/** The colour of a pass's words (board 68): a failure in danger, a stop in warn, a check that passed in ok. */
export function passTone(a: api.Activity): "ok" | "warn" | "danger" | undefined {
  if (a.result === "stopped") return "warn";
  if (a.result === "failed" || a.failed > 0) return "danger";
  return a.kind === "check" ? "ok" : undefined;
}

/** The step of a failed file: the line's name in short. */
export function stepText(kind: string): string {
  if (kind.startsWith("describe:")) return nameOf(kind.slice("describe:".length));
  if (kind.startsWith("match:")) return t("lines.name.match");
  if (kind.startsWith("resolve:")) return t("lines.name.resolve");
  if (kind === "thumbnail" || kind === "") return t("lines.fail.thumbnail");
  return textFor(`lines.name.${kind}`) ?? kind;
}
