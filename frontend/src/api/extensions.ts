// The UI's calls to Go: Settings › Extensions (ADR 0072, boards 189 to
// 201). Only the files of this folder talk to Go (ADR 0019); this one alone
// calls ExtensionService.

import type {
  Extension as ExtensionDTO,
  ExtensionCall,
  ExtensionCheck,
  ExtensionCommand,
  ExtensionFormat,
  ExtensionNeed,
  ExtensionNotice,
  ExtensionPermission,
  ExtensionPlace,
  ExtensionRun,
  ExtensionReview as ExtensionReviewDTO,
  MarketCheck,
} from "../../bindings/reflib/internal/api/models";
import * as ExtensionService from "../../bindings/reflib/internal/app/feature/extensions/extensionservice";
import { on } from "./internal";

export type {
  ExtensionCall,
  ExtensionCheck,
  ExtensionCommand,
  ExtensionFormat,
  ExtensionNeed,
  ExtensionNotice,
  ExtensionPermission,
  ExtensionPlace,
  ExtensionRun,
};

/** A text by language, as the extension wrote it: the owner's words, shown as they are. */
export type ExtensionText = Readonly<Record<string, string>>;

/** One extension as Settings shows it, its lists never null. */
export interface Extension extends Omit<
  ExtensionDTO,
  | "tags"
  | "name"
  | "about"
  | "needs"
  | "asked"
  | "granted"
  | "asksMore"
  | "scope"
  | "hooks"
  | "events"
  | "declaresHosts"
  | "commands"
  | "places"
  | "warnings"
  | "formats"
> {
  name: ExtensionText;
  about: ExtensionText;
  needs: ExtensionNeed[];
  asked: string[];
  granted: string[];
  asksMore: string[];
  scope: number[];
  hooks: string[];
  events: string[];
  declaresHosts: string[];
  commands: ExtensionCommand[];
  places: ExtensionPlace[];
  warnings: string[];
  /** The formats it says it draws, as its manifest names them (".vox"); empty for one that draws none. */
  formats: string[];
  /** The tags its replies may make when the library lacks them, by name. */
  tags: string[];
  /** It contacts the sites named in the files' sources. */
  declaresSourceHosts: boolean;
}

/** Settings › Extensions' list: the switch for all, every extension, the notice of a crash at the last run, and the profile's table of permissions. */
export interface ExtensionList {
  on: boolean;
  extensions: Extension[];
  notice: ExtensionNotice | null;
  profile: ExtensionPermission[];
  /** The least level to install (board 211, 2): any, signed, verified-publisher or reviewed. */
  minLevel: string;
}

/** A text by language from Go, its missing languages left out. */
export const textOf = (m: { [_ in string]?: string } | null | undefined): ExtensionText => {
  const out: Record<string, string> = {};
  for (const [k, v] of Object.entries(m ?? {})) if (v !== undefined) out[k] = v;
  return out;
};

/** An extension with its lists never null. */
export const extensionOf = (e: ExtensionDTO): Extension => ({
  ...e,
  name: textOf(e.name),
  about: textOf(e.about),
  needs: e.needs ?? [],
  asked: e.asked ?? [],
  granted: e.granted ?? [],
  asksMore: e.asksMore ?? [],
  scope: e.scope ?? [],
  hooks: e.hooks ?? [],
  events: e.events ?? [],
  declaresHosts: e.declaresHosts ?? [],
  commands: e.commands ?? [],
  places: e.places ?? [],
  warnings: e.warnings ?? [],
  formats: e.formats ?? [],
  tags: (e.tags ?? []).map((t) => t.name),
  declaresSourceHosts: e.declaresSourceHosts,
});

export const extensionList = (): Promise<ExtensionList> =>
  ExtensionService.List().then((l) => ({
    on: l.on,
    extensions: (l.extensions ?? []).map(extensionOf),
    notice: l.notice,
    profile: l.profile ?? [],
    minLevel: l.minLevel,
  }));
/** Sets the least level to install: an install or update below it is refused, from a source or a file. */
export const setExtensionMinLevel = (level: string): Promise<void> => ExtensionService.SetMinLevel(level);
/** Adds the extension in a folder, off, granted only what is always given. */
export const addExtensionFolder = (path: string): Promise<Extension> =>
  ExtensionService.AddFolder(path).then(extensionOf);
/** Adds a .smidja-extension: checked and unpacked into the data folder, off. */
export const addExtensionFile = (path: string): Promise<Extension> => ExtensionService.AddFile(path).then(extensionOf);
/** Adds a tool the owner runs at an address on this computer: its handshake must answer. */
export const addExtensionAddress = (address: string): Promise<Extension> =>
  ExtensionService.AddAddress(address).then(extensionOf);
/** Choose… beside Add's file field (board 205): the system's dialog, filtered to .smidja-extension and starting where the last one ended; "" when cancelled. */
export const chooseExtensionFile = (title: string, filter: string): Promise<string> =>
  ExtensionService.ChooseAddFile(title, filter);
/** Choose… beside Add's folder field (board 205): the system's folder dialog; "" when cancelled. */
export const chooseExtensionFolder = (title: string): Promise<string> => ExtensionService.ChooseAddFolder(title);
/** The way Add takes an extension dropped on the window (ExtensionDrop.way). */
export type ExtensionDropWay = "file" | "folder";
/** One extension let go on the window (board 189, 3): its path and the way Add takes it. */
export interface ExtensionDrop {
  path: string;
  way: ExtensionDropWay;
}
/** Calls back when one extension is let go on the window anywhere but on a folder (extensions.dropped). */
export const onExtensionDropped = (fn: (d: ExtensionDrop) => void): (() => void) =>
  on("extensions.dropped", (d) => {
    if (d.way === "file" || d.way === "folder") fn({ path: d.path, way: d.way });
  });
