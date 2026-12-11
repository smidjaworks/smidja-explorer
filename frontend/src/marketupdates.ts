// Settings › Extensions › Updates (board 210): the sources the installed
// extensions came from read again when Updates opens or on Check now, and
// the updates each offers for its own, worked out on this computer. Each
// opens the update review (board 192) through Install's way (marketinstall.ts).

import { signal } from "@preact/signals";
import * as api from "./api";
import type { MarketUpdates } from "./api";
import { loadState, marketFail, sayRevoked, state } from "./market";

/** What the last check found; null before one. */
export const updates = signal<MarketUpdates | null>(null);
/** When the last check ended, in Unix ms; 0 before one. */
export const checkedMs = signal(0);
/** A check on its way. */
export const checking = signal(false);

/** Reads the sources again and the updates they offer; asks nothing while the switch is off. */
export async function checkUpdates(): Promise<void> {
  if (checking.value) return;
  await loadState();
  if (state.value?.on !== true) return;
  checking.value = true;
  try {
    const u = await api.marketUpdates();
    updates.value = u;
    checkedMs.value = Date.now();
    sayRevoked(u.read);
  } catch (err) {
    marketFail(err);
  } finally {
    checking.value = false;
  }
}

/** For the tests: nothing checked. */
export function resetUpdates(): void {
  updates.value = null;
  checkedMs.value = 0;
}
