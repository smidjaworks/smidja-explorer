// The file log in the settings (design boards 7 and 56, ADR 0050): how much
// of the reading of files it writes down, where it is, and whether it can be
// written. While it cannot, every change to the owner's files is refused and
// a banner says so across the app.

import { signal } from "@preact/signals";
import * as api from "./api";
import { updateSettings } from "./settings";
import * as problem from "./problem";
import * as boot from "./boot";
import { live } from "./live";

/** The newest filelog.state taken; 0 before the first. */
let rev = 0;

/** Where the log is and how large; null until the section reads it. */
export const info = signal<api.FileLogInfo | null>(null);
/** False while the log cannot be written. */
export const writable = signal(true);

/** The level of the setting; Off until the settings are read. */
export function level(): api.FileLogLevel {
  const now = boot.info.value?.settings?.fileLog;
  return api.FILE_LOG_LEVELS.find((l) => l === now) ?? "off";
}

/** Stores the level; Go uses it at once. */
export async function setLevel(next: api.FileLogLevel): Promise<void> {
  await updateSettings({ fileLog: next });
}

/** Reads where the log is, how large, and whether it can be written. */
export async function load(): Promise<void> {
  try {
    const now = await api.fileLogInfo();
    info.value = now;
    if (rev === 0) writable.value = now.writable; // an event since says it better
  } catch (err) {
    problem.complain(err);
  }
}

/** Shows the log in Explorer. */
export function reveal(): void {
  void api.revealFileLog().catch(problem.complain);
}

/** Shows the data folder: the banner's way to see what is wrong with its drive. */
export function openDataFolder(): void {
  void api.openDataFolder().catch(problem.complain);
}

/** Reads whether the log can be written, and listens for the changes. */
export function listen(): () => void {
  void load();
  return api.onFileLog((now) => {
    if (now.rev < rev) return;
    rev = now.rev;
    writable.value = now.writable;
  });
}

// Kept up to date with Go (live.ts).
live("filelog", { listen });
