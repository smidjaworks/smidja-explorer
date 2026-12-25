// What the app reads once, when its window opens: the boot information
// (the settings as they were, the versions, how the system writes paths:
// folderpath.ts takes that, and which system it is: the texts follow it), the worker's state, which then follows its
// events, and the top of the folder tree. state.ts starts it
// with the browser (`start` there); app.tsx starts everything else after it.

import { signal } from "@preact/signals";
import * as api from "./api";
import { setPathRule } from "./folderpath";
import { setSystem } from "./i18n";
import { inTurn } from "./inturn";
import { complain } from "./problem";
import { applyTheme, asTheme } from "./theme";

/** What Boot answered; null until it has. */
export const info = signal<api.BootInfo | null>(null);
/** The worker's state, the newest by its revision. */
export const worker = signal<api.WorkerState | null>(null);
/** The standard folders and the drives; null until they are read. */
export const places = signal<api.Roots | null>(null);

/** The top of the tree: the standard folders, then the drives. */
export function roots(): readonly api.DirNode[] {
  const p = places.value;
  return p ? [...(p.known ?? []), ...(p.drives ?? [])] : [];
}

/** The start folder: the first standard folder (pictures), or the first drive. */
export const startDir = (): api.DirNode | undefined => roots()[0];

/** Shows settings as changed; Go has them already, or is about to. Nothing before the settings have been read. */
export function show(changed: Partial<api.Settings>): void {
  const held = info.value;
  if (held) info.value = { ...held, settings: { ...held.settings, ...changed } };
}

const saves = inTurn();

/**
 * Shows settings as changed at once, then keeps them with `save`, one save after another, so the last change made is
 * the one kept; a failure to keep them shows as the window's problem. Nothing before the settings have been read.
 */
export async function keep(changed: Partial<api.Settings>, save: () => Promise<unknown>): Promise<void> {
  if (!info.value) return;
  show(changed);
  await saves(save);
}

/** The worker's state follows what is newer than what is held. */
function workerNow(next: api.WorkerState): void {
  if (!worker.value || next.rev > worker.value.rev) worker.value = next;
}

/**
 * Starts reading. Once the boot information and the top of the tree are
 * there, `first` opens what is shown first. Returns the boot information
 * once Boot has answered, null when it failed; Go sends events only from
 * Boot on (docs/wails.md).
 */
export function start(first: (boot: api.BootInfo | null) => void): Promise<api.BootInfo | null> {
  api.onWorkerState(workerNow);
  const booted = api.boot().then(
    (b) => {
      info.value = b;
      setPathRule(b.pathSep, b.namesFoldCase);
      setSystem(b.system);
      applyTheme(asTheme(b.settings.theme));
      workerNow(b.worker);
      return b;
    },
    (err: unknown) => {
      complain(err);
      return null;
    },
  );
  api
    .roots()
    .then(async (r) => {
      places.value = r;
      first(await booted);
    })
    .catch(complain);
  return booted;
}

/** Reads the top of the tree again, after the library folders changed. */
export async function reloadRoots(): Promise<void> {
  places.value = await api.roots();
}
