// Settings › Extensions' list (ADR 0072, board 189): the switch for all,
// every extension, the profile's permissions, and the changes the owner
// sends. Go checks every rule; a change is shown in the section when it is
// refused, and extensions.changed (extensions.ts) reads the list again
// after it, one read at a time.

import { computed, signal } from "@preact/signals";
import * as api from "./api";
import type { Extension, ExtensionList } from "./api";
import { failure } from "./apiError";
import { profileFrom, textIn, type Filter, type Profile } from "./extensionstate";
import { language } from "./i18n";
import { say } from "./notice";
import * as problem from "./problem";

/** The list; null until it is read. */
export const list = signal<ExtensionList | null>(null);
/** The list's filter. */
export const filter = signal<Filter>("all");
/** The profile's permissions, as Go sends the table; empty until the list is read. */
export const profile = computed<Profile>(() => profileFrom(list.value?.profile ?? []));
/** The switch for all extensions; on until the list is read. */
export const allOn = computed<boolean>(() => list.value?.on ?? true);

const reading = failure();
const refusal = failure();
/** Why the list could not be read; null when it was. */
export const failed = reading.error;
/** Why the last change was refused; null when none was. */
export const refused = refusal.error;
export const dismiss = refusal.dismiss;

/** Runs a change of the owner's; a refusal is shown in the section. Go's extensions.changed brings the list up to date. */
export const change = (run: () => Promise<unknown>): Promise<boolean> => refusal.run(run);

/** Whether the notice of a crash was said in this run: once is enough. */
let crashSaid = false;

/** The read on its way, and whether another was asked for while it ran. */
let reads: Promise<void> | null = null;
let again = false;

/** Reads the list once; the notice of a crash at the last run is said once. */
async function readOnce(): Promise<void> {
  await reading.read(list, api.extensionList);
  const n = list.value?.notice;
  if (n?.code === "crashed" && !crashSaid) {
    crashSaid = true;
    const e = byId(n.extension);
    say({ kind: "extensionsCrashed", id: n.extension, name: e ? nameOf(e) : n.extension });
  }
}

/** Reads the list: one read at a time, so the replies come in order; asked while one runs, it reads once more after it. */
export function load(): Promise<void> {
  if (reads !== null) {
    again = true;
    return reads;
  }
  const run = async (): Promise<void> => {
    try {
      do {
        again = false;
        await readOnce();
      } while (again);
    } finally {
      reads = null;
    }
  };
  reads = run();
  return reads;
}

/** For the tests: the notice of a crash may be said again. */
export function resetList(): void {
  crashSaid = false;
}

/** An extension of the list by ID. */
export const byId = (id: string | null): Extension | undefined =>
  id === null ? undefined : list.value?.extensions.find((e) => e.id === id);

/** An extension's own text (its name, what it is, a command's label) in the app's language, else English, else any, else `fallback`. */
export const ownText = (text: Readonly<Record<string, string>>, fallback = ""): string =>
  textIn(text, language.value, fallback);

/** A text Go sent as it came (a command's label), in the app's language. */
export const sentText = (text: { [_ in string]?: string } | null | undefined, fallback = ""): string =>
  ownText(api.textOf(text), fallback);

/** Its name in the app's language. */
export const nameOf = (e: Extension): string => ownText(e.name, e.id);

/** The name of the extension of an ID, the ID while the list does not have it. */
export function nameById(id: string): string {
  const e = list.value?.extensions.find((x) => x.id === id);
  return e ? nameOf(e) : id;
}

/** A call beside the changes: its failure is shown as theirs, but it never puts away a refusal shown for another. */
async function aside(run: () => Promise<unknown>): Promise<boolean> {
  try {
    await run();
    return true;
  } catch (err) {
    refusal.fail(err);
    return false;
  }
}

/** Puts a command or what a tool lacks on the clipboard. */
export const copy = (text: string): Promise<boolean> => aside(() => api.copyText(text));
/** Opens a runtime's download page in the browser. */
export const openPage = (url: string): Promise<boolean> => aside(() => api.openURL(url));

export const switchAll = (on: boolean): Promise<boolean> => change(() => api.switchAllExtensions(on));
/** Sets the least level to install (board 211, 2). */
export const setMinLevel = (level: string): Promise<boolean> => change(() => api.setExtensionMinLevel(level));
export const switchOne = (id: string, on: boolean): Promise<boolean> => change(() => api.switchExtension(id, on));

/** Switches its background line of source.find on or off (step 3.4). */
export const switchBackground = (id: string, on: boolean): Promise<boolean> =>
  change(() => api.setExtensionBackground(id, on));
export const reach = (id: string): Promise<boolean> => change(() => api.reachExtension(id));

/** After a crash: keep the extensions on, the notice put away. */
export const keepOn = (): Promise<boolean> => change(api.dismissExtensionNotice);

/** The changes a toast's buttons send, wherever the owner is: a refusal shows as the window's problem. */
export const fromToast = {
  switchAll: (on: boolean): Promise<boolean> => problem.attempt(() => api.switchAllExtensions(on)),
  switchOne: (id: string, on: boolean): Promise<boolean> => problem.attempt(() => api.switchExtension(id, on)),
  keepOn: (): Promise<boolean> => problem.attempt(api.dismissExtensionNotice),
};
