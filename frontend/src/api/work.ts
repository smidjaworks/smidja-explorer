// The UI's calls to Go: the files in hand now and the files processed
// (board 95): one lane per process that reads files, and the last files
// each finished in this run.
// Only the files of this folder talk to Go (ADR 0019).

import { WorkNow as WorkNowEvent } from "../../bindings/events";
import type {
  Lane as LaneDTO,
  LaneFile,
  WorkDone,
  WorkNow as WorkNowDTO,
  WorkPage as WorkPageDTO,
  WorkAgain,
  WorkQuery,
} from "../../bindings/reflib/internal/api/models";
import * as WorkService from "../../bindings/reflib/internal/app/workservice";
import { on } from "./internal";

export type { LaneFile, WorkAgain, WorkDone, WorkQuery };

/** A lane as the screens get it: no list is null. */
export interface Lane extends Omit<LaneDTO, "files" | "lost"> {
  files: LaneFile[];
  lost: LaneFile[];
}

/** Every lane, and how many files ended since the last work.now. */
export interface WorkNow {
  rev: number;
  lanes: Lane[];
  ended: number;
}

/** A page of Processed files. */
export interface WorkPage extends Omit<WorkPageDTO, "rows"> {
  rows: WorkDone[];
}

/** The thumbnails' lane (api.LaneThumbnail); a model's lane is keyed by its ID. */
export const LANE_THUMBNAIL = "thumbnail";
/** How many files each lane keeps (api.WorkKept). */
export const WORK_KEPT = 200;
/** The query's kind for every model's work, the thumbnails apart (api.WorkAllModels). */
export const WORK_ALL_MODELS = "";
/** The orders of Processed files. */
export type WorkSort = "ended" | "took";
/** Where a lane's process runs. */
export type LaneWhere = "worker" | "server";

const laneOf = (l: LaneDTO): Lane => ({ ...l, files: l.files ?? [], lost: l.lost ?? [] });

const nowOf = (n: WorkNowDTO): WorkNow => ({ rev: n.rev, lanes: (n.lanes ?? []).map(laneOf), ended: n.ended });

/** Every lane with what it has in hand. */
export const workNow = (): Promise<WorkNow> => WorkService.Now().then(nowOf);
/** A page of the files the lanes finished in this run, as the query chooses and orders them. */
export const workDone = (q: WorkQuery, offset: number, limit: number): Promise<WorkPage> =>
  WorkService.Done(q, offset, limit).then((p) => ({ ...p, rows: p.rows ?? [] }));
/** Has work.now sent while on: the Queue is shown. */
export const watchWork = (on: boolean): Promise<void> => WorkService.Watch(on);
/** Puts a file's work of the kind back first in its model's line. */
export const tryWorkAgain = (file: number, kind: string, model: string): Promise<void> =>
  WorkService.TryAgain(file, kind, model);
/** Puts the work of every file picked back first in its line (board 108). */
export const retryWork = (files: readonly WorkAgain[]): Promise<void> => WorkService.Retry([...files]);
/** Calls back with every work.now. Returns the function that stops it. */
export const onWorkNow = (fn: (now: WorkNow) => void): (() => void) => on(WorkNowEvent, (n) => fn(nowOf(n)));
