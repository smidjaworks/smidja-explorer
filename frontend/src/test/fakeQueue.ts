// The fake of board 61's calls: the owner's pause of one kind, "Resume now"
// with or without the override of the battery and a full-screen program,
// "Run now" past them, and
// the limits of Settings › Background work, checked against their bounds as
// the Go side does.

import { vi } from "vitest";
import type { BackgroundLimits, BackgroundState, LimitsState } from "../api";

/** The kinds with a pause of their own, as Go lists them. */
export const PAUSABLE_KINDS: readonly string[] = [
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
  "copy",
  "compare",
];

const DEFAULTS: BackgroundLimits = {
  quietSeconds: 120,
  gpuHoldPct: 15,
  gpuHoldEncPct: 10,
  gpuQuietPct: 5,
  gpuWindowSeconds: 10,
  runNowMinutes: 120,
  modelHeadroomMb: 1024,
};
const MIN: BackgroundLimits = {
  quietSeconds: 10,
  gpuHoldPct: 1,
  gpuHoldEncPct: 1,
  gpuQuietPct: 0,
  gpuWindowSeconds: 4,
  runNowMinutes: 5,
  modelHeadroomMb: 0,
};
const MAX: BackgroundLimits = {
  quietSeconds: 1800,
  gpuHoldPct: 100,
  gpuHoldEncPct: 100,
  gpuQuietPct: 100,
  gpuWindowSeconds: 120,
  runNowMinutes: 1440,
  modelHeadroomMb: 16384,
};

/** The limits as the fake stores them. */
export interface LimitsData {
  values: BackgroundLimits;
}

type Reject = (code: string, reason: string, values?: Record<string, string>) => Error;
type Patch = (patch: Partial<BackgroundState>) => void;

const MINUTE = 60_000;

/** The first limit out of its bounds, or null. */
function outOfRange(l: BackgroundLimits): keyof BackgroundLimits | null {
  const keys = Object.keys(DEFAULTS).filter((k): k is keyof BackgroundLimits => k in l);
  return keys.find((k) => l[k] < MIN[k] || l[k] > MAX[k]) ?? null;
}

/** The calls of board 61, each a spy. `pauseModels` keeps the models' pause as the mode in the settings, as Go does, and gives the mode then in force. */
export function fakeQueue(reject: Reject, patch: Patch, pauseModels: (on: boolean) => string) {
  const data: LimitsData = { values: { ...DEFAULTS } };
  let kinds: string[] = [];
  const check = (kind: string): void => {
    if (kind !== "" && !PAUSABLE_KINDS.includes(kind)) throw reject("invalid", "kind_not_pausable", { kind });
  };
  /** The kinds paused from now on, as background.state says them; the models' ("describe") with the mode it changed. */
  const pausing = (next: string[]): Partial<BackgroundState> => {
    const [was, is] = [kinds, next].map((l) => l.includes("describe"));
    kinds = next;
    return is === was ? { pausedKinds: kinds } : { pausedKinds: kinds, mode: pauseModels(is === true) };
  };
  const spies = {
    pauseKind: vi.fn(async (kind: string): Promise<void> => {
      check(kind);
      patch(pausing([...new Set([...kinds, kind])].sort()));
    }),
    resumeKind: vi.fn(async (kind: string): Promise<void> => {
      check(kind);
      patch(pausing(kinds.filter((k) => k !== kind)));
    }),
    /** Ends the kind's pause, nothing more; with overrideHolds all work runs past the holds until the limit. */
    resumeNow: vi.fn(async (kind: string, overrideHolds: boolean): Promise<void> => {
      check(kind);
      const now = pausing(kind === "" ? [] : kinds.filter((k) => k !== kind));
      const untilMs = Date.now() + data.values.runNowMinutes * MINUTE;
      patch(overrideHolds ? { ...now, overrideHolds, untilMs } : now);
    }),
    /** "Run now" with all work past the holds until the limit. */
    runNowPastHolds: vi.fn(async (): Promise<void> => {
      const untilMs = Date.now() + data.values.runNowMinutes * MINUTE;
      patch({ override: "run_now", overrideHolds: true, untilMs });
    }),
    backgroundLimits: vi.fn(async (): Promise<LimitsState> => ({
      values: { ...data.values },
      defaults: DEFAULTS,
      min: MIN,
      max: MAX,
    })),
    setBackgroundLimits: vi.fn(async (l: BackgroundLimits): Promise<void> => {
      const bad = outOfRange(l);
      if (bad) throw reject("invalid", "limit_out_of_range", { limit: bad, min: `${MIN[bad]}`, max: `${MAX[bad]}` });
      data.values = { ...l };
    }),
    resetBackgroundLimits: vi.fn(async (): Promise<BackgroundLimits> => {
      data.values = { ...DEFAULTS };
      return { ...DEFAULTS };
    }),
  };
  const reset = (): void => {
    data.values = { ...DEFAULTS };
    kinds = [];
  };
  return { spies, data, reset };
}
