// The UI's calls to Go: the file log (board 56, ADR 0050 §4, §5).
// Only the files of this folder talk to Go (ADR 0019).

import { FilelogReading as FileLogReadingEvent, FilelogState as FileLogEvent } from "../../bindings/events";
import type {
  FileLogEntry,
  FileLogInfo,
  FileLogPage,
  FileLogQuery,
  FileLogReading,
  FileLogState,
  FileLogSummary,
} from "../../bindings/reflib/internal/api/models";
import * as FileLogService from "../../bindings/reflib/internal/app/feature/undo/filelogservice";
import { on } from "./internal";

export type { FileLogEntry, FileLogInfo, FileLogPage, FileLogQuery, FileLogReading, FileLogState, FileLogSummary };
/** How much of the reading of files the file log writes down: the setting fileLog. */
export type FileLogLevel = "off" | "counted" | "every";
export const FILE_LOG_LEVELS: readonly FileLogLevel[] = ["off", "counted", "every"];
/** The kinds of an entry of the file log: a change, a read, or a change made outside the app that it saw. */
export const FILE_LOG_CHANGE = "change";
export const FILE_LOG_READ = "read";
export const FILE_LOG_OUTSIDE = "outside";

/** Where the file log is, how large, and how many older files it has. */
export const fileLogInfo = (): Promise<FileLogInfo> => FileLogService.Info();
/** Shows files.jsonl in Explorer, selected; the logs folder before the first line. */
export const revealFileLog = (): Promise<void> => FileLogService.Reveal();
/** A page of the file log's entries the query picks, newest first. */
export const fileLogEntries = (q: FileLogQuery): Promise<FileLogPage> =>
  FileLogService.Entries(q).then((p) => ({
    ...p,
    entries: (p.entries ?? []).map((e) => ({ ...e, paths: e.paths ?? [], counts: e.counts ?? {} })),
  }));
/**
 * The counts per op and per result of the local days from the one that holds
 * from to the one that holds to, both included (Unix ms; the same day twice
 * for one day, 0 for an open end).
 */
export const fileLogSummary = (from: number, to: number): Promise<FileLogSummary> =>
  FileLogService.Summary(from, to).then((s) => ({
    ...s,
    ops: s.ops ?? {},
    results: s.results ?? {},
    outside: s.outside ?? {},
  }));
/** Calls back when the file log can no longer be written, and when it can again. */
export const onFileLog = (fn: (state: FileLogState) => void): (() => void) => on(FileLogEvent, fn);
/** Shows the file of an entry in Explorer: where it is now, or the folder it was in (board 62). */
export const revealFileLogEntry = (seq: number): Promise<void> => FileLogService.RevealEntry(seq);
/** The library's file at the path of an entry, for Show in the browser (board 155); 0 when there is none on disk. */
export const fileLogEntryFile = (seq: number): Promise<number> => FileLogService.FileOf(seq);
/** Calls back after each log file a read of the file log has read. */
export const onFileLogReading = (fn: (reading: FileLogReading) => void): (() => void) => on(FileLogReadingEvent, fn);
