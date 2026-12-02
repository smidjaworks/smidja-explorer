// The comparison of the taggers in the fake API (board 47): its state and
// its last report, kept in memory as a test sets them; compare.progress is
// sent by the test.

import { vi } from "vitest";
import type { ComparisonProgress, TaggerComparison } from "../api";

/** What the fake answers, set by a test. */
export interface CompareData {
  state: ComparisonProgress;
  report: TaggerComparison;
  /** The reason CompareTaggers is refused with; empty starts it. */
  refuse: string;
}

/** No report: atMs is 0. */
export const noReport = (): TaggerComparison => ({
  atMs: 0,
  active: { id: "", name: "" },
  candidate: { id: "", name: "" },
  files: 0,
  skipped: 0,
  seed: 0,
  kinds: [],
  all: {
    kind: "",
    confirmed: 0,
    rejected: 0,
    unknown: 0,
    active: { right: 0, wrong: 0, given: true },
    candidate: { right: 0, wrong: 0, given: true },
  },
  groups: [],
});

/** The state of no run. */
export const idle = (): ComparisonProgress => ({
  rev: 0,
  state: "idle",
  reason: "",
  active: "",
  candidate: "",
  files: 0,
  reading: 0,
  activeRead: 0,
  candidateRead: 0,
});

const empty = (): CompareData => ({ state: idle(), report: noReport(), refuse: "" });

type Reject = (code: string, reason: string) => Error;

/** The comparison's calls, each a spy, over data a test sets. */
export function fakeCompare(act: () => Promise<void>, reject: Reject) {
  const data = empty();
  const listeners = new Set<(p: ComparisonProgress) => void>();
  const spies = {
    compareTaggers: vi.fn(async (candidate: string): Promise<void> => {
      await act();
      if (data.refuse) throw reject("invalid", data.refuse);
      data.state = { ...idle(), rev: data.state.rev + 1, state: "running", candidate, files: 2000 };
    }),
    cancelComparison: vi.fn(async (): Promise<void> => {
      await act();
      data.state = { ...idle(), rev: data.state.rev + 1 };
    }),
    comparisonState: vi.fn(async (): Promise<ComparisonProgress> => ({ ...data.state })),
    comparisonReport: vi.fn(async (): Promise<TaggerComparison> => structuredClone(data.report)),
    onComparisonProgress: vi.fn((fn: (p: ComparisonProgress) => void): (() => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
  };
  return {
    spies,
    data,
    reset: (): void => {
      Object.assign(data, empty());
      listeners.clear();
    },
    /** Sends compare.progress, keeping it as the state. */
    send: (p: ComparisonProgress): void => {
      data.state = p;
      listeners.forEach((fn) => fn(p));
    },
  };
}
