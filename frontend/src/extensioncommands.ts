// The extensions' commands (step 3.1, board 195): the commands the owner
// may run now as Go lists them, their words in the language shown, and
// the lines of "Extensions ›" in a context menu, each greyed with its
// reason where it cannot run. They are added while the app runs, so they
// are not a scope of the registry's typed tables (commands.ts): the menus
// read them from here. Running one is extensionruns.ts.

import { signal } from "@preact/signals";
import { useEffect } from "preact/hooks";
import * as api from "./api";
import { textIn } from "./extensionstate";
import { language, t } from "./i18n";
import type { MenuEntry } from "./ui";

/** The commands the owner may run now; empty until read. */
export const entries = signal<readonly api.ExtensionMenuCommand[]>([]);

/** Reads the commands again: at the start, when a menu opens, after a run. A failure keeps the last. */
export async function load(): Promise<void> {
  try {
    entries.value = await api.extensionCommands();
  } catch {
    // the menus keep the commands they had
  }
}

/** Reads the commands again each time a menu opens: one switched on since shows in it. */
export function useCommandsOnOpen(open: unknown): void {
  useEffect(() => {
    if (open) void load();
  }, [open]);
}

/** An extension's words in the language shown, else in English, else any. */
export const wordsOf = (texts: api.ExtensionText): string => textIn(texts, language.value, "");

/** A command's key: "<extension>/<command>", as its line of the Queue names it. */
export const keyOf = (extension: string, command: string): string => `${extension}/${command}`;

/** The extension and the command a key names; null for one that is not a key. */
export function partsOf(key: string): { extension: string; command: string } | null {
  const at = key.indexOf("/");
  return at < 0 ? null : { extension: key.slice(0, at), command: key.slice(at + 1) };
}

/** The key of a command listed. */
const keyOfCommand = (c: api.ExtensionMenuCommand): string => keyOf(c.extension, c.id);

/** The command of a key, while it is listed. */
export const find = (key: string): api.ExtensionMenuCommand | undefined =>
  entries.value.find((c) => keyOfCommand(c) === key);

/** A command's name with its extension's: "Dead link checker: Check links"; the key for one no longer listed. */
export function fullName(key: string): string {
  const c = find(key);
  return c ? t("ext.command.line", { extension: wordsOf(c.extensionName), command: wordsOf(c.label) }) : key;
}

/** Why a command cannot run on `count` files now; undefined when it can. */
export function whyNot(c: api.ExtensionMenuCommand, count: number): string | undefined {
  if (c.asks) return t("ext.command.needsNewer");
  if (c.running) return t("ext.command.running");
  if (c.scope === "files" && count > c.max) return t("ext.command.tooMany", { count: c.max });
  return undefined;
}

/** A line of "Extensions ›" names its command so. */
export type ExtensionPick = `ext:${string}`;

/** Whether a menu's choice is a command of an extension. */
export const isExtensionPick = (value: string): value is ExtensionPick => value.startsWith("ext:");

/** The command a line names. */
export const pickedCommand = (pick: ExtensionPick): api.ExtensionMenuCommand | undefined => find(pick.slice(4));

/** One line: the command's label, its extension's name as the hint, or the reason it is greyed (board 195, 7). */
function lineOf(c: api.ExtensionMenuCommand, count: number): MenuEntry<ExtensionPick> {
  const label = wordsOf(c.label);
  const name = wordsOf(c.extensionName);
  const why = whyNot(c, count);
  const value: ExtensionPick = `ext:${keyOfCommand(c)}`;
  if (why === undefined)
    return { value, label, hint: name, title: t("ext.command.title", { command: label, extension: name }) };
  return {
    value,
    label,
    hint: why,
    disabled: true,
    title: t("ext.command.titleOff", { command: label, extension: name, why }),
  };
}

/** "Extensions ›" with the commands of a scope on `count` files, after a rule; nothing when no extension has one. */
export function extensionsSubmenu<V extends string>(
  scope: api.ExtensionMenuCommand["scope"],
  count: number,
): MenuEntry<V | ExtensionPick>[] {
  const mine = entries.value.filter((c) => c.scope === scope);
  if (mine.length === 0) return [];
  return ["-", { label: t("ext.menu"), items: mine.map((c) => lineOf(c, count)) }];
}
