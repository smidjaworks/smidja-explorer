// Settings › Extensions (ADR 0072, boards 189 to 201): the list and the
// switch for all, the extension's page, the dialogs of Add, the review and
// Remove, kept up to date through extensions.changed. Go checks every rule;
// this only shows them and sends the owner's changes.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { Extension, ExtensionCall, ExtensionCheck, ExtensionList, ExtensionNotice, ExtensionRun } from "./api";
import { failure } from "./apiError";
import { reviewTicks, textIn, tick, type Filter } from "./extensionstate";
import { openUpdate } from "./extensionupdates";
import { language } from "./i18n";
import { live } from "./live";
import { say } from "./notice";

/** The list; null until it is read. */
export const list = signal<ExtensionList | null>(null);
/** The extension whose page is shown, by ID; null for the list. */
export const shown = signal<string | null>(null);
/** The list's filter. */
export const filter = signal<Filter>("all");
/** The latest calls of the extension shown, newest first. */
export const calls = signal<ExtensionCall[]>([]);
/** The checks of the last Test of the extension shown; null before one. */
export const checks = signal<ExtensionCheck[] | null>(null);
/** A Test runs. */
export const testing = signal(false);

/** The ways in of Add (board 189, 5). */
export type AddWay = "folder" | "file" | "address";
export const ADD_WAYS: readonly AddWay[] = ["file", "folder", "address"];

/** Add's dialog: the way, what is typed, why it was refused, whether it runs. */
export interface AddDialog {
  kind: "add";
  way: AddWay;
  value: string;
  error: api.ApiError | null;
  busy: boolean;
}

/**
 * The review (board 190): the extension added, what is ticked, Switch on
 * after; `fresh` for a new add, whose Cancel removes it; `run` the command
 * it starts and its runtime as checked just now (null for a tool not
 * started by the app). Grant agrees to that command too.
 */
export interface ReviewDialog {
  kind: "review";
  id: string;
  run: ExtensionRun | null;
  ticked: string[];
  switchOn: boolean;
  fresh: boolean;
}

/** Remove's question (board 191, 9), with what it found ticked to go too or not. */
export interface RemoveDialog {
  kind: "remove";
  id: string;
  drop: boolean;
}

export type Dialog = AddDialog | ReviewDialog | RemoveDialog;
export const dialog = signal<Dialog | null>(null);

const reading = failure();
const refusal = failure();
/** Why the list could not be read; null when it was. */
export const failed = reading.error;
/** Why the last change was refused; null when none was. */
export const refused = refusal.error;
export const dismiss = refusal.dismiss;

/** Whether the notice of a crash was said in this run: once is enough. */
let crashSaid = false;

/** Reads the list, and the calls of the page shown; the notice of a crash at the last run is said once. */
export async function load(): Promise<void> {
  await reading.read(list, api.extensionList);
  const n = list.value?.notice;
  if (n?.code === "crashed" && !crashSaid) {
    crashSaid = true;
    const e = byId(n.extension);
    say({ kind: "extensionsCrashed", id: n.extension, name: e ? nameOf(e) : n.extension });
  }
  const id = shown.value;
  if (id !== null) await reading.read(calls, () => api.extensionCalls(id));
}

/** An extension of the list by ID. */
export const byId = (id: string | null): Extension | undefined =>
  id === null ? undefined : list.value?.extensions.find((e) => e.id === id);

/** Its name in the app's language. */
export const nameOf = (e: Extension): string => textIn(e.name, language.value, e.id);

/** What it is, in the app's language. */
export const aboutOf = (e: Extension): string => textIn(e.about, language.value, "");

/** Puts a command or what a tool lacks on the clipboard. */
export const copy = (text: string): Promise<boolean> => refusal.run(() => api.copyText(text));
/** Opens a runtime's download page in the browser. */
export const openPage = (url: string): Promise<boolean> => refusal.run(() => api.openURL(url));

/** Runs a change and reads the list again; a refusal is shown in the section. */
const change = (run: () => Promise<unknown>): Promise<boolean> => refusal.run(run, load);

export const switchAll = (on: boolean): Promise<boolean> => change(() => api.switchAllExtensions(on));
export const switchOne = (id: string, on: boolean): Promise<boolean> => change(() => api.switchExtension(id, on));
export const reach = (id: string): Promise<boolean> => change(() => api.reachExtension(id));
export const scope = (id: string, folders: readonly number[]): Promise<boolean> =>
  change(() => api.scopeExtension(id, folders));

/** Grants one permission more or one less, from the page's list: the others stay as granted. */
export function grantOne(e: Extension, name: string, on: boolean): Promise<boolean> {
  return change(() => api.grantExtension(e.id, tick(e.granted, name, on)));
}

/** Opens an extension's page; its calls are read, its last checks forgotten. */
export function open(id: string): void {
  shown.value = id;
  calls.value = [];
  checks.value = null;
  void reading.read(calls, () => api.extensionCalls(id));
}

/** Back to the list. */
export function back(): boolean {
  if (shown.value === null) return false;
  shown.value = null;
  return true;
}

