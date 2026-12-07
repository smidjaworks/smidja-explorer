// A tab's part of the state (ADR 0022). The signals of state.ts, sorting.ts,
// filtering.ts, viewmode.ts and problem.ts hold the active tab; a tab that is
// left keeps its part of them as a TabState (`save`), and gets it back when
// it is shown again (`load`), read again from the disk. tabs.ts keeps the
// tabs.

import { batch } from "@preact/signals";
import type * as api from "./api";
import * as flt from "./filter";
import { filter } from "./filtering";
import { failure, problem } from "./problem";
import * as rows from "./rows";
import * as sorting from "./sorting";
import * as nav from "./state";
import * as viewmode from "./viewmode";

/** A tab's part of the state, kept while another tab is shown. */
export interface TabState extends nav.Place {
  order: readonly api.SortBy[];
  ownOrder: boolean;
  filter: flt.Filter;
  /** How far down the list was scrolled. */
  top: number;
  failure: api.ApiError | null;
}

/** The state of a new tab: nothing open yet. */
export function blank(): TabState {
  return { ...nav.nowhere(), order: sorting.defaultOrder(), ownOrder: false, filter: flt.none, top: 0, failure: null };
}

/** The active tab's part of the state, as it is now. */
export function save(): TabState {
  return {
    ...nav.leave(),
    order: sorting.order.value,
    ownOrder: sorting.ownOrder.value,
    filter: filter.value,
    top: viewmode.scrolledTo(),
    failure: failure.value,
  };
}

/** Puts a tab's state in place of the active one's, then reads its folder again: it may have changed while hidden. */
export function load(t: TabState): void {
  nav.halt();
  rows.forget();
  batch(() => {
    nav.comeBack(t);
    sorting.put({ order: t.order, own: t.ownOrder });
    filter.value = t.filter;
    viewmode.startAt(t.top);
    viewmode.enter(t.location?.dir.id ?? null);
    failure.value = t.failure;
    problem.value = null;
    rows.listReplaced();
  });
  nav.resume(t);
}
