// The marketplace in the Extensions tab (ADR 0076, boards 206 to 211, 223
// to 227): the view shown (Discover, Installed, Updates), Discover's page
// (the list or an item's page), the switch and the sources, and the lists
// read. Nothing is asked of a source until the owner opens Discover with
// the switch on, presses Read again, or checks for updates; Go checks
// every rule, and a refusal is shown in the tab. The sources and the
// switches over all extensions are in Settings › Extensions.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { MarketItem, MarketItemDetails, MarketRead, MarketState } from "./api";
import { failure } from "./apiError";
import { latest } from "./latest";
import { say } from "./notice";
import { nameById } from "./extensionlist";
import { back, open } from "./extensionpage";
import type { BrowseQuery } from "./marketstate";
import { openSettingsAt } from "./tabs";

/** The views of the Extensions tab, in its column's order (board 223). */
export type Segment = "discover" | "installed" | "updates";
export const segment = signal<Segment>("installed");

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
/** Why the last change or read was refused; null when none was. */
export const refused = refusal.error;
export const dismiss = refusal.dismiss;

/** Whether the sources were read in this run: Browse reads them the first time it opens. */
let read = false;

/** Reads the switch and the sources; asks nothing of them. */
export const loadState = (): Promise<boolean> => refusal.read(state, api.marketState);

/** Runs a change, then reads the state again. */
const change = (run: () => Promise<unknown>): Promise<boolean> => refusal.run(run, loadState);

export const switchMarket = (on: boolean): Promise<boolean> =>
  change(async () => {
    await api.switchMarket(on);
    if (on && segment.value === "discover") void readSources();
  });
export const switchSource = (id: string, on: boolean): Promise<boolean> => change(() => api.switchMarketSource(id, on));

/** Says each extension a source switched off by its revocations (board 211), wherever the owner is. */
export function sayRevoked(r: MarketRead): void {
  for (const v of r.revoked) {
    const source = r.sources.find((s) => s.id === v.source)?.name ?? v.source;
    say({ kind: "extensionRevoked", id: v.id, name: nameById(v.id), version: v.version, source });
  }
}

/** Reads the sources (one, or "" every one on and ready), then what they list; the cards stay until the new ones come. */
export async function readSources(source = ""): Promise<void> {
  if (reading.value) return;
  reading.value = true;
  try {
    await refusal.run(async () => sayRevoked(await api.refreshMarket(source)));
    read = true;
    await refusal.read(items, api.browseMarket);
    await loadState();
  } finally {
    reading.value = false;
  }
}

/** Installed and Updates: the switch and the sources, and what the lists read in this run hold (Installed's first extensions); nothing is asked of a source. */
async function loadHeld(): Promise<void> {
  await loadState();
  if (state.value?.on === true) await refusal.read(items, api.browseMarket);
}

/** Opens a view; Discover reads the sources the first time in this run, when the switch is on; the others ask nothing. */
export async function openSegment(next: Segment): Promise<void> {
  segment.value = next;
  if (next !== "discover") return loadHeld();
  page.value = { kind: "list" };
  await loadState();
  if (state.value?.on !== true) return;
  if (read) await refusal.read(items, api.browseMarket);
  else await readSources();
}

/** Opens an extension's page (board 208), then reads its README apart when the list gives one. */
export async function openItem(source: string, name: string): Promise<void> {
  item.value = null;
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
      refusal.dismiss();
      taken = details;
    },
    (err) => {
      if (isOpen(source, name)) refusal.fail(err);
    },
  );
  return taken;
}

/** Reads the README of a version (a request in Privacy › Sent); a failure keeps the about line, with Try again. */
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
  if (state.value?.on === true) await refusal.read(items, api.browseMarket);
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
  read = false;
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
}

/** Runs a market change from elsewhere (the sources' dialogs, Install): its refusal shows in the section. */
export const marketChange = change;
/** Keeps why a call failed, to show in the section. */
export const marketFail = refusal.fail;
