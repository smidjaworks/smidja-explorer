// The open tabs (ADR 0022). A tab is a folder, with its own history,
// filter, selection and place in the list, or a tool: the settings, the
// queue, the tag manager, the duplicates, the review, the sequences, the batches or the extensions, at most one tab of each. The
// active folder tab lives in the signals of state.ts and the modules beside it (tabstate.ts); a tab that is left keeps its part as a TabState and gets it back,
// read again from the disk, when it is shown. The list of tabs, with each
// one's folder, is stored and comes back at the next start. The order of a
// folder is the folder's, not the tab's (ADR 0035). A pinned tab (board 148)
// stands first with the other pinned ones and is closed by nothing until it is
// unpinned; a tab's menu also closes the tabs on a side of it, or the others.
// An extension's tab place opens a tab of kind extension (board 197), one a
// place and aim, kept between runs with its aim as a folder's tab keeps its
// folder.
//
// This module knows no screen. A screen that opens in a tab registers what
// its tab does (`screen`): what happens when the tab comes on screen or
// leaves it, what it is opened on, what it keeps between runs. The viewer,
// which lies over the tab it was opened in, registers how it closes (`over`).
// tabscreens.ts loads every screen, so each is registered before a tab opens.

import { baseName, lastPart } from "./folderpath";
import { effect, signal } from "@preact/signals";
import * as api from "./api";
import type { Filter } from "./filter";
import type { Section as QueueSection } from "./queuenav";
import * as set from "./settings";
import type { Asked, FaceLook, GroupView } from "./similar";
import * as sources from "./sources";
import * as s from "./state";
import * as boot from "./boot";
import * as filtering from "./filtering";
import * as tabstate from "./tabstate";
import type { TabState } from "./tabstate";
import * as undo from "./undo";

export type TabKind = "folder" | ToolKind | "similar" | "extension";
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
  | "faces"
  | "sequences"
  | "tagmatch"
  | "batches"
  | "descriptions"
  | "extensions"
  | "guide";

/** What is kept of a tab between runs. */
export interface KeptTab {
  kind: TabKind;
  /** The folder; empty for a tool; an extension's tab's place and aim (extensionTabPath). */
  path: string;
  /** The folder's name, for the tab's label before it is shown. */
  name: string;
  /** The Batches tab's sort and filters (board 52), the Descriptions tab's choices (board 96), the Guide's article and section (board 139); absent for any other tab. */
  list?: string;
  /** The tab is pinned (board 148): it stands with the pinned ones at the left and nothing closes it. Absent for a tab that is not. */
  pinned?: boolean;
  /** The folder it was on before NSFW files were hidden, and the one above it was taken to (board 233): shown again, it goes back unless it was moved since. */
  was?: LeftFolder;
}

/** The folder a tab was taken out of as it is marked NSFW: its path and name, and where the tab was taken. */
export interface LeftFolder {
  path: string;
  name: string;
  at: string;
}

export interface Tab extends KeptTab {
  id: number;
  /** Its state while it is hidden; null for a tab not shown yet, which opens `path`. */
  state: TabState | null;
  /** The file the viewer showed over this folder tab when another tab was shown: it opens again with the tab. */
  viewing?: number;
  /** Its state in the folder it was taken out of (`was`): its place in the list and its history. */
  wasState?: TabState;
}

/** What a screen does for its tab. Every part is optional: a tab whose screen has none only shows. */
export interface TabScreen {
  /** Its tab comes on screen. */
  shown?: () => void;
  /** Another tab comes on screen in its place. */
  hidden?: () => void;
  /** Its tab is on screen already and was opened on something else: it reads again. */
  again?: () => void;
  /** What it keeps of its choices between runs, and how it takes them back at the start. */
  kept?: () => string;
  restore?: (list: string) => void;
  /** Asked before its tab closes: true keeps it open while a question is asked of something not saved; `then` closes it after the answer. */
  holds?: (then: () => void) => boolean;
  /** A tab of it was closed. */
  closed?: (tab: number) => void;
}

/** What the review's tab is opened on: a tag's suggestions (board 38), one group with a file under the cursor (board 39), or the new names that came with a site. */
export type ReviewOn = { tag: number } | { kind: api.ReviewKind; key: string; file?: number } | { siteNames: true };

/** What a find similar tab is opened on: files to find the like of, a picture's palette, an image from outside the library, or files to show as they are. */
export type SimilarOn =
  | { how: "similar"; asked: Asked }
  | { how: "palette"; asked: Asked }
  | { how: "face"; asked: Asked; face: Omit<FaceLook, "boxes"> }
  | { how: "outside"; img: api.OutsideImage; from: { dir: number; dirName: string } }
  | { how: "group"; rows: readonly api.FileRow[]; view?: GroupView };

