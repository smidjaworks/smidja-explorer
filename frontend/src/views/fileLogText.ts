// The words of the File log tab (board 62, ADR 0030): the codes Go sends
// for what was done, who did it and how it ended, turned into words from
// the catalogue, and the cells of a row.

import type { FileLogEntry } from "../api";
import { dayFrom } from "../days";
import type { Days } from "../filelogview";
import {
  formatClock,
  formatDayRange,
  formatDuration,
  formatLongDay,
  formatSize,
  formatWeekday,
  t,
  textFor,
} from "../i18n";
import type { ListCell, PropertyItem } from "../ui";
import { lastPart } from "../folderpath";
import { named, shown } from "../nsfwshown";

/** The ops of a read: what a reads line counts as looking at, apart from reading a file. */
const READ_OPS: ReadonlySet<string> = new Set(["list", "stat", "walk", "open", "icon", "hand-over", "watch"]);

/** Whether an op is one of the reads. */
export const isReadOp = (op: string): boolean => READ_OPS.has(op);

/** What was done, in a word or two. */
export const opText = (op: string): string => textFor(`filelog.op.${op}`) ?? t("filelog.op.other");

/** Who or which job did it. */
export const byText = (by: string): string => textFor(`filelog.by.${by}`) ?? t("filelog.by.unknown");

/** Why it failed or was refused, in words. */
export const errText = (code: string): string => textFor(`filelog.err.${code}`) ?? t("filelog.err.error");

/** The folder a path is in. */
const folderOf = (p: string): string => p.slice(0, Math.max(0, Math.max(p.lastIndexOf("\\"), p.lastIndexOf("/"))));

/** How a counted reads line reads: the files read, else the files looked at. */
function readsWhat(e: FileLogEntry): string {
  const counts = e.counts ?? {};
  const opened = counts.open ?? 0;
  if (opened > 0) return t("filelog.reads.read", { count: opened });
  const looked = Object.values(counts).reduce((a: number, b) => a + (b ?? 0), 0);
  return t("filelog.reads.looked", { count: looked });
}

/** What was done: the op's word, or for counted reads how many files. */
export const whatText = (e: FileLogEntry): string => (e.op === "reads" ? readsWhat(e) : opText(e.op));

/** A change outside the app of a file's size or date: from what size to what, or a new date. */
function changedText(e: FileLogEntry): string {
  return e.was !== e.size
    ? t("filelog.file.sized", { path: e.path, was: formatSize(e.was), size: formatSize(e.size) })
    : t("filelog.file.newDate", { path: e.path });
}

/** Whether Go left the paths of an entry out: what it was about is hidden (ADR 0079). The counted reads of a whole run have none of their own. */
const isHidden = (e: FileLogEntry): boolean =>
  !shown() &&
  e.op !== "reads" &&
  e.path === "" &&
  e.from === "" &&
  e.to === "" &&
  (e.paths ?? []).every((p) => p === "");

/** The file: full paths; "an NSFW file" for one hidden; a move or copy says from and to its folder, a rename the new name, a trash of several how many more. */
export function fileText(e: FileLogEntry): string {
  if (isHidden(e)) return named("");
  if (e.op === "outside.changed") return changedText(e);
  if (e.op === "reads") {
    if (e.path === "") return "";
    return e.bytes > 0
      ? t("filelog.reads.inSized", { path: e.path, size: formatSize(e.bytes) })
      : t("filelog.reads.in", { path: e.path });
  }
  if (e.from !== "" && e.to !== "") {
    const to = e.op === "rename" && folderOf(e.from) === folderOf(e.to) ? lastPart(e.to) : folderOf(e.to);
    return t("filelog.file.to", { from: e.from, to });
  }
  const paths = e.paths ?? [];
  const first = e.path !== "" ? e.path : (paths[0] ?? "");
  return paths.length > 1 ? t("filelog.file.more", { path: first, count: paths.length - 1 }) : first;
}

/** How it ended in words, and the tone they are said in. */
export interface ResultWords {
  text: string;
  tone: "ok" | "warn" | "danger" | undefined;
}

