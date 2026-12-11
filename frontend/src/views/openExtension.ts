// The way from a toast, a place or a dialog to the Extensions tab (board
// 223): an extension's page, at its top or at its Activity (Open log), or
// the tab's Updates.

import type { PagePart } from "../extensionpage";
import { openPage } from "../extensionsview";
import { openExtensions } from "../tabs";

/** Opens an extension's page in the Extensions tab; at Activity for Open log. */
export const openExtensionPage = (id: string, at: PagePart | null = null): void => openPage(id, at);

/** Open log: the extension's page at its Activity, its latest calls. */
export const openExtensionLog = (id: string): void => openExtensionPage(id, "activity");

/** Open Updates (board 210's toast): the Extensions tab at Updates, with what the daily check found. */
export const openExtensionUpdates = (): void => openExtensions("updates");
