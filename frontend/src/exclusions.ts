// What is left out of the library (ADR 0025, design board 19): folders
// chosen in the settings, folders holding a .ignore file, and names. The Go
// side keeps the rules and walks the library folders again when they change.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as lib from "./library";

/** The excluded folders and names; empty until the settings have asked. */
export const current = signal<api.Exclusions>({ dirs: [], patterns: [] });

/** Why the last change was refused; null when nothing went wrong. */
export const refused = signal<api.ApiError | null>(null);

/** Reads the exclusions again. */
export async function load(): Promise<void> {
  try {
    current.value = await api.exclusions();
  } catch (err) {
    refused.value = api.toApiError(err);
  }
}

/** Runs a change, then reads the exclusions and the library folders, whose counts follow. */
async function change(run: () => Promise<void>): Promise<void> {
  try {
    refused.value = null;
    await run();
    await Promise.all([load(), lib.load()]);
  } catch (err) {
    refused.value = api.toApiError(err);
  }
}

/** Asks for a folder with the dialog of the system and leaves it out. A cancelled dialog changes nothing. */
export async function excludeDir(title: string): Promise<void> {
  const path = await api.pickFolder(title).catch((err: unknown) => {
    refused.value = api.toApiError(err);
    return "";
  });
  if (path) await change(() => api.excludeDir(path));
}

/** Takes a folder chosen here off the list. */
export const includeDir = (path: string): Promise<void> => change(() => api.includeDir(path));

/** Adds an excluded name; a blank one or one already there changes nothing. */
export async function addPattern(text: string): Promise<void> {
  const name = text.trim();
  const now = current.value.patterns;
  if (!name || now.some((p) => p.toLowerCase() === name.toLowerCase())) return;
  await change(() => api.setExcludePatterns([...now, name]));
}

/** Takes an excluded name off the list. */
export function removePattern(name: string): Promise<void> {
  return change(() => api.setExcludePatterns(current.value.patterns.filter((p) => p !== name)));
}

/** Shows the .ignore file of a folder in Explorer. */
export const showIgnoreFile = (path: string): Promise<void> => change(() => api.showIgnoreFile(path));

export function dismiss(): void {
  refused.value = null;
}
