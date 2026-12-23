// The marketplace in the Extensions tab (ADR 0076, boards 206 to 211, 223
// to 227): the view shown (Discover, Installed, Updates), Discover's page
// (the list or an item's page), the switch and the sources, and the lists
// read. Nothing is asked of a source until the owner opens Discover with
// the switch on, presses Read again, or checks for updates; a source added
// or switched on is read when Discover opens or comes back, never at once
// from the settings. Go checks every rule; a change refused is shown over
// the tab, whichever view is shown, and a read that failed in the place of
// what it read. The sources and the switches over all extensions are in
// Settings › Extensions.

import { computed, signal } from "@preact/signals";
import * as api from "./api";
import type { MarketItem, MarketItemDetails, MarketRead, MarketSource, MarketState } from "./api";
import { failure } from "./apiError";
import { latest } from "./latest";
import { say } from "./notice";
import { nameById } from "./extensionlist";
import { back, open } from "./extensionpage";
import { readable, type BrowseQuery } from "./marketstate";
import { ordered } from "./ordered";
import { extensionsShown, openSettingsAt, type ExtensionsView } from "./tabs";

/** The view of the Extensions tab shown. */
export const segment = signal<ExtensionsView>("installed");

/** Discover's page: the list, or one extension's page. */
export type BrowsePage = { kind: "list" } | { kind: "item"; source: string; name: string };
export const page = signal<BrowsePage>({ kind: "list" });

/** The switch and the sources; null until read. */
export const state = signal<MarketState | null>(null);
/** What the sources read in this run list; null before the first read. */
export const items = signal<MarketItem[] | null>(null);
/** A read of the sources on its way. */
export const reading = signal(false);
/** Browse's bar. */
export const query = signal<BrowseQuery>({ text: "", sort: "name", from: "", installable: false });
/** The page open, once read. */
export const item = signal<MarketItemDetails | null>(null);

/** The README of the page open: none listed, being read, its text, or failed (the about line shows meanwhile). */
export type Readme = { kind: "none" } | { kind: "reading" } | { kind: "text"; text: string } | { kind: "failed" };
export const readme = signal<Readme>({ kind: "none" });
/** Which page's README is wanted: a read for another one is dropped. */
let readmeFor = "";
/** The reads of the page open: only the newest answer is taken, and only while its page is still open. */
const itemReads = latest();

const refusal = failure();
/** Why the last change was refused; null when none was. A read that works leaves it: only the next change or the owner puts it away. */
export const refused = refusal.error;
export const dismiss = refusal.dismiss;

const stateReads = ordered();
const sourceReads = ordered();
const listReads = ordered();
const itemReading = failure();
/** Why the switch and the sources could not be read; null when they were. */
export const stateFailed = stateReads.failed;
/** Why Discover could not be read (the sources, or what they list); null when it was. */
export const failed = computed(() => stateFailed.value ?? sourceReads.failed.value ?? listReads.failed.value);
/** Why the page open could not be read; null when it was. */
export const itemFailed = itemReading.error;

/** The sources read in this run, or tried, by ID; null before the first read: Discover reads the others when it opens. */
let read: Set<string> | null = null;

/** The sources that may be read and were not in this run. */
const unread = (): MarketSource[] =>
  (state.value?.sources ?? []).filter((s) => readable(s) && read?.has(s.id) !== true);

/** Reads the switch and the sources; asks nothing of them. One removed is forgotten: added again, it is read again. */
export async function loadState(): Promise<boolean> {
  const ok = await stateReads.read(state, api.marketState);
  const known = new Set(state.value?.sources.map((s) => s.id));
  if (ok && read !== null) read = new Set([...read].filter((id) => known.has(id)));
  return ok;
}

/** Reads what the lists read in this run hold; asks nothing of a source. */
const loadItems = (): Promise<boolean> => listReads.read(items, api.browseMarket);

/** Runs a change, then reads the state again. */
const change = (run: () => Promise<unknown>): Promise<boolean> => refusal.run(run, loadState);

export const switchMarket = (on: boolean): Promise<boolean> =>
  change(async () => {
    await api.switchMarket(on);
    if (on && segment.value === "discover" && extensionsShown()) void readSources();
  });
export const switchSource = (id: string, on: boolean): Promise<boolean> => change(() => api.switchMarketSource(id, on));

/** Says each extension a source switched off by its revocations (board 211), wherever the owner is. */
export function sayRevoked(r: MarketRead): void {
  for (const v of r.revoked) {
    const source = r.sources.find((s) => s.id === v.source)?.name ?? v.source;
    say({ kind: "extensionRevoked", id: v.id, name: nameById(v.id), version: v.version, source });
  }
}

/** Notes the sources a read was of: the one asked, or every one that may be read. */
function noteRead(source: string, got: MarketRead | null): void {
  const of = source === "" ? (got?.sources.filter(readable).map((s) => s.id) ?? []) : [source];
  read = new Set([...(read ?? []), ...of]);
}

