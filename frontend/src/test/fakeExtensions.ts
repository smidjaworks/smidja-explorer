// Settings › Extensions of the fake API (boards 189 to 201): the list held
// in memory as the Go side keeps it, every extension added off, granted
// only what is always given; extensions.changed sent to whoever listens.

import { vi } from "vitest";
import type {
  Extension,
  ExtensionCall,
  ExtensionCheck,
  ExtensionDrop,
  ExtensionFormat,
  ExtensionList,
  ExtensionReview,
  ExtensionNotice,
  ExtensionPermission,
  ExtensionNow,
  ExtensionRun,
} from "../api";

/** The profile's table as Go sends it (internal/extensions/permissions.go). */
export const PROFILE: ExtensionPermission[] = [
  ["file.facts", "give", "always"],
  ["file.md5", "give", "ticked"],
  ["file.sources", "give", "ticked"],
  ["file.metadata", "give", "ticked"],
  ["file.location", "give", "unticked"],
  ["file.description", "give", "ticked"],
  ["file.note", "give", "ticked"],
  ["file.thumbnail", "give", "ticked"],
  ["file.preview", "give", "ticked"],
  ["file.path", "give", "unticked"],
  ["file.bytes", "give", "unticked"],
  ["library.read", "read", "ticked"],
  ["sources.claim", "write", "ticked"],
  ["tags.add", "write", "ticked"],
  ["tags.remove", "write", "ticked"],
  ["tags.suggest", "write", "unticked"],
  ["files.create", "write", "unticked"],
  ["ui.viewer", "place", "ticked"],
  ["ui.tab", "place", "ticked"],
  ["ui.command", "place", "ticked"],
  ["ui.settings", "place", "ticked"],
  ["events.files", "event", "ticked"],
  ["events.tags", "event", "ticked"],
].map(([name = "", group = "", offered = ""]) => ({ name, group, offered }));

/** A tool the app does not start: no runtime. */
export const noRun: ExtensionRun = {
  runtime: "",
  status: "",
  program: "",
  version: "",
  engine: "",
  requires: "",
  download: "",
  image: "",
  pinned: false,
  command: "",
  agreed: "",
  running: false,
  idleMinutes: 10,
};

/** The dead-link checker as Go lists it, on and well, with what a test changes. */
export function extensionFixture(over: Partial<Extension> = {}): Extension {
  return {
    id: "dead-links",
    source: "",
    revoked: "",
    sourceName: "",
    revokedBy: "",
    revokedKey: false,
    level: "",
    belowLevel: false,
    name: { en: "Dead links", cs: "Mrtvé odkazy" },
    about: { en: "Finds the dead links in the files' sources." },
    version: "0.1.0",
    form: "folder",
    path: "J:\\ext\\dead-links",
    address: "",
    icon: "",
    iconSrc: "",
    homepage: "",
    on: true,
    off: "",
    reach: "reachable",
    failure: "",
    failureCode: "",
    needs: [],
    asked: ["file.facts", "file.sources", "tags.add", "ui.command"],
    granted: ["file.facts"],
    asksMore: [],
    scope: [],
    hooks: ["files.command"],
    events: [],
    declaresHosts: [],
    commands: [],
    places: [],
    key: "",
    signer: "",
    previous: "",
    waiting: "",
    addedMs: 1_764_770_000_000,
    seenMs: 0,
    lastCall: { atMs: 0, hook: "", call: "", files: 0, result: "", ms: 0, sent: 0, got: 0 },
    warnings: [],
    tags: ["dead link"],
    declaresSourceHosts: true,
    publisher: { id: "smidja", name: "smidja" },
    run: noRun,
    background: { offered: false, on: false, perMinute: 6 },
    formats: [],
    ...over,
  };
}

const CALLS: ExtensionCall[] = [
  { atMs: 1_764_770_700_000, hook: "files.command", call: "c1", files: 20, result: "ok", ms: 840, sent: 1, got: 1 },
  {
    atMs: 1_764_770_600_000,
    hook: "files.command",
    call: "c2",
    files: 1,
    result: "timed_out",
    ms: 30_000,
    sent: 1,
    got: 0,
  },
];

const CHECKS: ExtensionCheck[] = [
  { check: "handshake", hook: "", status: "pass", kind: "", code: "", detail: "" },
  { check: "views", hook: "action", status: "fail", kind: "invalid", code: "", detail: "blocks[4] is not a block" },
];

/** A package of no extension installed, as ReviewFile answers it: Add goes on (board 190). */
const newReview = (path: string): ExtensionReview => ({
  id: "dead-links",
  about: {},
  source: "",
  newKeyOf: "",
  level: "signed",
  minLevel: "",
  name: { en: "Dead links" },
  version: "0.1.0",
  installed: "",
  case: "new",
  file: path,
  openedMs: 0,
  signer: "",
  before: "",
  newPermissions: [],
  newHosts: [],
  newSourceHosts: false,
  newCommands: [],
  runChanged: false,
  iconFallback: false,
  checks: [],
});

