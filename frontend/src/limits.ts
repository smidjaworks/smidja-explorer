// Settings › Background work › Limits (board 61, ADR 0021): the seven
// numbers the governor steps aside by, each with its default and bounds.
// Go checks each value; one out of its bounds is not stored, and its field
// says the range. "Back to the defaults" resets all seven without asking.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as problem from "./problem";

/** A limit by its JSON name. */
export type LimitKey = keyof api.BackgroundLimits;

/** The groups of limits, in the order the board draws them. */
export type LimitGroupId = "quiet" | "gpu" | "runNow" | "models";

/** A group of limits under its level 3 heading. */
export interface LimitGroup {
  id: LimitGroupId;
  keys: readonly LimitKey[];
}

export const LIMIT_GROUPS: readonly LimitGroup[] = [
  { id: "quiet", keys: ["quietSeconds", "gpuQuietPct"] },
  { id: "gpu", keys: ["gpuHoldPct", "gpuHoldEncPct", "gpuWindowSeconds"] },
  { id: "runNow", keys: ["runNowMinutes"] },
  { id: "models", keys: ["modelHeadroomMb"] },
];

/** The limits as stored, with their defaults and bounds; null until read. */
export const limits = signal<api.LimitsState | null>(null);

/** How many times the limits went back to the defaults: a field shows its stored value again after each, whatever was typed. */
export const resets = signal(0);

/** Why a field's value was not stored: not a whole number, or out of its bounds. */
export type Problem = "number" | "range";

/** The fields whose last value was not stored, and why. */
export const problems = signal<Readonly<Partial<Record<LimitKey, Problem>>>>({});

/** Reads the limits. A failed read leaves them as they were. */
export async function load(): Promise<void> {
  try {
    limits.value = await api.backgroundLimits();
  } catch (err: unknown) {
    problem.complain(err);
  }
}

/** A whole number typed, with spaces and group commas allowed; null for anything else. */
export function parse(text: string): number | null {
  const clean = text.replace(/[\s,]/g, "");
  return /^\d{1,9}$/.test(clean) ? Number(clean) : null;
}

/** Marks or clears a field's problem. */
function mark(key: LimitKey, problem: Problem | null): void {
  const { [key]: _was, ...others } = problems.value;
  problems.value = problem ? { ...others, [key]: problem } : others;
}

/**
 * Stores one limit from what was typed: Go checks it against its bounds and
 * refuses it out of them, and the field says the range. The same value
 * changes nothing. Resolves to whether it was stored.
 */
export async function set(key: LimitKey, text: string): Promise<boolean> {
  const now = limits.value;
  if (!now) return false;
  const value = parse(text);
  if (value === null) {
    mark(key, "number");
    return false;
  }
  mark(key, null);
  if (value === now.values[key]) return false;
  const values = { ...now.values, [key]: value };
  try {
    await api.setBackgroundLimits(values);
  } catch (err: unknown) {
    const e = api.toApiError(err);
    if (e.reason === api.REASON_LIMIT_OUT_OF_RANGE) mark(key, "range");
    else problem.complain(err);
    return false;
  }
  limits.value = { ...now, values };
  return true;
}

/** "Back to the defaults": all seven at once, no question asked; the fields' problems go. */
export async function reset(): Promise<void> {
  const now = limits.value;
  try {
    const values = await api.resetBackgroundLimits();
    if (now) limits.value = { ...now, values };
    problems.value = {};
    resets.value += 1;
  } catch (err: unknown) {
    problem.complain(err);
  }
}

/** Whether a limit is not its default. */
export const changed = (key: LimitKey): boolean => {
  const now = limits.value;
  return now !== null && now.values[key] !== now.defaults[key];
};

/** The run-now limit in minutes: how long "Run now" and "Resume now" last. */
export const runNowMinutes = (): number => limits.value?.values.runNowMinutes ?? api.RUN_NOW_MINUTES;
