// The UI's calls to Go: the marketplace's sources (ADR 0076, boards 206 to
// 211). Only the files of this folder talk to Go (ADR 0019); this one alone
// calls ExtensionMarketService. Its lists come back never null.

import type {
  MarketItem as MarketItemDTO,
  MarketItemDetails as MarketItemDetailsDTO,
  MarketRead as MarketReadDTO,
  MarketRevoked,
  MarketSource,
  MarketSourceCheck,
  MarketUpdate as MarketUpdateDTO,
  MarketVersion,
} from "../../bindings/reflib/internal/api/models";
import * as MarketService from "../../bindings/reflib/internal/app/feature/extensions/extensionmarketservice";
import { extensionOf, reviewOf, textOf, type Extension, type ExtensionReview, type ExtensionText } from "./extensions";

export type { MarketRevoked, MarketSource, MarketSourceCheck, MarketVersion };

/** The switch for reaching the marketplace and its sources. */
export interface MarketState {
  on: boolean;
  sources: MarketSource[];
}

/** An item a source lists, at the version offered, its lists never null. */
export interface MarketItem extends Omit<
  MarketItemDTO,
  "identities" | "title" | "about" | "permissions" | "hosts" | "hooks"
> {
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

/** An update a source offers for an extension installed from it. */
export interface MarketUpdate extends Omit<MarketUpdateDTO, "title"> {
  title: ExtensionText;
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
});

const readOf = (r: MarketReadDTO): MarketRead => ({ sources: r.sources ?? [], revoked: r.revoked ?? [] });

const detailsOf = (d: MarketItemDetailsDTO): MarketItemDetails => ({ ...itemOf(d), versions: d.versions ?? [] });

export const marketState = (): Promise<MarketState> =>
  MarketService.State().then((s) => ({ on: s.on, sources: s.sources ?? [] }));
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
/** Downloads a version ("" the one offered), checks it against the index, and reviews it as a file. */
export const reviewMarketItem = (source: string, name: string, version: string): Promise<ExtensionReview> =>
  MarketService.Review(source, name, version).then(reviewOf);
/** Installs what the review read: a new one added off, or the update with the permissions ticked. */
export const installMarketItem = (source: string, name: string, ticked: readonly string[]): Promise<Extension> =>
  MarketService.Install(source, name, [...ticked]).then(extensionOf);
export const cancelMarketItem = (source: string, name: string): Promise<void> => MarketService.Cancel(source, name);
/** Reads the sources the installed extensions came from, and the updates each offers. */
export const marketUpdates = (): Promise<MarketUpdates> =>
  MarketService.Updates().then((u) => ({
    updates: (u.updates ?? []).map((x) => ({ ...x, title: textOf(x.title) })),
    read: readOf(u.read),
  }));
