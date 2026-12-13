// An extension's page in the Extensions tab (board 226; its states board 191's): which one is
// shown, its latest calls, the checks of its last Test, and the changes of
// its permissions and its scope, each sent as the latest list wanted and
// shown as wanted until the list read back replaces it.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { Extension, ExtensionCall, ExtensionCheck } from "./api";
import { failure } from "./apiError";
import { change, list, profile } from "./extensionlist";
import { needsReview, tick } from "./extensionstate";
import { wanted } from "./wanted";

/** The extension whose page is shown, by ID; null for the list, and while Settings is not shown. */
export const shown = signal<string | null>(null);
/** The latest calls of the extension shown, newest first. */
export const calls = signal<ExtensionCall[]>([]);
/** The checks of the last Test of the extension shown; null before one. */
export const checks = signal<ExtensionCheck[] | null>(null);
/** The extensions whose Test runs, by ID. */
export const testing = signal<ReadonlySet<string>>(new Set());

const callsReading = failure();
/** Why the calls of the page shown could not be read; null when they were. */
export const callsFailed = callsReading.error;

/** Reads the latest calls of the page shown, if one is; a reply after its page was left is dropped. */
export async function readCalls(): Promise<void> {
  const id = shown.value;
  if (id === null) return;
  const got: { value: ExtensionCall[] } = { value: [] };
  if ((await callsReading.read(got, () => api.extensionCalls(id))) && shown.value === id) calls.value = got.value;
}

/** A part of the page to scroll to once it is drawn: Activity, for Open log; null for the top. */
export type PagePart = "activity";
/** The part the page opened is to be scrolled to; the part sets it back to null once it is in view. */
export const scrollTo = signal<PagePart | null>(null);

/** Opens an extension's page, at a part when one is named; its calls are read, its last checks forgotten. */
export function open(id: string, at: PagePart | null = null): void {
  scrollTo.value = at;
  shown.value = id;
  calls.value = [];
  checks.value = null;
  callsReading.dismiss();
  void readCalls();
}

/** Back to the list. */
export function back(): boolean {
  if (shown.value === null) return false;
  shown.value = null;
  return true;
}

/** Settings was left: no page is shown, so no calls are read until one is opened again. */
export function leave(): void {
  back();
  calls.value = [];
  checks.value = null;
}

const toggled = (set: ReadonlySet<string>, id: string, on: boolean): ReadonlySet<string> => {
  const next = new Set(set);
  if (on) next.add(id);
  else next.delete(id);
  return next;
};

/** Test: the conformance checks against the running tool; a reply after its page was left is dropped. */
export async function test(id: string): Promise<void> {
  testing.value = toggled(testing.value, id, true);
  await change(async () => {
    const got = await api.testExtension(id);
    if (shown.value === id) checks.value = got;
  });
  testing.value = toggled(testing.value, id, false);
  if (shown.value === id) void readCalls();
}

const grants = wanted<string>((id, value) => change(() => api.grantExtension(id, value)));
const scopes = wanted<number>((id, value) => change(() => api.scopeExtension(id, value)));
// the list read back replaces what was wanted
list.subscribe(() => {
  grants.settle();
  scopes.settle();
});

/** What it is granted as the page shows it: as wanted while a change is on its way, else as read. */
export const grantedNow = (e: Extension): readonly string[] => grants.of(e.id) ?? e.granted;

/** The library folders it may see as the page shows them: as wanted while a change is on its way, else as read. */
export const scopeNow = (e: Extension): readonly number[] => scopes.of(e.id) ?? e.scope;

/** Grants one permission more or one less: the others stay as granted or as ticked just before. */
export const grantOne = (e: Extension, name: string, on: boolean): Promise<boolean> =>
  grants.set(e.id, e.granted, (g) => tick(profile.value, g, name, on));

/** Lets it see one library folder more or one less; the others stay as chosen or as ticked just before; the last one stays. */
export const scopeFolder = (e: Extension, dir: number, on: boolean): Promise<boolean> =>
  scopes.set(e.id, e.scope, (s) => {
    const next = on ? [...s.filter((d) => d !== dir), dir] : s.filter((d) => d !== dir);
    return next.length === 0 ? s : next;
  });

/** Lets it see every library folder again. */
export const scopeAll = (e: Extension): Promise<boolean> => scopes.set(e.id, e.scope, (s) => (s.length === 0 ? s : []));

/** Whether its permissions wait for the review: a changed manifest or command, or more asked. The page's list is then only read. */
export const awaitsReview = (e: Extension): boolean => needsReview(e) || e.off === "changed" || e.asksMore.length > 0;