/** Test: the conformance checks against the running tool. */
export async function test(id: string): Promise<void> {
  testing.value = true;
  await refusal.run(async () => (checks.value = await api.testExtension(id)));
  testing.value = false;
  void reading.read(calls, () => api.extensionCalls(id));
}

/** A notice of extensions.changed: an extension switched off after failing, said as a toast wherever the owner is. */
function heard(notice: ExtensionNotice | null): void {
  void load().then(() => {
    if (notice?.code !== "switched_off") return;
    const e = byId(notice.extension);
    say({ kind: "extensionOff", id: notice.extension, name: e ? nameOf(e) : notice.extension });
  });
}

/** Follows extensions.changed. */
export const listen = (): (() => void) => api.onExtensionsChanged(heard);

/** After a crash: keep the extensions on, the notice put away. */
export const keepOn = (): Promise<boolean> => change(api.dismissExtensionNotice);

live("extensions", {
  listen: () => {
    void listen();
    void load(); // the notice of a crash is in the list, so it is read at the start
  },
  readAgain: () => void load(),
});

/** The runtime and command checked now, for the review; null for a tool not started by the app, or a check refused. */
const runOf = (e: Extension): Promise<ExtensionRun | null> =>
  e.run.runtime === "" ? Promise.resolve(null) : api.checkExtensionRun(e.id).catch(() => null);

/** Opens Add's dialog for one way in; the folder's field starts with the folder open in the browser. */
export function startAdd(way: AddWay, openFolder = ""): void {
  dialog.value = { kind: "add", way, value: way === "folder" ? openFolder : "", error: null, busy: false };
}

/** Changes Add's dialog, when it is open. */
function editAdd(patch: Partial<AddDialog>): void {
  const d = dialog.value;
  if (d?.kind === "add") dialog.value = { ...d, ...patch };
}

export const typeAdd = (value: string): void => editAdd({ value, error: null });

const ADDS: Readonly<Record<AddWay, (value: string) => Promise<Extension>>> = {
  folder: api.addExtensionFolder,
  file: api.addExtensionFile,
  address: api.addExtensionAddress,
};

/** A file of an extension installed already: its update review (board 192) in place of Add's; false for a new one. */
async function updated(path: string): Promise<boolean> {
  const review = await api.reviewExtensionFile(path);
  if (review.case === "new") return false;
  dialog.value = null;
  openUpdate(review);
  return true;
}

/** Adds by the way chosen: the extension comes in off, and the review follows; a refusal stays in the dialog. */
export async function confirmAdd(): Promise<void> {
  const d = dialog.value;
  if (d?.kind !== "add" || d.value.trim() === "") return;
  editAdd({ busy: true });
  try {
    if (d.way === "file" && (await updated(d.value.trim()))) return;
    const e = await ADDS[d.way](d.value.trim());
    await load();
    const run = await runOf(e);
    dialog.value = { kind: "review", id: e.id, run, ticked: reviewTicks(e), switchOn: false, fresh: true };
  } catch (err) {
    editAdd({ busy: false, error: api.toApiError(err) });
  }
}

/** Opens the review of an extension added: Review on its page, when it changed, its command changed or it asks for more. */
export async function startReview(e: Extension): Promise<void> {
  const run = await runOf(e);
  dialog.value = { kind: "review", id: e.id, run, ticked: reviewTicks(e), switchOn: e.on, fresh: false };
}

/** Ticks a permission in the review, or unticks it. */
export function tickReview(name: string, on: boolean): void {
  const d = dialog.value;
  if (d?.kind === "review") dialog.value = { ...d, ticked: tick(d.ticked, name, on) };
}

export function setSwitchOn(switchOn: boolean): void {
  const d = dialog.value;
  if (d?.kind === "review") dialog.value = { ...d, switchOn };
}

/** Install: grants what is ticked, agrees to the manifest, switches it on when asked, and says so. */
export async function confirmReview(): Promise<void> {
  const d = dialog.value;
  if (d?.kind !== "review") return;
  dialog.value = null;
  const done = await change(async () => {
    await api.grantExtension(d.id, d.ticked);
    if (d.switchOn) await api.switchExtension(d.id, true);
  });
  const e = byId(d.id);
  if (done && d.fresh && e) say({ kind: "extensionAdded", id: d.id, name: nameOf(e), on: d.switchOn });
}

/** Cancel in the review: a fresh add is taken back, its files with it; a later review changes nothing. */
export async function cancelReview(): Promise<void> {
  const d = dialog.value;
  dialog.value = null;
  if (d?.kind === "review" && d.fresh) await change(() => api.removeExtension(d.id, true));
}

/** Asks before removing; what it found stays unless ticked. */
export function startRemove(id: string): void {
  dialog.value = { kind: "remove", id, drop: false };
}

export function setDrop(drop: boolean): void {
  const d = dialog.value;
  if (d?.kind === "remove") dialog.value = { ...d, drop };
}

/** Removes it, and goes back to the list. */
export async function confirmRemove(): Promise<void> {
  const d = dialog.value;
  if (d?.kind !== "remove") return;
  dialog.value = null;
  if (shown.value === d.id) shown.value = null;
  await change(() => api.removeExtension(d.id, d.drop));
}

export const closeDialog = (): void => {
  dialog.value = null;
};
