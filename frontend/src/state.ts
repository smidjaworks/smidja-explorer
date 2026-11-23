// What the base browser holds, and the actions that change it. Components
// read the signals and call the actions; only this module calls the API.

import { signal } from "@preact/signals";
import * as api from "./api";

export const info = signal<api.BootInfo | null>(null);
export const worker = signal<api.WorkerState | null>(null);
export const places = signal<api.Roots | null>(null);

/** The open folder; null shows the list of places. */
export const location = signal<api.Location | null>(null);
/** Every file of the open folder, in order. Rows come as they scroll into view. */
export const ids = signal<number[]>([]);
/** Goes up whenever the list is replaced, even by an equal one: the rows held for the old one are gone. */
export const generation = signal(0);
/** Goes up whenever rows arrive, so the grid draws again. */
export const rowsVersion = signal(0);
export const sort = signal<api.SortKey>("created");
export const ascending = signal(false);
export const busy = signal(false);
/** The last error. The view turns it into text, so the text follows the language. */
export const problem = signal<api.ApiError | null>(null);

const rowCache = new Map<number, api.FileRow>();
const asked = new Set<number>();
let opening = 0; // a newer open makes the answer of an older one unwanted
type Opener = () => Promise<api.Location>;
let current: Opener | null = null; // opens the folder on screen again
let pending: Opener | null = null; // the open still under way, if any

export const row = (id: number): api.FileRow | undefined => rowCache.get(id);

export function start(): void {
  api.onWorkerState((next) => {
    if (!worker.value || next.rev > worker.value.rev) worker.value = next;
  });
  api
    .boot()
    .then((b) => {
      info.value = b;
      if (!worker.value || b.worker.rev > worker.value.rev) worker.value = b.worker;
    })
    .catch(report);
  api
    .roots()
    .then((r) => (places.value = r))
    .catch(report);
}

function report(err: unknown): void {
  problem.value = api.toApiError(err);
}

/** Replaces the list and drops every row held for the old one. */
function replace(loc: api.Location | null, list: number[]): void {
  rowCache.clear();
  asked.clear();
  location.value = loc;
  ids.value = list;
  generation.value++;
}

async function show(open: Opener): Promise<void> {
  const mine = ++opening;
  pending = open;
  busy.value = true;
  problem.value = null;
  try {
    const loc = await open();
    const list = await api.filesIn(loc.dir.id, sort.value, ascending.value);
    if (mine !== opening) return;
    current = open;
    replace(loc, list);
  } catch (err) {
    if (mine === opening) report(err);
  } finally {
    if (mine === opening) {
      pending = null;
      busy.value = false;
    }
  }
}

export const openPath = (path: string): Promise<void> => show(() => api.openPath(path.trim()));
export const openDir = (dir: number): Promise<void> => show(() => api.openDir(dir));

export function goUp(): void {
  const loc = location.value;
  if (!loc) return;
  if (loc.dir.parent) void openDir(loc.dir.parent);
  else goHome();
}

export function goHome(): void {
  opening++;
  current = pending = null;
  replace(null, []);
  problem.value = null;
  busy.value = false;
}

export function setSort(key: api.SortKey): void {
  if (sort.value === key) ascending.value = !ascending.value;
  else {
    sort.value = key;
    ascending.value = key === "name"; // names read A to Z; the rest newest or largest first
  }
  // A navigation under way wins: sorting must not take the user back.
  const again = pending ?? current;
  if (again) void show(again);
}

/** Fetches the rows of these IDs that are not held yet. */
export function need(wanted: number[]): void {
  const missing = wanted.filter((id) => !rowCache.has(id) && !asked.has(id));
  if (missing.length === 0) return;
  for (const id of missing) asked.add(id);
  // The guard is the list, not the navigation: a navigation that failed
  // left the list, and the rows asked for it, in place.
  const mine = generation.value;
  api
    .rows(missing)
    .then((got) => {
      if (mine !== generation.value) return;
      for (const r of got) rowCache.set(r.id, r);
      rowsVersion.value++;
    })
    .catch((err) => {
      if (mine !== generation.value) return;
      for (const id of missing) asked.delete(id);
      report(err);
    });
}

export const reveal = (id: number): void => void api.reveal(id).catch(report);