/** Reads the sources (one, or "" every one on and ready), then what they list; the cards stay until the new ones come. */
export async function readSources(source = ""): Promise<void> {
  if (reading.value) return;
  reading.value = true;
  try {
    const got: { value: MarketRead | null } = { value: null };
    if (await sourceReads.read(got, () => api.refreshMarket(source))) noteRead(source, got.value);
    if (got.value !== null) sayRevoked(got.value);
    await loadItems();
    await loadState();
  } finally {
    reading.value = false;
  }
}

/** Installed and Updates: the switch and the sources, and what the lists read in this run hold (Installed's first extensions); nothing is asked of a source. */
async function loadHeld(): Promise<void> {
  await loadState();
  if (state.value?.on === true) await loadItems();
}

/** Discover in front, with the switch on: the sources read the first time in this run, then only those added or switched on since; else what the lists hold. */
export async function readDiscover(): Promise<void> {
  if (state.value?.on !== true) return;
  if (read === null) return readSources();
  const fresh = unread();
  if (fresh.length === 0) return void (await loadItems());
  for (const s of fresh) await readSources(s.id);
}

/** Opens a view; Discover reads the sources not read in this run, when the switch is on; the others ask nothing. */
export async function openSegment(next: ExtensionsView): Promise<void> {
  segment.value = next;
  if (next !== "discover") return loadHeld();
  page.value = { kind: "list" };
  await loadState();
  await readDiscover();
}

/** Opens an extension's page (board 208), then reads its README apart when the list gives one. */
export async function openItem(source: string, name: string): Promise<void> {
  item.value = null;
  itemReading.dismiss();
  readme.value = { kind: "none" };
  readmeFor = "";
  page.value = { kind: "item", source, name };
  const i = await readItem(source, name);
  if (i?.readme) await loadReadme(i.source, i.name, i.version);
}

/** Whether the page open is this extension's. */
const isOpen = (source: string, name: string): boolean => {
  const p = page.peek();
  return p.kind === "item" && p.source === source && p.name === name;
};

/** Reads a page into `item`; null, and nothing written, when it failed or another page or read came meanwhile. */
async function readItem(source: string, name: string): Promise<MarketItemDetails | null> {
  let taken: MarketItemDetails | null = null;
  await itemReads.read(
    () => api.marketItem(source, name),
    (details) => {
      if (!isOpen(source, name)) return;
      item.value = details;
      itemReading.dismiss();
      taken = details;
    },
    (err) => {
      if (isOpen(source, name)) itemReading.fail(err);
    },
  );
  return taken;
}

/** Reads the README of a version (a request listed in Privacy); a failure keeps the about line, with Try again. */
export async function loadReadme(source: string, name: string, version: string): Promise<void> {
  const key = `${source}\u0000${name}\u0000${version}`;
  readmeFor = key;
  readme.value = { kind: "reading" };
  try {
    const text = await api.marketReadme(source, name, version);
    if (readmeFor === key) readme.value = text === "" ? { kind: "none" } : { kind: "text", text };
  } catch {
    if (readmeFor === key) readme.value = { kind: "failed" };
  }
}

/** Reads the page open again, in place: after an install or an update. */
export const reloadItem = async (source: string, name: string): Promise<boolean> =>
  (await readItem(source, name)) !== null;

/** Back to Discover's list, the list read again from what Go holds. */
export async function backToList(): Promise<void> {
  page.value = { kind: "list" };
  itemReads.drop();
  item.value = null;
  readme.value = { kind: "none" };
  readmeFor = "";
  itemReading.dismiss();
  if (state.value?.on === true) await loadItems();
}

/** Opens an installed extension's own page, on Installed (Open on a card, Open on Installed). */
export function openInstalled(id: string): void {
  segment.value = "installed";
  open(id);
}

/** Open the setting (board 211): Settings › Extensions, where the least level to install is set (board 227). */
export function openLevelSetting(): void {
  back();
  openSettingsAt("extensions");
}

/** The sources, with their switches and Add a source…: in Settings › Extensions (board 227). */
export const openSources = (): void => openSettingsAt("extensions");

/** For the tests: nothing read, the first segment. */
export function resetMarket(): void {
  read = null;
  itemReads.drop();
  segment.value = "installed";
  page.value = { kind: "list" };
  state.value = null;
  items.value = null;
  item.value = null;
  readme.value = { kind: "none" };
  readmeFor = "";
  query.value = { text: "", sort: "name", from: "", installable: false };
  refusal.dismiss();
  itemReading.dismiss();
  for (const reads of [stateReads, sourceReads, listReads]) reads.drop();
}

/** Runs a market change from elsewhere (the sources' dialogs, Install): its refusal shows over the tab. */
export const marketChange = change;
