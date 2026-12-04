// The open tabs (ADR 0022). A tab is a folder, with its own history,
// filter, selection and place in the list, or a tool: the settings, the
// queue, the tag manager, the duplicates, the review, the sequences or the batches, at most one tab of each. The
// active folder tab lives in the signals of state.ts; a tab that is left keeps its part as a TabState and gets it back,
// read again from the disk, when it is shown. The list of tabs, with each
// one's folder, is stored and comes back at the next start. The order of a
// folder is the folder's, not the tab's (ADR 0035).

import { effect, signal } from "@preact/signals";
import * as api from "./api";
import * as batchlist from "./batchlist";
import * as dv from "./descriptionsview";
import { passageOf } from "./descriptiontags";
import * as dupes from "./duplicates";
import type { Filter } from "./filter";
import * as fv from "./filelogview";
import * as lookalikes from "./lookalikes";
import * as queuenav from "./queuenav";
import * as review from "./review";
import * as seqlist from "./seqlist";
import * as set from "./settings";
import * as similar from "./similar";
import * as sources from "./sources";
import * as s from "./state";
import * as tagman from "./tagmanager";
import * as tagmatch from "./tagmatch";
import * as undo from "./undo";
import * as viewer from "./viewer";

export type TabKind = "folder" | ToolKind | "similar";
/** The tools that open in a tab of their own. */
export type ToolKind =
  | "settings"
  | "queue"
  | "tags"
  | "duplicates"
  | "review"
  | "history"
  | "filelog"
  | "lookalikes"
  | "sequences"
  | "tagmatch"
  | "batches"
  | "descriptions";

/** What is kept of a tab between runs. */
export interface KeptTab {
  kind: TabKind;
  /** The folder; empty for a tool. */
  path: string;
  /** The folder's name, for the tab's label before it is shown. */
  name: string;
  /** The Batches tab's sort and filters (board 52), the Descriptions tab's choices (board 96); absent for any other tab. */
  list?: string;
}

export interface Tab extends KeptTab {
  id: number;
  /** Its state while it is hidden; null for a tab not shown yet, which opens `path`. */
  state: s.TabState | null;
}

/** The record stored in the settings. */
interface Stored {
  active: number;
  tabs: KeptTab[];
}

/** The tabs, left to right. */
export const tabs = signal<readonly Tab[]>([]);
/** The id of the tab shown. */
export const active = signal(0);

/** The record is stored this long after the last change. */
export const SAVE_MS = 500;

let previous = 0; // the tab shown before the active one: closing goes back to it
let nextId = 1;

export const activeTab = (): Tab | undefined => tabs.value.find((t) => t.id === active.value);

function folderTab(path: string, name: string): Tab {
  return { id: nextId++, kind: "folder", path, name, state: null };
}

const toolTab = (kind: ToolKind): Tab => ({ id: nextId++, kind, path: "", name: "", state: null });

/** The queue is on screen: its tab is the one shown (design boards 61 and 110). */
export const queueShown = (): boolean => activeTab()?.kind === "queue";

/** The tag manager is on screen (design board 38). */
export const tagsShown = (): boolean => activeTab()?.kind === "tags";

/** The duplicates are on screen (design board 12). */
export const duplicatesShown = (): boolean => activeTab()?.kind === "duplicates";

/** The review screen is on screen (design board 4). */
export const reviewShown = (): boolean => activeTab()?.kind === "review";

/** "Images for a tag" is on screen (board 27). It is not kept between runs. */
export const tagMatchShown = (): boolean => activeTab()?.kind === "tagmatch";

/** The history of undo is on screen (board 42). */
export const historyShown = (): boolean => activeTab()?.kind === "history";

/** The file log is on screen (board 62). */
export const fileLogShown = (): boolean => activeTab()?.kind === "filelog";

/** The look-alike groups are on screen (board 11). */
export const lookalikesShown = (): boolean => activeTab()?.kind === "lookalikes";

/** The Sequences tab is on screen (board 125). */
export const sequencesShown = (): boolean => activeTab()?.kind === "sequences";

/** The Batches tab is on screen (board 52). */
export const batchesShown = (): boolean => activeTab()?.kind === "batches";