/** What a tab of a kind is opened on; its screen is pointed at it (`aim`) before the tab shows. */
export interface OpenedOn {
  queue: QueueSection;
  /** The tag, or 0 for none. */
  tags: number;
  review: ReviewOn;
  /** The tag to find images for. */
  tagmatch: number;
  /** An undo step, or 0 for today. */
  filelog: number;
  /** The text to search the descriptions for, if any. */
  descriptions: string | undefined;
  similar: SimilarOn;
  /** The set of faces to show, or undefined for the one shown last. */
  faces: api.FaceSet | undefined;
  /** The Extensions tab's view (board 223): Discover, Installed or Updates; undefined for the one shown last. */
  extensions: ExtensionsView | undefined;
  /** The article and its section (board 138): F1's, a Learn more's, a line of Help; undefined for the one read last. */
  guide: GuidePlace | undefined;
}

/** A place in the user guide: an article by its ID ("guide.views") and a section of it, or none for its top. */
export interface GuidePlace {
  id: string;
  section?: string;
}

/** The views of the Extensions tab, in its column's order (board 223). */
export type ExtensionsView = "discover" | "installed" | "updates";

/** A screen whose tab is opened on something is pointed at it; the tab's id says which tab, for the kinds with several. */
type Aimed<K> = K extends keyof OpenedOn ? { aim: (on: OpenedOn[K], tab: number) => void } : unknown;

/** The kinds of tab whose screen registers. A folder's tab has none: state.ts holds it; the settings and the history are reached directly. */
export type ScreenKind = Exclude<TabKind, "folder" | "settings" | "history" | "extension">;

/** Every screen, by the kind of its tab. */
type Screens = { [K in ScreenKind]: TabScreen & Aimed<K> };

const screens: Partial<Screens> = {};

/** A screen's module registers what its tab does. The last to register a kind holds it. */
export function screen<K extends ScreenKind>(kind: K, does: Screens[K]): void {
  screens[kind] = does;
}

const HAS_SCREEN: Readonly<Record<ScreenKind, true>> = {
  queue: true,
  tags: true,
  duplicates: true,
  review: true,
  filelog: true,
  lookalikes: true,
  faces: true,
  sequences: true,
  tagmatch: true,
  batches: true,
  descriptions: true,
  similar: true,
  extensions: true,
  guide: true,
};
const isScreenKind = (kind: string): kind is ScreenKind => kind in HAS_SCREEN;

/** Every kind of tab whose screen registers. */
export const SCREEN_KINDS: readonly ScreenKind[] = Object.keys(HAS_SCREEN).filter(isScreenKind);

/** Whether a kind's screen is registered: its module is loaded. */
export const screened = (kind: ScreenKind): boolean => screens[kind] !== undefined;

/** What a kind's screen does for its tab; nothing for a kind without one, or while its module is not loaded. */
const screenOf = (kind: TabKind): TabScreen | undefined => (isScreenKind(kind) ? screens[kind] : undefined);

/** What lies over a folder tab: the viewer. It goes before another tab is shown, and comes back with its tab. */
export interface Over {
  /** Closes it. */
  close: () => void;
  /** The file it shows over the folder's own files, kept with the tab; undefined when it shows nothing to keep. */
  kept: () => number | undefined;
  /** Opens it again on the file kept, when the folder still has it. */
  restore: (file: number) => void;
}

let lying: Over = { close: () => undefined, kept: () => undefined, restore: () => undefined };

const closeOver = (): void => lying.close();

