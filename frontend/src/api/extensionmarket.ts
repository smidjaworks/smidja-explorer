// The UI's calls to Go: the marketplace's sources (ADR 0076, boards 206 to
// 211). Only the files of this folder talk to Go (ADR 0019); this one alone
// calls ExtensionMarketService. Its lists come back never null.

import type {
  MarketCheck,
  MarketItem as MarketItemDTO,
  MarketItemDetails as MarketItemDetailsDTO,
  MarketRead as MarketReadDTO,
  MarketRevoked,
  MarketSource,
  MarketSourceCheck,
  MarketUpdate as MarketUpdateDTO,
  MarketUpdates as MarketUpdatesDTO,
  MarketNotes,
  MarketVersion as MarketVersionDTO,
} from "../../bindings/reflib/internal/api/models";
import * as MarketService from "../../bindings/reflib/internal/app/feature/extensionmarket/extensionmarketservice";
import { extensionOf, reviewOf, textOf, type Extension, type ExtensionReview, type ExtensionText } from "./extensions";
import { on } from "./internal";

export type { MarketCheck, MarketNotes, MarketRevoked, MarketSource, MarketSourceCheck };

/** One version of an item: its level, size, release notes and the checks it passed, the checks never null. */
export interface MarketVersion extends Omit<MarketVersionDTO, "checks"> {
  checks: MarketCheck[];
}

/** The switch for reaching the marketplace, the daily check of updates, and the sources. */
export interface MarketState {
  on: boolean;
  daily: boolean;
  sources: MarketSource[];
}

/** An item a source lists, at the version offered, its lists never null. */
export interface MarketItem extends Omit<
  MarketItemDTO,
  "identities" | "title" | "about" | "permissions" | "hosts" | "hooks" | "checks"
> {
  checks: MarketCheck[];
  identities: string[];
  title: ExtensionText;
  about: ExtensionText;
  permissions: string[];
  hosts: string[];
  hooks: string[];
}

/** An item's page: the item, and every version listed. */
export interface MarketItemDetails extends MarketItem {
  versions: MarketVersion[];
}

/** What a read of the sources said, and the extensions switched off by a source's revocations. */
export interface MarketRead {
  sources: MarketSource[];
  revoked: MarketRevoked[];
}

/** An update a source offers for an extension installed from it; waits says why it is not offered ("app", "level"). */
export interface MarketUpdate extends Omit<MarketUpdateDTO, "title" | "asksMore" | "notes"> {
  title: ExtensionText;
  asksMore: string[];
  /** The release notes of each version since the installed one, highest first. */
  notes: MarketNotes[];
}

/** A package on its way: the bytes come and the size the source lists. */
export interface MarketDownload {
  source: string;
  name: string;
  got: number;
  size: number;
}

/** The updates found, and what the sources read said. */
export interface MarketUpdates {
  updates: MarketUpdate[];
  read: MarketRead;
}

const itemOf = (i: MarketItemDTO): MarketItem => ({
  ...i,
  identities: i.identities ?? [],
  title: textOf(i.title),
  about: textOf(i.about),
  permissions: i.permissions ?? [],
  hosts: i.hosts ?? [],
  hooks: i.hooks ?? [],
  checks: i.checks ?? [],
});

const versionOf = (v: MarketVersionDTO): MarketVersion => ({ ...v, checks: v.checks ?? [] });

const readOf = (r: MarketReadDTO): MarketRead => ({ sources: r.sources ?? [], revoked: r.revoked ?? [] });

const detailsOf = (d: MarketItemDetailsDTO): MarketItemDetails => ({
  ...itemOf(d),
  versions: (d.versions ?? []).map(versionOf),
});

export const marketState = (): Promise<MarketState> =>
  MarketService.State().then((s) => ({ on: s.on, daily: s.daily, sources: s.sources ?? [] }));
/** Switches the daily check of updates on or off; it asks only while the marketplace is on. */
export const setMarketDaily = (on: boolean): Promise<void> => MarketService.SetDailyCheck(on);
/** Names a source the owner added. */
export const renameMarketSource = (id: string, name: string): Promise<void> => MarketService.RenameSource(id, name);
export const switchMarket = (on: boolean): Promise<void> => MarketService.SwitchMarket(on);
export const switchMarketSource = (id: string, on: boolean): Promise<void> => MarketService.SwitchSource(id, on);
/** Reads an address and a key before they are added: the address as kept and the key's fingerprint. */
export const checkMarketSource = (base: string, key: string): Promise<MarketSourceCheck> =>
  MarketService.CheckSource(base, key);
/** Adds the owner's source, read as a static one, its key confirmed by the fingerprint compared. */
export const addMarketSource = (name: string, base: string, key: string, fingerprint: string): Promise<MarketSource> =>
  MarketService.AddSource(name, base, key, fingerprint);
export const removeMarketSource = (id: string): Promise<void> => MarketService.RemoveSource(id);
/** Reads a source again, "" every source on and ready. */
export const refreshMarket = (source: string): Promise<MarketRead> => MarketService.Refresh(source).then(readOf);
/** Every item of the sources read in this run; asks nothing. */
export const browseMarket = (): Promise<MarketItem[]> => MarketService.Browse().then((l) => (l ?? []).map(itemOf));
export const marketItem = (source: string, name: string): Promise<MarketItemDetails> =>
  MarketService.Item(source, name).then(detailsOf);
/** Reads the README the source lists for a version ("" the one offered), checked against its index; "" for none. */
export const marketReadme = (source: string, name: string, version: string): Promise<string> =>
  MarketService.Readme(source, name, version);
/** Downloads a version ("" the one offered), checks it against the index, and reviews it as a file. */
export const reviewMarketItem = (source: string, name: string, version: string): Promise<ExtensionReview> =>
  MarketService.Review(source, name, version).then(reviewOf);
/** Installs what the review read: a new one added off, or the update with the permissions ticked. */
export const installMarketItem = (source: string, name: string, ticked: readonly string[]): Promise<Extension> =>
  MarketService.Install(source, name, [...ticked]).then(extensionOf);
export const cancelMarketItem = (source: string, name: string): Promise<void> => MarketService.Cancel(source, name);
/** Gets the updates of one installed from a file or another source from this source, signed by the same key (board 208). */
export const takeOverMarketItem = (source: string, name: string): Promise<Extension> =>
  MarketService.TakeOver(source, name).then(extensionOf);
/** Reads the sources the installed extensions came from, and the updates each offers. */
export const marketUpdates = (): Promise<MarketUpdates> => MarketService.Updates().then(updatesOf);

const updatesOf = (u: MarketUpdatesDTO): MarketUpdates => ({
  updates: (u.updates ?? []).map((x) => ({
    ...x,
    title: textOf(x.title),
    asksMore: x.asksMore ?? [],
    notes: x.notes ?? [],
  })),
  read: readOf(u.read),
});

/** Calls back while Review downloads a package, with the bytes so far (extensions.market.download). */
export const onMarketDownload = (fn: (d: MarketDownload) => void): (() => void) =>
  on("extensions.market.download", (d) => fn({ source: d.source, name: d.name, got: d.got, size: d.size }));

/** Calls back after the daily check read the sources: what it found, and how many updates are new (extensions.market.checked). */
export const onMarketChecked = (fn: (u: MarketUpdates, fresh: number) => void): (() => void) =>
  on("extensions.market.checked", (c) => fn(updatesOf(c), c.new));
