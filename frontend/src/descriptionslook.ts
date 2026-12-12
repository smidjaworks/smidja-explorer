// How the Descriptions tab lists (board 239): as cards, the first time, or
// as lines. One setting, kept between starts; the tab opens in the view it
// was left in, never in Reading (descriptionsreading.ts). Each view's
// scroll is kept too, so coming back from Reading finds the list as it was.

import { signal } from "@preact/signals";
import * as api from "./api";
import { live } from "./live";
import * as problem from "./problem";

export const views = ["lines", "cards"] as const;
export type ListView = (typeof views)[number];

/** The view until the owner changes it. */
export const DEFAULT_VIEW: ListView = "cards";

/** The view the tab lists in. */
export const view = signal<ListView>(DEFAULT_VIEW);

/** Where each view was scrolled to, in px from its top, for the list as it is now. */
const tops: Record<ListView, number> = { lines: 0, cards: 0 };

export const topOf = (v: ListView): number => tops[v];
export const scrolled = (v: ListView, top: number): void => void (tops[v] = top);

/** Goes up with every new list: its view is drawn afresh, from the top. */
export const listNo = signal(0);

/** A new list: both views start at its top. */
export function toTop(): void {
  listNo.value++;
  tops.lines = 0;
  tops.cards = 0;
}

let saves: Promise<void> = Promise.resolve(); // one after another, so the last view chosen is the one kept

/** Lists in this view from now on, also after a restart. */
export function setView(next: ListView): void {
  if (next === view.value) return;
  view.value = next;
  saves = saves.then(() => api.saveDescriptionsView(next)).catch(problem.complain);
}

/** Takes the view kept by the last run from the boot information; none kept, or one not offered, is the default. */
export function startView(boot: api.BootInfo | null): void {
  view.value = views.find((v) => v === boot?.settings.descriptionsView) ?? DEFAULT_VIEW;
}

// Read at the start, before the tab is first drawn (live.ts).
live("descriptionslook", { booted: startView });
