// The UI's calls to Go: the Queue's lines (board 6): every kind of background work, the passes that ended.
// Only the files of this folder talk to Go (ADR 0019).

import { JobsActivity as JobsActivityEvent } from "../../bindings/events";
import type { Activity, JobFailure, JobNow, RetryFile } from "../../bindings/reflib/internal/api/models";
import * as JobService from "../../bindings/reflib/internal/app/jobservice";
import { on } from "./internal";

export type { Activity, JobNow, RetryFile };

/** The kinds of background work, one line each (api.JobScan, ...). */
export type LineKind =
  | "scan"
  | "thumbnail"
  | "sources"
  | "hash"
  | "palette"
  | "layout"
  | "describe"
  | "match"
  | "resolve"
  | "classify"
  | "caption_match"
  | "merge"
  | "census"
  | "lookalike"
  | "description_groups"
  | "sequences"
  | "search"
  | "cleanup"
  | "copy"
  | "check"
  | "prune"
  | "export"
  | "import"
  | "metadata"
  | "download"
  | "update"
  | "transfer"
  | "compare"
  | "extension"
  | "extension_find"
  | "extension_preview"
  | "pull";
export const LINE_KINDS: readonly LineKind[] = [
  "scan",
  "thumbnail",
  "sources",
  "hash",
  "palette",
  "layout",
  "describe",
  "match",
  "resolve",
  "classify",
  "caption_match",
  "merge",
  "census",
  "lookalike",
  "description_groups",
  "sequences",
  "search",
  "cleanup",
  "copy",
  "check",
  "prune",
  "export",
  "import",
  "metadata",
  "download",
  "update",
  "transfer",
  "compare",
  "extension",
  "extension_find",
  "extension_preview",
  "pull",
];
/** A line's state (api.JobWorking, ...). */
export type LineState = "working" | "waiting" | "held" | "paused" | "idle";
export const LINE_STATES: readonly LineState[] = ["working", "waiting", "held", "paused", "idle"];
/** What a line waits for besides another line (api.JobWait*), and the check that passed (api.JobCheckPassed). */
export const JOB_WAITS_FOR = "waits:";
export const JOB_WAIT_MORE_TAGS = "more_tags";
export const JOB_WAIT_QUIET = "quiet";
export const JOB_WAIT_SCHEDULE = "schedule";
export const JOB_WAIT_WATCHING = "watching";
export const JOB_CHECK_PASSED = "passed";
/** An idle Tag checks line has checked only what was asked: the whole-library switch is off (board 93, Q7). */
export const JOB_NOT_ASKED = "not_asked";
/** An idle model's line for a role no model holds (board 94, rule 4). */
export const JOB_NOT_IN_USE = "not_in_use";
/** An idle upkeep line that is off in Settings: the copies of the library (board 122). */
export const JOB_OFF = "off";
/** A working line that waits on the owner's answer: a copy or move asking about a name taken (board 137). */
export const JOB_ASKING = "asking";
/** An idle face model's line waits for a tag with Recognise by face on; the recogniser's line waits for the faces to be found (board 146). */
export const JOB_WAIT_FACE_TAG = "face_tag";
export const JOB_WAIT_FACES = "faces";
/** The results of a pass. */
export type ActivityResult = "done" | "stopped" | "failed";
/** How many passes Recent activity keeps. */
export const ACTIVITY_KEPT = 20;
/** The failures of every kind. */
export const ALL_KINDS = "all";

/** The files a job of the kind could not be done for, the latest first: "" the thumbnails, "all" every kind, "describe:<model>" one model, "match:<model>" and "resolve:<model>" the description model's tag checks and new names. */
export const failuresOf = (kind: string, limit: number): Promise<JobFailure[]> =>
  JobService.Failures(kind, limit).then((f) => f ?? []);
/** Puts every failed job of the kind back in the queue. */
export const retryFailedOf = (kind: string): Promise<void> => JobService.RetryFailed(kind);
/** The reasons a job fails the same way however often it is tried (Go's api.PermanentFailures): the Queue offers to set them aside. */
export const PERMANENT_FAILURES: readonly string[] = ["decode_failed", "unsupported", "no_preview"];
/** "Don't try these again": the failed jobs of the kind with a permanent reason leave the failures and the pill's count; says how many. */
export const setAsideFailed = (kind: string): Promise<number> => JobService.SetAside(kind);
/** How many failed jobs of every kind are set aside. */
export const setAsideCount = (): Promise<number> => JobService.SetAsideCount();
/** Puts every job set aside back in the queue; says how many. */
export const retrySetAside = (): Promise<number> => JobService.RetrySetAside();
/** Puts the failed jobs of the files picked first in their lines, their tries from none (board 108). */
export const retryFiles = (files: readonly RetryFile[]): Promise<void> => JobService.RetryFiles([...files]);
/** The passes that ended in this run, newest first. */
export const activity = (limit: number = ACTIVITY_KEPT): Promise<Activity[]> =>
  JobService.Activity(limit).then((a) => a ?? []);
/** Calls back with each pass as it ends (jobs.activity). Returns the function that stops it. */
export const onJobsActivity = (fn: (a: Activity) => void): (() => void) => on(JobsActivityEvent, fn);
