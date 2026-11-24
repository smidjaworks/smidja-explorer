// The open tabs (ADR 0022). A tab is a folder, with its own history, order,
// filter, selection and place in the list, or a tool: so far the settings,
// at most one tab of it. The active folder tab lives in the signals of
// state.ts; a tab that is left keeps its part as a TabState and gets it back,
// read again from the disk, when it is shown. The list of tabs, with each
// one's folder and order, is stored and comes back at the next start.

import { effect, signal } from "@preact/signals";
import * as api from "./api";
import * as set from "./settings";
import * as s from "./state";
import * as viewer from "./viewer";

export type TabKind = "folder" | "settings";

/** What is kept of a tab between runs. */
export interface KeptTab {
  kind: TabKind;
  /** The folder; empty for a tool. */
  path: string;
  /** The folder's name, for the tab's label before it is shown. */
  name: string;
  sort: api.SortKey;
  ascending: boolean;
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

function folderTab(path: string, name: string, order: Pick<KeptTab, "sort" | "ascending">): Tab {
  return { id: nextId++, kind: "folder", path, name, ...order, state: null };
}

const settingsTab = (): Tab => ({
  id: nextId++,
  kind: "settings",
  path: "",
  name: "",
  sort: "created",
  ascending: false,
  state: null,
});

/** The order the active folder is listed in, which a new tab starts with. */
const order = (): Pick<KeptTab, "sort" | "ascending"> => ({ sort: s.sort.value, ascending: s.ascending.value });

/** The active folder tab as it is now: its folder and its order. */
function described(t: Tab): Tab {
  if (t.kind !== "folder" || t.id !== active.value) return t;
  const loc = s.location.value;
  return { ...t, ...order(), path: loc?.dir.path ?? t.path, name: loc?.dir.name ?? t.name };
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

/** Shows a tab: the settings, or a folder with its state, or the folder a new tab opens. */
function show(t: Tab): void {
  set.open.value = t.kind === "settings";
  if (t.kind !== "folder") return;
  if (t.state) {
    s.load(t.state);
    return;
  }
  s.load(s.blank(t));
  if (t.path) void s.openNearest(t.path);
  else s.openStart();
}

/** Shows another tab. The viewer closes first: it belongs to the tab it was opened in. */
export function activate(id: number): void {
  const next = tabs.value.find((t) => t.id === id);
  if (!next || id === active.value) return;
  if (viewer.isOpen()) viewer.close();
  stash();
  previous = active.value;
  active.value = id;
  show(next);
}

/** Opens a folder in a new tab after the active one, in the active folder's order. */
export function openFolder(path: string, name: string): void {
  const t = folderTab(path, name, order());
  insert(t);
  activate(t.id);
}

/** A new tab in the folder that is open (Ctrl+T). */
export function newTab(): void {
  const here = s.location.value?.dir ?? s.startDir();
  if (here) openFolder(here.path, here.name);
}

/** Shows the settings, in their own tab; there is never a second one. */
export function openSettings(): void {
  const open = tabs.value.find((t) => t.kind === "settings");
  if (open) {
    activate(open.id);
    return;
  }
  const t = settingsTab();
  insert(t);
  activate(t.id);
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
  if (id !== active.value) {
    tabs.value = rest;
    return;
  }
  if (viewer.isOpen()) viewer.close();
  const start = s.startDir();
  const next = successor(rest, at) ?? folderTab(start?.path ?? "", start?.name ?? "", order());
  tabs.value = rest.length > 0 ? rest : [next];
  previous = 0;
  active.value = next.id;
  show(next);
}

export const closeActive = (): void => close(active.value);

/** Shows the tab to the right (1) or the left (-1), round the end. */
export function step(by: -1 | 1): void {
  const list = tabs.value;
  const at = list.findIndex((t) => t.id === active.value);
  const next = list[(at + by + list.length) % list.length];
  if (next) activate(next.id);
}

// ---- kept between runs ----

const SORT_KEYS: readonly string[] = ["created", "modified", "name", "size"] satisfies api.SortKey[];

const isSortKey = (v: unknown): v is api.SortKey => typeof v === "string" && SORT_KEYS.includes(v);

function keptTab(v: unknown): KeptTab | null {
  if (typeof v !== "object" || v === null) return null;
  const kind: unknown = Reflect.get(v, "kind");
  const path: unknown = Reflect.get(v, "path");
  const name: unknown = Reflect.get(v, "name");
  const sort: unknown = Reflect.get(v, "sort");
  const ascending: unknown = Reflect.get(v, "ascending");
  if (kind !== "folder" && kind !== "settings") return null;
  if (typeof path !== "string" || typeof name !== "string" || typeof ascending !== "boolean") return null;
  if (!isSortKey(sort) || (kind === "folder" && path === "")) return null;
  return { kind, path, name, sort, ascending };
}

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
  const kept = list.map(keptTab).filter((t): t is KeptTab => t !== null);
  if (kept.length === 0) return null;
  const index = typeof at === "number" && Number.isInteger(at) && at >= 0 && at < kept.length ? at : 0;
  return { active: index, tabs: kept };
}

/** What is stored: every tab's folder and order, and which one is shown. */
export function record(): string {
  const list = tabs.value.map(described);
  const kept: KeptTab[] = list.map(({ kind, path, name, sort, ascending }) => ({ kind, path, name, sort, ascending }));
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
  const list: Tab[] = kept
    ? kept.tabs.map((k) => ({ ...k, id: nextId++, state: null }))
    : [folderTab("", "", { sort: s.sort.value, ascending: s.ascending.value })];
  const first = list[kept?.active ?? 0] ?? list[0];
  if (!first) return;
  tabs.value = list;
  active.value = first.id;
  show(first);
  keep(stored);
}