/** The viewer registers how it closes, what of it a tab keeps, and how it comes back: it lies over the tab it was opened in. */
export function over(it: Over): void {
  lying = it;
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

/** The Faces tab is on screen (board 151). */
export const facesShown = (): boolean => activeTab()?.kind === "faces";

/** The Sequences tab is on screen (board 125). */
export const sequencesShown = (): boolean => activeTab()?.kind === "sequences";

/** The Batches tab is on screen (board 52). */
export const batchesShown = (): boolean => activeTab()?.kind === "batches";

/** The Descriptions tab is on screen (board 96). */
export const descriptionsShown = (): boolean => activeTab()?.kind === "descriptions";

/** The Extensions tab is on screen (board 223). */
export const extensionsShown = (): boolean => activeTab()?.kind === "extensions";

/** The Guide tab is on screen (board 139). */
export const guideShown = (): boolean => activeTab()?.kind === "guide";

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

/** How many of the tabs are pinned: they stand first. */
export const pinnedCount = (list: readonly KeptTab[]): number => list.filter((t) => t.pinned === true).length;

/** The tabs with the pinned ones first, each part in the order it had. */
export const pinnedFirst = <T extends KeptTab>(list: readonly T[]): T[] => [
  ...list.filter((t) => t.pinned === true),
  ...list.filter((t) => t.pinned !== true),
];

/** The tabs with one pinned or unpinned: it moves to the end of the pinned ones, or to the first place after them. */
export function withPinned(list: readonly Tab[], id: number, pinned: boolean): readonly Tab[] {
  const tab = list.find((t) => t.id === id);
  if (!tab || (tab.pinned === true) === pinned) return list;
  const rest = list.filter((t) => t.id !== id);
  const at = pinnedCount(rest);
  return [...rest.slice(0, at), { ...tab, pinned }, ...rest.slice(at)];
}

/** Which tabs a command of a tab's menu closes: those left of it, right of it, or all but it. */
export type CloseSide = "left" | "right" | "others";

/** The tabs a command of a tab's menu would close, by id: those on the side of the tab, never a pinned one. */
export function closedBy(list: readonly Tab[], id: number, side: CloseSide): number[] {
  const at = list.findIndex((t) => t.id === id);
  if (at < 0) return [];
  const sides: Readonly<Record<CloseSide, (i: number) => boolean>> = {
    left: (i) => i < at,
    right: (i) => i > at,
    others: (i) => i !== at,
  };
  return list.filter((t, i) => sides[side](i) && t.pinned !== true).map((t) => t.id);
}

/** Where a new tab goes: after the active one, and never among the pinned ones. */
export function placeForNew(list: readonly Tab[], activeId: number): number {
  const at = list.findIndex((x) => x.id === activeId);
  return Math.max(at < 0 ? list.length : at + 1, pinnedCount(list));
}

/** Puts a tab after the active one, past the pinned ones. */
function insert(t: Tab): void {
  const list = [...tabs.value];
  list.splice(placeForNew(list, active.value), 0, t);
  tabs.value = list;
}

/** The active tab keeps its part of the state before another is shown, with the file the viewer showed over it. */
function stash(viewing: number | undefined): void {
  tabs.value = tabs.value.map((t) =>
    t.id === active.value && t.kind === "folder"
      ? withViewing({ ...described(t), state: tabstate.save() }, viewing)
      : t,
  );
}

/** A tab with the file the viewer showed over it, or without one. */
function withViewing(t: Tab, viewing: number | undefined): Tab {
  const { viewing: _was, ...rest } = t;
  return viewing === undefined ? rest : { ...rest, viewing };
}

/** A folder tab shown again opens the viewer again on the file it showed, once. */
function viewAgain(t: Tab): void {
  if (t.viewing === undefined) return;
  const file = t.viewing;
  tabs.value = tabs.value.map((x) => (x.id === t.id ? withViewing(x, undefined) : x));
  lying.restore(file);
}

/** Shows a tab: a tool, or a folder with its state, or the folder a new tab opens. Resolves once a folder is open, to whether it is the one shown (state.ts). */
function show(t: Tab): Promise<boolean> {
  set.open.value = t.kind === "settings";
  for (const kind of SCREEN_KINDS) if (kind !== t.kind) screens[kind]?.hidden?.();
  screenOf(t.kind)?.shown?.();
  if (t.kind === "history") void undo.load();
  if (t.kind !== "folder") return Promise.resolve(true);
  if (t.state) {
    tabstate.load(t.state);
    viewAgain(t);
    return Promise.resolve(true);
  }
  tabstate.load(tabstate.blank());
  if (t.path) return s.openNearest(t.path);
  s.openStart();
  return Promise.resolve(true);
}

/** Shows another tab. The viewer closes first: it belongs to the tab it was opened in. Resolves once it is shown, to whether it is the one shown then. */
export function activate(id: number): Promise<boolean> {
  const next = tabs.value.find((t) => t.id === id);
  if (!next || id === active.value) return Promise.resolve(next !== undefined);
  const viewing = lying.kept();
  closeOver();
  stash(viewing);
  previous = active.value;
  active.value = id;
  return show(next);
}

/**
 * Opens a folder in a new tab after the active one. Resolves once the folder is open to true, or to false when it
 * could not be shown or another tab was chosen while it was read: what is done next to the folder is then not done.
 */
export function openFolder(path: string, name: string): Promise<boolean> {
  const t = folderTab(path, name);
  insert(t);
  return activate(t.id);
}

/** A new tab in the folder that is open (Ctrl+T). */
export function newTab(): void {
  const here = s.location.value?.dir ?? boot.startDir();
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
export const closeQueue = (): void => leaveTool("queue");

/** Shows the queue at a section (board 110): every segment of the status bar names its section. */
export function openQueueAt(section: QueueSection): void {
  screens.queue?.aim(section, 0);
  openQueue();
}

/** Shows the tag manager in its own tab, on a tag when one is given (design board 38). */
export function openTags(tag = 0): void {
  screens.tags?.aim(tag, 0);
  openTool("tags");
}

/** Closes the tag manager's tab. */
export const closeTags = (): void => leaveTool("tags");

/** Shows the duplicates in their own tab (design board 12). */
export const openDuplicates = (): void => openTool("duplicates");

/** Closes the duplicates' tab. */
export const closeDuplicates = (): void => leaveTool("duplicates");

/** Shows a tool pointed at something: the screen of a tab shown already reads again, any other as it comes on screen. */
function openAimed(kind: ScreenKind & ToolKind): void {
  if (activeTab()?.kind === kind) screens[kind]?.again?.();
  else openTool(kind);
}

/** Shows the review screen in its own tab (design board 4). */
export const openReview = (): void => openAimed("review");

/** Shows the review screen on a tag's suggestions (board 38). */
export function reviewTag(tag: number): void {
  screens.review?.aim({ tag }, 0);
  openReview();
}

/** Shows the review screen on one group, with a file under the cursor when it is given (board 39). */
export function reviewGroup(kind: api.ReviewKind, key: string, file?: number): void {
  screens.review?.aim(file === undefined ? { kind, key } : { kind, key, file }, 0);
  openReview();
}

/** Shows the review screen's New names filtered to those that came with a site (board 38). */
export function reviewSiteNames(): void {
  screens.review?.aim({ siteNames: true }, 0);
  openReview();
}

/** "Find images for this tag" (board 27): its tab, looking afresh for the tag. */
export function findImagesFor(tag: number): void {
  screens.tagmatch?.aim(tag, 0);
  openTool("tagmatch");
}

/** Closes the tab of the images for a tag. */
export const closeTagMatch = (): void => leaveTool("tagmatch");

/** Shows the history of undo in its own tab (board 42): from "Show history" in the menus, a toast, and Settings › Backup and transfer. */
export const openHistory = (): void => openTool("history");

/** Closes the history's tab. */
export const closeHistory = (): void => leaveTool("history");

/** Shows History with a step chosen: "Show its step in History" in the file log (board 62). */
export function showStep(step: number): void {
  undo.chosen.value = step;
  openHistory();
}

/** Shows the file log in its own tab (board 62), on today, or on one undo step's entries: from Settings › Files and a step of History. */
export function openFileLog(step = 0): void {
  screens.filelog?.aim(step, 0);
  openAimed("filelog");
}

/** Closes the file log's tab. */
export const closeFileLog = (): void => leaveTool("filelog");

/** Shows Settings › Models (boards 98 and 99): from every Open Models, the status pill, About and the tag manager's Taggers. */
export const openModels = (): void => openSettingsAt("models");

/** Shows the comparison of the taggers, a sub-page of Settings › Models (boards 47 and 98): from "Compare taggers" in Models. */
export const openCompare = (): void => openSettingsAt("models", "compare");

/** Shows the look-alike groups in their own tab (board 11). */
export const openLookalikes = (): void => openTool("lookalikes");

/** Closes the look-alike groups' tab. */
export const closeLookalikes = (): void => leaveTool("lookalikes");

/** Shows the Faces tab (board 151): on a set of faces when one is given, else on the set shown last. */
export function openFaces(on?: api.FaceSet): void {
  screens.faces?.aim(on, 0);
  openTool("faces");
}

/** Closes the Faces tab. */
export const closeFaces = (): void => leaveTool("faces");

/** Shows the suggested sequences in their own tab (board 125), from "This might be a sequence" in the sidebar. */
export const openSequences = (): void => openTool("sequences");

/** Closes the Sequences tab. */
export const closeSequences = (): void => leaveTool("sequences");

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
  screens.descriptions?.aim(text, 0);
  openTool("descriptions");
  if (already && text !== undefined) screens.descriptions?.again?.();
}

/** Closes the Descriptions tab. */
export const closeDescriptions = (): void => leaveTool("descriptions");

/** Closes the Batches tab. */
export const closeBatches = (): void => leaveTool("batches");

/** Shows the Extensions tab (board 223), at a view when one is given, else at the one shown last: from Tools, the sidebar, Ctrl+Shift+X and every notice about extensions. */
export function openExtensions(view?: ExtensionsView): void {
  screens.extensions?.aim(view, 0);
  openAimed("extensions");
}

/** Closes the Extensions tab. */
export const closeExtensions = (): void => leaveTool("extensions");

/** Shows the Guide tab (board 138): one at most, at an article and its section when one is given, else at the one read last; from F1, Help and Learn more. */
export function openGuide(place?: GuidePlace): void {
  screens.guide?.aim(place, 0);
  openAimed("guide");
}

/** Closes the Guide tab. */
export const closeGuide = (): void => leaveTool("guide");

/** Opens a batch of the Batches tab: in a new tab, or in the folder tab the list was opened from, the last one when that is gone; with the cursor in its label's field to rename it. The Batches tab stays. */
export async function openListedBatch(batch: api.Batch, how: "here" | "newTab" | "rename"): Promise<void> {
  const from = tabs.value.find((t) => t.id === batchesFrom && t.kind === "folder");
  if (!(await (how === "newTab" ? newTabHere() : from ? activate(from.id) : toFolderTab()))) return;
  if (how === "rename") sources.rename(batch);
  else sources.open(batch);
}

/** A tab for find similar or a group's files, after the active one, with its screen pointed at what it is opened on; never kept between runs. */
function similarTab(on: SimilarOn): void {
  const t: Tab = { id: nextId++, kind: "similar", path: "", name: "", state: null };
  insert(t);
  void activate(t.id);
  screens.similar?.aim(on, t.id);
}

/** An extension's tab place, and its aim: what an extension's tab is opened on (board 197). */
export interface ExtensionTabOf {
  extension: string;
  place: string;
  aim: string;
}

/** The path an extension's tab keeps: its extension, place and aim, each escaped. */
export const extensionTabPath = ({ extension, place, aim }: ExtensionTabOf): string =>
  [extension, place, aim].map(encodeURIComponent).join("/");

/** What an extension's tab is opened on; null for another tab, or a path that does not read. */
export function extensionTabOf(t: KeptTab): ExtensionTabOf | null {
  if (t.kind !== "extension") return null;
  const [extension, place, aim] = t.path.split("/").map((p) => {
    try {
      return decodeURIComponent(p);
    } catch {
      return "";
    }
  });
  return extension && place && aim !== undefined ? { extension, place, aim } : null;
}

/** Opens an extension's tab place in a tab of its own, titled with the place's title (board 197); never a second tab of the same place and aim. */
export function openExtensionTab(on: ExtensionTabOf, title: string): void {
  const path = extensionTabPath(on);
  const open = tabs.value.find((t) => t.kind === "extension" && t.path === path);
  if (open) {
    void activate(open.id);
    return;
  }
  const t: Tab = { id: nextId++, kind: "extension", path, name: title, state: null };
  insert(t);
  void activate(t.id);
}

/** The id of the extension's tab shown; undefined when another tab is shown. */
export const extensionTabShown = (): number | undefined => {
  const tab = activeTab();
  return tab?.kind === "extension" ? tab.id : undefined;
};

/** Opens find similar in a tab of its own (board 25): one file, or images like several. */
export function openSimilar(asked: Asked): void {
  if (asked.files.length > 0) similarTab({ how: "similar", asked });
}

/** Opens Like this palette in find similar's tab (board 80): the files whose colours are like one picture's. */
export function openPalette(asked: Asked): void {
  if (asked.files.length === 1) similarTab({ how: "palette", asked });
}

/** Opens Find pictures with this face in find similar's tab (board 147, Q4): the pictures with a face like one face of a picture. */
export function openFace(asked: Asked, face: Omit<FaceLook, "boxes">): void {
  if (asked.files.length === 1) similarTab({ how: "face", asked, face });
}

/** Opens a new tab in a folder and searches the whole library from it (board 79): a colour picked in the viewer, best match first. */
export async function openSearchIn(dir: string, search: (f: Filter) => Filter): Promise<void> {
  if (await openFolder(dir, baseName(dir))) filtering.changeFilter(search(filtering.filter.value));
}

/** Opens the search with an image from outside the library in find similar's tab (board 72). */
export function openOutside(img: api.OutsideImage, from: { dir: number; dirName: string }): void {
  similarTab({ how: "outside", img, from });
}

/** Opens a look-alike group's files as a view in a tab of their own (board 11), or other files under a view's own title. */
export function openGroupView(rows: readonly api.FileRow[], view?: GroupView): void {
  if (rows.length > 0) similarTab(view === undefined ? { how: "group", rows } : { how: "group", rows, view });
}

/** The active tab, made a folder tab first when a tool is shown: the last folder tab, else a new one at the home folder. Whether it is the one shown. */
export async function toFolderTab(): Promise<boolean> {
  if (activeTab()?.kind === "folder") return true;
  const folder = [...tabs.value].reverse().find((t) => t.kind === "folder");
  if (folder) return activate(folder.id);
  return newTabHere();
}

/** Opens a collection in the tab (board 40): its files from every folder, over the folder the tab is in. */
export async function showCollection(id: number): Promise<void> {
  closeOver();
  if (await toFolderTab()) s.showCollection(id);
}

/** Opens a new tab on the folder the active one is in, and waits until it is there. Whether it is the one shown. */
export async function newTabHere(): Promise<boolean> {
  const home = homeFolder();
  return home !== undefined && openFolder(home.path, home.name);
}

/** Opens a collection in a new tab, on the folder the active one is in. */
export async function showCollectionInNewTab(id: number): Promise<void> {
  if (await newTabHere()) s.showCollection(id);
}

/** Closes the review's tab. */
export const closeReview = (): void => leaveTool("review");

/** The folder the files of a tag are shown in: the last folder tab's, else the start folder. */
function homeFolder(): { path: string; name: string } | undefined {
  const folder = [...tabs.value].reverse().find((t) => t.kind === "folder" && t.path !== "");
  if (folder) return described(folder);
  return boot.startDir();
}

/** Opens a new tab with the files of a tag: the folder with everything below it, filtered by the tag. */
export function showTagged(tag: number): Promise<void> {
  return showTaggedWith([tag]);
}

/** Opens a new tab with the files that have every one of the tags, such as a character and an artist who drew it (board 38). */
export async function showTaggedWith(tags: readonly number[]): Promise<void> {
  const home = homeFolder();
  if (!home) return;
  if (!(await openFolder(home.path, home.name))) return;
  s.setExpanded(true);
  for (const tag of tags) if (!filtering.filter.value.tags.includes(tag)) filtering.toggleTagFilter(tag);
}

/** Opens a new tab on the open folder, a library folder, showing the files of a batch (board 36). */
export async function showBatch(batch: api.Batch): Promise<void> {
  const here = s.location.value?.dir;
  if (!here) return;
  if (await openFolder(here.path, here.name)) sources.open(batch);
}

/** Closes the settings' tab, or only the screen when the settings were shown without one. */
export function closeSettings(): void {
  if (tabs.value.some((t) => t.kind === "settings")) leaveTool("settings");
  else set.hide();
}

/** The tab shown after the active one closes: the one shown before it, else its neighbour. */
function successor(rest: readonly Tab[], at: number): Tab | undefined {
  return rest.find((t) => t.id === previous) ?? rest[Math.min(at, rest.length - 1)];
}

/**
 * A tool's own way out (Escape, its Back button): its tab closes. A pinned one stays, and the tab shown before it,
 * else its neighbour, is shown in its place.
 */
function leaveTool(kind: ToolKind): void {
  const at = tabs.value.findIndex((t) => t.kind === kind);
  const open = tabs.value[at];
  if (!open) return;
  if (open.pinned !== true) {
    close(open.id);
    return;
  }
  if (open.id !== active.value) return;
  const next = successor(
    tabs.value.filter((t) => t.id !== open.id),
    at,
  );
  if (next) void activate(next.id);
}

/** Tells a closed tab's screen, which lets go of what it holds beyond what shows it again at once. */
const closedTab = (t: Tab): void => screenOf(t.kind)?.closed?.(t.id);

/** Whether a tab's screen keeps it open to ask about something not saved: the tab is shown, with its question, and closes after the answer. */
function heldOpen(t: Tab): boolean {
  if (screenOf(t.kind)?.holds?.(() => close(t.id)) !== true) return false;
  void activate(t.id);
  return true;
}

/** Whether a tab is pinned. */
export const isPinned = (id: number): boolean => tabs.value.find((t) => t.id === id)?.pinned === true;

/** Pins a tab, which joins the pinned ones at the left, or unpins it, which puts it right after them (board 148). */
export function setPinned(id: number, pinned: boolean): void {
  tabs.value = withPinned(tabs.value, id, pinned);
}

/** Whether a tab's menu has anything to close on a side of it. */
export const closesAny = (id: number, side: CloseSide): boolean => closedBy(tabs.value, id, side).length > 0;

/** Closes the tabs on a side of a tab, or all the others, but the pinned ones; when the tab shown is among them, this one is shown. */
export function closeSide(id: number, side: CloseSide): void {
  const gone = new Set(closedBy(tabs.value, id, side));
  if (gone.has(active.value)) void activate(id);
  for (const t of tabs.value) if (gone.has(t.id) && heldOpen(t)) gone.delete(t.id);
  if (gone.size === 0) return;
  for (const t of tabs.value) if (gone.has(t.id)) closedTab(t);
  if (gone.has(previous)) previous = 0;
  tabs.value = tabs.value.filter((t) => !gone.has(t.id));
}

/** Closes a tab, unless it is pinned. Closing the last one opens a new tab at the start folder; the window stays. */
export function close(id: number): void {
  const at = tabs.value.findIndex((t) => t.id === id);
  const closing = tabs.value[at];
  if (!closing || closing.pinned === true || heldOpen(closing)) return;
  const rest = tabs.value.filter((t) => t.id !== id);
  closedTab(closing);
  if (id !== active.value) {
    tabs.value = rest;
    return;
  }
  closeOver();
  const start = boot.startDir();
  const next = successor(rest, at) ?? folderTab(start?.path ?? "", start?.name ?? "");
  tabs.value = rest.length > 0 ? rest : [next];
  previous = 0;
  active.value = next.id;
  void show(next);
}

export const closeActive = (): void => close(active.value);

/** Closes a tab whose content is gone (an extension's tab whose extension was removed), pinned or not: unpinned first. */
export function drop(id: number): void {
  if (isPinned(id)) setPinned(id, false);
  close(id);
}

/** Shows the tab to the right (1) or the left (-1), round the end. */
export function step(by: -1 | 1): void {
  const list = tabs.value;
  const at = list.findIndex((t) => t.id === active.value);
  const next = list[(at + by + list.length) % list.length];
  if (next) void activate(next.id);
}

// ---- out of the folders marked NSFW, and back (board 233) ----

/** A tab taken to the nearest folder above that is shown; what it leaves is kept, to go back to. */
function takenTo(t: Tab, at: string): Tab {
  const { viewing: _viewing, wasState: _wasState, was, ...rest } = t;
  const left: LeftFolder = was && was.at === t.path ? { ...was, at } : { path: t.path, name: t.name, at };
  const kept = was && was.at === t.path ? t.wasState : (t.state ?? undefined);
  return { ...rest, path: at, name: lastPart(at), state: null, was: left, ...(kept ? { wasState: kept } : {}) };
}

/** A tab back in the folder it was taken out of, where it was in it. */
function takenBack(t: Tab): Tab {
  const { was, wasState, viewing: _viewing, ...rest } = t;
  return was ? { ...rest, path: was.path, name: was.name, state: wasState ?? null } : t;
}

/** Where a tab goes now: to the nearest shown folder, back to the one it left, or nowhere, when it is the same tab. `up` says the nearest shown folder of a path. */
function followed(t: Tab, up: ReadonlyMap<string, string>): Tab {
  if (t.kind !== "folder" || t.path === "") return t;
  const at = up.get(t.path) ?? t.path;
  if (at !== t.path) return takenTo(t, at);
  if (!t.was) return t;
  if (t.was.at !== t.path) {
    const { was: _was, wasState: _wasState, ...rest } = t; // moved since: it stays where it is
    return rest;
  }
  return (up.get(t.was.path) ?? t.was.path) === t.was.path ? takenBack(t) : t;
}

/** Asks Go for the nearest shown folder of every folder the tabs are on or left. */
async function nearestShown(list: readonly KeptTab[]): Promise<ReadonlyMap<string, string>> {
  const paths = [...new Set(list.filter((t) => t.kind === "folder").flatMap((t) => [t.path, t.was?.path ?? ""]))];
  const asked = paths.filter((p) => p !== "");
  const up = asked.length === 0 ? [] : await api.shownAbove(asked);
  return new Map(asked.map((p, i) => [p, up[i] ?? p]));
}

/** What is marked NSFW, or whether it is shown, changed: every tab on a hidden folder goes to the nearest one above that is shown, and those taken out of a folder shown again go back, if they were not moved since. */
export async function followMarks(): Promise<void> {
  const up = await nearestShown(tabs.value.map(described));
  const here = activeTab();
  const now = here ? { ...described(here), state: here.kind === "folder" ? tabstate.save() : null } : undefined;
  const list = tabs.value.map((t) => followed(t.id === now?.id ? now : t, up));
  const next = list.find((t) => t.id === active.value);
  if (next && now && next.path !== now.path) {
    closeOver();
    tabs.value = list;
    void show(next);
    return;
  }
  tabs.value = list.map((t) => (t.id === here?.id ? { ...t, state: here.state } : t));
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
  "faces",
  "sequences",
  "batches",
  "descriptions",
  "extensions",
  "guide",
  "extension",
];
const isTabKind = (kind: unknown): kind is TabKind => tabKinds.some((k) => k === kind);

/** The tabs that keep their choices between runs. */
const keepsList = (kind: TabKind): boolean => kind === "batches" || kind === "descriptions" || kind === "guide";

/** What a tab keeps of its list; none for most. */
const listOf = (kind: TabKind): string | undefined => (keepsList(kind) ? screenOf(kind)?.kept?.() : undefined);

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
  if ((kind === "folder" || kind === "extension") && path === "") return null;
  const kept: KeptTab = { kind, path, name };
  if (keepsList(kind) && typeof list === "string") kept.list = list;
  if (Reflect.get(v, "pinned") === true) kept.pinned = true;
  const was = keptWas(Reflect.get(v, "was"));
  if (was && kind === "folder") kept.was = was;
  return kept;
}

