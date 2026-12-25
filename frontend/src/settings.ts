// The settings: what is stored of them, and the screen that changes them.
// They arrive with the boot information; a change is stored at once.
//
// How a setting is changed: with updateSettings, which sends Go only what
// changed, or, for one with a call of its own, with boot.keep, which shows it
// first. Both run one after another. A change that is built from the value
// before it (a list with one more) is built when its turn comes, or from the
// value shown, which has every change before it.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as lib from "./library";
import * as s from "./state";
import * as problem from "./problem";
import * as boot from "./boot";
import * as sorting from "./sorting";
import { applyTheme, asTheme, type Theme } from "./theme";

/** The settings screen lies over the browser. */
export const open = signal(false);

/**
 * The groups of the section list and their sections, in the order of the
 * list (board 98). A new section is one entry here, its label
 * `settings.section.<id>` in the catalogue, and its page in the views'
 * `PAGES`, which the type check asks for.
 */
export const groups = [
  { id: "library", sections: ["folders", "files", "tags", "browsing", "sidebar", "viewer"] },
  { id: "work", sections: ["models", "background"] },
  { id: "data", sections: ["data", "thumbnails", "storage"] },
  {
    id: "app",
    sections: [
      "window",
      "appearance",
      "language",
      "privacy",
      "assistants",
      "extensions",
      "keyboard",
      "updates",
      "about",
    ],
  },
] as const;
export type Section = (typeof groups)[number]["sections"][number];
export type Group = (typeof groups)[number]["id"];

/** Every section, in the order of the list. */
export const sections: readonly Section[] = groups.flatMap((g) => g.sections);

/** A part of a section too big for it, opened in its place with Breadcrumbs (board 98): Compare the taggers in Models. */
export type Subpage = "compare";

/** The section that is shown. */
export const section = signal<Section>("folders");

/** The sub-page shown in the section; null for the section itself. */
export const subpage = signal<Subpage | null>(null);

/** Shows a section, or a sub-page of it; the tab is opened by tabs.openSettingsAt. */
export function goTo(next: Section, sub: Subpage | null = null): void {
  section.value = next;
  subpage.value = sub;
}

/** Back from a sub-page to its section (a crumb, Alt+Left, Backspace); false when none is shown. */
export function back(): boolean {
  if (subpage.value === null) return false;
  subpage.value = null;
  return true;
}

export function show(): void {
  open.value = true;
}

export function hide(): void {
  open.value = false;
}

/** Whether the owner has switched deleting on. Off until the settings have been read (ADR 0033). */
export function allowDelete(): boolean {
  return boot.info.value?.settings?.allowDelete ?? false;
}

/** A change of the settings: its fields, or a function that builds them from the settings as they are when its turn comes. */
export type Change = Partial<api.Settings> | (() => Partial<api.Settings>);

let saves: Promise<unknown> = Promise.resolve(); // the saves under way, one after another

/**
 * Stores a change of the settings, and then does `after`. Go is sent only
 * what changed, so a setting changed elsewhere since the settings were read
 * (the models' pause) stays, and saves run one after another, so the last
 * change is the one kept. The settings show the change once the Go side has
 * it. Says whether it was stored; a failure shows as the problem.
 */
export function updateSettings(change: Change, after?: () => unknown): Promise<boolean> {
  const run = saves.then(async () => {
    const stored = await store(typeof change === "function" ? change() : change);
    if (stored && after) await after();
    return stored;
  });
  saves = run;
  return run;
}

async function store(patch: Partial<api.Settings>): Promise<boolean> {
  if (!boot.info.value) return false;
  if (Object.keys(patch).length === 0) return true; // nothing left to change
  if (!(await problem.attempt(() => api.saveSettings(patch)))) return false;
  boot.show(patch);
  return true;
}

/** The order every folder without one of its own follows (ADR 0035). */
export const defaultOrder = (): readonly api.SortBy[] => sorting.defaultOrder();

/** Stores the default order; the open folder follows it unless it has its own. */
export async function setDefaultOrder(next: readonly api.SortBy[]): Promise<void> {
  await updateSettings({ defaultOrder: [...next] }, sorting.followDefault);
}

/** The theme chosen in the settings; the system's until one is. */
export function theme(): Theme {
  return asTheme(boot.info.value?.settings?.theme);
}

/** Stores the theme and shows it at once. */
export async function setTheme(next: Theme): Promise<void> {
  if (!boot.info.value) return;
  applyTheme(next);
  if (!(await updateSettings({ theme: next }))) applyTheme(theme());
}

/** Whether hidden and system files are shown. Off until the settings have been read (ADR 0020). */
export function showHidden(): boolean {
  return boot.info.value?.settings?.showHidden ?? false;
}

/**
 * Stores the switch for hidden files. Once the Go side has it, what is on
 * screen is read again: the open folder, the tree and the library counts.
 */
export async function setShowHidden(on: boolean): Promise<void> {
  await updateSettings({ showHidden: on }, async () => {
    s.reloadShown();
    await lib.load();
  });
}

/** Whether this app's own metadata files (picture.png.reflib.json) are listed (board 118, panel 9). Off until the settings have been read. */
export function showAppFiles(): boolean {
  return boot.info.value?.settings?.showAppFiles ?? false;
}