export function fakeExtensions() {
  let list: ExtensionList = { on: true, extensions: [], notice: null, profile: PROFILE, minLevel: "any" };
  const listeners = new Set<(n: ExtensionNotice | null) => void>();
  const drops = new Set<(d: ExtensionDrop) => void>();
  const change = (patch: (l: ExtensionList) => ExtensionList, notice: ExtensionNotice | null = null): void => {
    list = patch(list);
    listeners.forEach((fn) => fn(notice));
  };
  const edit = (id: string, over: Partial<Extension>): void =>
    change((l) => ({ ...l, extensions: l.extensions.map((e) => (e.id === id ? { ...e, ...over } : e)) }));
  const add = async (path: string): Promise<Extension> => {
    const e = extensionFixture({ on: false, off: "owner", path });
    change((l) => ({ ...l, extensions: [...l.extensions, e] }));
    return e;
  };
  const spies = {
    extensionList: vi.fn(async (): Promise<ExtensionList> => list),
    addExtensionFolder: vi.fn(add),
    addExtensionFile: vi.fn(add),
    addExtensionAddress: vi.fn(add),
    reachExtension: vi.fn(async (id: string): Promise<Extension> => extensionFixture({ id })),
    testExtension: vi.fn(async (_id: string): Promise<ExtensionCheck[]> => CHECKS),
    switchExtension: vi.fn(async (id: string, on: boolean): Promise<void> => edit(id, { on, off: on ? "" : "owner" })),
    switchAllExtensions: vi.fn(async (on: boolean): Promise<void> => change((l) => ({ ...l, on }))),
    setExtensionMinLevel: vi.fn(async (minLevel: string): Promise<void> => change((l) => ({ ...l, minLevel }))),
    setExtensionBackground: vi.fn(async (id: string, on: boolean): Promise<void> =>
      edit(id, { background: { offered: true, on, perMinute: 6 } }),
    ),
    grantExtension: vi.fn(async (id: string, granted: readonly string[]): Promise<void> =>
      edit(id, { granted: [...granted] }),
    ),
    agreeExtension: vi.fn(async (id: string, granted: readonly string[], _agreeing: string): Promise<void> =>
      edit(id, { granted: [...granted], off: "", asksMore: [] }),
    ),
    scopeExtension: vi.fn(async (id: string, scope: readonly number[]): Promise<void> =>
      edit(id, { scope: [...scope] }),
    ),
    removeExtension: vi.fn(async (id: string, _drop: boolean): Promise<void> =>
      change((l) => ({ ...l, extensions: l.extensions.filter((e) => e.id !== id) })),
    ),
    extensionFormats: vi.fn(async (_id: string, formats: readonly string[]): Promise<ExtensionFormat[]> =>
      formats.map((format) => ({ format, refused: "", takenBy: "", files: 0, made: 0, none: 0 })),
    ),
    extensionCalls: vi.fn(async (_id: string): Promise<ExtensionCall[]> => CALLS),
    reviewExtensionNow: vi.fn(async (id: string): Promise<ExtensionNow> => ({
      extension: list.extensions.find((e) => e.id === id) ?? extensionFixture({ id }),
      agreeing: `now:${id}`,
    })),
    dismissExtensionNotice: vi.fn(async (): Promise<void> => change((l) => ({ ...l, notice: null }))),
    askExtensionAgain: vi.fn(async (_id: string, _file: number): Promise<number> => 1),
    forgetExtensionFound: vi.fn(async (_id: string, _file: number): Promise<void> => {}),
    onExtensionsChanged: vi.fn((fn: (n: ExtensionNotice | null) => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
    reviewExtensionFile: vi.fn(async (path: string): Promise<ExtensionReview> => newReview(path)),
    chooseExtensionFile: vi.fn(async (_title: string, _filter: string): Promise<string> => ""),
    chooseExtensionFolder: vi.fn(async (_title: string): Promise<string> => ""),
    onExtensionDropped: vi.fn((fn: (d: ExtensionDrop) => void) => {
      drops.add(fn);
      return () => drops.delete(fn);
    }),
  };
  return {
    spies,
    /** Adds one off, as an install from a market source does (Install). */
    install: (over: Partial<Extension>): Extension => {
      const e = extensionFixture({ on: false, off: "owner", ...over });
      change((l) => ({ ...l, extensions: [...l.extensions.filter((x) => x.id !== e.id), e] }));
      return e;
    },
    /** Puts these extensions in the list and sends extensions.changed, with a notice when given. */
    set: (extensions: Extension[], notice: ExtensionNotice | null = null): void =>
      change((l) => ({ ...l, extensions }), notice),
    /** Sends extensions.dropped: one extension let go on the window. */
    dropped: (d: ExtensionDrop): void => drops.forEach((fn) => fn(d)),
    reset: (): void => {
      list = { on: true, extensions: [], notice: null, profile: PROFILE, minLevel: "any" };
    },
  };
}
