// The settings: what is stored of them, and the screen that changes them.
// They arrive with the boot information; a change is stored at once.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as lib from "./library";
import * as s from "./state";
import { applyTheme, asTheme, type Theme } from "./theme";

/** The settings screen lies over the browser. */
export const open = signal(false);

/** The sections of the screen, in the order of their list. */
export const sections = ["folders", "files", "data", "appearance", "about"] as const;
export type Section = (typeof sections)[number];

/** The section that is shown. */
export const section = signal<Section>("folders");

export function show(): void {
  open.value = true;
}

export function hide(): void {
  open.value = false;
}

/** Whether the owner has switched deleting on. Off until the settings have been read (ADR 0033). */
export function allowDelete(): boolean {
  return s.info.value?.settings?.allowDelete ?? false;
}

/** The order every folder without one of its own follows (ADR 0035). */
export const defaultOrder = (): readonly api.SortBy[] => s.defaultOrder();

/** Stores the default order; the open folder follows it unless it has its own. */
export async function setDefaultOrder(next: readonly api.SortBy[]): Promise<void> {
  const boot = s.info.value;
  if (!boot) return;
  const settings: api.Settings = { ...boot.settings, defaultOrder: [...next] };
  try {
    await api.saveSettings(settings);
    s.info.value = { ...boot, settings };
    s.followDefault();
  } catch (err) {
    s.problem.value = api.toApiError(err);
  }
}

/** The theme chosen in the settings; the system's until one is. */
export function theme(): Theme {
  return asTheme(s.info.value?.settings?.theme);
}

/** Stores the theme and shows it at once. */
export async function setTheme(next: Theme): Promise<void> {
  const boot = s.info.value;
  if (!boot) return;
  const settings: api.Settings = { ...boot.settings, theme: next };
  applyTheme(next);
  try {
    await api.saveSettings(settings);
    s.info.value = { ...boot, settings };
  } catch (err) {
    applyTheme(asTheme(boot.settings.theme));
    s.problem.value = api.toApiError(err);
  }
}

/** Whether hidden and system files are shown. Off until the settings have been read (ADR 0020). */
export function showHidden(): boolean {
  return s.info.value?.settings?.showHidden ?? false;
}

/**
 * Stores the switch for hidden files. Once the Go side has it, what is on
 * screen is read again: the open folder, the tree and the library counts.
 */
export async function setShowHidden(on: boolean): Promise<void> {
  const boot = s.info.value;
  if (!boot) return;
  const next: api.Settings = { ...boot.settings, showHidden: on };
  try {
    await api.saveSettings(next);
    s.info.value = { ...boot, settings: next };
  } catch (err) {
    s.problem.value = api.toApiError(err);
    return;
  }
  s.reloadShown();
  await lib.load();
}

/** Stores the switch. It shows the new state only once the Go side has it. */
export async function setAllowDelete(on: boolean): Promise<void> {
  const boot = s.info.value;
  if (!boot) return;
  const next: api.Settings = { ...boot.settings, allowDelete: on };
  try {
    await api.saveSettings(next);
    s.info.value = { ...boot, settings: next };
  } catch (err) {
    s.problem.value = api.toApiError(err);
  }
}
