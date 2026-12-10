// The extensions' commands (step 3.1, board 195): the commands the owner
// may run now as Go lists them, their words in the language shown, and
// the lines of "Extensions ›" in a context menu, each greyed with its
// reason where it cannot run. They are added while the app runs, so they
// are not a scope of the registry's typed tables (commands.ts): the menus
// read them from here. Running one is extensionruns.ts.

import { signal } from "@preact/signals";
import * as api from "./api";
import { language, t } from "./i18n";
import type { MenuEntry } from "./ui";

/** The commands the owner may run now; empty until read. */
export const entries = signal<readonly api.ExtensionCommandEntry[]>([]);

/** Reads the commands again: at the start, when a menu opens, after a run. A failure keeps the last. */
export async function load(): Promise<void> {
  try {
    entries.value = await api.extensionCommands();
  } catch {
    // the menus keep the commands they had
  }
}

/** An extension's words in the language shown, else in English. */
export const wordsOf = (texts: api.Texts): string => texts[language.value] ?? texts["en"] ?? "";

/** A command's key: "<extension>/<command>", as its line of the Queue names it. */
export const keyOf = (c: api.ExtensionCommandEntry): string => `${c.extension}/${c.id}`;

/** The command of a key, while it is listed. */
export const find = (key: string): api.ExtensionCommandEntry | undefined => entries.value.find((c) => keyOf(c) === key);

/** A command's name with its extension's: "Dead link checker: Check links"; the key for one no longer listed. */
export function fullName(key: string): string {
  const c = find(key);
  return c ? t("ext.command.line", { extension: wordsOf(c.extensionName), command: wordsOf(c.label) }) : key;
}

/** Why a command cannot run on `count` files now; undefined when it can. */
export function whyNot(c: api.ExtensionCommandEntry, count: number): string | undefined {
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
export const pickedCommand = (pick: ExtensionPick): api.ExtensionCommandEntry | undefined => find(pick.slice(4));

/** One line: the command's label, its extension's name as the hint, or the reason it is greyed (board 195, 7). */
function lineOf(c: api.ExtensionCommandEntry, count: number): MenuEntry<ExtensionPick> {
  const label = wordsOf(c.label);
  const name = wordsOf(c.extensionName);
  const why = whyNot(c, count);
  const value: ExtensionPick = `ext:${keyOf(c)}`;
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
  scope: api.ExtensionCommandEntry["scope"],
  count: number,
): MenuEntry<V | ExtensionPick>[] {
  const mine = entries.value.filter((c) => c.scope === scope);
  if (mine.length === 0) return [];
  return ["-", { label: t("ext.menu"), items: mine.map((c) => lineOf(c, count)) }];
}
