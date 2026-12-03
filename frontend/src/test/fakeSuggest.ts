// "Suggest tags" and the description model's checks in the fake API (ADR
// 0036; boards 91 to 93): the plans a test sets, the runs it records, the
// whole-library switch, the reading of a new name, and suggest.progress
// sent as the Go side does.

import { vi } from "vitest";
import type { CheckProgress, NameRead, SuggestLibrary, SuggestPlan, SuggestRun } from "../api";

/** What the fake answers, set by a test. */
export interface SuggestData {
  /** What Plan answers for any files. */
  plan: SuggestPlan;
  /** What PlanForTag answers, or the reason it refuses with. */
  tagPlan: SuggestPlan | string;
  /** How far the checks are now. */
  progress: CheckProgress;
  /** The switch and the library's plan. */
  library: SuggestLibrary;
  /** What the description model read each new name as, by its key. */
  read: Map<string, NameRead>;
}

const plan = (): SuggestPlan => ({
  files: 0,
  checks: 0,
  seconds: 0,
  ask: false,
  model: false,
  reason: "no_description_model",
});
const idle = (): CheckProgress => ({ state: "idle", reason: "", done: 0, total: 0, failed: 0, seconds: 0 });

const empty = (): SuggestData => ({
  plan: plan(),
  tagPlan: "no_description_model",
  progress: idle(),
  library: { on: false, checks: 0, seconds: 0, reason: "no_description_model" },
  read: new Map(),
});

/** The checks of the fake. */
export function fakeSuggest(reject: (reason: string) => Error) {
  const data: SuggestData = empty();
  const listeners = new Set<(rev: number, p: CheckProgress) => void>();
  let rev = 0;
  const send = (p: Partial<CheckProgress>): void => {
    data.progress = { ...data.progress, ...p };
    rev++;
    listeners.forEach((fn) => fn(rev, data.progress));
  };
  const spies = {
    planSuggest: vi.fn(async (files: readonly number[]): Promise<SuggestPlan> => {
      await Promise.resolve();
      return { ...data.plan, files: Math.min(data.plan.files || files.length, files.length) };
    }),
    runSuggest: vi.fn(async (files: readonly number[]): Promise<SuggestRun> => {
      await Promise.resolve();
      return { scored: files.length, queued: data.plan.checks };
    }),
    planForTag: vi.fn(async (_tag: number): Promise<SuggestPlan> => {
      await Promise.resolve();
      if (typeof data.tagPlan === "string") throw reject(data.tagPlan);
      return data.tagPlan;
    }),
    runForTag: vi.fn(async (_tag: number): Promise<SuggestRun> => {
      await Promise.resolve();
      const files = typeof data.tagPlan === "string" ? 0 : data.tagPlan.files;
      return { scored: files, queued: files };
    }),
    checkStatus: vi.fn(async (): Promise<CheckProgress> => {
      await Promise.resolve();
      return { ...data.progress };
    }),
    libraryPlan: vi.fn(async (): Promise<SuggestLibrary> => {
      await Promise.resolve();
      return { ...data.library };
    }),
    setLibraryChecks: vi.fn(async (on: boolean): Promise<void> => {
      await Promise.resolve();
      data.library = { ...data.library, on };
    }),
    onCheckProgress: vi.fn((fn: (rev: number, p: CheckProgress) => void): (() => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
    nameRead: vi.fn(async (key: string): Promise<NameRead> => {
      await Promise.resolve();
      return data.read.get(key) ?? { model: "", tag: 0, files: 0 };
    }),
  };
  return {
    spies,
    data,
    send,
    reset: () => {
      Object.assign(data, empty());
      listeners.clear();
      rev = 0;
    },
  };
}

/** The constants of api/suggest.ts. */
export const suggestConstants = {
  SUGGEST_ASK_OVER: 20,
  REASON_NO_DESCRIBED_TAG: "no_described_tag",
};