/** Stores the switch for this app's metadata files; once the Go side has it, the open folder is read again. */
export async function setShowAppFiles(on: boolean): Promise<void> {
  await updateSettings({ showAppFiles: on }, () => s.reloadShown());
}

/** Stores whether a confirmed sequence shows as one tile (board 128) and reads the folder again, which leaves out or brings back the later steps. */
export async function setFoldShown(on: boolean): Promise<void> {
  await updateSettings({ foldSequences: on }, () => s.reloadShown());
}

/** Stores the switch. It shows the new state only once the Go side has it. */
export async function setAllowDelete(on: boolean): Promise<void> {
  await updateSettings({ allowDelete: on });
}

/** Whether a picture a web browser drags in as its address only is fetched (board 136). On until the owner turns it off. */
export function fetchDropped(): boolean {
  return boot.info.value?.settings?.fetchDropped ?? true;
}

/** Stores the switch for fetching a dragged picture's address. */
export async function setFetchDropped(on: boolean): Promise<void> {
  await updateSettings({ fetchDropped: on });
}

/** The thumbnail sizes and qualities the settings offer (board 7, ADR 0026). */
export const thumbSizes = ["256", "384", "512"] as const;
export type ThumbSizeChoice = (typeof thumbSizes)[number];
export const thumbQualities = ["70", "80", "90"] as const;
export type ThumbQualityChoice = (typeof thumbQualities)[number];

const DEFAULT_THUMB_SIZE = 384;
const DEFAULT_THUMB_QUALITY = 80;

/** The longest side of a normal thumbnail in pixels; the large one is twice this. */
export function thumbSize(): number {
  return boot.info.value?.settings?.thumbSize || DEFAULT_THUMB_SIZE;
}

/** The quality the thumbnails are made at. */
export function thumbQuality(): number {
  return boot.info.value?.settings?.thumbQuality || DEFAULT_THUMB_QUALITY;
}

/** The offered choice that is a stored value; the default's when it is none of them. */
const choiceOf = <V extends string>(choices: readonly V[], value: number, fallback: V): V =>
  choices.find((c) => c === String(value)) ?? fallback;

/** The thumbnail size as the settings offer it. */
export const thumbSizeChoice = (): ThumbSizeChoice => choiceOf(thumbSizes, thumbSize(), "384");

/** The thumbnail quality as the settings offer it. */
export const thumbQualityChoice = (): ThumbQualityChoice => choiceOf(thumbQualities, thumbQuality(), "80");

/** How often the thumbnails are cleaned up (board 7); every week until the owner changes it. */
export const cleanupIntervals = ["day", "week", "month"] as const;
export type CleanupChoice = (typeof cleanupIntervals)[number];

/** The interval of the clean-up as the settings offer it. */
export const cleanupChoice = (): CleanupChoice =>
  cleanupIntervals.find((c) => c === boot.info.value?.settings?.thumbCleanup) ?? "week";

/** Stores the interval of the clean-up. It shows the new one only once the Go side has it. */
export async function setThumbCleanup(every: CleanupChoice): Promise<void> {
  if (every !== cleanupChoice()) await updateSettings({ thumbCleanup: every });
}

/**
 * Stores the thumbnail size and quality. The Go side checks them and, when
 * one changed, makes every thumbnail again in the background; the rows read
 * again carry the new versions.
 */
export async function setThumbs(size: number, quality: number): Promise<void> {
  if (size === thumbSize() && quality === thumbQuality()) return;
  await updateSettings({ thumbSize: size, thumbQuality: quality }, s.reloadShown);
}

/** Which signals pause the background work (ADR 0021); both on until the owner turns one off. */
export interface Pauses {
  fullScreen: boolean;
  battery: boolean;
}

/** The switches as stored; on until the settings say otherwise. */
export function pauses(): Pauses {
  const stored = boot.info.value?.settings;
  return { fullScreen: stored?.pauseFullScreen ?? true, battery: stored?.pauseOnBattery ?? true };
}

/** Stores the switches changed, the others left as they are; the governor follows them at its next look. */
export async function setPauses(change: Partial<Pauses>): Promise<void> {
  await updateSettings({
    ...(change.fullScreen === undefined ? {} : { pauseFullScreen: change.fullScreen }),
    ...(change.battery === undefined ? {} : { pauseOnBattery: change.battery }),
  });
}

/** What closing the window does (board 33): keep running in the tray, the default, or quit. */
export const closeActions = [api.CLOSE_TO_TRAY, api.CLOSE_QUITS] as const;
export type CloseAction = (typeof closeActions)[number];

export function closeAction(): CloseAction {
  return boot.info.value?.settings?.closeAction === api.CLOSE_QUITS ? api.CLOSE_QUITS : api.CLOSE_TO_TRAY;
}

export async function setCloseAction(next: CloseAction): Promise<void> {
  await updateSettings({ closeAction: next });
}

/** Whether the app starts with Windows, in the tray, from where it is now. Off until the settings have been read. */
export function startWithWindows(): boolean {
  return boot.info.value?.settings?.startWithWindows ?? false;
}

/** Has the app start with Windows or not. Windows keeps it, not the settings: it has a call of its own. */
export async function setStartWithWindows(on: boolean): Promise<void> {
  if (!(await problem.attempt(() => api.setStartWithWindows(on)))) return;
  boot.show({ startWithWindows: on });
}