/** The Descriptions tab is on screen (board 96). */
export const descriptionsShown = (): boolean => activeTab()?.kind === "descriptions";

/** A find similar tab is on screen (board 25): its ID, or undefined. */
export function similarShown(): number | undefined {
  const tab = activeTab();
  return tab?.kind === "similar" ? tab.id : undefined;
}

/** A tool lies over the browser: the settings, or a tab other than a folder's (a tool or a find similar). */
export function toolShown(): boolean {
  const kind = activeTab()?.kind;
  return set.open.value || (kind !== undefined && kind !== "folder");
}

/** The active folder tab as it is now: its folder and its order. */
function described(t: Tab): Tab {
  if (t.kind !== "folder" || t.id !== active.value) return t;
  const loc = s.location.value;
  return { ...t, path: loc?.dir.path ?? t.path, name: loc?.dir.name ?? t.name };
}

/** Puts a tab after the active one. */
function insert(t: Tab): void {
  const list = [...tabs.value];
  const at = list.findIndex((x) => x.id === active.value);
  list.splice(at < 0 ? list.length : at + 1, 0, t);
  tabs.value = list;
}

/** The active tab keeps its part of the state before another is shown. */
function stash(): void {
  tabs.value = tabs.value.map((t) =>
    t.id === active.value && t.kind === "folder" ? { ...described(t), state: s.save() } : t,
  );
}

/** Shows a tab: a tool, or a folder with its state, or the folder a new tab opens. Resolves once a folder is open. */
function show(t: Tab): Promise<void> {
  set.open.value = t.kind === "settings";
  if (t.kind === "tags") void tagman.load();
  if (t.kind === "duplicates") void dupes.lookAgain();
  if (t.kind === "review") void review.open();
  else review.hide();
  if (t.kind === "history") void undo.load();
  if (t.kind === "filelog") void fv.load();
  if (t.kind === "batches") void batchlist.load();
  if (t.kind === "descriptions") void dv.open();
  if (t.kind === "sequences") void seqlist.open();
  if (t.kind === "lookalikes") void lookalikes.open();
  else lookalikes.hide();
  if (t.kind !== "folder") return Promise.resolve();
  if (t.state) {
    s.load(t.state);
    return Promise.resolve();
  }
  s.load(s.blank());
  if (t.path) return s.openNearest(t.path);
  s.openStart();
  return Promise.resolve();
}

/** Shows another tab. The viewer closes first: it belongs to the tab it was opened in. Resolves once it is shown. */
export function activate(id: number): Promise<void> {
  const next = tabs.value.find((t) => t.id === id);
  if (!next || id === active.value) return Promise.resolve();
  if (viewer.isOpen()) viewer.close();
  stash();
  previous = active.value;
  active.value = id;
  return show(next);
}

/** Opens a folder in a new tab after the active one; resolves once the folder is open. */
export function openFolder(path: string, name: string): Promise<void> {
  const t = folderTab(path, name);
  insert(t);
  return activate(t.id);
}

/** A new tab in the folder that is open (Ctrl+T). */
export function newTab(): void {
  const here = s.location.value?.dir ?? s.startDir();
  if (here) void openFolder(here.path, here.name);
}

/** Shows a tool in its own tab; there is never a second one of it. */
function openTool(kind: ToolKind): void {
  const open = tabs.value.find((t) => t.kind === kind);
  if (open) {
    void activate(open.id);
    return;
  }
  const t = toolTab(kind);
  insert(t);
  void activate(t.id);
}

/** Shows the settings, in their own tab, at the section last shown. */
export const openSettings = (): void => openTool("settings");

/** Shows the settings at a section, or a sub-page of it (board 98): every way in names its section. */
export function openSettingsAt(section: set.Section, sub: set.Subpage | null = null): void {
  set.goTo(section, sub);
  openTool("settings");
}

/** Shows the queue, in its own tab (design boards 61 and 110); the tray then stops asking for attention for what failed (board 33). */
export function openQueue(): void {
  openTool("queue");
  void api.queueSeen().catch(() => undefined); // the tray stops asking for attention
}

