// Asking for descriptions (board 97): the pictures picked, a folder, a
// tag. Up to 100 picked pictures go at once, as "Describe now" always did;
// more, a folder or a tag ask first in a dialog with how many, how many
// are described already, and the time at today's pace. The boxes change
// the ask: those already described again, a folder's subfolders, its new
// pictures later, a tag's suggestions; the count and the time follow
// them. After asking, a toast says what will be described.

import { signal } from "@preact/signals";
import * as api from "./api";
import { activeIn } from "./modelrows";
import * as models from "./models";
import { say } from "./notice";
import * as resume from "./resumenow";
import * as problem from "./problem";

/** The role of the description model. */
export const CAPTIONER = "captioner:image";

/** Whether a description model is in use: the asks are offered only then. Here, apart from the tabs, so a menu can ask. */
export const inUse = (): boolean => activeIn(models.list(), CAPTIONER) !== undefined;

/** Picked pictures up to this many are asked at once; more ask first (board 97, D7). */
export const AT_ONCE = 100;

/** The question open now: the ask's scope, what it would do (null while it is read), and a name of what it is about. */
export interface Asking {
  scope: api.DescribeScope;
  plan: api.DescribePlan | null;
}

/** The question before an ask; null while none is open. */
export const asking = signal<Asking | null>(null);

/** The boxes of the dialog: what each changes in the scope. */
export type AskOption = "again" | "below" | "follow" | "suggested";

/** Reads what the open question's ask would do; an answer for another scope than the one open now is dropped. */
async function plan(scope: api.DescribeScope): Promise<void> {
  try {
    const got = await api.describePlan(scope);
    if (asking.value?.scope === scope) asking.value = { scope, plan: got };
  } catch (err: unknown) {
    asking.value = null;
    problem.complain(err);
  }
}

/** Opens the question for a scope. */
function ask(scope: api.DescribeScope): void {
  asking.value = { scope, plan: null };
  void plan(scope);
}

/** "Describe now" on picked pictures: up to AT_ONCE at once, more ask first. Says whether it asked first. */
export function askFirst(files: readonly number[]): boolean {
  if (files.length <= AT_ONCE) return false;
  ask(api.scopeOf("files", { files: [...files] }));
  return true;
}

/** "Describe this folder…": its subfolders taken by default (D3). */
export const askFolder = (dir: number): void => ask(api.scopeOf("dir", { dir, below: true }));

/** "Describe its pictures…": the pictures the tag is on by you or confirmed (D5). */
export const askTag = (tag: number): void => ask(api.scopeOf("tag", { tag }));

/** "Describe again" on described pictures, from the descriptions' tab: those already described are taken too. */
export function askAgain(files: readonly number[]): void {
  ask(api.scopeOf("files", { files: [...files], again: true }));
}

/** A box of the dialog changed: the scope with it, planned again. */
export function setOption(option: AskOption, on: boolean): void {
  const now = asking.value;
  if (!now) return;
  ask({ ...now.scope, [option]: on });
}

/** No: nothing is asked. */
export function cancel(): void {
  asking.value = null;
}

/** Yes: the ask goes, and the toast says what it does. */
export async function confirm(): Promise<void> {
  const now = asking.value;
  asking.value = null;
  if (now) await send(now.scope, now.plan);
}

/** Sends an ask; while a full-screen program or the battery holds the models, picked pictures ask about it first, as "Describe now". */
async function send(scope: api.DescribeScope, planned: api.DescribePlan | null): Promise<void> {
  try {
    const got = await api.describeAsk(scope);
    if (got.ask === api.REASON_GAME || got.ask === api.REASON_BATTERY) {
      const hold = got.ask === api.REASON_GAME ? "game" : "battery";
      resume.asking.value = { action: "describe", kind: "", name: "", hold, files: scope.files ?? [] };
      return;
    }
    say({ kind: "asked", count: got.queued, already: got.already || (planned?.described ?? 0), name: got.name });
    void readAsks();
  } catch (err: unknown) {
    problem.complain(err);
  }
}

// ---- the Queue's "Asked for" ----

/** The asks, the first asked first; null until read. */
export const asks = signal<readonly api.DescribeAsk[] | null>(null);

/** Reads the asks again. */
export async function readAsks(): Promise<void> {
  try {
    asks.value = await api.describeAsks();
  } catch (err: unknown) {
    problem.complain(err);
  }
}

// ---- Settings › Background work › Descriptions ----

/** The whole-library switch, how much is described and what the rest would take; null until read. */
export const library = signal<api.DescribeLibrary | null>(null);

/** Reads the switch and its counts. */
export async function readLibrary(): Promise<void> {
  try {
    library.value = await api.describeLibrary();
  } catch (err: unknown) {
    problem.complain(err);
  }
}

/** Turns describing the whole library on or off. */
export async function setLibrary(on: boolean): Promise<void> {
  if (await problem.attempt(() => api.setDescribeLibrary(on))) await readLibrary();
}

/** Cancel, or Stop on a folder kept open: what is described stays, the rest leaves the line. */
export async function cancelAsk(id: number): Promise<void> {
  if (await problem.attempt(() => api.cancelAsk(id))) await readAsks();
}
