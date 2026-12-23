// The Extensions tab (ADR 0076, boards 223 to 227): which view it shows
// (Discover, Installed, Updates), the way to each, and what the tab does
// when it opens, comes back or closes. Discover reads the sources the
// first time it opens in a run, with the switch on, and one added or
// switched on since when it opens or comes back; Updates looks for updates
// each time it is opened. The switches over all extensions and the
// sources are in Settings › Extensions.

import { computed } from "@preact/signals";
import * as x from "./extensions";
import * as m from "./market";
import * as mu from "./marketupdates";
import { openExtensions, screen, type ExtensionsView } from "./tabs";

/** The views in the column's order (board 223). */
export const VIEWS: readonly ExtensionsView[] = ["discover", "installed", "updates"];

/** How many updates are offered for what is installed: Updates' alert in the column and the sidebar. */
export const waitingUpdates = computed<number>(() => mu.waitingOffered.value.length);

/** Shows a view of the tab: an extension's page put away, Discover's list read, Updates looked for. */
export async function showView(view: ExtensionsView): Promise<void> {
  x.back();
  await m.openSegment(view);
  if (view === "updates") await mu.checkUpdates();
}

/** The view the tab was opened at, taken when it shows. */
let aimed: ExtensionsView | undefined;
/** Whether the tab was shown in this run: the first time, the view shown is read. */
let opened = false;

/** The tab comes on screen, or was opened again on a view while shown: that view, else the one shown last, read the first time. */
function arrive(): void {
  const view = aimed;
  aimed = undefined;
  if (view !== undefined) void showView(view);
  else if (!opened) void m.openSegment(m.segment.value);
  else if (m.segment.value === "discover" && x.shown.value === null) void m.readDiscover();
  opened = true;
}

screen("extensions", {
  aim: (view) => {
    aimed = view;
  },
  shown: arrive,
  again: arrive,
  closed: () => x.leave(),
});

/** An installed extension's page in the tab, at its Activity for Open log. */
export function openPage(id: string, at: x.PagePart | null = null): void {
  openExtensions("installed");
  x.open(id, at);
}