/** The folder a kept tab was taken out of; undefined for none, or one that does not read. */
function keptWas(v: unknown): LeftFolder | undefined {
  if (typeof v !== "object" || v === null) return undefined;
  const [path, name, at]: unknown[] = [Reflect.get(v, "path"), Reflect.get(v, "name"), Reflect.get(v, "at")];
  if (typeof path !== "string" || typeof name !== "string" || typeof at !== "string") return undefined;
  return { path, name, at };
}

/** The tabs with a tool kept once, at its first place: a run before board 98 may have kept Models and the settings both. An extension's tab is one a place and aim. */
const onceEach = (list: readonly KeptTab[]): KeptTab[] =>
  list.filter(
    (t, i) =>
      t.kind === "folder" ||
      list.findIndex((o) => o.kind === t.kind && (t.kind !== "extension" || o.path === t.path)) === i,
  );

/** Whether two kept tabs are the one tool: the same kind but a folder, an extension's tab of the same place and aim. */
const sameTool = (t: KeptTab, o: KeptTab): boolean =>
  t.kind !== "folder" && t.kind === o.kind && (t.kind !== "extension" || t.path === o.path);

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
  const kept = pinnedFirst(onceEach(read.filter((t): t is KeptTab => t !== null)));
  if (kept.length === 0) return null;
  const index = wanted ? kept.findIndex((t) => t === wanted || sameTool(t, wanted)) : 0;
  return { active: Math.max(0, index), tabs: kept };
}

