// The UI's calls to Go: Settings › Extensions (ADR 0072, boards 189 to
// 201). Only the files of this folder talk to Go (ADR 0019); this one alone
// calls ExtensionService.

import { Events } from "@wailsio/runtime";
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
  /** The tags it declares it adds, by name; [] until Go sends them. */
  tags: string[];
  /** It contacts the sites named in the files' sources; false until Go sends it. */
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

const isRecord = (v: unknown): v is Record<string, unknown> => typeof v === "object" && v !== null;

/** A declared tag's name: a string, or an object with a name. */
const tagName = (v: unknown): string =>
  typeof v === "string" ? v : isRecord(v) && typeof v.name === "string" ? v.name : "";

/** What the DTO does not name yet: the declared tags and the sites of the sources, read when Go sends them. */
function declared(dto: object): Pick<Extension, "tags" | "declaresSourceHosts"> {
  const raw: unknown = dto;
  if (!isRecord(raw)) return { tags: [], declaresSourceHosts: false };
  const tags = Array.isArray(raw.tags) ? raw.tags.map(tagName).filter((n) => n !== "") : [];
  return { tags, declaresSourceHosts: raw.declaresSourceHosts === true };
}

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
  ...declared(e),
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
/** Grants the permissions ticked among those asked, and agrees to the manifest as it is now. */
export const grantExtension = (id: string, permissions: readonly string[]): Promise<void> =>
  ExtensionService.Grant(id, [...permissions]);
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

/** The notice an event carries, when it carries one. */
function noticeOf(data: unknown): ExtensionNotice | null {
  const n = isRecord(data) ? data.notice : null;
  if (!isRecord(n) || typeof n.code !== "string" || typeof n.extension !== "string") return null;
  return { code: n.code, extension: n.extension };
}

/**
 * Calls back on extensions.changed with its notice, or null. The event is
 * not registered with a type yet (internal/shell), so its data is read as
 * unknown and narrowed.
 */
export const onExtensionsChanged = (fn: (notice: ExtensionNotice | null) => void): (() => void) =>
  Events.On("extensions.changed", (event) => {
    const data: unknown = event.data;
    fn(noticeOf(data));
  });
