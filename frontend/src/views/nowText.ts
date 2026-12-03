// What Now and Processed files say (board 95): a lane's title and where it
// runs, what it is doing in a word with its batch and what asked, its foot
// line; a row's work, its result in the Queue's words, how long it took.

import * as api from "../api";
import { formatClock, formatDuration, formatNumber, inside, t, textFor } from "../i18n";
import { nameOf } from "../modelnames";
import { ROLES, type Role } from "../modelwork";
import * as lines from "../queuelines";
import type { Tone } from "../ui";
import { stateText, stateTone } from "./linesText";
import { roleWork } from "./workText";

/** A lane's role, when it is one the app knows. */
const roleOf = (role: string): Role | undefined => ROLES.find((r) => r === role);

/** A lane's title: the thumbnails, or the role's process in words ("Description model", "Tags"). */
export function laneTitle(lane: api.Lane): string {
  const role = roleOf(lane.role);
  if (!role) return t("lines.name.thumbnail");
  return textFor(`now.title.${role}`) ?? roleWork(role);
}

/** A lane's note: its model and where it runs; no model chosen for a role not in use. */
export function laneNote(lane: api.Lane): string {
  if (lane.key === api.LANE_THUMBNAIL) return t("now.where.thumbnail");
  if (lane.model === "") return t("lines.unused.detail");
  return lane.where === "server"
    ? t("now.where.server", { model: nameOf(lane.model) })
    : t("now.where.worker", { model: nameOf(lane.model) });
}

/** The line of the Queue the lane's process works for: the thumbnails', or its role's model's; undefined for none. */
export function lineOf(lane: api.Lane): api.JobStatus | undefined {
  if (lane.key === api.LANE_THUMBNAIL) return lines.lines.value.find((l) => l.kind === "thumbnail");
  return lines.lines.value.find((l) => l.kind === "describe" && l.role === lane.role);
}

/** What the process does, in a word: Reading, Tagging, Describing, Checking tags, New names. */
export function doingWord(lane: api.Lane): string {
  if (lane.doing === "match" || lane.doing === "resolve") return t(`now.doing.${lane.doing}`);
  const role = roleOf(lane.role);
  return role ? t(`now.doing.${role}`) : t("now.doing.thumbnail");
}

/** The batch in hand and what asked for it, in words. */
export function batchText(lane: api.Lane): string {
  if (lane.key === api.LANE_THUMBNAIL) return t("now.thumbs.pace", { count: lane.files.length, pace: lane.perSecond });
  const count = lane.batch;
  switch (lane.asked.code) {
    case "picked":
      return t("now.batch.picked", { count });
    case "tag":
      return t("now.batch.tag", { count, tag: lane.asked.path });
    case "library":
      return t("now.batch.library", { count });
    default:
      return t("now.batch", { count });
  }
}

/** The Status of a lane: what it does with the files in hand, else its card's state (board 61). */
export interface LaneStatus {
  word: string;
  tone: Tone;
  detail: string;
  stopped: boolean;
}

/** A lane's Status now. */
export function laneStatus(lane: api.Lane, workerState: string | undefined): LaneStatus {
  if (lane.files.length > 0) return { word: doingWord(lane), tone: "ok", detail: batchText(lane), stopped: false };
  if (lane.model === "" && lane.key !== api.LANE_THUMBNAIL)
    return { word: t("lines.state.notInUse"), tone: "idle", detail: "", stopped: false };
  const line = lineOf(lane);
  if (!line) return { word: t("lines.state.idle"), tone: "idle", detail: t("now.nothing"), stopped: false };
  if (lines.cardState(line, workerState) === "failed")
    return { word: t("now.stopped"), tone: "danger", detail: "", stopped: true };
  return { word: stateText(line), tone: stateTone(line), detail: t("now.nothing"), stopped: false };
}

/** The time since a file was sent, as "2.4 s". */
export const secondsText = (sentMs: number, now: number): string => formatDuration(Math.max(0, now - sentMs));

/** The line under a lane's pictures: where the thumbnails are, the model server's file with its seconds, when a batch was sent, what was lost, or the last file. */
export function footText(lane: api.Lane, stopped: boolean, now = Date.now()): string {
  const first = lane.files[0];
  if (first && lane.key === api.LANE_THUMBNAIL) return t("now.thumbs.in", { path: first.dirPath });
  if (first && lane.where === "server") {
    const seconds = secondsText(first.sentMs, now);
    const more = lane.files.length - 1;
    return more > 0
      ? t("now.sentNamedMore", { name: first.name, more: formatNumber(more), seconds })
      : t("now.sentNamed", { name: first.name, seconds });
  }
  if (first) return t("now.sent", { time: formatClock(first.sentMs) });
  const lost = lane.lost[0];
  if (stopped && lost)
    return lane.lost.length > 1
      ? t("now.lostMore", { name: lost.name, count: lane.lost.length - 1 })
      : t("now.lost", { name: lost.name });
  if (lane.model === "" && lane.key !== api.LANE_THUMBNAIL) return textFor(`lines.unused.${lane.role}`) ?? "";
  if (lane.last.file === 0) return t("now.none");
  return t("now.last", { name: lane.last.name, time: formatClock(lane.last.endMs) });
}

// ---- Processed files ----

/** A row's work: the role's for a model's own work, the task's for the description model's other work. */
export function workText(row: api.WorkDone): string {
  if (row.kind === "match" || row.kind === "resolve") return t(`lines.name.${row.kind}`);
  const role = roleOf(row.role);
  return role ? roleWork(role) : t("lines.name.thumbnail");
}

/** What came of a row, in the Queue's words: done with what it counted, or failed and why. */
export function resultText(row: api.WorkDone): string {
  if (row.result === "failed")
    return t("done.failed", { why: inside(textFor(`queue.reason.${row.code}`) ?? t("queue.reason.other")) });
  if (row.kind === "match") return t("done.match", { count: row.count, of: row.of });
  if (row.kind === "resolve") return t("done.resolve", { count: row.count });
  if (row.role === "tagger:image" || row.role === "tagger:image:photo") return t("done.tags", { count: row.count });
  return t("done.done");
}

/** How long a row took: its own time, or the batch's shared out with its size (rule 9). */
export function tookText(row: api.WorkDone): string {
  const took = formatDuration(row.tookMs);
  return row.batch > 1 ? t("done.tookBatch", { took, count: row.batch }) : took;
}
