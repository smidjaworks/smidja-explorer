// The Found by chip of the viewer's Source part (board 196; docs/design/
// extensions.md §11): a source an extension found for the file shown,
// asked again (Find source online for that file and extension) or
// forgotten, Forget asking first (board 196, 13). A press under way
// greys that extension's buttons; a refusal is the window's problem.
// Either has the file's sources read again, and sources.changed draws
// the part anew.

import { signal } from "@preact/signals";
import * as api from "./api";
import { byId, nameById } from "./extensionlist";
import { formatPercent, t } from "./i18n";
import * as problem from "./problem";
import { whenText } from "./views/stepText";

/** A press of the chip's buttons. */
export type FoundPress = "ask" | "forget";

/** Forget what was found, waiting for its answer. */
export interface Forgetting {
  extension: string;
  file: number;
  name: string;
}

/** The most an extension's claim counts with (Go's ExtensionCapDefault): the owner raises no extension's cap yet. */
export const EXTENSION_CAP = 0.75;

/** The presses under way, by pressKey. */
export const pressing = signal<Readonly<Record<string, FoundPress>>>({});

/** Forget's question, or null when none is asked. */
export const forgetting = signal<Forgetting | null>(null);

/** The key of an extension's press for a file. */
const pressKey = (extension: string, file: number): string => `${extension}/${file}`;

/** The press under way for the extension and file, if any. */
export const pressOf = (extension: string, file: number): FoundPress | undefined =>
  pressing.value[pressKey(extension, file)];

/** Runs a press once at a time for its extension and file; whether it went through. */
async function press(extension: string, file: number, kind: FoundPress, run: () => Promise<unknown>): Promise<boolean> {
  const key = pressKey(extension, file);
  if (pressing.value[key] !== undefined) return false;
  pressing.value = { ...pressing.value, [key]: kind };
  try {
    return await problem.attempt(run);
  } finally {
    pressing.value = Object.fromEntries(Object.entries(pressing.value).filter(([k]) => k !== key));
  }
}

/** Ask again: the extension is asked about the file now. */
export const askAgain = (extension: string, file: number): Promise<boolean> =>
  press(extension, file, "ask", () => api.askExtensionAgain(extension, file));

/** Ask again is offered while the extension is installed; what one removed found can only be forgotten. */
export const canAsk = (extension: string): boolean => byId(extension) !== undefined;

/** Forget what was found: asks first. */
export function startForget(extension: string, file: number): void {
  forgetting.value = { extension, file, name: nameById(extension) };
}

/** Cancel in Forget's question. */
export function cancelForget(): void {
  forgetting.value = null;
}

/** Forget in Forget's question: the extension's results of the file dropped. */
export async function confirmForget(): Promise<boolean> {
  const f = forgetting.value;
  if (f === null) return false;
  forgetting.value = null;
  return press(f.extension, f.file, "forget", () => api.forgetExtensionFound(f.extension, f.file));
}

/** The chip of what an extension found: Found by <name>, its version (older ones said), its capped score, and when in its title. */
export function chipOf(f: api.FoundBy): { label: string; detail: string; score: string; title: string } {
  const name = nameById(f.extension);
  const values = { name, version: f.version, when: whenText(f.atMs), cap: formatPercent(EXTENSION_CAP) };
  return {
    label: t("viewer.source.foundBy", { name }),
    detail: f.older ? t("viewer.source.foundBy.older", { version: f.version }) : f.version,
    score: formatPercent(f.confidence),
    title: t(f.older ? "viewer.source.foundBy.titleOlder" : "viewer.source.foundBy.title", values),
  };
}

/** The names of the extensions whose claim is the file's site: Found from's words for them. */
export const namesOnSite = (data: api.FileSource): string[] =>
  data.foundBy.filter((f) => f.site === data.site).map((f) => nameById(f.extension));
