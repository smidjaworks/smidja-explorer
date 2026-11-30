// The model manager's screen (board 9): the catalogue with what is
// installed, read again on every models.changed; the downloads, one at a
// time with the rest waiting (Q2); the speed of the one that runs (Q5);
// how far a switch of the embedder has read (ADR 0014); and the questions
// before a switch and a removal. Go downloads and checks; this keeps only
// what the screen shows and the order the owner asked for.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { Model, ModelProgress, ModelsChanged, ModelsState } from "./api";
import { withSample, type Sample } from "./downloadrate";
import { packOf, packReady } from "./gpupack";

/** The screen; null until it is read. */
export const state = signal<ModelsState | null>(null);
/** Why it could not be read; null when it was. */
export const failed = signal<api.ApiError | null>(null);
/** Why the last action was refused; null when none was. */
export const refused = signal<api.ApiError | null>(null);

/** A download accepted and waiting for the one that runs: a new one with its licence key, or a resume. */
export interface Queued {
  id: string;
  key: string;
  resume: boolean;
}
/** The downloads waiting, first to start first. */
export const queue = signal<readonly Queued[]>([]);
/** The bytes of each download over the last seconds, for its speed. */
export const samples = signal<ReadonlyMap<string, readonly Sample[]>>(new Map());
/** How far each model in a role has read the library (describe.progress). */
export const progress = signal<readonly ModelProgress[]>([]);

/** A switch of a role's model, asked before it is made (Q3). */
export interface Switch {
  role: string;
  id: string;
}
export const switching = signal<Switch | null>(null);
/** The model whose removal is asked; empty when none. */
export const removing = signal("");

/** The last "Check for new models" this run: how it ended, or why the call failed. */
export const checked = signal<api.CatalogueCheck | null>(null);
export const checkFailed = signal<api.ApiError | null>(null);

/** The catalogue as read last, empty before. */
export const list = (): readonly Model[] => state.value?.models ?? [];
/** A model of the catalogue by its ID. */
export const byId = (id: string): Model | undefined => list().find((m) => m.id === id);
/** Whether a download waits behind another. */
export const isWaiting = (id: string): boolean => queue.value.some((q) => q.id === id);
/** The download a waiting one waits for: the one that runs. */
export const running = (): Model | undefined => list().find((m) => m.state === "downloading");

/** Reads the screen, then starts a download waiting if none runs. */
export async function load(): Promise<void> {
  if (await api.failInto(failed, async () => (state.value = await api.models()))) failed.value = null;
  await pump();
}

let stops: (() => void)[] = [];

/** Reads the screen and listens to its events. */
export function listen(): void {
  stops.forEach((stop) => stop());
  stops = [api.onModelsChanged(changed), api.onModelProgress((p) => (progress.value = p))];
  void load();
}

/** A models.changed: the bytes of a download are noted for its speed, and the screen is read again. */
export function changed(e: ModelsChanged, atMs = Date.now()): Promise<void> {
  if (e.id !== "" && e.state === "downloading") {
    const next = new Map(samples.value);
    next.set(e.id, withSample(next.get(e.id) ?? [], { done: e.done, atMs }));
    samples.value = next;
  }
  return load();
}

/** Runs an action, keeping why it was refused, and reads the screen again. */
async function act(run: () => Promise<unknown>): Promise<boolean> {
  refused.value = null;
  const ok = await api.failInto(refused, run);
  await load();
  return ok;
}

let pumping = false;

/** Starts the first download waiting once none runs; a model waits for the GPU pack to be ready (board 46). */
async function pump(): Promise<void> {
  const next = queue.value[0];
  if (pumping || !next || running()) return;
  const all = list();
  if (byId(next.id)?.kind === "model" && packOf(all) && !packReady(all)) return;
  pumping = true;
  queue.value = queue.value.slice(1);
  try {
    await act(() => (next.resume ? api.resumeModel(next.id) : api.downloadModel(next.id, next.key)));
  } finally {
    pumping = false;
  }
}

/** Downloads an entry whose licences were accepted, by their key; it waits while another downloads. */
export function download(id: string, key: string): Promise<void> {
  queue.value = [...queue.value.filter((q) => q.id !== id), { id, key, resume: false }];
  return pump();
}

/** Goes on with a paused download; it waits while another downloads. */
export function resume(id: string): Promise<void> {
  queue.value = [...queue.value.filter((q) => q.id !== id), { id, key: "", resume: true }];
  return pump();
}

/** Takes a download out of the queue before it starts. */
export function cancelWaiting(id: string): void {
  queue.value = queue.value.filter((q) => q.id !== id);
}

/** Pauses a download, keeping what came. */
export const pause = (id: string): Promise<boolean> => act(() => api.pauseModel(id));
/** "Download again" or "Try again". */
export const retry = (id: string): Promise<boolean> => act(() => api.retryModel(id));

/** Asks before a model is made the active one of a role. */
export function askSwitch(role: string, id: string): void {
  switching.value = { role, id };
}

/** The switch was agreed: an embedder is read in full first, a tagger takes over at once. */
export async function confirmSwitch(): Promise<void> {
  const s = switching.value;
  switching.value = null;
  if (s) await act(() => api.selectModel(s.role, s.id));
}

/** Gives up a switch under way: the active model stays. */
export const cancelSwitch = (role: string): Promise<boolean> => act(() => api.cancelSwitch(role));

/** Asks before a model is removed. */
export function askRemove(id: string): void {
  removing.value = id;
}

/** The removal was agreed: the files go to the recycle bin, or stay to be removed by hand. */
export async function confirmRemove(): Promise<void> {
  const id = removing.value;
  removing.value = "";
  if (id) await act(() => api.removeModel(id));
}

/** Closes the question of a switch or a removal. */
export function closeQuestion(): void {
  switching.value = null;
  removing.value = "";
}

/** "Check for new models": the catalogue is read, off while it has no address; nothing downloads (rule 11). */
export async function check(): Promise<void> {
  checkFailed.value = null;
  if (await api.failInto(checkFailed, async () => (checked.value = await api.checkForModels()))) await load();
}

/** How the check reads now: off, done (with when it last worked), failed with its reason, or not asked yet this run. */
export type CheckLook =
  | { kind: "off" }
  | { kind: "done"; atMs: number }
  | { kind: "failed"; reason: string; detail: string }
  | { kind: "error"; error: api.ApiError }
  | { kind: "never" };

/** The line under "Check for new models". */
export function checkLook(): CheckLook {
  const err = checkFailed.value;
  if (err) return { kind: "error", error: err };
  const c = checked.value;
  const updates = state.value?.updates;
  if (c?.status === "failed") return { kind: "failed", reason: c.reason, detail: c.detail };
  if (c?.status === "off" || (updates && !updates.on)) return { kind: "off" };
  const atMs = c?.checkedMs || updates?.checkedMs || 0;
  return atMs > 0 ? { kind: "done", atMs } : { kind: "never" };
}

/** How far a role's model has read the library: the files done of all it has had. */
export interface Reading {
  done: number;
  total: number;
}

/** How far a model has read the library in a role; null before describe.progress names it. */
export function readingOf(id: string, role: string): Reading | null {
  const p = progress.value.find((m) => m.model === id && m.role === role);
  if (!p) return null;
  return { done: p.done, total: p.done + p.pending + p.running + p.failed };
}

/** Closes the note on a refused action. */
export function dismiss(): void {
  refused.value = null;
}
