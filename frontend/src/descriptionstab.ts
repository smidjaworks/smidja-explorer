// The Descriptions tab among the others (boards 96 and 239): what it reads
// when it comes on screen, what it is opened on, what it keeps between runs
// and when it is closed; the question before a text not saved in Reading is
// closed with it; and, kept up to date with Go, the counts for the sidebar's
// row and the list or the picture read while the tab is open; the groups at
// its left are descriptiongroups.ts.

import * as api from "./api";
import { live } from "./live";
import * as dg from "./descriptiongroups";
import * as dv from "./descriptionsview";
import { keptOf, queryFrom } from "./descriptionsquery";
import * as rd from "./descriptionsreading";
import { descriptionsShown, openDescriptions, screen } from "./tabs";
import { unsavedText } from "./unsaved";

/** The tab comes on screen: the counts, and the list or the picture read, as they are now. */
export async function open(): Promise<void> {
  await Promise.all([dv.readCounts(), dg.load(), rd.reading.value ? rd.changed() : dv.openList()]);
}

/** "Search in the descriptions" from the search field's menu, or "All descriptions" from the viewer: the tab with a search typed, or as it was. */
export function begin(text?: string): void {
  if (text === undefined) {
    if (!rd.reading.value) dv.findFocus.value++;
    return;
  }
  const asking = rd.unsaved();
  rd.leave(() => {
    rd.close();
    dv.drop();
    dv.findFocus.value++;
    const sort = text.trim() === "" ? dv.query.value.sort : "best";
    dv.query.value = { ...dv.query.value, text, sort };
    if (asking) void dv.openList(); // the tab came on screen before the answer
  });
}

/** The tab was closed: Reading with it, and the rows past the first page. */
export function closed(): void {
  rd.close();
  dv.trim();
}

/** Before the tab closes: true when a text not saved keeps it open and is asked about first; `then` closes it after the answer. */
export function holds(then: () => void): boolean {
  if (!rd.unsaved()) return false;
  rd.leave(then);
  return true;
}

// ---- the count for the sidebar ----

/** While descriptions are written and the tab is not shown, the counts are read at most this often. */
export const COUNT_EVERY_MS = 3000;

let stops: (() => void)[] = [];
let waiting: ReturnType<typeof setTimeout> | undefined;

/** Reads the counts for the sidebar's row (board 96, D2). A failure leaves them as they were: the sidebar is no place for it. */
export async function recount(): Promise<void> {
  try {
    dv.counts.value = await api.descriptionCounts();
  } catch {
    // read again after the next description
  }
}

/** Counts once COUNT_EVERY_MS after the first change, however many follow. */
function recountSoon(): void {
  if (waiting !== undefined) return;
  waiting = setTimeout(() => {
    waiting = undefined;
    void recount();
  }, COUNT_EVERY_MS);
}

/** Descriptions were written: the counts read again, at once with what the tab shows while it is open, else a little later. */
function changed(isOpen: () => boolean): void {
  if (isOpen()) void open();
  else recountSoon();
}

/** Counts now for the sidebar, and listens to descriptions.changed. */
export function listen(isOpen: () => boolean): void {
  stops.forEach((stop) => stop());
  void recount();
  stops = [api.onDescriptionsChanged(() => changed(isOpen))];
}

/** What is marked NSFW, or whether it is shown, changed: the counts, and the list or what Reading walks. */
async function marksChanged(): Promise<void> {
  if (!descriptionsShown()) await recount();
  else if (rd.reading.value) await Promise.all([dv.readCounts(), rd.askAgain()]);
  else await open();
}

/** Takes back the choices kept with the tab. */
function restore(text: string): void {
  dv.query.value = queryFrom(text) ?? dv.query.value;
}

screen("descriptions", {
  shown: () => void open(),
  again: () => void dv.openList(),
  aim: begin,
  kept: () => keptOf(dv.query.value),
  restore,
  closed,
  holds,
});

// The text not saved in Reading, for the app's end.
unsavedText("descriptions", {
  ...rd.field,
  show: () => {
    if (!descriptionsShown()) openDescriptions();
  },
});

// Kept up to date with Go (live.ts).
live("descriptionstab", {
  listen: () => listen(descriptionsShown),
  after: ["describing"],
  onHiding: (gone) => rd.without(dv.goneBy(gone)),
  onNsfw: () => void marksChanged(),
});
