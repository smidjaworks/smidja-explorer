// The UI's calls to Go: the extensions' commands (step 3.1, board 195): the
// commands the owner may run now, a run started and cancelled, and how it
// ended. Settings › Extensions' calls are ./extensions.ts (step 2.5).
// Only the files of this folder talk to Go (ADR 0019).

import type {
  ExtensionCommandEntry as EntryDTO,
  ExtensionRan as RanDTO,
} from "../../bindings/reflib/internal/api/models";
import * as ExtensionService from "../../bindings/reflib/internal/app/feature/extensions/extensionservice";
import { on } from "./internal";

/** Words by language, as an extension wrote them: "en" always, "cs" when it has them. */
export type Texts = Readonly<Record<string, string>>;

/** A command of an extension the owner may run now: of a selection (files), a folder, or the app. */
export interface ExtensionCommandEntry {
  extension: string;
  extensionName: Texts;
  icon: string;
  id: string;
  scope: "files" | "folder" | "app";
  label: Texts;
  /** The most files a selection may have. */
  max: number;
  /** It asks first with a form, which this version does not draw: disabled. */
  asks: boolean;
  /** A run of it is under way: Already running. */
  running: boolean;
  /** "source.find" for Find source online (step 2.3), "" for a command of files.command. */
  hook: string;
}

/** A write of a reply the app refused, and why: a permission not granted, names the library lacks, files the call did not give. */
export interface ExtensionRefusal {
  why: string;
  permission: string;
  names: readonly string[];
  count: number;
}

/** How a command's run ended (extensions.ran). */
export interface ExtensionRan extends Omit<RanDTO, "refused" | "written" | "state"> {
  state: "done" | "failed" | "cancelled";
  written: { added: number; removed: number; files: number; made: readonly string[]; claims: number; step: number };
  refused: readonly ExtensionRefusal[];
}

const texts = (m: { [_ in string]?: string } | null | undefined): Texts => {
  const out: Record<string, string> = {};
  for (const [k, v] of Object.entries(m ?? {})) if (v !== undefined) out[k] = v;
  return out;
};

const scopeOf = (s: string): ExtensionCommandEntry["scope"] => (s === "folder" || s === "app" ? s : "files");

const commandOf = (e: EntryDTO): ExtensionCommandEntry => ({
  ...e,
  extensionName: texts(e.extensionName),
  label: texts(e.label),
  scope: scopeOf(e.scope),
});

const stateOf = (s: string): ExtensionRan["state"] => (s === "failed" || s === "cancelled" ? s : "done");

const ranOf = (r: RanDTO): ExtensionRan => ({
  ...r,
  state: stateOf(r.state),
  written: { ...r.written, made: r.written.made ?? [] },
  refused: (r.refused ?? []).map((x) => ({ ...x, names: x.names ?? [] })),
});

/** The commands the owner may run now. */
export const extensionCommands = async (): Promise<ExtensionCommandEntry[]> =>
  ((await ExtensionService.Commands()) ?? []).map(commandOf);

/** Starts a command on files, a folder or nothing; gives the run's ID. A refusal is the error. */
export const runExtensionCommand = (req: {
  extension: string;
  command: string;
  files: readonly number[];
  folder: number;
  search: string;
}): Promise<string> => ExtensionService.RunCommand({ ...req, files: [...req.files] });

/** Stops the run of an extension's command. */
export const cancelExtensionCommand = (extension: string, command: string): Promise<void> =>
  ExtensionService.CancelCommand(extension, command);

/** Calls back when a command's run ends. Returns the function that stops it. */
export const onExtensionRan = (fn: (ran: ExtensionRan) => void): (() => void) =>
  on("extensions.ran", (r) => fn(ranOf(r)));