/** What is kept of one tab: its folder, its list's choices and its pin. */
function keptOf({ kind, path, name, pinned, was }: Tab): KeptTab {
  const kept: KeptTab = { kind, path, name };
  const list = listOf(kind);
  if (list !== undefined) kept.list = list;
  if (pinned === true) kept.pinned = true;
  if (was) kept.was = was;
  return kept;
}

/** What is stored: every tab's folder, order and pin, and which one is shown. */
export function record(): string {
  const list = tabs.value.filter((t) => t.kind !== "similar").map(described);
  const kept: KeptTab[] = list.map(keptOf);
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

/** A kept tab's screen takes back the choices of its list. */
function restoreList(k: KeptTab): void {
  if (k.list !== undefined && keepsList(k.kind)) screenOf(k.kind)?.restore?.(k.list);
}

/** The folders of the tabs of the last run, none of them hidden now: each at the nearest folder above that is shown. With no answer, the start folder. */
async function shownFolders(list: readonly Tab[]): Promise<Tab[]> {
  try {
    const up = await nearestShown(list);
    return list.map((t) => followed(t, up));
  } catch {
    return list.map((t) => (t.kind === "folder" ? { ...t, path: "", name: "" } : t));
  }
}

/** Puts the tabs of the last run in the strip and shows the one that was shown; then keeps them. */
function begin(list: readonly Tab[], at: number, stored: string): void {
  const first = list[at] ?? list[0];
  if (!first) return;
  tabs.value = list;
  active.value = first.id;
  void show(first);
  keep(stored);
}

/** Opens the tabs of the last run, or one tab at the start folder; then keeps them. While NSFW files are hidden, Go says first which folders may be named. Given to state.start. */
export function start(boot: api.BootInfo | null): void {
  const stored = boot?.settings?.tabs ?? "";
  const kept = parse(stored);
  const list: Tab[] = kept ? kept.tabs.map((k) => ({ ...k, id: nextId++, state: null })) : [folderTab("", "")];
  for (const k of kept?.tabs ?? []) restoreList(k);
  const at = kept?.active ?? 0;
  if (boot?.settings?.showNsfw === false) void shownFolders(list).then((now) => begin(now, at, stored));
  else begin(list, at, stored);
}