/** How the app saw a change outside it, in the words of the table. */
export const seenText = (e: FileLogEntry): string => textFor(`filelog.seen.${e.seen}`) ?? t("filelog.seen.listed");

/** What a change outside the app came to, in the words of the table: gone is marked missing, a move known by its content. */
function outsideWords(e: FileLogEntry): ResultWords {
  if (e.op === "outside.gone") return { text: t("filelog.seen.missing"), tone: "warn" };
  if (e.op === "outside.moved") return { text: t("filelog.seen.kept"), tone: "ok" };
  if (e.op === "outside.changed") return { text: t("filelog.seen.readAgain", { seen: seenText(e) }), tone: "ok" };
  return { text: seenText(e), tone: "ok" };
}

/** How an entry ended, in the words of the table. */
export function resultWords(e: FileLogEntry): ResultWords {
  if (e.kind === "outside") return outsideWords(e);
  switch (e.result) {
    case "ok":
      return { text: t("filelog.done"), tone: "ok" };
    case "failed":
      return { text: t("filelog.failed", { why: errText(e.err) }), tone: "danger" };
    case "refused":
      return { text: t("filelog.refused", { why: errText(e.err) }), tone: "danger" };
    case "stopped":
      return { text: t("filelog.stopped"), tone: "warn" };
    case "unfinished":
      return { text: t(e.running ? "filelog.running" : "filelog.stoppedDuring"), tone: "warn" };
  }
  return { text: e.op === "reads" ? t("filelog.reads.counted") : "", tone: undefined };
}

/** The bar a row carries, as ListRow takes it: danger for failed and refused, warn for stopped and unfinished, none else. */
export function toneOf(e: FileLogEntry): { tone?: "warn" | "danger" } {
  const tone = resultWords(e).tone;
  return tone === "warn" || tone === "danger" ? { tone } : {};
}

/** How long it took; nothing when not known or unfinished. */
export const tookText = (e: FileLogEntry): string =>
  e.tookMs >= 0 && e.result !== "unfinished" && e.op !== "reads" ? formatDuration(e.tookMs) : "";

/** The cells of an entry's row: time, what, file, by, result, took. */
export function cellsOf(e: FileLogEntry): ListCell[] {
  const result = resultWords(e);
  return [
    { text: formatClock(e.startMs), mono: true },
    { text: whatText(e) },
    { text: fileText(e) },
    { text: byText(e.by) },
    result.tone ? { text: result.text, tone: result.tone } : { text: result.text },
    { text: tookText(e), mono: true },
  ];
}

/** A day as the Day menu names it: today and yesterday by name, else by its weekday. */
export function dayName(ms: number, now: number): string {
  const day = dayFrom(ms, now);
  if (day === "earlier") return formatWeekday(ms);
  return t(day === "today" ? "filelog.day.today" : "filelog.day.yesterday", { day: formatLongDay(ms) });
}

/** The days shown, as the Day button says them. */
export function daysText(d: Days, now: number): string {
  if (d.preset === "all") return t("filelog.day.all");
  if (d.preset === "last7" || d.preset === "last30") return t(`filelog.day.${d.preset}`);
  if (d.preset === "day") return dayName(d.first, now);
  return formatDayRange(d.first, d.last);
}

/** The paths of an entry: from and to, or the file, or the files. */
export function pathFields(e: FileLogEntry): PropertyItem[] {
  if (isHidden(e)) return [{ label: t("filelog.entry.path"), value: named("") }];
  if (e.from !== "" || e.to !== "") {
    return [
      { label: t("filelog.entry.from"), value: e.from, mono: true },
      { label: t("filelog.entry.to"), value: e.to, mono: true },
    ];
  }
  const paths = e.paths ?? [];
  if (paths.length > 1) return [{ label: t("filelog.entry.files"), value: paths.join("\n"), mono: true, clamp: 6 }];
  const path = e.path !== "" ? e.path : (paths[0] ?? "");
  return path === "" ? [] : [{ label: t("filelog.entry.path"), value: path, mono: true }];
}
