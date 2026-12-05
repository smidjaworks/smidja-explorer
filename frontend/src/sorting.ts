// The order the open folder is listed in (ADR 0035): its keys, whether the
// folder has an order of its own or follows the default one, and the ways to
// change it. A collection keeps the order last picked in it for the session
// (ADR 0046 §2). Every change lists the folder again (relisting.ts);
// state.ts, which lists it, gives a folder that arrives its order (`arriving`,
// `put`).

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { info } from "./boot";
import * as flt from "./filter";
import { changeFilter, filter, setBestMatch } from "./filtering";
import * as ord from "./order";
import { complain } from "./problem";
import { openDir, resort } from "./relisting";

/** The keys the open folder is listed in, each with its direction (ADR 0035). */
export const order = signal<readonly api.SortBy[]>(ord.fallback);
/** The open folder has an order of its own; otherwise it follows the default order. */
export const ownOrder = signal(false);

/** How a folder is ordered: by its own order, or by the default one. */
export interface Sorted {
  order: readonly api.SortBy[];
  own: boolean;
}

/** The order every folder without one of its own follows, as the settings hold it. */
export function defaultOrder(): readonly api.SortBy[] {
  const kept = ord.valid(info.value?.settings?.defaultOrder);
  return kept.length > 0 ? kept : ord.fallback;
}

/** The order a folder arrives in. */
export function arriving(loc: api.Location): Sorted {
  const own = ord.valid(loc.order);
  return own.length > 0 ? { order: own, own: true } : { order: defaultOrder(), own: false };
}

/** The order on screen. */
export const shown = (): Sorted => ({ order: order.value, own: ownOrder.value });

/** The list on screen is in this order: a folder arrived, or a tab came back. */
export function put(sorted: Sorted): void {
  order.value = sorted.order;
  ownOrder.value = sorted.own;
}

/** The order last picked in each collection this session: "Your order", or keys (ADR 0046 §2). */
const collectionOrders = new Map<number, { yourOrder: boolean; order: readonly api.SortBy[] }>();

/** The order a collection is listed in when it is shown: "Your order" until keys were picked in it this session. Puts those keys on screen. */
export function enterCollection(collection: number): { yourOrder: boolean } {
  const kept = collectionOrders.get(collection);
  if (kept && !kept.yourOrder) order.value = kept.order;
  return { yourOrder: kept?.yourOrder ?? true };
}

/** "Your order" orders the list: a collection is listed in the owner's order. */
export const yourOrder = (): boolean => filter.value.yourOrder && flt.listsCollection(filter.value);

/** The open folder is listed in this order from now on, and it is stored with the folder (ADR 0035). */
export function pickOrder(next: readonly api.SortBy[]): void {
  const dir = openDir();
  const inCollection = flt.listsCollection(filter.value);
  batch(() => {
    order.value = next;
    if (!inCollection) ownOrder.value = true;
    if (filter.value.bestMatch || filter.value.yourOrder)
      filter.value = { ...filter.value, bestMatch: false, yourOrder: false };
  });
  if (inCollection) collectionOrders.set(filter.value.collection, { yourOrder: false, order: next });
  else if (dir !== undefined) api.setOrder(dir, next).catch(complain);
  resort();
}

/** "Your order" orders the collection listed again, and is kept for it. */
export function setYourOrder(): void {
  const f = filter.value;
  if (!flt.listsCollection(f) || f.yourOrder) return;
  collectionOrders.set(f.collection, { yourOrder: true, order: order.value });
  changeFilter({ ...f, yourOrder: true, bestMatch: false });
}

/** A quick key, or a click on a column: that key alone. Choosing the key that is already alone turns it round. */
export const setSort = (key: api.SortKey): void => pickOrder(ord.only(order.value, key));

/** A quick key while "Best match" orders a search: the folder's order again when it is that key alone; else that key alone, as setSort. */
export function quickSort(key: api.SortKey): void {
  if (filter.value.bestMatch && ord.single(order.value)?.key === key) setBestMatch(false);
  else setSort(key);
}

/** Shift and a click on a column: the key goes after the others. */
export const thenSort = (key: api.SortKey): void => pickOrder(ord.after(order.value, key));

/** The open folder gives up its own order and follows the default again. */
export function useDefaultOrder(): void {
  const dir = openDir();
  batch(() => {
    order.value = defaultOrder();
    ownOrder.value = false;
  });
  if (dir !== undefined) api.setOrder(dir, []).catch(complain);
  resort();
}

/** The default order changed: the open folder follows it unless it has its own. */
export function followDefault(): void {
  if (ownOrder.value || ord.same(order.value, defaultOrder())) return;
  order.value = defaultOrder();
  resort();
}
