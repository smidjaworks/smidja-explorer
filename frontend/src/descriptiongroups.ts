// The description groups at the left of the Descriptions tab (ADR 0080,
// board 241): descriptions that say much the same, by the text model, made
// by Go in the background with the look-alikes' method. The side lists them
// largest or most alike first, 20 at a time; Tighter and Looser move the
// likeness two descriptions need. Choosing a group lists only its pictures
// (descriptionsview's query.group); All descriptions lists every one again.
// After descgroups.changed the groups are read again while the tab is shown,
// and the list too while a group is chosen.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import * as dv from "./descriptionsview";
import { live } from "./live";
import { pagedGroups } from "./pagedgroups";
import * as problem from "./problem";
import { descriptionsShown } from "./tabs";

/** How many groups "Show 20 more" adds, and how many are read first. */
export const PAGE = 20;
/** The most groups one call returns. */
const CALL_MAX = 100;

/** How many pictures the groups hold in all. */
export const filesInGroups = signal(0);
/** The likeness two descriptions need to be joined, from 0 to 1. */
export const tau = signal(0);
/** The bounds Looser and Tighter stop at, from 0 to 1. */
export const bounds = signal({ min: 0, max: 1 });
/** Tighter or Looser is making the groups again: both wait. */
export const moving = signal(false);
/** The order of the groups. */
export const order = signal<api.LookalikeOrder>("largest");
/** Why there are no groups to show: no_text_model; empty otherwise. */
export const failed = signal("");

/** No text model is shown in place of the groups; true when it was that. */
function fail(err: unknown): boolean {
  const reason = api.toApiError(err).reason ?? "";
  if (reason !== api.REASON_NO_TEXT_MODEL) return false;
  batch(() => {
    groups.value = [];
    total.value = 0;
    filesInGroups.value = 0;
    failed.value = reason;
  });
  return true;
}

/** Takes a read of the groups from their start. */
function took(page: api.DescriptionGroupPage): void {
  batch(() => {
    groups.value = page.groups;
    total.value = page.total;
    filesInGroups.value = page.files;
    tau.value = page.tau;
    bounds.value = { min: page.minTau, max: page.maxTau };
    failed.value = "";
  });
}

/** The groups in the order chosen, read a page at a time; a superseded read is stopped. */
const paged = pagedGroups({
  query: () => order.value,
  read: (by: api.LookalikeOrder, offset: number, n: number) => api.descriptionGroups(by, offset, n),
  page: PAGE,
  callMax: CALL_MAX,
  took,
  more: "after",
  fail,
});
/** The groups read, in the order chosen; null while they are read. */
export const groups = paged.groups;
/** How many groups there are in all. */
export const total = paged.total;
/** Why the last read of the groups failed; null once one succeeds. */
export const loadFailed = paged.failed;

/** Reads the groups shown again, at least a page. */
export const load = (): Promise<void> => paged.load();

/** Shows 20 more groups. */
export const more = (): Promise<void> => paged.more();

/** The group the list holds, by the file it is named by; 0 for every description. */
export const chosen = (): number => dv.query.value.group;

/** Lists only a group's pictures, or every description with null. */
export function choose(group: api.DescriptionGroup | null): Promise<void> {
  return dv.setGroup(group?.id ?? 0, group?.text ?? "");
}

/** Lists the groups in another order, from the first. */
export function setOrder(next: api.LookalikeOrder): Promise<void> {
  if (next === order.value) return Promise.resolve();
  batch(() => {
    order.value = next;
    groups.value = null;
  });
  return load();
}

/** Half a point: a likeness this near a bound is at it. */
const NEAR = 0.005;

/** Whether Tighter can move the likeness up, and Looser down. */
export const atTightest = (): boolean => tau.value >= bounds.value.max - NEAR;
export const atLoosest = (): boolean => tau.value <= bounds.value.min + NEAR;

/** Moves the likeness a step, then reads the groups, and the list when a group is chosen; a press while one moves, or at the bound, does nothing. */
async function move(call: () => Promise<number>, tighter: boolean): Promise<void> {
  if (moving.value || (tighter ? atTightest() : atLoosest())) return;
  moving.value = true;
  try {
    if (!(await problem.attempt(async () => (tau.value = await call())))) return;
    await reread();
  } finally {
    moving.value = false;
  }
}

/** Tighter: descriptions must be more alike to be joined. */
export const tighter = (): Promise<void> => move(api.descriptionGroupsTighter, true);

/** Looser: descriptions less alike are joined too. */
export const looser = (): Promise<void> => move(api.descriptionGroupsLooser, false);

/** Reads the groups again, and the list while a group is chosen: a group gone lists every description again. */
async function reread(): Promise<void> {
  await load();
  if (chosen() !== 0) await dv.reload();
}

/** The groups were made again, or that news was missed: read again while the tab is shown. */
export function changed(): void {
  if (descriptionsShown()) void reread();
}

let listening = false;

/** Follows descgroups.changed. */
function listen(): void {
  if (listening) return;
  listening = true;
  api.onDescriptionGroupsChanged(changed);
}

// Kept up to date with Go (live.ts).
live("descriptiongroups", {
  onMarked: () => {
    if (descriptionsShown()) void load();
  },
  onHiding: (_gone, all) => {
    if (all) paged.forget();
  },
  listen,
  readAgain: changed,
});
