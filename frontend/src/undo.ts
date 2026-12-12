// Undo and redo (ADR 0046 §3, board 42). Go keeps one line of steps; this
// module holds the history as last read, announces a step just made with a
// toast that offers Undo, and runs Ctrl+Z, Ctrl+Y and "Undo to here",
// saying in a toast what each did. A step is undone whole, or, for files,
// file by file; the files left are kept for "Show them" in the History tab.

import { signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import { latest } from "./latest";
import { menuState } from "./menus";
import { say } from "./notice";
import * as problem from "./problem";
import { live } from "./live";

/** How many steps the history lists: all Go keeps. */
export const HISTORY = 50;

/** The steps as last read; null until the first read. */
export const history = signal<api.UndoHistory | null>(null);
/** The files the last undo or redo left as they were, for "Show them"; null when none was left. */
export const left = signal<{ step: api.Step; files: readonly api.UndoLeft[] } | null>(null);
/** The row chosen in the History tab, for "Undo to here"; 0 for none. */
export const chosen = signal(0);
/** The menu of a step of the History tab and where it opens (board 62: "Show in the file log"); null while closed. */
export const { menu, open: openMenu, close: closeMenu } = menuState<{ step: number }>();

/**
 * The actions whose toast their caller says, with what only it knows: an
 * add counts the files that were in already, a delete those that went, a
 * transfer those that arrived, the import of an export those it matched.
 * Those toasts offer Undo too. A note is saved as it is typed, so it says
 * nothing.
 */
const saidByCaller: ReadonlySet<string> = new Set([
  "collection.add",
  "import",
  "file.note",
  "file.delete",
  "file.rename",
  "file.move",
  "file.copy",
  "file.copyup",
  "file.import",
  "file.web",
  "duplicates.keep_suggested", // its toast also says the copies that stayed (board 173)
  "review.confirm",
  "review.reject",
  "review.stopIgnoring",
  "nsfw.files", // the toast also offers to show what it hid, or names the folder (board 232)
  "nsfw.dirs",
  "extension.command", // the run's toast says it with the tool's own words and Undo (board 195, 5)
]);

/** No step to undo or to do again: Ctrl+Z says nothing (board 42). */
export const NOTHING = "nothing";

let seen = 0; // the newest step known: one made after it is announced
const reads = latest();

/** The step made since the last read that a toast announces, if any: the newest, done and undoable, and newer than `known`. */
export function madeSince(before: api.UndoHistory | null, now: api.UndoHistory, known: number): api.Step | undefined {
  const top = now.steps[0];
  if (!before || !top || top.id <= known || top.state !== "done" || !top.undoable) return undefined;
  return saidByCaller.has(top.action) ? undefined : top;
}

/** Why the last read of the history failed, drawn over it with Try again (board 75); null once one works. */
export const loadFailed = failure();

/** Takes a read history: announces a step made since, and remembers the newest. */
function took(now: api.UndoHistory): void {
  loadFailed.dismiss();
  const made = madeSince(history.value, now, seen);
  history.value = now;
  seen = Math.max(seen, now.steps[0]?.id ?? 0);
  if (made) say({ kind: "step", step: made });
}

/** Reads the history again; only the newest answer is taken. */
export const load = (): Promise<void> => reads.read(() => api.undoHistory(HISTORY), took, loadFailed.fail);

let listening = false;

/** Reads the history, and again whenever a step is made, undone or done again. */
export function listen(): void {
  void load();
  if (listening) return;
  listening = true;
  api.onUndoChanged(() => void load());
}

/** Says what an undo (`back`) or a redo did: nothing, refused, in part, or whole. */
export function tell(r: api.UndoResult, back: boolean): void {
  if (r.reason === NOTHING) return;
  if (r.left.length > 0) left.value = { step: r.step, files: r.left };
  if (r.reason !== "") say({ kind: "refused", step: r.step, reason: r.reason });
  else if (r.left.length > 0) say({ kind: "partly", step: r.step, done: r.done, left: r.left });
  else say({ kind: back ? "undone" : "redone", step: r.step });
}

const walkedFns = new Set<() => void>();

/**
 * Calls `fn` after each undo or redo run from here, done or refused: a
 * screen that shows what a step changed and hears of it by no other event
 * reads it again. Not after a step is made: its maker reads after its own
 * call (ADR 0019). Returns the call that stops it.
 */
export function onWalked(fn: () => void): () => void {
  walkedFns.add(fn);
  return () => walkedFns.delete(fn);
}

/** Tells those listening that an undo or a redo ran. */
function walked(): void {
  for (const fn of walkedFns) fn();
}

/**
 * Undoes the step when it is still the one Ctrl+Z undoes, for a toast
 * elsewhere (the import's, in Settings); whether it was. Those listening
 * hear of it as of any undo run from here.
 */
export async function undoStep(step: number): Promise<boolean> {
  try {
    return await api.undoStep(step);
  } finally {
    walked();
  }
}

/** Undoes one step by its id, from a toast elsewhere, when it is still the newest done step; the toast says it as Ctrl+Z's does ("Undid: …", with Redo). */
export async function undoOne(step: number): Promise<void> {
  if (!(await undoStep(step))) return;
  await load();
  const undone = history.value?.steps.find((s) => s.id === step);
  if (undone) say({ kind: "undone", step: undone });
}

/** Runs an undo or a redo and says what it did; a failure shows as the window's problem. */
async function walk(call: () => Promise<api.UndoResult>, back: boolean): Promise<void> {
  await problem.attempt(async () => {
    tell(await call(), back);
  });
  walked();
}

/** The steps whose undo is asked about first: an import sends many copies to the recycle bin (board 54, ADR 0033). */
const askedFirst: ReadonlySet<string> = new Set(["file.import"]);
/** The step whose undo waits for the owner's answer. */
export const asking = signal<api.Step | null>(null);

/** Ctrl+Z: undoes the newest step that is done, after asking for an import. With none, a toast says there is nothing to undo. */
export function undo(): Promise<void> {
  const step = next(history.value, true);
  if (!step && history.value !== null) {
    say({ kind: "hint", hint: "nothingToUndo" });
    return Promise.resolve();
  }
  if (step && askedFirst.has(step.action)) {
    asking.value = step;
    return Promise.resolve();
  }
  return walk(api.undo, true);
}

/** The owner agreed: the step asked about is undone, when it is still the one Ctrl+Z undoes. */
export async function confirmAsked(): Promise<void> {
  const step = asking.value;
  asking.value = null;
  if (step && next(history.value, true)?.id === step.id) await walk(api.undo, true);
}

export function dropAsked(): void {
  asking.value = null;
}

/** Ctrl+Y and Ctrl+Shift+Z: does the oldest undone step again. */
export const redo = (): Promise<void> => walk(api.redo, false);

/** The question before "Undo to here" takes more than one step: the step chosen, how many, and whether files on disk change. */
export interface UndoToAsk {
  step: number;
  count: number;
  files: boolean;
}

/** The question "Undo to here" asks while it is open; null while it is not. */
export const askingTo = signal<UndoToAsk | null>(null);

/** The done steps "Undo to here" from a step takes, newest first. */
export const stepsTo = (h: api.UndoHistory | null, step: number): api.Step[] =>
  (h?.steps ?? []).filter((s) => s.id >= step && s.state === "done");

/** "Undo to here" from History: asks first when it takes more than one step (UX review M2), else undoes the one. */
export function askUndoTo(step: number): Promise<void> {
  const steps = stepsTo(history.value, step);
  if (steps.length <= 1) return undoTo(step);
  askingTo.value = { step, count: steps.length, files: steps.some((s) => s.action.startsWith("file.")) };
  return Promise.resolve();
}

/** The question was answered yes: the steps are undone. */
export function confirmUndoTo(): Promise<void> {
  const asked = askingTo.value;
  askingTo.value = null;
  return asked ? undoTo(asked.step) : Promise.resolve();
}

/** The question was answered no. */
export function dropUndoTo(): void {
  askingTo.value = null;
}

/** "Undo to here": the step and every done step after it, newest first. The toast says how many were undone, or how the first that went in part or not at all went. */
export async function undoTo(step: number): Promise<void> {
  await problem.attempt(async () => {
    const done = (await api.undoTo(step)).filter((r) => r.reason !== NOTHING);
    const odd = done.find((r) => r.reason !== "" || r.left.length > 0);
    const last = odd ?? done[done.length - 1];
    if (!odd && done.length > 1) say({ kind: "undoneSteps", count: done.length });
    else if (last) tell(last, true);
  });
  walked();
}

/** Whether a step can be taken by "Undo to here": it is done, and can be undone. */
export const canUndoTo = (step: api.Step): boolean => step.state === "done" && step.undoable;

/** The step Ctrl+Z would undo, or undefined while there is none. */
export function next(h: api.UndoHistory | null, back: boolean): api.Step | undefined {
  const step = back ? h?.undo : h?.redo;
  return step && step.id !== 0 ? step : undefined;
}

// Kept up to date with Go (live.ts).
live("undo", { listen, readAgain: () => void load() });
