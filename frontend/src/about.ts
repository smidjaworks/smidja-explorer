// The page "About and diagnostics" in the settings (board UiAbout): what Go
// reports, turned into the rows the page shows and the text "Copy details"
// puts on the clipboard. Both come from the same rows, so the copy is the
// page. Nothing here is sent anywhere.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { AboutApp, AboutData, AboutLibrary, AboutWorker, Diagnostics, Problem } from "./api";
import { formatDate, formatDateTime, formatList, formatNumber, formatSize, t, textFor } from "./i18n";
import type { Tone } from "./ui";

/** What Go reported; null until it is read. */
export const info = signal<Diagnostics | null>(null);
/** Why it could not be read, or why the last button failed; null when nothing did. */
export const failed = signal<api.ApiError | null>(null);

/** One line of a section: what it is, and its value. */
export interface AboutRow {
  label: string;
  value: string;
  /** Set in the count type: versions, paths, numbers. */
  mono: boolean;
  /** Drawn as a status with this colour. */
  tone?: Tone;
}

/** One section of the page. */
export interface AboutSection {
  title: string;
  rows: readonly AboutRow[];
}

/** One recent problem: when, what kind, and what happened. */
export type ProblemLine = readonly [when: string, kind: string, text: string];

const row = (label: string, value: string, mono = true, tone?: Tone): AboutRow =>
  tone ? { label, value, mono, tone } : { label, value, mono };

/** Reads the diagnostics again. */
export async function load(): Promise<void> {
  try {
    info.value = await api.diagnostics();
    failed.value = null;
  } catch (err) {
    failed.value = api.toApiError(err);
  }
}

/** Puts the page on the clipboard as text. */
export async function copyDetails(now: number = Date.now()): Promise<void> {
  const d = info.value;
  if (!d) return;
  try {
    await api.copyText(detailsText(d, now));
  } catch (err) {
    failed.value = api.toApiError(err);
  }
}

/** Opens the folder of the log in the file manager. */
export async function openLogFolder(): Promise<void> {
  try {
    await api.showLog();
  } catch (err) {
    failed.value = api.toApiError(err);
  }
}

/** The four sections of the grid, in the board's order. */
export function sections(d: Diagnostics, now: number): AboutSection[] {
  return [
    { title: t("about.app"), rows: appRows(d.app, now) },
    { title: t("about.worker"), rows: workerRows(d.worker) },
    { title: t("about.data"), rows: dataRows(d.data) },
    { title: t("about.library"), rows: libraryRows(d.library) },
  ];
}

function appRows(a: AboutApp, now: number): AboutRow[] {
  const unknown = t("about.unknown");
  return [
    row(
      t("about.app.version"),
      a.builtMs ? t("about.app.versionBuilt", { version: a.version, date: formatDate(a.builtMs) }) : a.version,
    ),
    row(t("about.app.format"), formatNumber(a.databaseFormat)),
    row(
      t("about.app.windows"),
      a.windows ? t("about.app.windowsBuild", { release: a.windows, build: String(a.windowsBuild) }) : unknown,
    ),
    row(t("about.app.webView"), a.webView || unknown),
    row(
      t("about.app.started"),
      t("about.app.running", { time: formatDateTime(a.startedMs), running: duration(now - a.startedMs) }),
      false,
    ),
  ];
}

/** A span of time in hours and minutes. */
export function duration(ms: number): string {
  const minutes = Math.max(0, Math.floor(ms / 60_000));
  const hours = Math.floor(minutes / 60);
  return hours > 0
    ? t("about.duration.hours", { hours, minutes: minutes % 60 })
    : t("about.duration.minutes", { minutes });
}

const workerTones: Readonly<Record<string, Tone>> = { ready: "ok", failed: "danger" };

function workerRows(w: AboutWorker): AboutRow[] {
  const formats = w.formats ?? [];
  const state = textFor(`queue.worker.state.${w.state}`) ?? w.state;
  return [
    row(t("about.worker.state"), state, false, workerTones[w.state] ?? "warn"),
    row(
      t("about.worker.version"),
      w.version ? t("about.worker.versionProtocol", { version: w.version, protocol: w.protocol }) : t("about.unknown"),
    ),
    row(t("about.worker.restarts"), formatNumber(w.restarts)),
    row(
      t("about.worker.decoders"),
      formats.length ? formatList(formats.map((f) => f.toUpperCase())) : t("about.unknown"),
    ),
    row(
      t("about.worker.lastStop"),
      w.stop ? (textFor(`queue.worker.stop.${w.stop}`) ?? w.stop) : t("about.none"),
      false,
    ),
  ];
}

function dataRows(d: AboutData): AboutRow[] {
  return [
    row(t("about.data.folder"), d.path),
    ...(d.files ?? []).map((f) =>
      row(
        textFor(`about.data.file.${f.name.replace(/\.db$/i, "")}`) ?? f.name,
        t("about.data.fileSize", { name: f.name, size: formatSize(f.bytes) }),
      ),
    ),
    row(t("about.data.free"), d.freeBytes >= 0 ? formatSize(d.freeBytes) : t("about.unknown")),
    row(
      t("about.data.copy"),
      d.copyMs ? t("about.data.copyWhen", { date: formatDate(d.copyMs) }) : t("about.data.noCopy"),
      false,
    ),
  ];
}

function libraryRows(l: AboutLibrary): AboutRow[] {
  return [
    row(t("about.library.folders"), foldersText(l), false),
    row(t("about.library.files"), formatNumber(l.files)),
    row(t("about.library.missing"), formatNumber(l.missing)),
    row(t("about.library.waiting"), formatNumber(l.jobsWaiting)),
    row(t("about.library.failed"), formatNumber(l.jobsFailed), true, l.jobsFailed > 0 ? "danger" : undefined),
  ];
}

/** How many library folders there are, and how many can be read. */
function foldersText(l: AboutLibrary): string {
  if (l.folders === 0) return t("about.none");
  if (l.connected === l.folders) return t("about.library.allConnected", { count: l.folders });
  return t("about.library.someConnected", { count: l.folders, connected: l.connected });
}

/** The last part of a path: the file's or the folder's name. */
const nameOf = (path: string): string => path.split(/[\\/]/).filter(Boolean).pop() ?? path;

/** A recent problem in words: thumbnails by the file's name, scans by the folder's path. */
export function problemLine(p: Problem): ProblemLine {
  const kind = textFor(`about.kind.${p.kind}`) ?? p.kind;
  const name = p.kind === "thumbnail" ? nameOf(p.subject) : p.subject;
  const text =
    textFor(`about.problem.${p.kind}.${p.code}`, { name }) ?? t("about.problem.other", { name, code: p.code });
  return [formatDateTime(p.atMs), kind, text];
}

/** The page as text, section by section, for a bug report. */
export function detailsText(d: Diagnostics, now: number): string {
  const lines = [t("settings.section.about")];
  for (const s of sections(d, now)) {
    lines.push("", s.title, ...s.rows.map((r) => t("about.copy.line", { label: r.label, value: r.value })));
  }
  const problems = d.problems ?? [];
  lines.push("", t("about.problems"));
  if (problems.length === 0) lines.push(t("about.problems.none"));
  for (const p of problems) {
    const [when, kind, text] = problemLine(p);
    lines.push(t("about.copy.problem", { when, kind, text }));
  }
  return lines.join("\n") + "\n";
}
