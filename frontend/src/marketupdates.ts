// Settings › Extensions › Updates (board 210): the sources the installed
// extensions came from read again when Updates opens or on Check now, and
// the updates each offers for its own, worked out on this computer. Each
// opens the update review (board 192) through Install's way
// (marketinstall.ts); Review all reviews every one offered at once
// (marketreviewall.ts). The daily check (off by default) is Go's: what it
// found comes here as an event, with one toast when something is new.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { MarketUpdate, MarketUpdates } from "./api";
import { failure } from "./apiError";
import { dialogSignal } from "./dialogsession";
import { live } from "./live";
import { loadState, marketChange, sayRevoked, state } from "./market";
import { say } from "./notice";

/** What the last check found; null before one. */
export const updates = signal<MarketUpdates | null>(null);
/** When the last check ended, in Unix ms; 0 before one. */
export const checkedMs = signal(0);
/** A check on its way. */
export const checking = signal(false);
/** The update whose release notes are open (What changed), null for none. */
export const notesOpen = dialogSignal<MarketUpdate>();

const check = failure();
/** Why the last check failed; null when it did not. */
export const failed = check.error;

/** Keeps what a check found. */
function found(u: MarketUpdates): void {
  updates.value = u;
  check.dismiss();
  checkedMs.value = Date.now();
  sayRevoked(u.read);
}

/** Reads the sources again and the updates they offer; asks nothing while the switch is off. */
export async function checkUpdates(): Promise<void> {
  if (checking.value) return;
  checking.value = true;
  try {
    await loadState();
    if (state.value?.on !== true) return;
    found(await api.marketUpdates());
  } catch (err) {
    check.fail(err);
  } finally {
    checking.value = false;
  }
}

/** Whether an update is offered: neither waiting for a newer app nor below the least level. */
export const offered = (u: MarketUpdate): boolean => u.waits === "";

/** The version of the update the last check offered for an extension, "" for none: Installed's Update waiting. */
export function listedUpdate(id: string): string {
  const u = updates.value?.updates.find((x) => x.id === id && offered(x));
  return u?.version ?? "";
}

/** Switches the daily check on or off. */
export const setDaily = (on: boolean): Promise<boolean> => marketChange(() => api.setMarketDaily(on));

/** What the daily check found: kept as Check now's, and one toast when an update is new. */
function heard(u: MarketUpdates, fresh: number): void {
  found(u);
  if (fresh > 0) say({ kind: "extensionUpdates", count: fresh });
}

/** For the tests: nothing checked. */
export function resetUpdates(): void {
  updates.value = null;
  checkedMs.value = 0;
  notesOpen.value = null;
  check.dismiss();
}

live("marketupdates", { listen: () => void api.onMarketChecked(heard) });
