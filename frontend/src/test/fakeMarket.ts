// The marketplace of the fake API (boards 206 to 211): the switch off, the
// two built-in sources as the app ships them (the marketplace not open yet,
// the static source without a key yet), or a test's; the items a read
// lists; Review answering a new package, Install adding it off.

import { vi } from "vitest";
import type {
  Extension,
  ExtensionReview,
  MarketItem,
  MarketDownload,
  MarketItemDetails,
  MarketRead,
  MarketSource,
  MarketSourceCheck,
  MarketState,
  MarketUpdates,
} from "../api";

/** A source as Go lists it, with what a test changes. */
export function sourceFixture(over: Partial<MarketSource> = {}): MarketSource {
  return {
    id: "smidja-explorer-extensions",
    name: "smidja-explorer-extensions",
    kind: "static",
    base: "https://smidjaworks.github.io/smidja-explorer-extensions/",
    fingerprint: "",
    status: "no_key",
    on: true,
    owner: false,
    checkedMs: 0,
    failed: "",
    items: 0,
    ...over,
  };
}

/** The built-in sources as the app ships them today. */
export const SHIPPED: readonly MarketSource[] = [
  sourceFixture({
    id: "smidja",
    name: "smidja marketplace",
    kind: "marketplace",
    base: "https://market.smidja.app/",
    status: "not_open",
  }),
  sourceFixture(),
];

/** An item a source lists, with what a test changes. */
export function itemFixture(over: Partial<MarketItem> = {}): MarketItem {
  return {
    name: "smidja.dead-links",
    source: "smidja-explorer-extensions",
    sourceName: "smidja-explorer-extensions",
    sourceKind: "static",
    publisher: { id: "smidja", name: "smidja" },
    identities: [],
    version: "0.2.0",
    level: "signed",
    publishedMs: 1_764_770_000_000,
    size: 4_200_000,
    key: "ed25519:k7qx2mfa9d3b41pt",
    requires: "",
    fits: true,
    belowLevel: false,
    revoked: "",
    revokedKey: false,
    revokedMs: 0,
    readme: false,
    notes: "",
    checks: [],
    title: { en: "Dead link checker" },
    about: { en: "Tags the pictures whose page is gone with dead link." },
    icon: "external",
    iconSrc: "",
    license: "MIT",
    repository: "https://github.com/smidjaworks/dead-links",
    homepage: "",
    permissions: ["file.facts", "file.sources", "tags.add"],
    hosts: [],
    hooks: ["files.command"],
    runtime: "docker",
    installed: "",
    from: "",
    takenBy: "",
    update: false,
    installedRevoked: false,
    takeOver: false,
    ...over,
  };
}

/** A package's review as Go gives it, from a source, with what a test changes. */
export const reviewFixture = (over: Partial<ExtensionReview> = {}): ExtensionReview => ({
  id: "dead-links",
  about: {},
  source: "smidja-explorer-extensions",
  newKeyOf: "",
  level: "signed",
  minLevel: "",
  name: { en: "Dead links" },
  version: "0.2.0",
  installed: "",
  case: "new",
  file: "reflib-market-1.smidja-extension",
  openedMs: 0,
  signer: "ed25519:k7qx2mfa9d3b41pt",
  before: "",
  newPermissions: [],
  newHosts: [],
  newSourceHosts: false,
  newCommands: [],
  runChanged: false,
  iconFallback: false,
  checks: [{ id: "package", by: "source" }],
  ...over,
});

export function fakeMarket(add: (e: Partial<Extension>) => Extension) {
  let state: MarketState = { on: false, daily: false, sources: [...SHIPPED] };
  let listed: MarketItem[] = [];
  let found: MarketUpdates = { updates: [], read: { sources: [], revoked: [] } };
  const read = (): MarketRead => ({ sources: state.sources, revoked: [] });
  const downloads = new Set<(d: MarketDownload) => void>();
  const checks = new Set<(u: MarketUpdates, fresh: number) => void>();
  const spies = {
    marketState: vi.fn(async (): Promise<MarketState> => state),
    switchMarket: vi.fn(async (on: boolean): Promise<void> => {
      state = { ...state, on };
    }),
    switchMarketSource: vi.fn(async (id: string, on: boolean): Promise<void> => {
      state = { ...state, sources: state.sources.map((s) => (s.id === id ? { ...s, on } : s)) };
    }),
    checkMarketSource: vi.fn(async (base: string, _key: string): Promise<MarketSourceCheck> => ({
      base,
      fingerprint: "q3mv 8tza 1kce 77rd",
    })),
    addMarketSource: vi.fn(
      async (name: string, base: string, _key: string, fingerprint: string): Promise<MarketSource> => {
        const s = sourceFixture({ id: name, name, base, fingerprint, status: "ready", owner: true });
        state = { ...state, sources: [...state.sources, s] };
        return s;
      },
    ),
    renameMarketSource: vi.fn(async (id: string, name: string): Promise<void> => {
      state = { ...state, sources: state.sources.map((s) => (s.id === id ? { ...s, name } : s)) };
    }),
    setMarketDaily: vi.fn(async (daily: boolean): Promise<void> => {
      state = { ...state, daily };
    }),
    onMarketDownload: vi.fn((fn: (d: MarketDownload) => void) => {
      downloads.add(fn);
      return () => downloads.delete(fn);
    }),
    onMarketChecked: vi.fn((fn: (u: MarketUpdates, fresh: number) => void) => {
      checks.add(fn);
      return () => checks.delete(fn);
    }),
    removeMarketSource: vi.fn(async (id: string): Promise<void> => {
      state = { ...state, sources: state.sources.filter((s) => s.id !== id) };
    }),
    refreshMarket: vi.fn(async (_source: string): Promise<MarketRead> => read()),
    browseMarket: vi.fn(async (): Promise<MarketItem[]> => listed),
    marketItem: vi.fn(async (source: string, name: string): Promise<MarketItemDetails> => {
      const i = listed.find((x) => x.source === source && x.name === name) ?? itemFixture();
      return { ...i, versions: [i] };
    }),
    marketReadme: vi.fn(async (_source: string, _name: string, _version: string): Promise<string> => ""),
    reviewMarketItem: vi.fn(async (source: string, _name: string, _version: string): Promise<ExtensionReview> =>
      reviewFixture({ source }),
    ),
    installMarketItem: vi.fn(async (source: string, _name: string, _ticked: readonly string[]): Promise<Extension> =>
      add({ source, version: "0.2.0" }),
    ),
    cancelMarketItem: vi.fn(async (_source: string, _name: string): Promise<void> => {}),
    takeOverMarketItem: vi.fn(async (source: string, _name: string): Promise<Extension> => add({ source })),
    marketUpdates: vi.fn(async (): Promise<MarketUpdates> => found),
  };
  return {
    spies,
    /** Sets the switch and the sources, and what a read lists. */
    set: (over: Partial<MarketState>, items: MarketItem[] = listed): void => {
      state = { ...state, ...over };
      listed = items;
    },
    /** Sends extensions.market.download: the bytes of a download so far. */
    downloaded: (d: MarketDownload): void => downloads.forEach((fn) => fn(d)),
    /** Sends extensions.market.checked: what the daily check found, fresh of it new. */
    checked: (u: MarketUpdates, fresh: number): void => checks.forEach((fn) => fn(u, fresh)),
    /** What Updates finds. */
    updates: (u: MarketUpdates): void => {
      found = u;
    },
    reset: (): void => {
      state = { on: false, daily: false, sources: [...SHIPPED] };
      listed = [];
      found = { updates: [], read: { sources: [], revoked: [] } };
    },
  };
}