/** Closes the queue's tab: its second Escape (board 113, D7). */
export function closeQueue(): void {
  const open = tabs.value.find((t) => t.kind === "queue");
  if (open) close(open.id);
}

/** Shows the queue at a section (board 110): every segment of the status bar names its section. */
export function openQueueAt(section: queuenav.Section): void {
  queuenav.goTo(section);
  openQueue();
}

/** Shows the tag manager in its own tab, on a tag when one is given (design board 38). */
export function openTags(tag = 0): void {
  tagman.openOn(tag);
  openTool("tags");
}

/** Closes the tag manager's tab. */
export function closeTags(): void {
  const open = tabs.value.find((t) => t.kind === "tags");
  if (open) close(open.id);
}

/** Shows the duplicates in their own tab (design board 12). */
export const openDuplicates = (): void => openTool("duplicates");

/** Closes the duplicates' tab. */
export function closeDuplicates(): void {
  const open = tabs.value.find((t) => t.kind === "duplicates");
  if (open) close(open.id);
}

/** Shows the review screen in its own tab (design board 4). */
export const openReview = (): void => openTool("review");

/** Shows the review screen on a tag's suggestions (board 38). */
export function reviewTag(tag: number): void {
  review.openOn("suggested", review.tagKey(tag));
  openTool("review");
}

/** Shows the review screen on one group, with a file under the cursor when it is given (board 39). */
export function reviewGroup(kind: api.ReviewKind, key: string, file?: number): void {
  review.openOn(kind, key, false, file);
  openTool("review");
}

/** Shows the review screen's New names filtered to those that came with a site (board 38). */
export function reviewSiteNames(): void {
  review.openOn("unresolved", "", true);
  openTool("review");
}

/** "Find images for this tag" (board 27): its tab, looking afresh for the tag. */
export function findImagesFor(tag: number): void {
  void tagmatch.find(tag);
  openTool("tagmatch");
}

/** Closes the tab of the images for a tag. */
export function closeTagMatch(): void {
  const open = tabs.value.find((t) => t.kind === "tagmatch");
  if (open) close(open.id);
}

/** Shows the history of undo in its own tab (board 42): from "Show history" in the menus, a toast, and Settings › Data. */
export const openHistory = (): void => openTool("history");

/** Closes the history's tab. */
export function closeHistory(): void {
  const open = tabs.value.find((t) => t.kind === "history");
  if (open) close(open.id);
}

/** Shows History with a step chosen: "Show its step in History" in the file log (board 62). */
export function showStep(step: number): void {
  undo.chosen.value = step;
  openHistory();
}

/** Shows the file log in its own tab (board 62), on today, or on one undo step's entries: from Settings › Files and a step of History. */
export function openFileLog(step = 0): void {
  fv.openOn(step);
  if (fileLogShown()) void fv.load();
  else openTool("filelog");
}

/** Closes the file log's tab. */
export function closeFileLog(): void {
  const open = tabs.value.find((t) => t.kind === "filelog");
  if (open) close(open.id);
}

/** Shows Settings › Models (boards 98 and 99): from every Open Models, the status pill, About and the tag manager's Taggers. */
export const openModels = (): void => openSettingsAt("models");

/** Shows the comparison of the taggers, a sub-page of Settings › Models (boards 47 and 98): from "Compare taggers" in Models. */
export const openCompare = (): void => openSettingsAt("models", "compare");

/** Shows the look-alike groups in their own tab (board 11). */
export const openLookalikes = (): void => openTool("lookalikes");

/** Closes the look-alike groups' tab. */
export function closeLookalikes(): void {
  const open = tabs.value.find((t) => t.kind === "lookalikes");
  if (open) close(open.id);
}

/** Shows the suggested sequences in their own tab (board 125), from "This might be a sequence" in the sidebar. */
export const openSequences = (): void => openTool("sequences");

/** Closes the Sequences tab. */
export function closeSequences(): void {
  const open = tabs.value.find((t) => t.kind === "sequences");
  if (open) close(open.id);
}

/** The folder tab the Batches tab was opened from: a batch opens there (board 52). */
let batchesFrom = 0;

