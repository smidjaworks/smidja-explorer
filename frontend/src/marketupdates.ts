// Settings › Extensions › Updates (board 210): the sources the installed
// extensions came from read again when Updates opens or on Check now, and
// the updates each offers for its own, worked out on this computer. Each
// opens the update review (board 192) through Install's way
// (marketinstall.ts); Review all reviews every one offered at once
// (marketreviewall.ts). The daily check (off by default) is Go's: what it
// found comes here as an event, with one toast when something is new.

import { computed, signal } from "@preact/signals";
import * as api from "./api";
import type { MarketUpdate, MarketUpdates } from "./api";
import { failure } from "./apiError";
import { dialogSignal } from "./dialogsession";
import { byId, list } from "./extensionlist";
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

/** Whether an update is still one: its extension installed, at another version. All of them while the list is not read. */
function stillWaits(u: MarketUpdate): boolean {
  if (list.value === null) return true;
  const e = byId(u.id);
  return e !== undefined && e.version !== u.version;
}

/** The updates of the last check still waiting, one installed since left out; none while the marketplace is off. The one list Updates, Review all, the alerts and Installed's rows read. */
export const waiting = computed<readonly MarketUpdate[]>(() =>
  state.value?.on === false ? [] : (updates.value?.updates ?? []).filter(stillWaits),
);

/** Those of them offered now: what Review all takes and the alerts count. */
export const waitingOffered = computed<readonly MarketUpdate[]>(() => waiting.value.filter(offered));

/** The version of the update waiting for an extension, "" for none: Installed's Update waiting. */
export const listedUpdate = (id: string): string => waitingOffered.value.find((x) => x.id === id)?.version ?? "";

/** Switches the daily check on or off. */
export const setDaily = (on: boolean): Promise<boolean> => marketChange(() => api.setMarketDaily(on));

/** What the daily check found: kept as Check now's, and one toast when an update is new. */
function heard(u: MarketUpdates, fresh: number): void {
  found(u);
  if (fresh > 0) say({ kind: "extensionUpdates", count: fresh });
}

live("marketupdates", { listen: () => void api.onMarketChecked(heard) });
