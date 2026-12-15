// Taking over the updates (ADR 0076, board 208): an extension installed
// from a file or another source, that the page's source lists signed by
// the same key, gets its updates from that source once the owner confirms
// in a dialog naming the source, its address and the key. Go checks the
// key again and refuses anything else.

import * as api from "./api";
import type { MarketItemDetails } from "./api";
import { dialogSignal } from "./dialogsession";
import { byId } from "./extensionlist";
import { marketChange, reloadItem, state } from "./market";
import { idOf } from "./marketstate";

/** The confirmation: the item, its source's name and address, and the key both are signed by. */
export interface TakeOverDialog {
  source: string;
  name: string;
  sourceName: string;
  address: string;
  key: string;
}
export const takeOverDialog = dialogSignal<TakeOverDialog>();

/** Opens the confirmation for the page's item; the key is the installed copy's. */
export function startTakeOver(i: MarketItemDetails): void {
  const address = state.value?.sources.find((s) => s.id === i.source)?.base ?? "";
  const key = byId(idOf(i))?.signer ?? i.key;
  takeOverDialog.value = { source: i.source, name: i.name, sourceName: i.sourceName, address, key };
}

export const closeTakeOver = (): void => {
  takeOverDialog.value = null;
};

/** Takes the updates over, then reads the page again: it says Installed from this source, or Update when one is listed. */
export async function confirmTakeOver(): Promise<void> {
  const d = takeOverDialog.value;
  if (d === null) return;
  takeOverDialog.value = null;
  if (await marketChange(() => api.takeOverMarketItem(d.source, d.name))) await reloadItem(d.source, d.name);
}
