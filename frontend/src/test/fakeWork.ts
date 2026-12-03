// The files in hand and the files processed in the fake API (board 95):
// the calls are spies over the lanes and rows a test sets; work.now is
// sent by the test, as Go would, only while watched.

import { vi } from "vitest";
import type { Lane, WorkAgain, WorkDone, WorkNow, WorkPage, WorkQuery } from "../api";

/** What the fake answers, set by a test. */
export interface WorkData {
  lanes: Lane[];
  /** Every row the lanes keep, in the order they ended. */
  rows: WorkDone[];
  watched: boolean;
}

const fresh = (): WorkData => ({ lanes: [], rows: [], watched: false });

/** A lane as a test gives it: its key and what it says; the rest empty. */
export const laneOf = (l: Pick<Lane, "key"> & Partial<Lane>): Lane => ({
  role: "",
  model: "",
  where: "worker",
  doing: "",
  batch: 0,
  asked: { code: "", path: "", count: 0, model: "" },
  files: [],
  last: { file: 0, name: "", dir: 0, dirPath: "", sentMs: 0, endMs: 0 },
  lost: [],
  perSecond: 0,
  ...l,
});

/** A row as a test gives it: its file and work; done, at once. */
export const workRowOf = (r: Pick<WorkDone, "id" | "file" | "kind"> & Partial<WorkDone>): WorkDone => ({
  name: `file${r.file}.jpg`,
  dir: 5,
  dirPath: "C:\\Users\\me\\Pictures\\Art",
  lane: "",
  role: "",
  model: "",
  sentMs: 1_764_510_000_000,
  endMs: 1_764_510_001_000,
  tookMs: 1000,
  batch: 0,
  result: "done",
  code: "",
  count: 0,
  of: 0,
  ...r,
});

/** Whether a row is of the query's kind, as Go chooses them. */
function ofKind(r: WorkDone, q: WorkQuery): boolean {
  if (q.kind === "thumbnail") return r.kind === "thumbnail";
  if (r.kind === "thumbnail") return false;
  return q.kind === "" || (r.kind === q.kind && (q.role === "" || r.role === q.role));
}

/** The page of a query, as Go answers it. */
function pageOf(rows: readonly WorkDone[], q: WorkQuery, offset: number, limit: number): WorkPage {
  const mine = rows.filter((r) => ofKind(r, q));
  const shown = mine.filter((r) => !q.failedOnly || r.result === "failed");
  const by = (r: WorkDone): number => (q.sort === "took" ? r.tookMs : r.endMs);
  shown.sort((a, b) => (q.ascending ? 1 : -1) * (by(a) - by(b) || a.id - b.id));
  return {
    rows: shown.slice(offset, offset + limit),
    total: shown.length,
    files: mine.length,
    failed: mine.filter((r) => r.result === "failed").length,
    sinceMs: Math.min(...mine.map((r) => r.sentMs)),
  };
}

/** The calls of board 95, each a spy, and the event a test sends. */
export function fakeWork() {
  const data = fresh();
  const listeners = new Set<(now: WorkNow) => void>();
  let rev = 0;
  const spies = {
    workNow: vi.fn(async (): Promise<WorkNow> => ({ rev, lanes: data.lanes, ended: 0 })),
    workDone: vi.fn(async (q: WorkQuery, offset: number, limit: number): Promise<WorkPage> =>
      pageOf(data.rows, q, offset, limit),
    ),
    watchWork: vi.fn(async (on: boolean): Promise<void> => {
      data.watched = on;
    }),
    tryWorkAgain: vi.fn(async (_file: number, _kind: string, _model: string): Promise<void> => undefined),
    retryWork: vi.fn(async (_files: readonly WorkAgain[]): Promise<void> => undefined),
    onWorkNow: vi.fn((fn: (now: WorkNow) => void): (() => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
  };
  /** Sends work.now with the lanes, and the rows ended since the last, while watched. */
  const sendWork = (lanes: Lane[], ended: WorkDone[] = []): void => {
    data.lanes = lanes;
    data.rows.push(...ended);
    if (data.watched) listeners.forEach((fn) => fn({ rev: ++rev, lanes, ended: ended.length }));
  };
  const reset = (): void => {
    Object.assign(data, fresh());
    listeners.clear();
    rev = 0;
  };
  return { spies, data, sendWork, reset };
}
