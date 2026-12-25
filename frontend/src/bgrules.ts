// The graphics card's part of Settings › Background work (board 7, ADR 0047
// §12): whether other programs' use of the card holds the models, the
// program list, when the models work (automatic, set hours, only when the
// owner says) and the reading of the card, every 2 seconds while the
// section is shown. A change is stored at once, as every setting is.

import { signal } from "@preact/signals";
import * as api from "./api";
import { poll } from "./poll";
import { updateSettings } from "./settings";
import * as problem from "./problem";
import * as boot from "./boot";

/** The models' rules as the settings hold them. */
export interface Rules {
  gpu: boolean;
  mode: api.BackgroundMode;
  from: number;
  to: number;
  programs: readonly string[];
}

/** The hours until the owner sets others: 01:00 to 07:00. */
export const DEFAULT_HOURS = { from: 1, to: 7 } as const;

const modeOf = (code: string | undefined): api.BackgroundMode => api.BACKGROUND_MODES.find((m) => m === code) ?? "auto";

/** The stored rules; the defaults until the settings have been read. */
export function rules(): Rules {
  const set = boot.info.value?.settings;
  if (!set) return { gpu: true, mode: "auto", ...DEFAULT_HOURS, programs: [] };
  // Settings stored before phase 4 lack the fields: the defaults stand in.
  return {
    gpu: set.pauseGpu ?? true,
    mode: modeOf(set.backgroundMode),
    from: set.backgroundFrom ?? DEFAULT_HOURS.from,
    to: set.backgroundTo ?? DEFAULT_HOURS.to,
    programs: set.backgroundPrograms ?? [],
  };
}

/** Stores the rules changed, the others left as Go has them; the governor follows them at its next look. */
export async function setRules(change: Partial<Rules>): Promise<void> {
  await updateSettings({
    ...(change.gpu === undefined ? {} : { pauseGpu: change.gpu }),
    ...(change.mode === undefined ? {} : { backgroundMode: change.mode }),
    ...(change.from === undefined ? {} : { backgroundFrom: change.from }),
    ...(change.to === undefined ? {} : { backgroundTo: change.to }),
    ...(change.programs === undefined ? {} : { backgroundPrograms: [...change.programs] }),
  });
}

/** A program's name compared: lower case, without ".exe". */
const programKey = (name: string): string =>
  name
    .trim()
    .toLowerCase()
    .replace(/\.exe$/, "");

/** The list with a program added at its end, unless it is on it already, in any case, with or without ".exe". */
export function withProgram(list: readonly string[], name: string): string[] {
  const clean = name.trim();
  if (clean === "" || list.some((p) => programKey(p) === programKey(clean))) return [...list];
  return [...list, clean];
}

/** Adds a program to the list. */
export async function addProgram(name: string): Promise<void> {
  await updateSettings(() => {
    const now = rules().programs;
    const next = withProgram(now, name);
    return next.length === now.length ? {} : { backgroundPrograms: next };
  });
}

/** Takes a program off the list. */
export async function removeProgram(name: string): Promise<void> {
  await updateSettings(() => ({ backgroundPrograms: rules().programs.filter((p) => p !== name) }));
}

/** The programs running now that are not on the list, for "Add a program"; null until read. */
export const running = signal<readonly string[] | null>(null);

/** Reads the programs running now. */
export async function loadRunning(): Promise<void> {
  try {
    const all = await api.runningPrograms();
    const listed = new Set(rules().programs.map(programKey));
    running.value = all.filter((p) => !listed.has(programKey(p)));
  } catch (err) {
    running.value = [];
    problem.complain(err);
  }
}

// ---- the hours ----

/** An hour as a time of day in the owner's language: "01:00". */
export const hourMs = (hour: number): number => new Date(2000, 0, 1, hour).getTime();

/** What typing an hour gave: the hour, or why it is not one. */
export type HourParse = { hour: number } | { problem: "format" | "whole" };

/** Reads an hour typed as "1", "01", "1:00" or "01:00"; minutes other than 00 are refused: the hours are whole. */
export function parseHour(text: string): HourParse {
  const m = /^\s*(\d{1,2})(?:[:.](\d{2}))?\s*$/.exec(text);
  if (!m) return { problem: "format" };
  const hour = Number(m[1]);
  if (hour > 23 || Number(m[2] ?? "0") > 59) return { problem: "format" };
  return m[2] !== undefined && m[2] !== "00" ? { problem: "whole" } : { hour };
}

// ---- the reading of the card ----

/** The last reading; null until read. */
export const reading = signal<api.GPUReading | null>(null);

/** How often the reading is taken while the section is shown, as the governor reads the card. */
export const READ_EVERY_MS = 2000;

/** Reads the card now and every READ_EVERY_MS until the function returned is called; a failed read shows none. */
export function watch(): () => void {
  return poll(api.gpuReading, (r) => (reading.value = r), { every: READ_EVERY_MS, fail: () => (reading.value = null) });
}

/** The card's memory in use and in all, in GB; null when not known. */
export function memory(r: api.GPUReading): { used: number; total: number; free: number } | null {
  if (r.memTotalMb <= 0 || r.memFreeMb < 0) return null;
  const gb = (mb: number): number => Math.round((mb / 1024) * 10) / 10;
  return { used: gb(r.memTotalMb - r.memFreeMb), total: gb(r.memTotalMb), free: gb(r.memFreeMb) };
}
