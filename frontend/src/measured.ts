// The card "Measured on this computer" of About and diagnostics (board 218,
// ADR 0075): what Go measured since the app started, turned into the rows
// of its four tables and the lines "Copy details" adds. Read with the
// diagnostics when the page opens and on Refresh; the page never polls.
// Nothing here is sent anywhere.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { Metrics, MetricRow, RuntimeFigure } from "./api";
import { failure } from "./apiError";
import { formatDuration, formatNumber, formatSize, formatTime, t, textFor } from "./i18n";
import { stepText } from "./views/linesText";

/** What Go measured; null until it is read. */
export const measured = signal<Metrics | null>(null);
const reading = failure();
/** Why Refresh could not read the figures; null once it did. */
export const failed = reading.error;
/** Lets the failure go. */
export const dismiss = reading.dismiss;

/** Reads the figures again (Refresh). */
export async function refresh(): Promise<void> {
  await reading.read(measured, api.metrics);
}

/** Takes the figures the diagnostics carried, read with the page. */
export function take(m: Metrics | null): void {
  measured.value = m;
}

/** One row of the worker's or the databases' table. */
export interface CallLine {
  key: string;
  name: string;
  /** How many, for a plural form. */
  n: number;
  count: string;
  p50: string;
  /** The 95th, with the limit in words when past it. */
  p95: string;
  /** Queries past the slow limit; the databases' only. */
  slow?: string;
  /** Past the slow limit: the row takes the warn tone. */
  over: boolean;
  series: readonly number[];
  /** The line's range in words, its tooltip and its name. */
  seriesLabel: string;
}

/** One row of the background work's table. */
export interface JobRowLine {
  key: string;
  name: string;
  passes: string;
  files: string;
  last: string;
}

/** One row of the runtime's table. */
export interface FigureLine {
  key: string;
  name: string;
  now: string;
  most: string;
  series: readonly number[];
  seriesLabel: string;
}

/** Nothing measured yet: no call, query, pass or thumbnail. */
export function isEmpty(m: Metrics): boolean {
  return !(m.worker?.length || m.stores?.length || m.jobs?.length || m.thumbs.count);
}

/** A time in words: tenths under a millisecond, whole milliseconds, tenths of a second, then minutes. */
export function timeText(ms: number): string {
  if (ms < 1) return t("measured.ms", { value: formatNumber(Math.round(ms * 10) / 10) });
  if (ms < 1000) return t("measured.ms", { value: formatNumber(Math.round(ms)) });
  if (ms < 60_000) return t("measured.s", { value: formatNumber(Math.round(ms / 100) / 10) });
  return formatDuration(ms);
}

/** The worker's method in words; the protocol's code when the catalogue has none. */
export const workerName = (code: string): string => textFor(`measured.worker.${code}`) ?? code;

/** The database in words, its file's name in brackets. */
export const storeName = (code: string): string =>
  textFor(`measured.store.${code}`) ?? t("measured.store.other", { name: code });

/** The range of a line in words: least to most of its steps, since the start. */
function lineLabel(name: string, series: readonly number[], m: Metrics, show: (n: number) => string): string {
  if (series.length === 0) return t("measured.notYet");
  const values = { name, from: show(Math.min(...series)), to: show(Math.max(...series)) };
  return t("measured.line", { ...values, time: formatTime(m.sinceMs) });
}

/** A row of calls or queries: past the slow limit its 95th says so in words. */
function callLine(r: MetricRow, name: string, m: Metrics): CallLine {
  const over = r.p95Ms > m.slowMs;
  const p95 = over ? t("measured.over", { time: timeText(r.p95Ms), limit: timeText(m.slowMs) }) : timeText(r.p95Ms);
  return {
    key: r.name,
    name,
    n: r.count,
    count: formatNumber(r.count),
    p50: timeText(r.p50Ms),
    p95,
    over,
    series: r.series ?? [],
    seriesLabel: lineLabel(name, r.series ?? [], m, timeText),
  };
}

/** The worker's table: a row a kind of call, most made first. */
export function workerLines(m: Metrics): CallLine[] {
  return (m.worker ?? []).map((r) => callLine(r, workerName(r.name), m));
}

/** The databases' table: a row a file, its line the queries of each five minutes. */
export function storeLines(m: Metrics): CallLine[] {
  return (m.stores ?? []).map((r) => {
    const name = storeName(r.name);
    const series = r.series ?? [];
    const seriesLabel =
      series.length === 0
        ? t("measured.notYet")
        : t("measured.bars", {
            name,
            from: formatNumber(Math.min(...series)),
            to: formatNumber(Math.max(...series)),
          });
    return { ...callLine(r, name, m), slow: formatNumber(r.slow), seriesLabel };
  });
}

/** The background work's table: a row a kind of job, then the thumbnails served. */
export function jobLines(m: Metrics): JobRowLine[] {
  const rows = (m.jobs ?? []).map((r) => ({
    key: r.name,
    name: stepText(r.name),
    passes: formatNumber(r.count),
    files: formatNumber(r.files),
    last: timeText(r.lastMs),
  }));
  if (m.thumbs.count > 0) {
    rows.push({
      key: "thumbs-served",
      name: t("measured.thumbsServed"),
      passes: t("measured.dash"),
      files: formatNumber(m.thumbs.count),
      last: t("measured.mostTake", { time: timeText(m.thumbs.p50Ms) }),
    });
  }
  return rows;
}

/** A runtime figure in words: memory as a size, the pause as a time, the rest as a number. */
function figureText(f: RuntimeFigure, value: number): string {
  if (f.name === "heap_bytes" || f.name === "total_bytes") return formatSize(value);
  if (f.name === "gc_pause_ms") return timeText(value);
  return formatNumber(Math.round(value * 10) / 10);
}

/** The runtime's table: memory, the clean-ups and the goroutines, now and the most today. */
export function figureLines(m: Metrics): FigureLine[] {
  return (m.runtime ?? []).map((f) => {
    const name = textFor(`measured.figure.${f.name}`) ?? f.name;
    const series = f.series ?? [];
    return {
      key: f.name,
      name,
      now: figureText(f, f.now),
      most: figureText(f, f.most),
      series,
      seriesLabel: lineLabel(name, series, m, (n) => figureText(f, n)),
    };
  });
}

/** The figures as lines of text for Copy details: since the start, without the lines. */
export function measuredText(m: Metrics): string[] {
  const out = [t("measured.copy.head", { since: formatTime(m.sinceMs), read: formatTime(m.readMs) })];
  if (isEmpty(m)) return [...out, t("measured.empty.title")];
  for (const r of workerLines(m)) {
    out.push(t("measured.copy.call", { name: r.name, count: r.n, p50: r.p50, p95: r.p95 }));
  }
  for (const r of storeLines(m)) {
    out.push(t("measured.copy.query", { name: r.name, count: r.n, p50: r.p50, p95: r.p95, slow: r.slow ?? "" }));
  }
  for (const r of jobLines(m)) {
    out.push(t("measured.copy.job", { name: r.name, passes: r.passes, files: r.files, last: r.last }));
  }
  for (const r of figureLines(m)) out.push(t("measured.copy.figure", { name: r.name, now: r.now, most: r.most }));
  return out;
}
