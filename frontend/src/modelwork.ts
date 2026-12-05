// The models' backlog (board 6, ADR 0047 §17): how far each model in a role
// is, from describe.progress, and an estimate of the time left on the
// graphics card from how fast the files went lately. The pill shows the
// first model with work; the Queue tab lists them all.

import { signal } from "@preact/signals";
import * as api from "./api";
import { live } from "./live";

/** The roles in the order the backlog lists them and the pill picks one: the descriptions and their vectors after the tags (board 85). */
export const ROLES = [
  "embedder:image",
  "tagger:image",
  "tagger:image:photo",
  "captioner:image",
  "embedder:text",
  "detector:face",
  "recogniser:face",
] as const;
export type Role = (typeof ROLES)[number];

/** The progress as last sent; null until it is known. */
export const progress = signal<api.DescribeProgress | null>(null);

/** One model's line: its role, ID, files done and in all, and whether work is left. */
export interface ModelLine {
  role: Role;
  model: string;
  done: number;
  total: number;
  left: number;
  failed: number;
}

/** Whether a code names one of the roles the backlog shows. */
export const isRole = (code: string): code is Role => ROLES.some((r) => r === code);

/** A model's line, or null for a role the backlog does not show. */
function lineOf(m: api.ModelProgress): ModelLine | null {
  if (!isRole(m.role)) return null;
  const left = m.pending + m.running;
  return { role: m.role, model: m.model, done: m.done, total: m.done + left, left, failed: m.failed };
}

/** Every model's line, in the order of the roles. */
export function lines(p: api.DescribeProgress | null = progress.value): ModelLine[] {
  const out = (p?.models ?? []).map(lineOf).filter((l): l is ModelLine => l !== null);
  return out.sort((a, b) => ROLES.indexOf(a.role) - ROLES.indexOf(b.role));
}

/** The first model with work left, which the pill shows; null when none has. */
export const working = (p: api.DescribeProgress | null = progress.value): ModelLine | null =>
  lines(p).find((l) => l.left > 0) ?? null;

/** Files left for every model together. */
export const leftInAll = (p: api.DescribeProgress | null = progress.value): number =>
  lines(p).reduce((sum, l) => sum + l.left, 0);

// ---- the estimate ----

/** One look at how many files the models had done, and when. */
export interface Sample {
  at: number;
  done: number;
}

/** The estimate looks this far back. */
export const WINDOW_MS = 10 * 60_000;
/** It needs at least this long of samples, so a first batch does not give a wild figure. */
export const LEAST_MS = 60_000;

/** The samples kept: the last WINDOW_MS, a new one added. A count that went down (a restart) starts again. */
export function addSample(samples: readonly Sample[], next: Sample): Sample[] {
  const last = samples[samples.length - 1];
  if (last && next.done < last.done) return [next];
  return [...samples.filter((s) => next.at - s.at <= WINDOW_MS), next];
}

/** The time left in milliseconds at the pace of the samples; null while they say too little. */
export function leftMs(samples: readonly Sample[], left: number): number | null {
  const first = samples[0];
  const last = samples[samples.length - 1];
  if (!first || !last || last.at - first.at < LEAST_MS || last.done <= first.done) return null;
  const perMs = (last.done - first.done) / (last.at - first.at);
  return left / perMs;
}

const samples = signal<readonly Sample[]>([]);

/** The estimate of the time left on the card now; null while it is not known. */
export const estimate = (): number | null => (progress.value ? leftMs(samples.value, leftInAll()) : null);

const doneInAll = (p: api.DescribeProgress): number => lines(p).reduce((sum, l) => sum + l.done, 0);

/** Takes a progress, newer than the one shown. */
export function took(next: api.DescribeProgress, now = Date.now()): void {
  if (progress.value && next.rev !== 0 && next.rev < progress.value.rev) return;
  progress.value = next;
  samples.value = addSample(samples.value, { at: now, done: doneInAll(next) });
}

/** Reads the progress now; a failure leaves it as it was. */
export async function load(): Promise<void> {
  try {
    took(await api.describeProgress());
  } catch {
    // the next describe.progress says it
  }
}

/** Listens to describe.progress and reads it once. */
export function start(): void {
  api.onDescribeProgress((p) => took(p));
  void load();
}

// Kept up to date with Go (live.ts).
live("modelwork", { listen: start, readAgain: () => void load() });