/** Shows every batch in its own tab (board 52), from "All batches" in the sidebar. */
export function openBatches(): void {
  const from = activeTab();
  if (from?.kind === "folder") batchesFrom = from.id;
  openTool("batches");
}

/** Shows every description in its own tab (board 96): from the viewer's "All descriptions", the Queue's "Show them", or the search field's "Search in the descriptions" with its text. */
export function openDescriptions(text?: string): void {
  const already = descriptionsShown();
  dv.begin(text);
  openTool("descriptions");
  if (already && text !== undefined) void dv.load();
}

/** "Find descriptions like this tag" (board 111, D12): the Descriptions tab in Meaning, with the tag's passage as the sentence. */
export function findDescriptionsLike(tag: api.Tag): void {
  const already = descriptionsShown();
  dv.beginLike(passageOf(tag));
  openTool("descriptions");
  if (already) void dv.load();
}

/** Closes the Descriptions tab. */
export function closeDescriptions(): void {
  const open = tabs.value.find((t) => t.kind === "descriptions");
  if (open) close(open.id);
}

/** Closes the Batches tab. */
export function closeBatches(): void {
  const open = tabs.value.find((t) => t.kind === "batches");
  if (open) close(open.id);
}

/** Opens a batch of the Batches tab: in a new tab, or in the folder tab the list was opened from, the last one when that is gone; with the cursor in its label's field to rename it. The Batches tab stays. */
export async function openListedBatch(batch: api.Batch, how: "here" | "newTab" | "rename"): Promise<void> {
  if (how === "newTab") await newTabHere();
  else {
    const from = tabs.value.find((t) => t.id === batchesFrom && t.kind === "folder");
    await (from ? activate(from.id) : toFolderTab());
  }
  if (how === "rename") sources.rename(batch);
  else sources.open(batch);
}

/** A tab for find similar or a group's files, after the active one; never kept between runs. */
function similarTab(): Tab {
  const t: Tab = { id: nextId++, kind: "similar", path: "", name: "", state: null };
  insert(t);
  void activate(t.id);
  return t;
}

/** Opens find similar in a tab of its own (board 25): one file, or images like several. */
export function openSimilar(asked: similar.Asked): void {
  if (asked.files.length === 0) return;
  void similar.begin(similarTab().id, asked);
}

/** Opens Like this palette in find similar's tab (board 80): the files whose colours are like one picture's. */
export function openPalette(asked: similar.Asked): void {
  if (asked.files.length === 1) void similar.beginPalette(similarTab().id, asked);
}

/** Opens a new tab in a folder and searches the whole library from it (board 79): a colour picked in the viewer, best match first. */
export async function openSearchIn(dir: string, search: (f: Filter) => Filter): Promise<void> {
  await openFolder(dir, dir.slice(dir.lastIndexOf("\\") + 1));
  s.changeFilter(search(s.filter.value));
}

/** Opens the search with an image from outside the library in find similar's tab (board 72). */
export function openOutside(img: api.OutsideImage, from: { dir: number; dirName: string }): void {
  void similar.beginOutside(similarTab().id, img, from);
}

/** Opens a look-alike group's files as a view in a tab of their own (board 11), or other files under a view's own title. */
export function openGroupView(rows: readonly api.FileRow[], view?: similar.GroupView): void {
  if (rows.length > 0) similar.showGroup(similarTab().id, rows, view);
}

/** The active tab, made a folder tab first when a tool is shown: the last folder tab, else a new one at the home folder. */
export async function toFolderTab(): Promise<void> {
  if (activeTab()?.kind === "folder") return;
  const folder = [...tabs.value].reverse().find((t) => t.kind === "folder");
  if (folder) return activate(folder.id);
  const home = homeFolder();
  if (home) await openFolder(home.path, home.name);
}

/** Opens a collection in the tab (board 40): its files from every folder, over the folder the tab is in. */
export async function showCollection(id: number): Promise<void> {
  if (viewer.isOpen()) viewer.close();
  await toFolderTab();
  s.showCollection(id);
}

