// The way from a toast, a place or a dialog to an extension's page in
// Settings › Extensions, at its top or at its Activity (Open log).

import * as x from "../extensions";
import type { PagePart } from "../extensionpage";
import { openSegment } from "../market";
import { openSettingsAt } from "../tabs";

/** Opens an extension's page in Settings › Extensions; at Activity for Open log. */
export function openExtensionPage(id: string, at: PagePart | null = null): void {
  openSettingsAt("extensions");
  x.open(id, at);
}

/** Open log: the extension's page at its Activity, its latest calls. */
export const openExtensionLog = (id: string): void => openExtensionPage(id, "activity");

/** Open Updates (board 210's toast): Settings › Extensions at its Updates, with what the daily check found. */
export function openExtensionUpdates(): void {
  openSettingsAt("extensions");
  x.back();
  void openSegment("updates");
}
