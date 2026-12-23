// The marketplace's screens worked out from what Go sends (boards 206 to
// 211), pure: a source's state, the levels as TrustMark draws them, Browse's
// cards (one per extension however many sources list it), its search,
// sort and filters, and how each stands on this computer.

import type { MarketItem, MarketSource } from "./api";
import type { TrustLevel } from "./ui";

/** A source's state, one Status on its card, in the order they win (board 206). */
export type SourceState =
  | "off"
  | "notOpen"
  | "noKey"
  | "notSigned"
  | "turnedBack"
  | "outOfDate"
  | "unreachable"
  | "newerApp"
  | "refused"
  | "ready"
  | "unread";

/** The tone of each state's Status and Banner. */
export const SOURCE_TONES: Readonly<Record<SourceState, "ok" | "warn" | "danger" | "idle">> = {
  off: "idle",
  notOpen: "idle",
  noKey: "idle",
  notSigned: "danger",
  turnedBack: "danger",
  outOfDate: "warn",
  unreachable: "warn",
  newerApp: "warn",
  refused: "danger",
  ready: "ok",
  unread: "idle",
};

/** A failed read's code (ReasonMarketRefused, ReasonMarketUnreachable) as a state. */
const FAILURES: Readonly<Record<string, SourceState>> = {
  signature: "notSigned",
  serial: "turnedBack",
  expired: "outOfDate",
  unreachable: "unreachable",
  bad_reply: "unreachable",
  too_large: "unreachable",
  check_failed: "unreachable",
  format: "newerApp",
};

/** How a source stands: switched off, closed (not open yet, no key yet), its last read failed, read, or not read yet. */
export function sourceState(s: MarketSource): SourceState {
  if (!s.on) return "off";
  if (s.status === "not_open") return "notOpen";
  if (s.status === "no_key") return "noKey";
  if (s.failed !== "") return FAILURES[s.failed] ?? "refused";
  return s.checkedMs > 0 ? "ready" : "unread";
}

/** The states of a source whose last read failed: Browse names each in a Banner over the cards. */
export type FailedState = Extract<
  SourceState,
  "notSigned" | "turnedBack" | "outOfDate" | "unreachable" | "newerApp" | "refused"
>;

/** A source's failed state, null when its last read did not fail (or it is off, or closed). */
export function failedOf(s: MarketSource): FailedState | null {
  const state = sourceState(s);
  switch (state) {
    case "notSigned":
    case "turnedBack":
    case "outOfDate":
    case "unreachable":
    case "newerApp":
    case "refused":
      return state;
    default:
      return null;
  }
}

/** When the sources were last read, in Unix ms; 0 for never. */
export const lastRead = (sources: readonly MarketSource[]): number => Math.max(0, ...sources.map((s) => s.checkedMs));

/** Whether a source may be read: on, with a key, open. */
export const readable = (s: MarketSource): boolean => s.on && s.status === "ready";

/** The index's level word as TrustMark draws it: verified-publisher is verified, unsigned a file's without a signature; one the app does not know reads as signed, the least a listed version has. */
export function trustLevel(level: string): TrustLevel {
  if (level === "verified-publisher" || level === "verified") return "verified";
  if (level === "reviewed" || level === "signed" || level === "revoked" || level === "unsigned") return level;
  return "signed";
}

/** How a listed extension stands here, as the card's one Status: some of its states. */
export type Standing = "none" | "installed" | "update";

/** Installed, or an update to review (Go says whether it is later, and from the source installed from); else nothing drawn. */
export function listingState(i: MarketItem): Standing {
  if (i.installed === "") return "none";
  return i.update ? "update" : "installed";
}

/** A card's one Status (board 207, ExtensionCard): the first of revoked, its ID taken by another publisher's, below the least level, needs a newer app, update, installed. */
export type CardState = Standing | "revoked" | "taken" | "below" | "needs";

/** Whether another publisher's extension is installed with its ID: only one can be, so this one is not to install. */
export const isTaken = (i: Pick<MarketItem, "takenBy">): boolean => i.takenBy !== "";

/** How a card stands: the version installed revoked; its ID taken; else what it would install below the least level or not fitting this app; else as listingState. */
export function cardState(i: MarketItem): CardState {
  const state = listingState(i);
  if (i.installedRevoked) return "revoked";
  if (state === "installed") return state;
  if (isTaken(i)) return "taken";
  if (i.belowLevel) return "below";
  return i.fits ? state : "needs";
}

/** One card: the item from the source it would install from, and the same item in the other sources listing it. */
export interface Listing {
  item: MarketItem;
  also: MarketItem[];
}

/** One card per extension, from Go's list (by name, the marketplace's first): the first source wins, the rest are named. */
export function listingsOf(items: readonly MarketItem[]): Listing[] {
  const out: Listing[] = [];
  const byName = new Map<string, Listing>();
  for (const item of items) {
    const known = byName.get(item.name);
    if (known) {
      known.also.push(item);
      continue;
    }
    const l: Listing = { item, also: [] };
    byName.set(item.name, l);
    out.push(l);
  }
  return out;
}

/** Browse's sorts: neutral, never by anything a source could buy. */
export type BrowseSort = "name" | "published" | "publisher";
export const BROWSE_SORTS: readonly BrowseSort[] = ["name", "published", "publisher"];

/** What Browse's bar asks: the words searched, the sort, one source or every ("" every), only ones to install. */
export interface BrowseQuery {
  text: string;
  sort: BrowseSort;
  from: string;
  installable: boolean;
}

/** The words a search reads of a listing: its title, what it does, its publisher and its name. */
export type Words = (l: Listing) => { title: string; about: string };

const matches = (l: Listing, text: string, words: Words): boolean => {
  if (text === "") return true;
  const w = words(l);
  return [w.title, w.about, l.item.publisher.name, l.item.name].some((s) => s.toLowerCase().includes(text));
};

/** The listings the bar shows, in its order; `compare` orders names as the app's language does. */
export function shownListings(
  all: readonly Listing[],
  q: BrowseQuery,
  words: Words,
  compare: (a: string, b: string) => number,
): Listing[] {
  const text = q.text.trim().toLowerCase();
  const shown = all.filter(
    (l) =>
      matches(l, text, words) &&
      (q.from === "" || [l.item, ...l.also].some((i) => i.source === q.from)) &&
      (!q.installable || (l.item.fits && !isTaken(l.item))),
  );
  const byName = (a: Listing, b: Listing): number => compare(words(a).title, words(b).title);
  const sorts: Readonly<Record<BrowseSort, (a: Listing, b: Listing) => number>> = {
    name: byName,
    published: (a, b) => b.item.publishedMs - a.item.publishedMs || byName(a, b),
    publisher: (a, b) => compare(a.item.publisher.name, b.item.publisher.name) || byName(a, b),
  };
  return shown.sort(sorts[q.sort]);
}

/** The ID of the extension an item installs: its name without its publisher's ID before it. */
export function idOf(i: Pick<MarketItem, "name" | "publisher">): string {
  const head = `${i.publisher.id}.`;
  return i.publisher.id !== "" && i.name.startsWith(head) ? i.name.slice(head.length) : i.name;
}