/** Opens a new tab on the folder the active one is in, and waits until it is there. */
export async function newTabHere(): Promise<void> {
  const home = homeFolder();
  if (home) await openFolder(home.path, home.name);
}

/** Opens a collection in a new tab, on the folder the active one is in. */
export async function showCollectionInNewTab(id: number): Promise<void> {
  await newTabHere();
  s.showCollection(id);
}

/** Closes the review's tab. */
export function closeReview(): void {
  const open = tabs.value.find((t) => t.kind === "review");
  if (open) close(open.id);
}

/** Opens a file in the viewer from a tool: a new tab on its folder, then the viewer on it; look only when the folder does not show it. */
export async function showFile(id: number): Promise<void> {
  let path = "";
  if (!(await s.attempt(async () => (path = (await api.detail(id)).path)))) return;
  const cut = path.lastIndexOf("\\");
  if (cut < 0) return;
  const dir = cut === 2 ? path.slice(0, 3) : path.slice(0, cut); // a file at the top of a drive: "D:\"
  await openFolder(dir, dir.slice(dir.lastIndexOf("\\") + 1));
  viewer.openInItsFolder(id);
}

/** The folder the files of a tag are shown in: the last folder tab's, else the start folder. */
function homeFolder(): { path: string; name: string } | undefined {
  const folder = [...tabs.value].reverse().find((t) => t.kind === "folder" && t.path !== "");
  if (folder) return described(folder);
  return s.startDir();
}

/** Opens a new tab with the files of a tag: the folder with everything below it, filtered by the tag. */
export function showTagged(tag: number): Promise<void> {
  return showTaggedWith([tag]);
}

/** Opens a new tab with the files that have every one of the tags, such as a character and an artist who drew it (board 38). */
export async function showTaggedWith(tags: readonly number[]): Promise<void> {
  const home = homeFolder();
  if (!home) return;
  await openFolder(home.path, home.name);
  s.setExpanded(true);
  for (const tag of tags) if (!s.filter.value.tags.includes(tag)) s.toggleTagFilter(tag);
}

/** Opens a new tab on the open folder, a library folder, showing the files of a batch (board 36). */
export async function showBatch(batch: api.Batch): Promise<void> {
  const here = s.location.value?.dir;
  if (!here) return;
  await openFolder(here.path, here.name);
  sources.open(batch);
}

/** Closes the settings' tab, or only the screen when the settings were shown without one. */
export function closeSettings(): void {
  const open = tabs.value.find((t) => t.kind === "settings");
  if (open) close(open.id);
  else set.hide();
}

/** The tab shown after the active one closes: the one shown before it, else its neighbour. */
function successor(rest: readonly Tab[], at: number): Tab | undefined {
  return rest.find((t) => t.id === previous) ?? rest[Math.min(at, rest.length - 1)];
}

/** Closes a tab. Closing the last one opens a new tab at the start folder; the window stays. */
export function close(id: number): void {
  const at = tabs.value.findIndex((t) => t.id === id);
  if (at < 0) return;
  const rest = tabs.value.filter((t) => t.id !== id);
  similar.forget(id);
  if (id !== active.value) {
    tabs.value = rest;
    return;
  }
  if (viewer.isOpen()) viewer.close();
  const start = s.startDir();
  const next = successor(rest, at) ?? folderTab(start?.path ?? "", start?.name ?? "");
  tabs.value = rest.length > 0 ? rest : [next];
  previous = 0;
  active.value = next.id;
  void show(next);
}

export const closeActive = (): void => close(active.value);

/** Shows the tab to the right (1) or the left (-1), round the end. */
export function step(by: -1 | 1): void {
  const list = tabs.value;
  const at = list.findIndex((t) => t.id === active.value);
  const next = list[(at + by + list.length) % list.length];
  if (next) void activate(next.id);
}

// ---- kept between runs ----

const tabKinds: readonly TabKind[] = [
  "folder",
  "settings",
  "queue",
  "tags",
  "duplicates",
  "review",
  "history",
  "filelog",
  "lookalikes",
  "sequences",
  "batches",
  "descriptions",
];
const isTabKind = (kind: unknown): kind is TabKind => tabKinds.some((k) => k === kind);

