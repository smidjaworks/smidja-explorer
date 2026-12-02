// The UI's calls to Go: the Queue's lines (board 6): every kind of background work, the passes that ended.
// Only the files of this folder talk to Go (ADR 0019).

import { JobsActivity as JobsActivityEvent } from "../../bindings/events";
import type { Activity, JobFailure, JobNow } from "../../bindings/reflib/internal/api/models";
import * as JobService from "../../bindings/reflib/internal/app/jobservice";
import { on } from "./internal";

export type { Activity, JobNow };

/** The kinds of background work, one line each (api.JobScan, ...). */
export type LineKind =
  | "scan"
  | "thumbnail"
  | "sources"
  | "hash"
  | "describe"
  | "classify"
  | "merge"
  | "census"
  | "lookalike"
  | "search"
  | "cleanup"
  | "check"
  | "prune"
  | "export"
  | "import"
  | "download"
  | "transfer"
  | "compare";
export const LINE_KINDS: readonly LineKind[] = [
  "scan",
  "thumbnail",
  "sources",
  "hash",
  "describe",
  "classify",
  "merge",
  "census",
  "lookalike",
  "search",
  "cleanup",
  "check",
  "prune",
  "export",
  "import",
  "download",
  "transfer",
  "compare",
];
/** A line's state (api.JobWorking, ...). */
export type LineState = "working" | "waiting" | "held" | "paused" | "idle";
export const LINE_STATES: readonly LineState[] = ["working", "waiting", "held", "paused", "idle"];
/** The results of a pass. */
export type ActivityResult = "done" | "stopped" | "failed";
/** How many passes Recent activity keeps. */
export const ACTIVITY_KEPT = 20;
/** The failures of every kind. */
export const ALL_KINDS = "all";

/** The files a job of the kind could not be done for, the latest first: "" the thumbnails, "all" every kind, "describe:<model>" one model. */
export const failuresOf = (kind: string, limit: number): Promise<JobFailure[]> =>
  JobService.Failures(kind, limit).then((f) => f ?? []);
/** Puts every failed job of the kind back in the queue. */
export const retryFailedOf = (kind: string): Promise<void> => JobService.RetryFailed(kind);
/** The passes that ended in this run, newest first. */
export const activity = (limit: number = ACTIVITY_KEPT): Promise<Activity[]> =>
  JobService.Activity(limit).then((a) => a ?? []);
/** Calls back with each pass as it ends (jobs.activity). Returns the function that stops it. */
export const onJobsActivity = (fn: (a: Activity) => void): (() => void) => on(JobsActivityEvent, fn);