/** The handshake now: Try again. */
export const reachExtension = (id: string): Promise<Extension> => ExtensionService.Reach(id).then(extensionOf);
/** The conformance checks against the running tool. */
export const testExtension = (id: string): Promise<ExtensionCheck[]> => ExtensionService.Test(id).then((c) => c ?? []);
export const switchExtension = (id: string, on: boolean): Promise<void> => ExtensionService.Switch(id, on);
export const switchAllExtensions = (on: boolean): Promise<void> => ExtensionService.SwitchAll(on);
/** Switches an extension's background line of source.find on or off. */
export const setExtensionBackground = (id: string, on: boolean): Promise<void> =>
  ExtensionService.SetBackground(id, on);
/** Grants the permissions ticked among those of the manifest agreed to, from the page; agrees to nothing new. */
export const grantExtension = (id: string, permissions: readonly string[]): Promise<void> =>
  ExtensionService.Grant(id, [...permissions]);
/** An extension as it is now, for the owner to agree to: a changed folder's manifest and the command it would start with; agreeing names exactly that, for agreeExtension. */
export interface ExtensionNow {
  extension: Extension;
  agreeing: string;
}
/** Reads the extension as it is now, its runtime checked: before its review opens. */
export const reviewExtensionNow = (id: string): Promise<ExtensionNow> =>
  ExtensionService.ReviewNow(id).then((n) => ({ extension: extensionOf(n.extension), agreeing: n.agreeing }));
/** The review's: grants the permissions ticked among those asked, and agrees to what reviewExtensionNow showed, named by agreeing; refused when it changed since. */
export const agreeExtension = (id: string, permissions: readonly string[], agreeing: string): Promise<void> =>
  ExtensionService.Agree(id, [...permissions], agreeing);
/** The library folders it may see, by ID; none is all. */
export const scopeExtension = (id: string, folders: readonly number[]): Promise<void> =>
  ExtensionService.Scope(id, [...folders]);
/** Removes it; dropResults removes what it found too. */
export const removeExtension = (id: string, dropResults: boolean): Promise<void> =>
  ExtensionService.Remove(id, dropResults);
/** Asks the extension where the file came from again, as Find source online does (board 196's Found by chip): how many claims were kept. */
export const askExtensionAgain = (id: string, file: number): Promise<number> => ExtensionService.AskAgain(id, file);
/** Drops what the extension found for the file; its sources are read again. */
export const forgetExtensionFound = (id: string, file: number): Promise<void> => ExtensionService.ForgetFound(id, file);
/** Keeps the extensions on after the notice of a crash. */
export const dismissExtensionNotice = (): Promise<void> => ExtensionService.DismissNotice();
/** Its latest calls, newest first. */
export const extensionFormats = (id: string, formats: readonly string[]): Promise<ExtensionFormat[]> =>
  ExtensionService.Formats(id, [...formats]).then((f) => f ?? []);
export const extensionCalls = (id: string): Promise<ExtensionCall[]> => ExtensionService.Calls(id).then((c) => c ?? []);

/** Calls back on extensions.changed with its notice, or null. */
export const onExtensionsChanged = (fn: (notice: ExtensionNotice | null) => void): (() => void) =>
  on("extensions.changed", (data) => {
    fn(data.notice ?? null);
  });

/** A package checked against the extension installed with its ID (board 192): only what changed; its lists never null. */
export interface ExtensionReview extends Omit<
  ExtensionReviewDTO,
  "name" | "about" | "newPermissions" | "newHosts" | "newCommands" | "checks"
> {
  name: ExtensionText;
  about: ExtensionText;
  newPermissions: string[];
  newHosts: string[];
  newCommands: ExtensionCommand[];
  /** What the source says was checked before the version was listed; empty for a file. */
  checks: MarketCheck[];
}

export const reviewOf = (r: ExtensionReviewDTO): ExtensionReview => ({
  ...r,
  name: textOf(r.name),
  about: textOf(r.about),
  newPermissions: r.newPermissions ?? [],
  newHosts: r.newHosts ?? [],
  newCommands: r.newCommands ?? [],
  checks: r.checks ?? [],
});

/** Checks a .smidja-extension against the one installed with its ID; an update is held until Update or Forget. */
export const reviewExtensionFile = (path: string): Promise<ExtensionReview> =>
  ExtensionService.ReviewFile(path).then(reviewOf);
/** The review of the update waiting: Review again. */
export const pendingExtensionUpdate = (id: string): Promise<ExtensionReview> =>
  ExtensionService.PendingUpdate(id).then(reviewOf);
/** Installs the update waiting; of its new permissions, those ticked are granted. */
export const updateExtension = (id: string, ticked: readonly string[]): Promise<void> =>
  ExtensionService.Update(id, [...ticked]);
/** Drops the update waiting; the file opened stays. */
export const forgetExtensionUpdate = (id: string): Promise<void> => ExtensionService.Forget(id);
/** Swaps the version in use and the previous one kept. */
export const goBackExtension = (id: string): Promise<void> => ExtensionService.GoBack(id);