/** The tabs that keep their choices between runs. */
const keepsList = (kind: TabKind): boolean => kind === "batches" || kind === "descriptions";

/** What a tab keeps of its list; none for most. */
function listOf(kind: TabKind): string | undefined {
  if (kind === "batches") return batchlist.kept();
  return kind === "descriptions" ? dv.kept() : undefined;
}

/** The tabs of runs before board 98, Models and Compare the taggers: now the settings' tab. */
const settingsOf = (kind: unknown): unknown => (kind === "models" || kind === "compare" ? "settings" : kind);

function keptTab(v: unknown): KeptTab | null {
  if (typeof v !== "object" || v === null) return null;
  const kind: unknown = settingsOf(Reflect.get(v, "kind"));
  const path: unknown = Reflect.get(v, "path");
  const name: unknown = Reflect.get(v, "name");
  const list: unknown = Reflect.get(v, "list");
  if (!isTabKind(kind)) return null;
  if (typeof path !== "string" || typeof name !== "string") return null;
  if (kind === "folder" && path === "") return null;
  return keepsList(kind) && typeof list === "string" ? { kind, path, name, list } : { kind, path, name };
}

/** The tabs with a tool kept once, at its first place: a run before board 98 may have kept Models and the settings both. */
const onceEach = (list: readonly KeptTab[]): KeptTab[] =>
  list.filter((t, i) => t.kind === "folder" || list.findIndex((o) => o.kind === t.kind) === i);

/** Reads a stored record; null when there is none or it does not parse. A tab that does not read is left out. */
export function parse(text: string): Stored | null {
  let v: unknown;
  try {
    v = JSON.parse(text);
  } catch {
    return null;
  }
  if (typeof v !== "object" || v === null) return null;
  const list: unknown = Reflect.get(v, "tabs");
  const at: unknown = Reflect.get(v, "active");
  if (!Array.isArray(list)) return null;
  const read = list.map(keptTab);
  const wanted = typeof at === "number" && Number.isInteger(at) ? read[at] : undefined;
  const kept = onceEach(read.filter((t): t is KeptTab => t !== null));
  if (kept.length === 0) return null;
  const index = wanted ? kept.findIndex((t) => t === wanted || (t.kind !== "folder" && t.kind === wanted.kind)) : 0;
  return { active: Math.max(0, index), tabs: kept };
}

/** What is stored: every tab's folder and order, and which one is shown. */
export function record(): string {
  const list = tabs.value.filter((t) => t.kind !== "similar").map(described);
  const kept: KeptTab[] = list.map(({ kind, path, name }) => {
    const kept = listOf(kind);
    return kept === undefined ? { kind, path, name } : { kind, path, name, list: kept };
  });
  const out: Stored = {
    active: Math.max(
      0,
      list.findIndex((t) => t.id === active.value),
    ),
    tabs: kept,
  };
  return JSON.stringify(out);
}

/** Stores the record a moment after each change. A failed save is let go: the next change saves again. */
function keep(stored: string): void {
  let last = stored;
  let timer: ReturnType<typeof setTimeout> | undefined;
  effect(() => {
    const now = record();
    if (now === last) return;
    last = now;
    clearTimeout(timer);
    timer = setTimeout(() => void api.saveTabs(now).catch(() => undefined), SAVE_MS);
  });
}

/** Opens the tabs of the last run, or one tab at the start folder; then keeps them. Given to state.start. */
export function start(boot: api.BootInfo | null): void {
  const stored = boot?.settings?.tabs ?? "";
  const kept = parse(stored);
  const list: Tab[] = kept ? kept.tabs.map((k) => ({ ...k, id: nextId++, state: null })) : [folderTab("", "")];
  for (const k of kept?.tabs ?? []) {
    if (k.list === undefined) continue;
    if (k.kind === "batches") batchlist.restore(k.list);
    else if (k.kind === "descriptions") dv.restore(k.list);
  }
  const first = list[kept?.active ?? 0] ?? list[0];
  if (!first) return;
  tabs.value = list;
  active.value = first.id;
  void show(first);
  keep(stored);
}
