// The UI's calls to Go: Settings › Extensions (ADR 0072, boards 189 to
// 201). Only the files of this folder talk to Go (ADR 0019); this one alone
// calls ExtensionService.

import type {
  Extension as ExtensionDTO,
  ExtensionCall,
  ExtensionCheck,
  ExtensionCommand,
  ExtensionNeed,
  ExtensionNotice,
  ExtensionPlace,
  ExtensionRun,
} from "../../bindings/reflib/internal/api/models";
import * as ExtensionService from "../../bindings/reflib/internal/app/feature/extensions/extensionservice";
import { on } from "./internal";

export type {
  ExtensionCall,
  ExtensionCheck,
  ExtensionCommand,
  ExtensionNeed,
  ExtensionNotice,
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
  /** The tags its replies may make when the library lacks them, by name. */
  tags: string[];
  /** It contacts the sites named in the files' sources. */
  declaresSourceHosts: boolean;
}

/** Settings › Extensions' list: the switch for all, every extension, and the notice of a crash at the last run. */
export interface ExtensionList {
  rev: number;
  on: boolean;
  extensions: Extension[];
  notice: ExtensionNotice | null;
}

const textOf = (m: { [_ in string]?: string } | null): ExtensionText => {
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
  tags: (e.tags ?? []).map((t) => t.name),
  declaresSourceHosts: e.declaresSourceHosts,
});

export const extensionList = (): Promise<ExtensionList> =>
  ExtensionService.List().then((l) => ({
    rev: l.rev,
    on: l.on,
    extensions: (l.extensions ?? []).map(extensionOf),
    notice: l.notice,
  }));
/** Adds the extension in a folder, off, granted only what is always given. */
export const addExtensionFolder = (path: string): Promise<Extension> =>
  ExtensionService.AddFolder(path).then(extensionOf);
/** Adds a .smidja-extension: checked and unpacked into the data folder, off. */
export const addExtensionFile = (path: string): Promise<Extension> => ExtensionService.AddFile(path).then(extensionOf);
/** Adds a tool the owner runs at an address on this computer: its handshake must answer. */
export const addExtensionAddress = (address: string): Promise<Extension> =>
  ExtensionService.AddAddress(address).then(extensionOf);
/** The handshake now: Try again. */
export const reachExtension = (id: string): Promise<Extension> => ExtensionService.Reach(id).then(extensionOf);
/** The conformance checks against the running tool. */
export const testExtension = (id: string): Promise<ExtensionCheck[]> => ExtensionService.Test(id).then((c) => c ?? []);
export const switchExtension = (id: string, on: boolean): Promise<void> => ExtensionService.Switch(id, on);
export const switchAllExtensions = (on: boolean): Promise<void> => ExtensionService.SwitchAll(on);
/** Grants the permissions ticked among those of the manifest agreed to, from the page; agrees to nothing new. */
export const grantExtension = (id: string, permissions: readonly string[]): Promise<void> =>
  ExtensionService.Grant(id, [...permissions]);
/** The review's: grants the permissions ticked among those asked now, and agrees to the manifest and command as they are now. */
export const agreeExtension = (id: string, permissions: readonly string[]): Promise<void> =>
  ExtensionService.Agree(id, [...permissions]);
/** The library folders it may see, by ID; none is all. */
export const scopeExtension = (id: string, folders: readonly number[]): Promise<void> =>
  ExtensionService.Scope(id, [...folders]);
/** Removes it; dropResults removes what it found too. */
export const removeExtension = (id: string, dropResults: boolean): Promise<void> =>
  ExtensionService.Remove(id, dropResults);
/** Checks the runtime of a tool the app starts, now: before the review shows the command it would agree to. */
export const checkExtensionRun = (id: string): Promise<ExtensionRun> => ExtensionService.CheckRun(id);
/** Keeps the extensions on after the notice of a crash. */
export const dismissExtensionNotice = (): Promise<void> => ExtensionService.DismissNotice();
/** Its latest calls, newest first. */
export const extensionCalls = (id: string): Promise<ExtensionCall[]> => ExtensionService.Calls(id).then((c) => c ?? []);

/** Calls back on extensions.changed with its notice, or null. */
export const onExtensionsChanged = (fn: (notice: ExtensionNotice | null) => void): (() => void) =>
  on("extensions.changed", (data) => {
    fn(data.notice ?? null);
  });
